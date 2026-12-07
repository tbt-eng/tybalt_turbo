package routes

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strings"

	"github.com/pocketbase/dbx"
	validation "github.com/pocketbase/ozzo-validation/v4"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"

	"tybalt/errs"
	"tybalt/hooks"
	"tybalt/utilities"
)

// createActivateRateSheetHandler creates a handler that activates a rate sheet.
// Only users with the 'job' claim can activate rate sheets.
// The rate sheet must have entries for all roles before it can be activated.
func createActivateRateSheetHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		id := e.Request.PathValue("id")

		// Check for job claim
		hasJobClaim, err := utilities.HasClaim(app, e.Auth, "job")
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to check claims", err)
		}
		if !hasJobClaim {
			return e.Error(http.StatusForbidden, "you do not have permission to activate rate sheets", nil)
		}

		// Get the rate sheet
		record, err := app.FindRecordById("rate_sheets", id)
		if err != nil {
			return e.Error(http.StatusNotFound, "rate sheet not found", err)
		}

		// A request's proposed rates are activated when the job is created.
		if hooks.IsRateSheetDraft(record) {
			return e.JSON(http.StatusBadRequest, hooks.RateSheetDraftError("active"))
		}

		// Check if already active
		if record.GetBool("active") {
			return e.JSON(http.StatusOK, map[string]any{
				"message": "rate sheet is already active",
				"id":      id,
				"active":  true,
			})
		}

		// Check if a newer revision exists (cannot activate older revisions)
		code := record.GetString("code")
		revision := record.GetInt("revision")
		newerExists, err := hooks.CheckNewerRevisionExists(app, code, revision)
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to check for newer revisions", err)
		}
		if newerExists {
			return e.Error(http.StatusBadRequest, "cannot activate - a newer revision exists", nil)
		}

		// Validate completeness using the existing hook logic
		missingRoles, err := hooks.ValidateRateSheetComplete(app, id)
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to validate rate sheet", err)
		}
		if len(missingRoles) > 0 {
			return e.Error(http.StatusBadRequest, "rate sheet is incomplete - missing entries for some roles", map[string]any{
				"missing_roles": missingRoles,
			})
		}

		// Check for a duplicate, deactivate the other revisions and activate this
		// one in a single transaction, so that two identical sheets can't both
		// pass the check and be activated at the same time.
		err = app.RunInTransaction(func(txApp core.App) error {
			return hooks.ActivateRateSheet(txApp, record)
		})
		if err != nil {
			var hookErr *errs.HookError
			if errors.As(err, &hookErr) {
				return e.JSON(hookErr.Status, hookErr)
			}
			return e.Error(http.StatusInternalServerError, "failed to activate rate sheet", err)
		}

		return e.JSON(http.StatusOK, map[string]any{
			"message": "rate sheet activated",
			"id":      id,
			"active":  true,
		})
	}
}

// rateSheetWaitingStatuses are the statuses of a project request whose next
// step checks, with no action from the requester, that its rate sheet is
// active: approval (Awaiting approval) and job creation (Awaiting creation).
// A Draft, Recalled or Rejected request is checked again when it is
// submitted, so it does not stop a deactivation.
var rateSheetWaitingStatuses = []any{"Awaiting approval", "Awaiting creation"}

// rateSheetWaitingRequest is a project request that stops a deactivation.
type rateSheetWaitingRequest struct {
	ID          string `db:"id" json:"id"`
	Description string `db:"description" json:"description"`
	Status      string `db:"status" json:"status"`
}

// rateSheetWaitingRequests returns the requests that use the sheet and wait
// for approval or job creation, oldest submission first.
func rateSheetWaitingRequests(app core.App, sheetID string) ([]rateSheetWaitingRequest, error) {
	requests := []rateSheetWaitingRequest{}
	err := app.DB().
		Select("id", "description", "status").
		From("job_requests").
		Where(dbx.HashExp{"rate_sheet": sheetID}).
		AndWhere(dbx.In("status", rateSheetWaitingStatuses...)).
		OrderBy("submitted", "id").
		All(&requests)
	return requests, err
}

