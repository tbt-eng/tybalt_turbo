package routes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"tybalt/constants"
	"tybalt/errs"
	"tybalt/hooks"
	"tybalt/utilities"

	"github.com/pocketbase/dbx"
	validation "github.com/pocketbase/ozzo-validation/v4"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

// JobUpsertRequest models the request body for creating/updating a job and its
// divisions (rows in job_time_allocations).
//
// LoadedDivisions is the list of divisions the job had when the editor loaded
// it. An update that changes the divisions is refused when the stored list no
// longer matches it, because the save replaces the whole list: an old form
// would otherwise remove a division that someone added in the meantime, such
// as an accepted division proposal (issue 226). A client that leaves it out
// gets no such check.
type JobUpsertRequest struct {
	Job             map[string]any        `json:"job"`
	Allocations     []JobAllocationUpdate `json:"allocations"`
	LoadedDivisions *[]string             `json:"loaded_divisions"`
}

// JobAllocationUpdate is one division on a job or a project request. Turbo no
// longer shows or takes division hours (issue #219), so hours that a client
// still sends are ignored: a division already on the record keeps its stored
// hours, and a new division gets 0. See saveDivisionRows.
type JobAllocationUpdate struct {
	Division string `json:"division"`
}

func allocationDivisionFieldName(index int) string {
	return fmt.Sprintf("allocation_division_%d", index)
}

func basicAllocationValidationError(index int, code string, message string) *errs.HookError {
	return &errs.HookError{
		Status:  http.StatusBadRequest,
		Message: "division validation failed",
		Data: map[string]errs.CodeError{
			allocationDivisionFieldName(index): {
				Code:    code,
				Message: message,
			},
		},
	}
}

func validateAllocationInputs(allocations []JobAllocationUpdate) error {
	if len(allocations) == 0 {
		return &errs.HookError{
			Status:  http.StatusBadRequest,
			Message: "division validation failed",
			Data: map[string]errs.CodeError{
				"allocations": {
					Code:    "required",
					Message: "at least one division is required",
				},
			},
		}
	}

	seen := make(map[string]int, len(allocations))
	for idx, a := range allocations {
		if a.Division == "" {
			return basicAllocationValidationError(idx, "required", "division is required")
		}
		if firstIdx, ok := seen[a.Division]; ok {
			return basicAllocationValidationError(idx, "duplicate_division", fmt.Sprintf("division is already selected on row %d", firstIdx+1))
		}
		seen[a.Division] = idx
	}
	return nil
}

// allocationsDiffer reports whether the divisions sent differ from the
// divisions of the stored rows. Hours are not compared: they are no longer
// sent, and a save keeps the stored hours of each division that stays.
func allocationsDiffer(existing []string, incoming []JobAllocationUpdate) bool {
	if len(existing) != len(incoming) {
		return true
	}

	existingDivisions := make(map[string]bool, len(existing))
	for _, division := range existing {
		if existingDivisions[division] {
			// Treat duplicate existing rows as a mismatch so we normalize on save.
			return true
		}
		existingDivisions[division] = true
	}

	for _, alloc := range incoming {
		if !existingDivisions[alloc.Division] {
			return true
		}
	}

	return false
}

// divisionsChangedSinceLoad reports whether the stored divisions are a
// different set from the divisions the editor loaded.
func divisionsChangedSinceLoad(stored []string, loaded []string) bool {
	storedSet := make(map[string]bool, len(stored))
	for _, division := range stored {
		storedSet[division] = true
	}
	loadedSet := make(map[string]bool, len(loaded))
	for _, division := range loaded {
		loadedSet[division] = true
	}
	if len(storedSet) != len(loadedSet) {
		return true
	}
	for division := range loadedSet {
		if !storedSet[division] {
			return true
		}
	}
	return false
}

// rowDivisions returns the division of each stored row, in order.
func rowDivisions(rows []*core.Record) []string {
	divisions := make([]string, 0, len(rows))
	for _, row := range rows {
		divisions = append(divisions, row.GetString("division"))
	}
	return divisions
}