// rateSheetWaitingRequestsError refuses a deactivation and names the
// requests in the way. It is keyed by active, as the activation errors are.
func rateSheetWaitingRequestsError(requests []rateSheetWaitingRequest) *errs.HookError {
	message := "A project request that uses this rate sheet is waiting for approval or job creation, so the sheet can't be deactivated."
	if len(requests) > 1 {
		message = fmt.Sprintf("%d project requests that use this rate sheet are waiting for approval or job creation, so the sheet can't be deactivated.", len(requests))
	}
	return &errs.HookError{
		Status:  http.StatusConflict,
		Message: message,
		Data: map[string]errs.CodeError{
			"active": {
				Code:    "rate_sheet_requests_waiting",
				Message: message,
				Data: map[string]any{
					"count":    len(requests),
					"requests": requests,
				},
			},
		},
	}
}

// createDeactivateRateSheetHandler creates a handler that deactivates a rate sheet.
// Only users with the 'job' claim can deactivate rate sheets. A sheet that a
// project request waiting for approval or job creation uses stays active,
// because that next step would refuse an inactive sheet.
func createDeactivateRateSheetHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		id := e.Request.PathValue("id")

		// Check for job claim
		hasJobClaim, err := utilities.HasClaim(app, e.Auth, "job")
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to check claims", err)
		}
		if !hasJobClaim {
			return e.Error(http.StatusForbidden, "you do not have permission to deactivate rate sheets", nil)
		}

		// Check and save in one transaction. Request submission, approval and
		// job creation read the sheet in their own transactions, and
		// PocketBase runs write transactions one at a time, so a request
		// can't be submitted on this sheet between the check and the save.
		wasActive := false
		err = app.RunInTransaction(func(txApp core.App) error {
			record, err := txApp.FindRecordById("rate_sheets", id)
			if err != nil {
				return rateSheetRouteError(http.StatusNotFound, "global", "rate_sheet_not_found", "rate sheet not found")
			}
			if !record.GetBool("active") {
				return nil
			}
			wasActive = true
			waiting, err := rateSheetWaitingRequests(txApp, id)
			if err != nil {
				return err
			}
			if len(waiting) > 0 {
				return rateSheetWaitingRequestsError(waiting)
			}
			record.Set("active", false)
			return txApp.Save(record)
		})
		if err != nil {
			var hookErr *errs.HookError
			if errors.As(err, &hookErr) {
				return e.JSON(hookErr.Status, hookErr)
			}
			return e.Error(http.StatusInternalServerError, "failed to deactivate rate sheet", err)
		}

		message := "rate sheet deactivated"
		if !wasActive {
			message = "rate sheet is already inactive"
		}
		return e.JSON(http.StatusOK, map[string]any{
			"message": message,
			"id":      id,
			"active":  false,
		})
	}
}

// rateSheetDeleteRefs counts what refers to a rate sheet. These are all the
// relations to rate_sheets (jobs, job_rate_sheets, job_requests,
// rate_sheets.based_on, rate_sheet_name_changes, rate_sheet_code_changes and
// rate_sheet_entries), except the entries, which go with the sheet.
type rateSheetDeleteRefs struct {
	Jobs           int `db:"jobs"`
	Requests       int `db:"requests"`
	BasedOn        int `db:"based_on"`
	NameChanges    int `db:"name_changes"`
	CodeChanges    int `db:"code_changes"`
	PendingAbsorbs int `db:"pending_absorbs"`
}

// checkRateSheetDeletable refuses the delete of a sheet unless it is
// inactive, is not a project request's proposed rates, and nothing uses it or
// has used it. Run it in the delete transaction.
func checkRateSheetDeletable(app core.App, sheet *core.Record) error {
	if sheet.GetBool("active") {
		return rateSheetRouteError(http.StatusBadRequest, "global", "rate_sheet_active",
			"Deactivate the rate sheet before you delete it.")
	}
	// Deleting the request deletes its draft.
	if hooks.IsRateSheetDraft(sheet) {
		return rateSheetRouteError(http.StatusBadRequest, "global", "rate_sheet_draft",
			"This rate sheet holds the proposed rates of a project request. Delete the request to delete it.")
	}

	var refs rateSheetDeleteRefs
	// A job uses a sheet as jobs.rate_sheet or in any period of its rate
	// sheet history, current or past. A pending rate sheet absorb is counted
	// whatever its sheets are: its undo restores saved sheets whose based_on
	// and references must still exist.
	err := app.DB().NewQuery(`
		SELECT
			(SELECT COUNT(*) FROM (
				SELECT j.id FROM jobs j WHERE j.rate_sheet = {:id}
				UNION
				SELECT h.job FROM job_rate_sheets h WHERE h.rate_sheet = {:id}
			)) AS jobs,
			(SELECT COUNT(*) FROM job_requests r WHERE r.rate_sheet = {:id}) AS requests,
			(SELECT COUNT(*) FROM rate_sheets s WHERE s.based_on = {:id}) AS based_on,
			(SELECT COUNT(*) FROM rate_sheet_name_changes n WHERE n.rate_sheet = {:id}) AS name_changes,
			(SELECT COUNT(*) FROM rate_sheet_code_changes c WHERE c.rate_sheet = {:id}) AS code_changes,
			(SELECT COUNT(*) FROM absorb_actions a WHERE a.collection_name = 'rate_sheets') AS pending_absorbs
	`).Bind(dbx.Params{"id": sheet.Id}).One(&refs)
	if err != nil {
		return err
	}

	switch {
	case refs.Jobs > 0:
		return rateSheetRouteError(http.StatusBadRequest, "global", "rate_sheet_used_by_job",
			"A job uses or has used this rate sheet, so it can't be deleted.")
	case refs.Requests > 0:
		return rateSheetRouteError(http.StatusBadRequest, "global", "rate_sheet_used_by_request",
			"A project request uses this rate sheet, so it can't be deleted.")
	case refs.BasedOn > 0:
		return rateSheetRouteError(http.StatusBadRequest, "global", "rate_sheet_based_on",
			"The rates of a project request started from this rate sheet, so it can't be deleted.")
	case refs.NameChanges > 0:
		return rateSheetRouteError(http.StatusBadRequest, "global", "rate_sheet_has_name_history",
			"This rate sheet has former names, so it can't be deleted.")
	case refs.CodeChanges > 0:
		return rateSheetRouteError(http.StatusBadRequest, "global", "rate_sheet_has_code_history",
			"This rate sheet has former codes, so it can't be deleted.")
	case refs.PendingAbsorbs > 0:
		return rateSheetRouteError(http.StatusConflict, "global", "rate_sheet_absorb_pending",
			"A rate sheet absorb is waiting to be committed or undone. Finish it before you delete a rate sheet.")
	}
	return nil
}

// createDeleteRateSheetHandler creates a handler that deletes a rate sheet
// that was saved by mistake. Only users with the 'admin' claim can delete,
// and only a sheet that checkRateSheetDeletable allows. Any revision may be
// deleted. The entries go with the sheet (cascadeDelete). The code stays in
// rate_sheet_codes, so it is never issued again.
func createDeleteRateSheetHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		id := e.Request.PathValue("id")

		// Check for admin claim
		hasAdminClaim, err := utilities.HasClaim(app, e.Auth, "admin")
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to check claims", err)
		}
		if !hasAdminClaim {
			return e.Error(http.StatusForbidden, "you do not have permission to delete rate sheets", nil)
		}

		// Check and delete in one transaction, so nothing can start to use
		// the sheet in between.
		err = app.RunInTransaction(func(txApp core.App) error {
			record, err := txApp.FindRecordById("rate_sheets", id)
			if err != nil {
				return rateSheetRouteError(http.StatusNotFound, "global", "rate_sheet_not_found", "Rate sheet not found.")
			}
			if err := checkRateSheetDeletable(txApp, record); err != nil {
				return err
			}
			return txApp.Delete(record)
		})
		if err != nil {
			return writeRateSheetError(e, err)
		}

		return e.JSON(http.StatusOK, map[string]any{
			"message": "rate sheet deleted",
			"id":      id,
		})
	}
}

// UpdateRateSheetEntryRequest defines the allowed fields for updating a rate sheet entry
type UpdateRateSheetEntryRequest struct {
	Rate         *float64 `json:"rate"`
	OvertimeRate *float64 `json:"overtime_rate"`
}