// saveDivisionRows makes the stored division rows of a job or a project
// request match the divisions sent. It does not touch a row whose division
// stays, so that row keeps its id and its hours. It deletes a row whose
// division was removed, and any second row for one division. It adds a row
// with 0 hours for each new division. newRow returns an unsaved row that
// already refers to the job or the request.
func saveDivisionRows(app core.App, ctx context.Context, rows []*core.Record, incoming []JobAllocationUpdate, newRow func() *core.Record) error {
	wanted := make(map[string]bool, len(incoming))
	for _, a := range incoming {
		wanted[a.Division] = true
	}
	// Deletes come first, because a job or request has one row per division.
	kept := make(map[string]bool, len(rows))
	for _, row := range rows {
		division := row.GetString("division")
		if wanted[division] && !kept[division] {
			kept[division] = true
			continue
		}
		if err := app.DeleteWithContext(ctx, row); err != nil {
			return err
		}
	}
	for _, a := range incoming {
		if kept[a.Division] {
			continue
		}
		row := newRow()
		row.Set("division", a.Division)
		row.Set("hours", 0)
		if err := app.SaveWithContext(ctx, row); err != nil {
			return err
		}
		kept[a.Division] = true
	}
	return nil
}

// createUpsertJobHandler returns a handler that updates a job and its divisions in a single transaction.
func createUpsertJobHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		authRecord := e.Auth
		if authRecord == nil || authRecord.Id == "" {
			return e.Error(http.StatusUnauthorized, "unauthorized", nil)
		}

		jobID := e.Request.PathValue("id")
		if jobID == "" {
			return e.Error(http.StatusBadRequest, "missing job id", nil)
		}

		var req JobUpsertRequest
		if err := json.NewDecoder(e.Request.Body).Decode(&req); err != nil {
			return e.Error(http.StatusBadRequest, "invalid JSON body", err)
		}

		// Basic allocations validation
		if err := validateAllocationInputs(req.Allocations); err != nil {
			var hookErr *errs.HookError
			if errors.As(err, &hookErr) {
				return e.JSON(hookErr.Status, hookErr)
			}
			return e.Error(http.StatusBadRequest, "division validation failed", err)
		}

		var httpResponseStatusCode = http.StatusOK
		var noticeIDs []string

		err := app.RunInTransaction(func(txApp core.App) error {
			// Load the job
			jobRec, err := txApp.FindRecordById("jobs", jobID)
			if err != nil {
				httpResponseStatusCode = http.StatusNotFound
				return &CodeError{
					Code:    "job_not_found",
					Message: fmt.Sprintf("job not found: %v", err),
				}
			}

			// Read the current assignment inside the save transaction.
			canEditDivisions, hasJobClaim, claimErr := jobDivisionEditor(txApp, authRecord, jobRec)
			if claimErr != nil {
				httpResponseStatusCode = http.StatusInternalServerError
				return &CodeError{Code: "claim_check_failed", Message: claimErr.Error()}
			}
			isProposal := strings.HasPrefix(jobRec.GetString("number"), "P")
			// An empty job object is still a full job save and must keep its validation.
			allocationOnly := req.Job == nil
			if !canEditDivisions || (!hasJobClaim && !allocationOnly && !isProposal) {
				httpResponseStatusCode = http.StatusForbidden
				return &CodeError{Code: "job_edit_forbidden", Message: "only job claim holders may change project fields; assigned managers may save divisions only"}
			}

			// The existing editor sends only allocations for managers without the job
			// claim. Do not run full job validation or save the job record here: old
			// projects may lack billing data, and their approved fields must not change.
			// Keep the editing switch and terminal proposal rule in this path because
			// ProcessJobCore normally checks them during a full job edit.
			if allocationOnly {
				if status, err := checkDivisionOnlyEdit(txApp, jobRec); err != nil {
					httpResponseStatusCode = status
					return err
				}
			}

			// Only the dedicated renumber action may change a number. A new number
			// can turn a project into a proposal and clear its approved value.
			if number, ok := req.Job["number"]; ok && fmt.Sprint(number) != jobRec.GetString("number") {
				httpResponseStatusCode = http.StatusBadRequest
				return &CodeError{Code: "number_immutable", Message: "use Change Number to renumber a job"}
			}

			// Update job fields (ignore id/system fields)
			if req.Job != nil {
				for k, v := range req.Job {
					switch k {
					case "id", "collectionId", "collectionName", "created", "updated", "divisions":
						// ignore
					default:
						if jobRec.Collection().Fields.GetByName(k) != nil {
							jobRec.Set(k, v)
						}
					}
				}
			}

			// Run job validation and business rules (this will also handle number generation for creates)
			if !allocationOnly {
				if err := hooks.ProcessJobCore(txApp, jobRec, authRecord); err != nil {
					// If it's a HookError, preserve the status code
					var hookErr *errs.HookError
					if errors.As(err, &hookErr) {
						httpResponseStatusCode = hookErr.Status
					} else {
						httpResponseStatusCode = http.StatusBadRequest
					}
					return err
				}
			}

			// Validate all divisions exist and are active
			for idx, a := range req.Allocations {
				divRec, err := txApp.FindRecordById("divisions", a.Division)
				if err != nil {
					httpResponseStatusCode = http.StatusBadRequest
					return &errs.HookError{
						Status:  http.StatusBadRequest,
						Message: "division validation failed",
						Data: map[string]errs.CodeError{
							allocationDivisionFieldName(idx): {
								Code:    "invalid_division",
								Message: "selected division was not found",
							},
						},
					}
				}
				if !divRec.GetBool("active") {
					httpResponseStatusCode = http.StatusBadRequest
					return &errs.HookError{
						Status:  http.StatusBadRequest,
						Message: "division validation failed",
						Data: map[string]errs.CodeError{
							allocationDivisionFieldName(idx): {
								Code:    "division_not_active",
								Message: "selected division is inactive",
							},
						},
					}
				}
			}

			existingRows, err := txApp.FindRecordsByFilter("job_time_allocations", "job={:job}", "division", 0, 0, dbx.Params{"job": jobID})
			if err != nil {
				httpResponseStatusCode = http.StatusInternalServerError
				return &CodeError{
					Code:    "error_loading_allocations",
					Message: fmt.Sprintf("error loading existing divisions: %v", err),
				}
			}

			// Allocation edits count as job edits for writeback tracking.
			allocationsChanged := allocationsDiffer(rowDivisions(existingRows), req.Allocations)

			// An old form must not replace a list that changed after it loaded.
			if allocationsChanged && req.LoadedDivisions != nil &&
				divisionsChangedSinceLoad(rowDivisions(existingRows), *req.LoadedDivisions) {
				httpResponseStatusCode = http.StatusConflict
				message := "The divisions on this job changed after you opened it."
				return &errs.HookError{
					Status:  http.StatusConflict,
					Message: message,
					Data: map[string]errs.CodeError{
						"allocations": {Code: "divisions_changed", Message: message},
					},
				}
			}

			// A no-op must not change the division rows or invalidate a pending review.
			if allocationOnly && !allocationsChanged {
				return nil
			}
			if !allocationOnly {
				if err := txApp.Save(jobRec); err != nil {
					httpResponseStatusCode = http.StatusBadRequest
					// Check if it's a validation error with field-level details
					var validationErrs validation.Errors
					if errors.As(err, &validationErrs) {
						// Convert to HookError format for consistent frontend handling
						fieldErrors := make(map[string]errs.CodeError)
						for field, fieldErr := range validationErrs {
							fieldErrors[field] = errs.CodeError{
								Code:    "validation_error",
								Message: fieldErr.Error(),
							}
						}
						return &errs.HookError{
							Status:  http.StatusBadRequest,
							Message: "validation failed",
							Data:    fieldErrors,
						}
					}
					return &CodeError{
						Code:    "error_saving_job",
						Message: fmt.Sprintf("error saving job: %v", err),
					}
				}
			}
			if !allocationsChanged {
				return nil
			}
			if err := utilities.MarkJobNotImported(txApp, jobID); err != nil {
				httpResponseStatusCode = http.StatusInternalServerError
				return &CodeError{
					Code:    "error_marking_job_not_imported",
					Message: fmt.Sprintf("error marking job as modified: %v", err),
				}
			}

			// Keep each division that stays as it is, with its hours. Only a
			// new division gets a new row, with 0 hours.
			allocCol, err := txApp.FindCollectionByNameOrId("job_time_allocations")
			if err != nil {
				httpResponseStatusCode = http.StatusInternalServerError
				return &CodeError{
					Code:    "error_finding_collection",
					Message: fmt.Sprintf("error finding job_time_allocations: %v", err),
				}
			}
			newRow := func() *core.Record {
				rec := core.NewRecord(allocCol)
				rec.Set("job", jobID)
				return rec
			}
			if err := saveDivisionRows(txApp, context.Background(), existingRows, req.Allocations, newRow); err != nil {
				httpResponseStatusCode = http.StatusBadRequest
				return &CodeError{
					Code:    "error_creating_allocation",
					Message: fmt.Sprintf("error saving divisions: %v", err),
				}
			}

			// A division added here settles its open proposal, as an
			// acceptance would (issue 226).
			stored := make(map[string]bool, len(existingRows))
			for _, division := range rowDivisions(existingRows) {
				stored[division] = true
			}
			added := []string{}
			for _, a := range req.Allocations {
				if !stored[a.Division] {
					added = append(added, a.Division)
				}
			}
			if noticeIDs, err = settleDivisionProposals(txApp, jobRec, added, authRecord.Id); err != nil {
				httpResponseStatusCode = http.StatusInternalServerError
				return &CodeError{
					Code:    "error_settling_division_proposals",
					Message: fmt.Sprintf("error settling division proposals: %v", err),
				}
			}

			return nil
		})

		if err != nil {
			// Check if it's a HookError and return it directly (same format as AnnotateHookError)
			var hookErr *errs.HookError
			if errors.As(err, &hookErr) {
				return e.JSON(httpResponseStatusCode, hookErr)
			}
			// Otherwise handle as CodeError or generic error
			if codeError, ok := err.(*CodeError); ok {
				return e.JSON(httpResponseStatusCode, map[string]any{
					"error": codeError.Message,
					"code":  codeError.Code,
				})
			}
			return e.JSON(httpResponseStatusCode, map[string]string{"error": err.Error()})
		}

		sendWorkflowNotices(app, noticeIDs)
		return e.JSON(http.StatusOK, map[string]any{"id": jobID})
	}
}