// createUpdateRateSheetEntryHandler creates a handler that updates a rate sheet entry.
// Only users with the 'admin' claim can update entries.
// Only rate and overtime_rate fields can be updated.
func createUpdateRateSheetEntryHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		id := e.Request.PathValue("id")

		// Check for admin claim
		hasAdminClaim, err := utilities.HasClaim(app, e.Auth, "admin")
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to check claims", err)
		}
		if !hasAdminClaim {
			return e.Error(http.StatusForbidden, "you do not have permission to update rate sheet entries", nil)
		}

		// Parse request body
		var req UpdateRateSheetEntryRequest
		if err := json.NewDecoder(e.Request.Body).Decode(&req); err != nil {
			return e.Error(http.StatusBadRequest, "invalid request body", err)
		}

		// Validate at least one field is being updated
		if req.Rate == nil && req.OvertimeRate == nil {
			return e.Error(http.StatusBadRequest, "at least one of rate or overtime_rate must be provided", nil)
		}

		// Get the entry
		record, err := app.FindRecordById("rate_sheet_entries", id)
		if err != nil {
			return e.Error(http.StatusNotFound, "rate sheet entry not found", err)
		}

		// Update only the provided fields
		if req.Rate != nil {
			if *req.Rate < 1 {
				return e.Error(http.StatusBadRequest, "rate must be at least 1", nil)
			}
			// Validate rate is a whole number
			if *req.Rate != math.Floor(*req.Rate) {
				return e.Error(http.StatusBadRequest, "rate must be a whole number", nil)
			}
			record.Set("rate", int(*req.Rate))
		}
		if req.OvertimeRate != nil {
			if *req.OvertimeRate < 1 {
				return e.Error(http.StatusBadRequest, "overtime_rate must be at least 1", nil)
			}
			if !hooks.HasAtMostTwoDecimals(*req.OvertimeRate) {
				return e.Error(http.StatusBadRequest, hooks.OvertimeRateDecimalsMessage, nil)
			}
			record.Set("overtime_rate", *req.OvertimeRate)
		}

		// Check for a duplicate and save in a single transaction. A change may
		// not make an active sheet's rates equal to another active sheet's. An
		// inactive sheet is not checked here, because activation checks it.
		err = app.RunInTransaction(func(txApp core.App) error {
			sheet, err := txApp.FindRecordById("rate_sheets", record.GetString("rate_sheet"))
			if err != nil {
				return err
			}
			// The requester changes proposed rates through the request.
			if hooks.IsRateSheetDraft(sheet) {
				return hooks.RateSheetDraftError("entry")
			}
			if sheet.GetBool("active") {
				entries, err := hooks.LoadRateSheetEntryValues(txApp, sheet.Id)
				if err != nil {
					return err
				}
				// Apply the change. Each role is on a sheet at most once.
				role := record.GetString("role")
				for i := range entries {
					if entries[i].Role == role {
						entries[i].Rate = record.GetFloat("rate")
						entries[i].OvertimeRate = record.GetFloat("overtime_rate")
					}
				}
				// Revisions of this sheet are excluded by code.
				comparison, err := hooks.CompareWithActiveRateSheets(txApp, entries, sheet.GetString("code"))
				if err != nil {
					return err
				}
				if len(comparison.Exact) > 0 {
					return hooks.DuplicateRateSheetError("entry", comparison.Exact)
				}
			}
			return txApp.Save(record)
		})
		if err != nil {
			var hookErr *errs.HookError
			if errors.As(err, &hookErr) {
				return e.JSON(hookErr.Status, hookErr)
			}
			return e.Error(http.StatusInternalServerError, "failed to update rate sheet entry", err)
		}

		return e.JSON(http.StatusOK, map[string]any{
			"message":       "rate sheet entry updated",
			"id":            id,
			"rate":          record.GetInt("rate"),
			"overtime_rate": record.GetFloat("overtime_rate"),
		})
	}
}

// CreateRateSheetEntry defines a single entry in the rate sheet creation request
type CreateRateSheetEntry struct {
	Role         string  `json:"role"`
	Rate         float64 `json:"rate"`
	OvertimeRate float64 `json:"overtime_rate"`
}

// CreateRateSheetRequest defines the request body for creating a rate sheet with entries.
// Code names the sheet that a revision (revision > 0) revises; the new revision takes that
// code. A new sheet (revision 0) gets the next code when it is saved, so it may not send one.
// A revision without a code is matched to its sheet by name, as before codes existed.
type CreateRateSheetRequest struct {
	Code          string                 `json:"code"`
	Name          string                 `json:"name"`
	EffectiveDate string                 `json:"effective_date"`
	Revision      int                    `json:"revision"`
	Entries       []CreateRateSheetEntry `json:"entries"`
}

type entryValidationError struct {
	index  int
	errors validation.Errors
}

func (e *entryValidationError) Error() string {
	return "entry validation error"
}

type codeError interface {
	Code() string
}

func setValidationError(errs validation.Errors, key string, err error) {
	if err == nil {
		return
	}
	if _, exists := errs[key]; !exists {
		errs[key] = err
	}
}

func rateSheetUniqueValidationErrors() validation.Errors {
	return validation.Errors{
		"revision": validation.NewError("validation_not_unique", "code and revision must be unique"),
	}
}

func hasUniqueValidationError(errs validation.Errors) bool {
	for _, fieldErr := range errs {
		if fieldErr == nil {
			continue
		}
		if ce, ok := fieldErr.(codeError); ok && ce.Code() == "validation_not_unique" {
			return true
		}
		if strings.Contains(strings.ToLower(fieldErr.Error()), "unique") {
			return true
		}
	}
	return false
}

func asValidationErrors(err error) (validation.Errors, bool) {
	if err == nil {
		return nil, false
	}
	if ve, ok := err.(validation.Errors); ok {
		return ve, true
	}
	if ve, ok := err.(*validation.Errors); ok && ve != nil {
		return *ve, true
	}
	return nil, false
}

func prefixEntryErrors(index int, errs validation.Errors) validation.Errors {
	prefixed := validation.Errors{}
	for field, fieldErr := range errs {
		prefixed[fmt.Sprintf("entries.%d.%s", index, field)] = fieldErr
	}
	return prefixed
}

// validateRateSheetEntryInputs adds an error to validationErrors for each
// invalid entry of a new sheet or of a request's proposed rates: at least one
// entry, each role once, a whole rate of at least 1 and an overtime rate of at
// least 1 with at most two decimal places. prefix goes before each key, such as "proposed_rates.".
func validateRateSheetEntryInputs(entries []CreateRateSheetEntry, prefix string, validationErrors validation.Errors) {
	if len(entries) == 0 {
		setValidationError(validationErrors, prefix+"entries", validation.NewError("value_required", "at least one entry is required"))
	}
	seenRoles := map[string]bool{}
	for i, entry := range entries {
		entryPrefix := fmt.Sprintf("%sentries.%d.", prefix, i)
		if entry.Role == "" {
			setValidationError(validationErrors, entryPrefix+"role", validation.NewError("value_required", "entry role is required"))
		} else if seenRoles[entry.Role] {
			setValidationError(validationErrors, entryPrefix+"role", validation.NewError("validation_not_unique", "entry role must be unique"))
		} else {
			seenRoles[entry.Role] = true
		}
		if entry.Rate < 1 {
			setValidationError(validationErrors, entryPrefix+"rate", validation.NewError("validation_negative_number", "entry rate must be at least 1"))
		} else if entry.Rate != math.Floor(entry.Rate) {
			setValidationError(validationErrors, entryPrefix+"rate", validation.NewError("validation_not_whole_number", "entry rate must be a whole number"))
		}
		if entry.OvertimeRate < 1 {
			setValidationError(validationErrors, entryPrefix+"overtime_rate", validation.NewError("validation_negative_number", "entry overtime_rate must be at least 1"))
		} else if !hooks.HasAtMostTwoDecimals(entry.OvertimeRate) {
			setValidationError(validationErrors, entryPrefix+"overtime_rate", validation.NewError(hooks.OvertimeRateDecimalsCode, "entry "+hooks.OvertimeRateDecimalsMessage))
		}
	}
}