// jobDivisionEditor reports whether auth may change the divisions of job: a
// holder of the job claim (procurement), or the job's manager or alternate
// manager. It also reports whether auth holds the job claim, which a full job
// save needs. The job editor and division proposals (issue 226) both use it:
// whoever may add a division decides its proposals.
func jobDivisionEditor(app core.App, auth, job *core.Record) (canEdit bool, hasJobClaim bool, err error) {
	hasJobClaim, err = utilities.HasClaim(app, auth, "job")
	if err != nil {
		return false, false, err
	}
	isManager := job.GetString("manager") == auth.Id || job.GetString("alternate_manager") == auth.Id
	return hasJobClaim || isManager, hasJobClaim, nil
}

// checkDivisionOnlyEdit refuses a change to a job's divisions that does not
// save the job itself, while job editing is turned off or the job is a
// cancelled proposal. A full job save gets these checks from ProcessJobCore.
// It returns the HTTP status that goes with the error.
func checkDivisionOnlyEdit(app core.App, job *core.Record) (int, error) {
	enabled, err := utilities.IsJobsEditingEnabled(app)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if !enabled {
		return utilities.ErrJobsEditingDisabled.Status, utilities.ErrJobsEditingDisabled
	}
	if strings.HasPrefix(job.GetString("number"), "P") && job.GetString("status") == "Cancelled" {
		return http.StatusBadRequest, &CodeError{Code: "cancelled_proposal_immutable", Message: "cancelled proposals cannot be modified"}
	}
	return http.StatusOK, nil
}