// createRateSheetHandler creates a handler that atomically creates a rate sheet
// and all its entries in a single transaction. This prevents partial-save states
// where the rate sheet exists but some entries are missing.
//
// Permission model:
//   - revision == 0 (new/copy): requires "job" claim
//   - revision > 0 (revise): requires "rate_sheet_revise" or "admin" claim
func createRateSheetHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		// Parse request body
		var req CreateRateSheetRequest
		if err := json.NewDecoder(e.Request.Body).Decode(&req); err != nil {
			return e.Error(http.StatusBadRequest, "invalid request body", err)
		}

		// Check claims based on revision
		if req.Revision == 0 {
			// New rate sheet or copy: requires "job" claim
			hasJobClaim, err := utilities.HasClaim(app, e.Auth, "job")
			if err != nil {
				return e.Error(http.StatusInternalServerError, "failed to check claims", err)
			}
			if !hasJobClaim {
				return e.Error(http.StatusForbidden, "you do not have permission to create rate sheets", nil)
			}
		} else {
			// Revision: requires "rate_sheet_revise" or "admin" claim
			hasReviseClaim, err := utilities.HasClaim(app, e.Auth, "rate_sheet_revise")
			if err != nil {
				return e.Error(http.StatusInternalServerError, "failed to check claims", err)
			}
			hasAdminClaim, err := utilities.HasClaim(app, e.Auth, "admin")
			if err != nil {
				return e.Error(http.StatusInternalServerError, "failed to check claims", err)
			}
			if !hasReviseClaim && !hasAdminClaim {
				return e.Error(http.StatusForbidden, "you do not have permission to revise rate sheets", nil)
			}
		}

		validationErrors := validation.Errors{}

		// The name is an optional description. A revision keeps its sheet's
		// name.
		req.Name = strings.TrimSpace(req.Name)

		// Validate effective_date format (YYYY-MM-DD)
		req.EffectiveDate = strings.TrimSpace(req.EffectiveDate)
		datePattern := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
		if req.EffectiveDate == "" {
			setValidationError(validationErrors, "effective_date", validation.NewError("value_required", "effective date is required"))
		} else if !datePattern.MatchString(req.EffectiveDate) {
			setValidationError(validationErrors, "effective_date", validation.NewError("validation_invalid_date", "effective date must be in YYYY-MM-DD format"))
		} else if err := utilities.IsValidDate(req.EffectiveDate); err != nil {
			setValidationError(validationErrors, "effective_date", err)
		}

		// Validate revision
		if req.Revision < 0 {
			setValidationError(validationErrors, "revision", validation.NewError("validation_negative_number", "revision must be 0 or greater"))
		}

		validateRateSheetEntryInputs(req.Entries, "", validationErrors)

		if len(validationErrors) > 0 {
			return apis.NewBadRequestError("Validation error", validationErrors)
		}

		// A revision takes the code of the sheet it revises.
		req.Code = strings.TrimSpace(req.Code)
		if req.Revision == 0 && req.Code != "" {
			return apis.NewBadRequestError("Validation error", validation.Errors{
				"code": validation.NewError("validation_not_allowed", "a new rate sheet gets its code when it is saved"),
			})
		}
		var revised *core.Record
		if req.Revision > 0 {
			var err error
			revised, err = revisedRateSheet(app, req.Code, req.Name)
			if err != nil {
				return e.Error(http.StatusInternalServerError, "failed to find the rate sheet to revise", err)
			}
			if revised == nil {
				return apis.NewBadRequestError("Validation error", validation.Errors{
					"code": validation.NewError("validation_missing_rate_sheet", "there is no rate sheet to revise"),
				})
			}
			// A request's proposed rates have no revisions until the job is
			// created and they become an ordinary sheet.
			if hooks.IsRateSheetDraft(revised) {
				return e.JSON(http.StatusBadRequest, hooks.RateSheetDraftError("name"))
			}
			req.Code = revised.GetString("code")
			// A revision keeps the name of its sheet.
			if req.Name == "" {
				req.Name = revised.GetString("name")
			}
		}

		// Validate revision effective date (for revisions, must be >= previous revision's date)
		if req.Revision > 0 {
			prevEffectiveDate, err := hooks.CheckRevisionEffectiveDate(app, req.Code, req.Revision, req.EffectiveDate)
			if err != nil {
				return e.Error(http.StatusInternalServerError, "failed to validate effective date", err)
			}
			if prevEffectiveDate != "" {
				return e.Error(http.StatusBadRequest, "effective date must be on or after the previous revision's effective date", map[string]any{
					"previous_effective_date": prevEffectiveDate,
				})
			}
		}

		// Run in transaction for atomicity
		var createdSheetId string
		var createdCode string
		var entriesCreated int

		err := app.RunInTransaction(func(txApp core.App) error {
			// Get the rate_sheets collection
			rateSheetsCollection, err := txApp.FindCollectionByNameOrId("rate_sheets")
			if err != nil {
				return err
			}

			if req.Revision > 0 {
				// Check for existing revision to provide a consistent conflict response
				existing, err := txApp.CountRecords("rate_sheets", dbx.HashExp{"code": req.Code, "revision": req.Revision})
				if err != nil {
					return err
				}
				if existing > 0 {
					return &uniqueConstraintError{
						message: "this rate sheet already has this revision",
						data:    rateSheetUniqueValidationErrors(),
					}
				}
			} else {
				// Two sheets can't have the same name, in any letter case.
				// Several sheets may have none. A request's proposed rates
				// hold their name too, and the message says so.
				holder, err := hooks.RateSheetNameHolder(txApp, req.Name, "")
				if err != nil {
					return err
				}
				if holder != nil {
					code, message := hooks.RateSheetNameHeld(holder)
					return &uniqueConstraintError{
						message: message,
						data:    validation.Errors{"name": validation.NewError(code, message)},
					}
				}
			}

			// Block a sheet whose rates are identical to another active sheet.
			// The revisions of a revised sheet are excluded, so a revision that
			// changes only the effective date is allowed.
			comparison, err := hooks.CompareWithActiveRateSheets(txApp, rateSheetEntryValues(req.Entries), req.Code)
			if err != nil {
				return err
			}
			if len(comparison.Exact) > 0 {
				return hooks.DuplicateRateSheetError("entries", comparison.Exact)
			}

			// Create the rate sheet record
			rateSheet := core.NewRecord(rateSheetsCollection)
			rateSheet.Set("name", req.Name)
			rateSheet.Set("effective_date", req.EffectiveDate)
			rateSheet.Set("revision", req.Revision)
			rateSheet.Set("active", false)
			// A revision takes the code of the sheet it revises. A new sheet
			// gets the next code when it is saved.
			rateSheet.Set("code", req.Code)

			if err := txApp.Save(rateSheet); err != nil {
				return err
			}

			createdSheetId = rateSheet.Id
			createdCode = rateSheet.GetString("code")

			// Get the rate_sheet_entries collection
			entriesCollection, err := txApp.FindCollectionByNameOrId("rate_sheet_entries")
			if err != nil {
				return err
			}

			// Create all entries
			for i, entry := range req.Entries {
				entryRecord := core.NewRecord(entriesCollection)
				entryRecord.Set("rate_sheet", createdSheetId)
				entryRecord.Set("role", entry.Role)
				entryRecord.Set("rate", int(entry.Rate))
				entryRecord.Set("overtime_rate", entry.OvertimeRate)

				if err := txApp.Save(entryRecord); err != nil {
					if ve, ok := asValidationErrors(err); ok {
						return &entryValidationError{index: i, errors: ve}
					}
					if strings.Contains(err.Error(), "UNIQUE constraint failed") {
						return &entryValidationError{
							index: i,
							errors: validation.Errors{
								"role": validation.NewError("validation_not_unique", "entry role must be unique"),
							},
						}
					}
					return err
				}
				entriesCreated++
			}

			return nil
		})

		if err != nil {
			// Check if it's our custom unique constraint error
			if uce, ok := err.(*uniqueConstraintError); ok {
				return apis.NewApiError(http.StatusConflict, uce.message, uce.data)
			}
			var hookErr *errs.HookError
			if errors.As(err, &hookErr) {
				return e.JSON(hookErr.Status, hookErr)
			}
			if eve, ok := err.(*entryValidationError); ok {
				return apis.NewBadRequestError("Validation error", prefixEntryErrors(eve.index, eve.errors))
			}
			if ve, ok := asValidationErrors(err); ok {
				if hasUniqueValidationError(ve) {
					return apis.NewApiError(http.StatusConflict, "a rate sheet with this code and revision already exists", ve)
				}
				return apis.NewBadRequestError("Validation error", ve)
			}
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				return apis.NewApiError(http.StatusConflict, "a rate sheet with this code and revision already exists", rateSheetUniqueValidationErrors())
			}
			return e.Error(http.StatusInternalServerError, "failed to create rate sheet", err)
		}

		return e.JSON(http.StatusCreated, map[string]any{
			"id":              createdSheetId,
			"code":            createdCode,
			"name":            req.Name,
			"revision":        req.Revision,
			"entries_created": entriesCreated,
		})
	}
}