// createCreateJobHandler returns a handler that creates a job and its divisions in a single transaction.
func createCreateJobHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		authRecord := e.Auth
		if authRecord == nil || authRecord.Id == "" {
			return e.Error(http.StatusUnauthorized, "unauthorized", nil)
		}

		var req JobUpsertRequest
		if err := json.NewDecoder(e.Request.Body).Decode(&req); err != nil {
			return e.Error(http.StatusBadRequest, "invalid JSON body", err)
		}

		// Authorization: holders of 'job' claim can create
		hasJobClaim, claimErr := utilities.HasClaim(app, authRecord, "job")
		if claimErr != nil {
			return e.Error(http.StatusInternalServerError, "claim check failed", claimErr)
		}
		if !hasJobClaim {
			return apis.NewForbiddenError("you are not authorized to create jobs", nil)
		}

		// Validate allocations
		if err := validateAllocationInputs(req.Allocations); err != nil {
			var hookErr *errs.HookError
			if errors.As(err, &hookErr) {
				return e.JSON(hookErr.Status, hookErr)
			}
			return e.Error(http.StatusBadRequest, "division validation failed", err)
		}

		var newJobID string
		var httpResponseStatusCode = http.StatusOK

		err := app.RunInTransaction(func(txApp core.App) error {
			// Create job
			jobsCol, err := txApp.FindCollectionByNameOrId("jobs")
			if err != nil {
				return &CodeError{
					Code:    "error_finding_collection",
					Message: fmt.Sprintf("error finding jobs collection: %v", err),
				}
			}
			jobRec := core.NewRecord(jobsCol)
			if req.Job != nil {
				for k, v := range req.Job {
					switch k {
					case "id", "collectionId", "collectionName", "created", "updated", "divisions":
						// ignore
					default:
						jobRec.Set(k, v)
					}
				}
			}

			// Run job validation and business rules (this will generate the job number)
			if err := hooks.ProcessJobCore(txApp, jobRec, authRecord); err != nil {
				// If it's a HookError, preserve the status code
				var hookErr *errs.HookError
				if errors.As(err, &hookErr) {
					httpResponseStatusCode = hookErr.Status
				} else {
					httpResponseStatusCode = http.StatusBadRequest
				}
				return err
			}

			if err := txApp.Save(jobRec); err != nil {
				httpResponseStatusCode = http.StatusBadRequest
				// Check if it's a validation error with field-level details
				var validationErrs validation.Errors
				if errors.As(err, &validationErrs) {
					// Convert to HookError format for consistent frontend handling
					fieldErrors := make(map[string]errs.CodeError)
					for field, fieldErr := range validationErrs {
						fieldErrors[field] = errs.CodeError{
							Code:    "validation_error",
							Message: fieldErr.Error(),
						}
					}
					return &errs.HookError{
						Status:  http.StatusBadRequest,
						Message: "validation failed",
						Data:    fieldErrors,
					}
				}
				return &CodeError{
					Code:    "error_creating_job",
					Message: fmt.Sprintf("error creating job: %v", err),
				}
			}
			newJobID = jobRec.Id

			// Validate all divisions exist and are active
			for idx, a := range req.Allocations {
				divRec, err := txApp.FindRecordById("divisions", a.Division)
				if err != nil {
					httpResponseStatusCode = http.StatusBadRequest
					return &errs.HookError{
						Status:  http.StatusBadRequest,
						Message: "division validation failed",
						Data: map[string]errs.CodeError{
							allocationDivisionFieldName(idx): {
								Code:    "invalid_division",
								Message: "selected division was not found",
							},
						},
					}
				}
				if !divRec.GetBool("active") {
					httpResponseStatusCode = http.StatusBadRequest
					return &errs.HookError{
						Status:  http.StatusBadRequest,
						Message: "division validation failed",
						Data: map[string]errs.CodeError{
							allocationDivisionFieldName(idx): {
								Code:    "division_not_active",
								Message: "selected division is inactive",
							},
						},
					}
				}
			}

			// Prepare allocations collection
			allocCol, err := txApp.FindCollectionByNameOrId("job_time_allocations")
			if err != nil {
				httpResponseStatusCode = http.StatusInternalServerError
				return &CodeError{
					Code:    "error_finding_collection",
					Message: fmt.Sprintf("error finding job_time_allocations: %v", err),
				}
			}

			// Create the divisions. Each new division gets 0 hours.
			newRow := func() *core.Record {
				rec := core.NewRecord(allocCol)
				rec.Set("job", newJobID)
				return rec
			}
			if err := saveDivisionRows(txApp, context.Background(), nil, req.Allocations, newRow); err != nil {
				httpResponseStatusCode = http.StatusBadRequest
				return &CodeError{
					Code:    "error_creating_allocation",
					Message: fmt.Sprintf("error saving divisions: %v", err),
				}
			}
			return nil
		})

		if err != nil {
			// Check if it's a HookError and return it directly (same format as AnnotateHookError)
			var hookErr *errs.HookError
			if errors.As(err, &hookErr) {
				return e.JSON(httpResponseStatusCode, hookErr)
			}
			// Otherwise handle as CodeError or generic error
			if codeError, ok := err.(*CodeError); ok {
				return e.JSON(httpResponseStatusCode, map[string]any{
					"error": codeError.Message,
					"code":  codeError.Code,
				})
			}
			return e.JSON(httpResponseStatusCode, map[string]string{"error": err.Error()})
		}

		return e.JSON(http.StatusOK, map[string]any{"id": newJobID})
	}
}