// uniqueConstraintError is a custom error type for unique constraint violations
type uniqueConstraintError struct {
	message string
	data    validation.Errors
}

func (e *uniqueConstraintError) Error() string {
	return e.message
}

// rateSheetEntryValues converts request entries to the form that
// hooks.CompareWithActiveRateSheets takes.
func rateSheetEntryValues(entries []CreateRateSheetEntry) []hooks.RateSheetEntryValues {
	values := make([]hooks.RateSheetEntryValues, 0, len(entries))
	for _, entry := range entries {
		values = append(values, hooks.RateSheetEntryValues{
			Role:         entry.Role,
			Rate:         entry.Rate,
			OvertimeRate: entry.OvertimeRate,
		})
	}
	return values
}

// CompareRateSheetRequest is the body of POST /api/rate_sheets/compare. Code
// is the code of the sheet being revised; its active revision is not compared.
// A request without a code is matched to a sheet by name, as before codes
// existed. A new sheet sends neither.
type CompareRateSheetRequest struct {
	Code    string                 `json:"code"`
	Name    string                 `json:"name"`
	Entries []CreateRateSheetEntry `json:"entries"`
}

// createCompareRateSheetHandler compares unsaved entries with the active rate
// sheets. It returns the exact matches, which a save or an activation would
// block, and a few close sheets as information. It changes nothing. Only users
// who can save a sheet can call it: the 'job' claim creates new sheets and
// copies, and the 'rate_sheet_revise' or 'admin' claim creates revisions.
func createCompareRateSheetHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		allowed := false
		for _, claim := range []string{"job", "rate_sheet_revise", "admin"} {
			hasClaim, err := utilities.HasClaim(app, e.Auth, claim)
			if err != nil {
				return e.Error(http.StatusInternalServerError, "failed to check claims", err)
			}
			if hasClaim {
				allowed = true
				break
			}
		}
		if !allowed {
			return e.Error(http.StatusForbidden, "you do not have permission to compare rate sheets", nil)
		}

		var req CompareRateSheetRequest
		if err := json.NewDecoder(e.Request.Body).Decode(&req); err != nil {
			return e.Error(http.StatusBadRequest, "invalid request body", err)
		}

		excludeCode := ""
		revised, err := revisedRateSheet(app, strings.TrimSpace(req.Code), strings.TrimSpace(req.Name))
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to compare rate sheets", err)
		}
		if revised != nil {
			excludeCode = revised.GetString("code")
		}
		comparison, err := hooks.CompareWithActiveRateSheets(app, rateSheetEntryValues(req.Entries), excludeCode)
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to compare rate sheets", err)
		}

		return e.JSON(http.StatusOK, map[string]any{
			"exact": comparison.Exact,
			"near":  comparison.Closest(hooks.RateSheetNearMatchMaxRoles, hooks.RateSheetNearMatchLimit),
		})
	}
}

// revisedRateSheet returns the latest revision of the sheet with code, or,
// when code is empty, of the sheet named name, so that a client that sends
// only the name still finds the sheet it revises. It returns nil when there
// is none.
func revisedRateSheet(app core.App, code, name string) (*core.Record, error) {
	if code == "" {
		if name == "" {
			return nil, nil
		}
		named, err := app.FindRecordsByFilter("rate_sheets", "name = {:name}", "-revision", 1, 0, dbx.Params{"name": name})
		if err != nil || len(named) == 0 {
			return nil, err
		}
		code = named[0].GetString("code")
	}
	family, err := hooks.RateSheetFamily(app, code)
	if err != nil || len(family) == 0 {
		return nil, err
	}
	return family[len(family)-1], nil
}