// createValidateProposalHandler returns a handler that validates a proposal for project creation readiness.
// It checks if the proposal would pass validation if saved, without actually modifying the record.
// Returns { valid: true } if the proposal is valid, or { valid: false, errors: {...} } with validation errors.
func createValidateProposalHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		authRecord := e.Auth
		if authRecord == nil || authRecord.Id == "" {
			return e.Error(http.StatusUnauthorized, "unauthorized", nil)
		}

		proposalID := e.Request.PathValue("id")
		if proposalID == "" {
			return e.Error(http.StatusBadRequest, "missing proposal id", nil)
		}

		// Load the proposal
		proposalRec, err := app.FindRecordById("jobs", proposalID)
		if err != nil {
			return e.JSON(http.StatusNotFound, map[string]any{
				"valid": false,
				"errors": map[string]any{
					"global": map[string]string{
						"code":    "not_found",
						"message": "proposal not found",
					},
				},
			})
		}

		// Verify it's actually a proposal (number starts with "P")
		number := proposalRec.GetString("number")
		if !strings.HasPrefix(number, "P") {
			return e.JSON(http.StatusBadRequest, map[string]any{
				"valid": false,
				"errors": map[string]any{
					"global": map[string]string{
						"code":    "not_a_proposal",
						"message": "the specified job is not a proposal",
					},
				},
			})
		}

		// Validate the proposal using the same logic as ProcessJobCore
		// We create a clone to avoid modifying the original record
		validationErrors := validateProposalForProjectCreation(app, proposalRec)

		if len(validationErrors) > 0 {
			return e.JSON(http.StatusOK, map[string]any{
				"valid":  false,
				"errors": validationErrors,
			})
		}

		return e.JSON(http.StatusOK, map[string]any{
			"valid": true,
		})
	}
}

// validateProposalForProjectCreation checks if a proposal has all required fields
// and would pass validation if saved AND is ready to be used as a template for project creation.
// Returns a map of field errors, or empty map if valid.
func validateProposalForProjectCreation(app core.App, record *core.Record) map[string]map[string]string {
	errors := make(map[string]map[string]string)

	// Check for valid location (Plus Code)
	loc := record.GetString("location")
	if loc == "" || !constants.LocationPlusCodeRegex.MatchString(loc) {
		errors["location"] = map[string]string{
			"code":    "invalid_or_missing",
			"message": "location (Plus Code) is required",
		}
	}

	// Check for required branch
	if record.GetString("branch") == "" {
		errors["branch"] = map[string]string{
			"code":    "required",
			"message": "branch is required",
		}
	}

	// Check for required client
	if record.GetString("client") == "" {
		errors["client"] = map[string]string{
			"code":    "required",
			"message": "client is required",
		}
	}

	// Check for required contact
	contactRef := record.GetString("contact")
	if contactRef == "" {
		errors["contact"] = map[string]string{
			"code":    "required",
			"message": "contact is required",
		}
	} else {
		// Verify contact belongs to client
		clientRef := record.GetString("client")
		if clientRef != "" {
			contactRec, err := app.FindRecordById("client_contacts", contactRef)
			if err != nil || contactRec == nil {
				errors["contact"] = map[string]string{
					"code":    "invalid_reference",
					"message": "specified contact not found",
				}
			} else if contactRec.GetString("client") != clientRef {
				errors["contact"] = map[string]string{
					"code":    "contact_client_mismatch",
					"message": "contact must belong to the selected client",
				}
			}
		}
	}

	// Check for required manager - use utilities.IsUserActive which checks admin_profiles
	managerID := record.GetString("manager")
	if managerID == "" {
		errors["manager"] = map[string]string{
			"code":    "required",
			"message": "manager is required",
		}
	} else {
		// Verify manager is an active user via admin_profiles
		active, err := utilities.IsUserActive(app, managerID)
		if err != nil {
			errors["manager"] = map[string]string{
				"code":    "check_failed",
				"message": "failed to verify manager active status",
			}
		} else if !active {
			errors["manager"] = map[string]string{
				"code":    "inactive_user",
				"message": "manager must be an active user",
			}
		}
	}

	// Check alternate_manager if set - use utilities.IsUserActive which checks admin_profiles
	altManagerID := record.GetString("alternate_manager")
	if altManagerID != "" {
		active, err := utilities.IsUserActive(app, altManagerID)
		if err != nil {
			errors["alternate_manager"] = map[string]string{
				"code":    "check_failed",
				"message": "failed to verify alternate manager active status",
			}
		} else if !active {
			errors["alternate_manager"] = map[string]string{
				"code":    "inactive_user",
				"message": "alternate manager must be an active user",
			}
		}
	}

	// Check proposal dates
	proposalOpeningDate := record.GetString("proposal_opening_date")
	proposalSubmissionDueDate := record.GetString("proposal_submission_due_date")

	if proposalOpeningDate == "" {
		errors["proposal_opening_date"] = map[string]string{
			"code":    "required_for_proposal",
			"message": "proposal_opening_date is required",
		}
	}

	if proposalSubmissionDueDate == "" {
		errors["proposal_submission_due_date"] = map[string]string{
			"code":    "required_for_proposal",
			"message": "proposal_submission_due_date is required",
		}
	}

	// Validate date order if both dates are present
	if proposalOpeningDate != "" && proposalSubmissionDueDate != "" {
		if proposalSubmissionDueDate < proposalOpeningDate {
			errors["proposal_submission_due_date"] = map[string]string{
				"code":    "invalid_date_order",
				"message": "proposal submission due date must be on or after opening date",
			}
		}
	}

	// For project creation readiness, the proposal must have proposal_value > 0 OR time_and_materials = true.
	// This is required because projects can only reference Awarded proposals, and Awarded status
	// requires this. We check it regardless of current status so the proposal is ready to be awarded.
	proposalValue := record.GetInt("proposal_value")
	timeAndMaterials := record.GetBool("time_and_materials")
	if proposalValue <= 0 && !timeAndMaterials {
		errors["proposal_value"] = map[string]string{
			"code":    "value_required_for_project_creation",
			"message": "proposal must have a proposal value or be marked as time and materials to create a referencing project",
		}
	}

	// Check description (required, min 3 chars)
	description := record.GetString("description")
	if len(description) < 3 {
		errors["description"] = map[string]string{
			"code":    "min_length",
			"message": "description must be at least 3 characters",
		}
	}

	return errors
}
