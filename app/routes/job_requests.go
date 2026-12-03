package routes

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	validation "github.com/pocketbase/ozzo-validation/v4"
	"tybalt/errs"
	"tybalt/hooks"
	"tybalt/utilities"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/security"
)

const JOB_REQUEST_ABANDONMENT_DAYS = utilities.JOB_REQUEST_ABANDONMENT_DAYS
const creationQueueFilter = "status = 'Awaiting creation'"

var requestBusinessFields = []string{"project_status", "approver", "client", "job_owner", "contact", "manager", "alternate_manager", "branch", "rate_sheet", "parent", "proposal", "invoicing_information", "description", "scope_of_services", "notes", "location", "client_po", "client_reference_number", "project_award_date", "project_completion_date", "project_value", "time_and_materials"}

type requestWrite struct {
	Request     map[string]any        `json:"request"`
	Allocations []JobAllocationUpdate `json:"allocations"`
	Version     int                   `json:"version"`
	// ProposedRates replaces the choice of an active rate sheet with new
	// rates that the request owns as a draft (job_request_rate_sheets.go).
	ProposedRates *proposedRatesWrite `json:"proposed_rates"`
}
type workflowAction struct {
	Version          int            `json:"version"`
	ReviewToken      string         `json:"review_token"`
	DocumentHash     string         `json:"document_hash"`
	ChecklistVersion int            `json:"checklist_version"`
	ChecklistAnswers map[string]any `json:"checklist_answers"`
	RejectionReason  string         `json:"rejection_reason"`
	// RatesApproved is the approver's statement that they approve the creation
	// of the proposed rate sheet and its rates (approveProposedRates).
	RatesApproved bool `json:"rates_approved"`
	// RateSheetName lets the job creator rename proposed rates as the job is
	// created (renameProposedRates). Empty keeps the requester's name.
	RateSheetName string `json:"rate_sheet_name"`
	// FnAgreementAnswer is the First Nations agreement answer, Yes or No. The
	// approver gives it at approval. The job creator sends it at creation,
	// unchanged or changed (fnAgreementAnswer).
	FnAgreementAnswer string `json:"fn_agreement_answer"`
}

func registerJobRequestRoutes(se *core.ServeEvent, app core.App) {
	upgradeLegacyApprovalsOnServe(app)
	r := se.Router.Group("/api/job_requests")
	r.Bind(apis.RequireAuth("users"))
	r.BindFunc(workflowResponseErrors)
	r.GET("", requestListHandler(app))
	r.GET("/options", requestOptionsHandler(app))
	r.POST("", requestSaveHandler(app))
	r.POST("/compare_rates", requestCompareRatesHandler(app))
	r.POST("/find_rates", requestFindRatesHandler(app))
	r.GET("/{id}", requestDetailHandler(app))
	r.PATCH("/{id}", requestSaveHandler(app))
	r.GET("/{id}/print", requestDetailHandler(app))
	r.GET("/{id}/duplicates", requestDuplicatesHandler(app))
	r.POST("/{id}/document", requestDocumentHandler(app, false))
	r.DELETE("/{id}/document", requestDocumentHandler(app, true))
	for _, action := range []string{"submit", "recall", "reject", "approve", "create"} {
		r.POST("/{id}/"+action, requestActionHandler(app, action))
	}
	r.POST("/{id}/invoicing_profile", requestInvoicingHandler(app))
	r.DELETE("/{id}", requestDeleteHandler(app))
	se.Router.GET("/api/project_authorization/approvers", authorizationApproversHandler(app)).Bind(apis.RequireAuth("users"))
	se.Router.GET("/api/project_authorization/limits", createGetProjectAuthorizationLimitsHandler(app)).Bind(apis.RequireAuth("users"))
	a := se.Router.Group("/api/job_attachments")
	a.Bind(apis.RequireAuth("users"))
	a.BindFunc(workflowResponseErrors)
	a.GET("", attachmentListHandler(app))
	a.POST("", attachmentSaveHandler(app))
	a.PATCH("/{id}", attachmentSaveHandler(app))
	a.GET("/{id}/document", attachmentDocumentHandler(app))
	a.DELETE("/{id}", attachmentDeleteHandler(app))
	a.POST("/{id}/approve", attachmentActionHandler(app, true))
	a.POST("/{id}/reject", attachmentActionHandler(app, false))
}

func workflowResponseErrors(e *core.RequestEvent) error {
	err := e.Next()
	var h *errs.HookError
	if errors.As(err, &h) {
		return e.JSON(h.Status, h)
	}
	var v validation.Errors
	if errors.As(err, &v) {
		return apis.NewBadRequestError("Check the request fields.", v)
	}
	return err
}

func workflowError(message string) error { return apis.NewBadRequestError(message, nil) }
func workflowContext(ctx context.Context) context.Context {
	return hooks.WithProjectWorkflowMutation(ctx, hooks.ProjectWorkflowMutationRequest)
}
func workflowClaim(app core.App, auth *core.Record, claim string) error {
	if auth == nil {
		return apis.NewUnauthorizedError("Sign in to continue.", nil)
	}
	ok, err := utilities.HasClaim(app, auth, claim)
	if err != nil {
		return err
	}
	if !ok {
		return apis.NewForbiddenError("The "+claim+" claim is required.", nil)
	}
	return nil
}
func requestEnabled(app core.App) error {
	enabled, err := utilities.IsJobRequestApprovalRequired(app)
	if err != nil {
		return err
	}
	if !enabled {
		return apis.NewForbiddenError("Project requests are disabled.", nil)
	}
	return nil
}
func abandonedRequest(r *core.Record) bool {
	return !r.GetDateTime("last_edited").Time().After(time.Now().UTC().AddDate(0, 0, -JOB_REQUEST_ABANDONMENT_DAYS))
}
func requestCanView(app core.App, r, auth *core.Record) (bool, error) {
	if r.GetString("creator") == auth.Id {
		return true, nil
	}
	for _, claim := range []string{"job", "project_authorization", "admin"} {
		ok, err := utilities.HasClaim(app, auth, claim)
		if err != nil {
			return false, err
		}
		if ok && (claim == "job" || (claim == "project_authorization" && r.GetString("approver") == auth.Id) || (claim == "admin" && abandonedRequest(r))) {
			return true, nil
		}
	}
	return false, nil
}
func loadVisibleRequest(app core.App, id string, auth *core.Record) (*core.Record, error) {
	r, err := app.FindRecordById("job_requests", id)
	if err != nil {
		return nil, apis.NewNotFoundError("Project request not found.", err)
	}
	ok, err := requestCanView(app, r, auth)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, apis.NewForbiddenError("You cannot view this request.", nil)
	}
	return r, nil
}
func requestEditable(app core.App, r, auth *core.Record) error {
	if err := requestEnabled(app); err != nil {
		return err
	}
	if r.GetString("creator") != auth.Id {
		return apis.NewForbiddenError("Only the creator can edit this request.", nil)
	}
	switch r.GetString("status") {
	case "Draft", "Recalled", "Rejected":
		return nil
	}
	return workflowError("Recall this request before editing it.")
}
func requestAttachment(app core.App, id string) (*core.Record, error) {
	r, err := app.FindFirstRecordByData("job_attachments", "request", id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return r, err
}
func requestAllocations(app core.App, id string) ([]*core.Record, error) {
	return app.FindRecordsByFilter("job_request_allocations", "request={:id}", "division", 0, 0, dbx.Params{"id": id})
}

// requestVersion rejects actions based on older saved request data. Compare the
// revision, not updated: two writes can share a millisecond timestamp.
func requestVersion(r *core.Record, version int) error {
	if version != r.GetInt("version") {
		return apis.NewApiError(http.StatusConflict, "This request changed. Reload it before continuing.", nil)
	}
	return nil
}
func clearAttachmentApproval(a *core.Record) {
	for _, key := range []string{"approver", "approved", "review_token", "rejector", "rejected", "rejection_reason", "fn_agreement_set_by", "fn_agreement_set"} {
		a.Set(key, "")
	}
	for _, key := range []string{"approval_max_value", "request_version", "checklist_version", "approval_sequence"} {
		a.Set(key, 0)
	}
	a.Set("status", "Pending")
}

// The First Nations agreement answer belongs to the approval: the approver
// gives it and the job creator may change it. Whatever ends or replaces an
// approval clears it, so a fresh approval needs a fresh answer. The answer's
// who and when are on the attachment (clearAttachmentApproval).
func clearRequestFnAgreement(r *core.Record) {
	r.Set("fn_agreement_answer", "")
}

// fnAgreementAnswer checks the answer that an approve or create action sends.
// There is no default: an empty answer is refused, never taken as No.
func fnAgreementAnswer(input workflowAction) (string, error) {
	switch input.FnAgreementAnswer {
	case "Yes", "No":
		return input.FnAgreementAnswer, nil
	}
	return "", workflowError("Answer the First Nations agreement question: Yes or No.")
}
func clearRequestRejection(r *core.Record) {
	for _, key := range []string{"rejector", "rejected", "rejection_reason"} {
		r.Set(key, "")
	}
}
func markRequestEdited(app core.App, ctx context.Context, r *core.Record) error {
	r.Set("version", r.GetInt("version")+1)
	r.Set("last_edited", time.Now().UTC())
	// Editable requests have no live submission. Only submit may issue a token;
	// business edits cannot reuse an earlier submission's approval identity.
	r.Set("submission_token", "")
	clearRequestFnAgreement(r)
	if r.GetString("status") == "Rejected" {
		r.Set("status", "Draft")
	}
	clearRequestRejection(r)
	a, err := requestAttachment(app, r.Id)
	if err != nil {
		return err
	}
	if a != nil {
		clearAttachmentApproval(a)
		a.Set("project_value", r.Get("project_value"))
		a.Set("version", a.GetInt("version")+1)
		if err = app.SaveWithContext(workflowContext(ctx), a); err != nil {
			return err
		}
	}
	return app.SaveWithContext(workflowContext(ctx), r)
}
func validWholeAmount(value any, positive bool) bool {
	v, ok := value.(float64)
	return ok && !math.IsNaN(v) && !math.IsInf(v, 0) && v == math.Trunc(v) && v <= 9007199254740991 && ((positive && v > 0) || (!positive && v >= 0))
}
func applyRequestData(r *core.Record, data map[string]any) error {
	allowed := map[string]bool{}
	for _, key := range requestBusinessFields {
		allowed[key] = true
	}
	for key, value := range data {
		if !allowed[key] {
			return workflowError("Field is not editable: " + key)
		}
		if key == "project_value" && !validWholeAmount(value, false) {
			return workflowError("Project value must be a whole CAD dollar amount.")
		}
		if key == "notes" {
			notes, ok := value.(string)
			if !ok {
				return workflowError("Notes must be text.")
			}
			// Job creation copies the notes into a client note, so apply its limits.
			notes = strings.TrimSpace(notes)
			if n := utf8.RuneCountInString(notes); n > 0 && (n < 10 || n > 1000) {
				return workflowError("Notes must be 10 to 1000 characters, or blank.")
			}
			value = notes
		}
		if key == "scope_of_services" {
			scope, err := cleanScopeOfServices(value)
			if err != nil {
				return err
			}
			value = scope
		}
		if key == "time_and_materials" {
			if _, ok := value.(bool); !ok {
				return workflowError("Select a fee basis.")
			}
			r.Set("time_and_materials_set", true)
		}
		r.Set(key, value)
	}
	return nil
}

// scopeOfServicesMax is the longest Scope of Services, in characters. The
// job_requests field has the same limit.
const scopeOfServicesMax = 5000

// cleanScopeOfServices checks a Scope of Services and returns it as it is
// stored: see utilities.NormalizeScopeOfServices.
func cleanScopeOfServices(value any) (string, error) {
	scope, ok := value.(string)
	if !ok {
		return "", workflowError("Scope of Services must be text.")
	}
	scope = utilities.NormalizeScopeOfServices(scope)
	if utf8.RuneCountInString(scope) > scopeOfServicesMax {
		return "", workflowError(fmt.Sprintf("Scope of Services must be %d characters or fewer.", scopeOfServicesMax))
	}
	return scope, nil
}

func validateRequestDraft(app core.App, r *core.Record) error {
	return validateRequestDraftAuthority(app, r, true)
}
func validateRequestDraftAuthority(app core.App, r *core.Record, checkAuthority bool) error {
	if status := r.GetString("project_status"); status != "Active" && status != "Closed" {
		return workflowError("Select Active or Closed for the project status.")
	}
	if err := utilities.ValidateClientReferences(app, r); err != nil {
		return err
	}
	if id := r.GetString("approver"); id != "" && checkAuthority {
		if _, err := utilities.ProjectAuthorizationLimit(app, id, r.GetFloat("project_value")); err != nil {
			return err
		}
	}
	if id := r.GetString("parent"); id != "" {
		p, err := app.FindRecordById("jobs", id)
		if err != nil {
			return workflowError("Select a valid parent project.")
		}
		if !regexp.MustCompile(`^\d{2}-\d{3,4}$`).MatchString(p.GetString("number")) {
			return workflowError("Only a top-level project can be a parent.")
		}
		if r.GetString("client") != p.GetString("client") {
			return workflowError("The subjob must use the parent project's client.")
		}
	}
	if id := r.GetString("proposal"); id != "" {
		p, err := app.FindRecordById("jobs", id)
		if err != nil {
			return workflowError("Select a valid proposal.")
		}
		if !strings.HasPrefix(p.GetString("number"), "P") || p.GetString("client") != r.GetString("client") {
			return workflowError("Select a proposal for this client.")
		}
		switch status := p.GetString("status"); status {
		case "In Progress", "Submitted", "Awarded":
		default:
			return workflowError(fmt.Sprintf("Proposal %s is %s. Select an In Progress, Submitted, or Awarded proposal.", p.GetString("number"), status))
		}
	}
	return nil
}

// requireAwardedProposal is the creation gate. A request may be submitted and
// approved while its proposal is In Progress or Submitted, but the job is
// created only from an Awarded proposal. The refusal carries the code and the
// proposal id in the shape the jobs hook uses, so the page can offer to award
// the proposal and try again. It never awards the proposal itself.
func requireAwardedProposal(app core.App, r *core.Record) error {
	id := r.GetString("proposal")
	if id == "" {
		return nil
	}
	p, err := app.FindRecordById("jobs", id)
	if err != nil {
		return err
	}
	if p.GetString("status") == "Awarded" {
		return nil
	}
	message := fmt.Sprintf("Proposal %s is %s. Award it before you create the job.", p.GetString("number"), p.GetString("status"))
	return &errs.HookError{
		Status:  http.StatusBadRequest,
		Message: message,
		Data: map[string]errs.CodeError{
			"proposal": {Code: "proposal_not_awarded", Message: message, Data: map[string]string{"proposal_id": id}},
		},
	}
}
func validateRequestComplete(app core.App, r *core.Record, checkAuthority bool) (*core.Record, error) {
	if err := validateRequestDraftAuthority(app, r, checkAuthority); err != nil {
		return nil, err
	}
	for _, key := range []string{"description", "location", "client", "contact", "manager", "branch", "rate_sheet", "project_award_date", "approver"} {
		if strings.TrimSpace(r.GetString(key)) == "" {
			return nil, workflowError("Required field: " + key)
		}
	}
	if !r.GetBool("time_and_materials_set") {
		return nil, workflowError("Select a fee basis.")
	}
	if r.GetFloat("project_value") <= 0 {
		return nil, workflowError("Project value must be positive.")
	}
	// The draft check above limits a linked proposal to In Progress, Submitted
	// or Awarded. Only job creation needs Awarded (requireAwardedProposal).
	if err := utilities.ValidateClientReferences(app, r); err != nil {
		return nil, err
	}
	if err := utilities.ValidateRequestContactEmails(app, r); err != nil {
		return nil, err
	}
	allocs, err := requestAllocations(app, r.Id)
	if err != nil {
		return nil, err
	}
	inputs := []JobAllocationUpdate{}
	for _, a := range allocs {
		inputs = append(inputs, JobAllocationUpdate{Division: a.GetString("division")})
	}
	if err = validateRequestAllocationInputs(app, inputs, true); err != nil {
		return nil, err
	}
	if err := hooks.ValidateProjectRequestData(app, r); err != nil {
		return nil, err
	}
	a, err := requestAttachment(app, r.Id)
	if err != nil {
		return nil, err
	}
	if a == nil || a.GetString("document") == "" || a.GetString("document_hash") == "" {
		return nil, workflowError("Upload an authorization PDF.")
	}
	if err := ensureAuthorizationFile(app, a, nil); err != nil {
		return nil, err
	}
	return a, nil
}
func validateRequestAllocationInputs(app core.App, allocs []JobAllocationUpdate, required bool) error {
	if len(allocs) == 0 && !required {
		return nil
	}
	if err := validateAllocationInputs(allocs); err != nil {
		return err
	}
	// Hours are not checked: Turbo no longer takes them (issue #219), and a
	// save keeps the stored hours of each division that stays.
	for _, a := range allocs {
		d, err := app.FindRecordById("divisions", a.Division)
		if err != nil {
			return workflowError("Select a valid division.")
		}
		if !d.GetBool("active") {
			return workflowError("Select an active division.")
		}
	}
	return nil
}
func requestSaveHandler(app core.App) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		var input requestWrite
		if err := e.BindBody(&input); err != nil {
			return workflowError("Invalid request data.")
		}
		var id string
		err := app.RunInTransaction(func(tx core.App) error {
			if err := requestEnabled(tx); err != nil {
				return err
			}
			var r *core.Record
			var err error
			creating := e.Request.PathValue("id") == ""
			if creating {
				if err = workflowClaim(tx, e.Auth, "time"); err != nil {
					return err
				}
				c, err := tx.FindCollectionByNameOrId("job_requests")
				if err != nil {
					return err
				}
				r = core.NewRecord(c)
				r.Set("creator", e.Auth.Id)
				r.Set("status", "Draft")
				r.Set("project_status", "Active")
				r.Set("version", 1)
				r.Set("last_edited", time.Now().UTC())
			} else {
				r, err = loadVisibleRequest(tx, e.Request.PathValue("id"), e.Auth)
				if err != nil {
					return err
				}
				if err = requestEditable(tx, r, e.Auth); err != nil {
					return err
				}
				if err = requestVersion(r, input.Version); err != nil {
					return err
				}
			}
			before := map[string]any{}
			for _, key := range requestBusinessFields {
				before[key] = r.Get(key)
			}
			before["time_and_materials_set"] = r.GetBool("time_and_materials_set")
			if err = applyRequestData(r, input.Request); err != nil {
				return err
			}
			if err = validateRequestDraft(tx, r); err != nil {
				return err
			}
			// The request either chooses an active sheet or proposes new
			// rates. Choosing a sheet drops a draft the request had.
			own, err := requestDraft(tx, r)
			if err != nil {
				return err
			}
			_, choosesSheet := input.Request["rate_sheet"]
			var plan *proposedRatesPlan
			var dropDraft *core.Record
			if input.ProposedRates != nil {
				if chosen := r.GetString("rate_sheet"); choosesSheet && chosen != "" && (own == nil || chosen != own.Id) {
					return workflowError("Choose a rate sheet or propose new rates, not both.")
				}
				if plan, err = prepareProposedRates(tx, r, own, *input.ProposedRates); err != nil {
					return err
				}
				if own != nil {
					r.Set("rate_sheet", own.Id)
				}
			} else if choosesSheet {
				if err = checkChosenRateSheet(tx, r.GetString("rate_sheet"), own); err != nil {
					return err
				}
				if own != nil && r.GetString("rate_sheet") != own.Id {
					dropDraft = own
				}
			}
			old, err := requestAllocations(tx, r.Id)
			if err != nil {
				return err
			}
			allocationChanged := input.Allocations != nil && allocationsDiffer(rowDivisions(old), input.Allocations)
			if input.Allocations != nil {
				if err = validateRequestAllocationInputs(tx, input.Allocations, false); err != nil {
					return err
				}
			}
			changed := allocationChanged || (plan != nil && plan.changed)
			for key, value := range before {
				if !reflect.DeepEqual(value, r.Get(key)) {
					changed = true
				}
			}
			if !creating && !changed {
				id = r.Id
				return nil
			}
			if creating {
				err = tx.SaveWithContext(workflowContext(e.Request.Context()), r)
				// The draft refers to the request, so it is saved second.
				if err == nil && plan != nil {
					if err = saveProposedRates(tx, r, plan); err == nil {
						err = tx.SaveWithContext(workflowContext(e.Request.Context()), r)
					}
				}
			} else {
				if plan != nil {
					if err = saveProposedRates(tx, r, plan); err != nil {
						return err
					}
				}
				err = markRequestEdited(tx, e.Request.Context(), r)
			}
			if err != nil {
				return err
			}
			if err = deleteRequestDraft(tx, dropDraft); err != nil {
				return err
			}
			if allocationChanged {
				c, err := tx.FindCollectionByNameOrId("job_request_allocations")
				if err != nil {
					return err
				}
				// A division that stays keeps its row and its hours. A new
				// division gets 0 hours.
				newRow := func() *core.Record {
					row := core.NewRecord(c)
					row.Set("request", r.Id)
					return row
				}
				if err = saveDivisionRows(tx, workflowContext(e.Request.Context()), old, input.Allocations, newRow); err != nil {
					return err
				}
			}
			id = r.Id
			return nil
		})
		if err != nil {
			return err
		}
		return respondRequestDetail(app, e, id)
	}
}

// requestChecklistScope names the checklist that a request's next action answers.
func requestChecklistScope(r *core.Record) string {
	if r.GetString("status") == "Awaiting creation" {
		return utilities.RequestChecklistScopeCreation
	}
	return utilities.RequestChecklistScopeApproval
}

// canRejectRequest allows the selected approver until the job is created. A job
// holder can reject once the request is approved, because a job holder confirms
// that it does not duplicate an existing job.
func canRejectRequest(app core.App, r *core.Record, auth *core.Record) (bool, error) {
	state := r.GetString("status")
	if state != "Awaiting approval" && state != "Awaiting creation" {
		return false, nil
	}
	if r.GetString("approver") == auth.Id {
		ok, err := utilities.HasClaim(app, auth, "project_authorization")
		if ok || err != nil {
			return ok, err
		}
	}
	if state != "Awaiting creation" {
		return false, nil
	}
	return utilities.HasClaim(app, auth, "job")
}

// validateChecklist requires a true answer to every question of the scope's
// current checklist. The caller records input.ChecklistVersion, never the answers.
func validateChecklist(app core.App, scope string, input workflowAction) error {
	version, questions, err := utilities.CurrentRequestChecklist(app, scope)
	if err != nil {
		return err
	}
	if version == 0 {
		return workflowError("No " + scope + " checklist is saved.")
	}
	if input.ChecklistVersion < 1 || input.ChecklistVersion > version {
		return workflowError(fmt.Sprintf("Checklist version %d is not supported.", input.ChecklistVersion))
	}
	// A page opened before a checklist change shows the old statements.
	if input.ChecklistVersion != version {
		return apis.NewApiError(http.StatusConflict, "The checklist changed. Reload the request and review it again.", nil)
	}
	if len(input.ChecklistAnswers) != len(questions) {
		return workflowError(fmt.Sprintf("Use only the %d checklist answers for version %d.", len(questions), version))
	}
	for _, question := range questions {
		v, ok := input.ChecklistAnswers[question.Key].(bool)
		if !ok || !v {
			return workflowError("Confirm: " + question.Key)
		}
	}
	return nil
}
func requestActionHandler(app core.App, action string) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		var input workflowAction
		if err := e.BindBody(&input); err != nil {
			return workflowError("Invalid action data.")
		}
		var result map[string]any
		var notices []string
		err := app.RunInTransaction(func(tx core.App) error {
			if err := requestEnabled(tx); err != nil {
				return err
			}
			r, err := loadVisibleRequest(tx, e.Request.PathValue("id"), e.Auth)
			if err != nil {
				return err
			}
			if err = requestVersion(r, input.Version); err != nil {
				return err
			}
			ctx := workflowContext(e.Request.Context())
			state := r.GetString("status")
			a, err := requestAttachment(tx, r.Id)
			if err != nil {
				return err
			}
			switch action {
			case "submit":
				if err = workflowClaim(tx, e.Auth, "time"); err != nil {
					return err
				}
				if err = requestEditable(tx, r, e.Auth); err != nil {
					return err
				}
				if state == "Rejected" {
					return workflowError("Edit the rejected request before submission.")
				}
				if a, err = validateRequestComplete(tx, r, true); err != nil {
					return err
				}
				clearAttachmentApproval(a)
				clearRequestFnAgreement(r)
				if err = clearProposedRatesApproval(tx, r); err != nil {
					return err
				}
				a.Set("project_value", r.Get("project_value"))
				r.Set("status", "Awaiting approval")
				r.Set("submitted", time.Now().UTC())
				// Issue a new identity even when the creator resubmits unchanged data
				// and the same PDF. Clearing database approval fields cannot invalidate
				// checklist answers held in an old browser page. requestReviewToken
				// binds that page to this token, so a later submission rejects it.
				// Generate here, after validation, in the same transaction as the
				// status change. A failed save/notification rolls the token back too.
				// Do not change version or last_edited: no business edit occurred.
				r.Set("submission_token", security.RandomStringWithAlphabet(32, "abcdefghijklmnopqrstuvwxyz0123456789"))
			case "recall", "reject":
				if state != "Awaiting approval" && state != "Awaiting creation" {
					return workflowError("This action requires a submitted or approved request.")
				}
				if action == "recall" {
					if r.GetString("creator") != e.Auth.Id {
						return apis.NewForbiddenError("Only the creator can recall this request.", nil)
					}
					r.Set("status", "Recalled")
					clearRequestRejection(r)
				} else {
					canReject, err := canRejectRequest(tx, r, e.Auth)
					if err != nil {
						return err
					}
					if !canReject {
						return apis.NewForbiddenError("Only the selected approver, or a job holder once the request is approved, can reject this request.", nil)
					}
					if strings.TrimSpace(input.RejectionReason) == "" {
						return workflowError("Enter a rejection reason.")
					}
					r.Set("status", "Rejected")
					r.Set("rejected", time.Now().UTC())
					r.Set("rejector", e.Auth.Id)
					r.Set("rejection_reason", strings.TrimSpace(input.RejectionReason))
				}
				// End this submission together with its saved approval/checklist.
				// Resubmission must issue a new token, never revive this one.
				r.Set("submission_token", "")
				clearRequestFnAgreement(r)
				if err = clearProposedRatesApproval(tx, r); err != nil {
					return err
				}
				if a != nil {
					clearAttachmentApproval(a)
					if action == "reject" {
						a.Set("status", "Rejected")
						for _, key := range []string{"rejector", "rejected", "rejection_reason"} {
							a.Set(key, r.Get(key))
						}
					}
				}
			case "approve":
				if state != "Awaiting approval" || r.GetString("rejected") != "" {
					return workflowError("Only a submitted request can be approved.")
				}
				// A missing token must not fall back to a data-only review digest.
				// The digest below binds the browser's approval to this submission
				// and these fields/PDF; it is not an authorization credential.
				if r.GetString("submission_token") == "" {
					return apis.NewApiError(http.StatusConflict, "This request has no submission token. Recall and submit it again.", nil)
				}
				if r.GetString("approver") != e.Auth.Id {
					return apis.NewForbiddenError("Only the selected approver can approve this request.", nil)
				}
				limit, err := utilities.ProjectAuthorizationLimit(tx, e.Auth.Id, r.GetFloat("project_value"))
				if err != nil {
					return err
				}
				if err = validateChecklist(tx, utilities.RequestChecklistScopeApproval, input); err != nil {
					return err
				}
				answer, err := fnAgreementAnswer(input)
				if err != nil {
					return err
				}
				a, err = validateRequestComplete(tx, r, true)
				if err != nil {
					return err
				}
				token, err := requestReviewToken(tx, r)
				if err != nil {
					return err
				}
				if input.ReviewToken != token || input.DocumentHash != a.GetString("document_hash") {
					return apis.NewApiError(http.StatusConflict, "The reviewed data changed. Reload and review it again.", nil)
				}
				a.Set("status", "Approved")
				a.Set("approver", e.Auth.Id)
				a.Set("approved", time.Now().UTC())
				a.Set("project_value", r.Get("project_value"))
				a.Set("approval_max_value", limit)
				a.Set("request_version", r.GetInt("version"))
				a.Set("checklist_version", input.ChecklistVersion)
				// The answer is not in the review digest, so setting it here
				// leaves the digest that the approver reviewed unchanged.
				r.Set("fn_agreement_answer", answer)
				a.Set("fn_agreement_set_by", e.Auth.Id)
				a.Set("fn_agreement_set", time.Now().UTC())
				if err = approveProposedRates(tx, r, input.RatesApproved, e.Auth.Id); err != nil {
					return err
				}
				// The digest covers the rate sheet, and the approval of proposed
				// rates has just changed it. Save the digest of the approved
				// state, which is what job creation compares.
				if token, err = requestReviewToken(tx, r); err != nil {
					return err
				}
				a.Set("review_token", token)
				r.Set("status", "Awaiting creation")
			case "create":
				if err = workflowClaim(tx, e.Auth, "job"); err != nil {
					return err
				}
				if state != "Awaiting creation" {
					return workflowError("This request is not awaiting creation.")
				}
				// Retain the submission identity through creation. Comparing both
				// the attachment's approved digest and the caller's digest below
				// prevents creation using approval from a different submission.
				if r.GetString("submission_token") == "" {
					return apis.NewApiError(http.StatusConflict, "This request has no submission token. Recall and submit it again.", nil)
				}
				if err = validateChecklist(tx, utilities.RequestChecklistScopeCreation, input); err != nil {
					return err
				}
				answer, err := fnAgreementAnswer(input)
				if err != nil {
					return err
				}
				a, err = validateRequestComplete(tx, r, false)
				if err != nil {
					return err
				}
				// Before the approval checks, so an unawarded proposal gets
				// its own coded refusal rather than a stale-approval one.
				if err = requireAwardedProposal(tx, r); err != nil {
					return err
				}
				token, err := requestReviewToken(tx, r)
				if err != nil {
					return err
				}
				// A request approved before a change to the digest saved an
				// older form of it (requestLegacyReviewTokens). Accept a match
				// for the saved approval only; the page must send the current
				// digest. The server also upgrades such approvals when it
				// starts (upgradeLegacyRequestApprovals).
				approvedToken, err := approvedDigestMatches(tx, r, a.GetString("review_token"))
				if err != nil {
					return err
				}
				if a.GetString("status") != "Approved" || a.GetInt("request_version") != r.GetInt("version") || a.GetFloat("project_value") != r.GetFloat("project_value") || !approvedToken || input.DocumentHash != a.GetString("document_hash") {
					return apis.NewApiError(http.StatusConflict, "The approval is stale. Recall the request for a new approval.", nil)
				}
				// The saved approval still covers the request, and only the
				// page is out of date: a colleague changed the invoicing
				// profile, or the page was loaded before a deploy changed the
				// digest. A reload is enough; a recall would throw away a
				// valid approval.
				if input.ReviewToken != token {
					return apis.NewApiError(http.StatusConflict, "The request changed after this page loaded. Reload the page, then create the job.", nil)
				}
				if a.GetString("approver") != r.GetString("approver") || a.GetString("approved") == "" || a.GetFloat("approval_max_value") < r.GetFloat("project_value") || a.GetString("rejected") != "" || r.GetString("rejected") != "" {
					return workflowError("The saved approval is incomplete. Recall the request for a new approval.")
				}
				approvedChecklist, err := utilities.RequestChecklistVersionExists(tx, utilities.RequestChecklistScopeApproval, a.GetInt("checklist_version"))
				if err != nil {
					return err
				}
				if !approvedChecklist {
					return workflowError("The saved checklist is invalid.")
				}
				a.Set("creation_checklist_version", input.ChecklistVersion)
				// The creator may change the approver's answer. The answer is
				// not in the review digest, so the change keeps the approval,
				// and it is applied only after the approval checks above. Only
				// a change records the creator; an unchanged answer keeps the
				// approver as the one who set it.
				if answer != r.GetString("fn_agreement_answer") {
					r.Set("fn_agreement_answer", answer)
					a.Set("fn_agreement_set_by", e.Auth.Id)
					a.Set("fn_agreement_set", time.Now().UTC())
				}
				if err = requireProposedRatesApproval(tx, r); err != nil {
					return err
				}
				if err = renameProposedRates(tx, r, input.RateSheetName, e.Auth.Id); err != nil {
					return err
				}
				id, err := createJobFromRequest(tx, e, r, a)
				if err != nil {
					return err
				}
				job, err := tx.FindRecordById("jobs", id)
				if err != nil {
					return err
				}
				if notices, err = queueRequestNotice(tx, r, "created", e.Auth.Id, job, false); err != nil {
					return err
				}
				result = map[string]any{"id": id, "job_id": id}
				return nil
			}
			if a != nil {
				if err = tx.SaveWithContext(ctx, a); err != nil {
					return err
				}
			}
			if err = tx.SaveWithContext(ctx, r); err != nil {
				return err
			}
			if event := map[string]string{"submit": "submitted", "approve": "approved", "reject": "rejected"}[action]; event != "" {
				// Only the approver can withdraw an approval; a job holder rejects.
				withdrawn := action == "reject" && state == "Awaiting creation" && r.GetString("approver") == e.Auth.Id
				if notices, err = queueRequestNotice(tx, r, event, e.Auth.Id, nil, withdrawn); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
		sendWorkflowNotices(app, notices)
		if result != nil {
			return e.JSON(http.StatusOK, result)
		}
		return respondRequestDetail(app, e, e.Request.PathValue("id"))
	}
}
func createJobFromRequest(app core.App, e *core.RequestEvent, r, a *core.Record) (string, error) {
	// Approved proposed rates become an active sheet in this transaction, so
	// the job can use it and gets its opening rate sheet period on it.
	if err := hooks.ActivateRequestRateSheet(app, r); err != nil {
		return "", err
	}
	c, err := app.FindCollectionByNameOrId("jobs")
	if err != nil {
		return "", err
	}
	job := core.NewRecord(c)
	for _, key := range requestBusinessFields {
		if c.Fields.GetByName(key) != nil && key != "approver" {
			job.Set(key, r.Get(key))
		}
	}
	job.Set("status", r.GetString("project_status"))
	// The create action has checked that the answer is Yes or No.
	job.Set("fn_agreement", r.GetString("fn_agreement_answer") == "Yes")
	job.Set("authorizing_document", "PA")
	if err = hooks.ProcessJobWorkflow(app, job, e.Auth, hooks.ProjectWorkflowMutationCreateJob); err != nil {
		return "", err
	}
	job.Set("request_creator", r.Get("creator"))
	job.Set("request_created", r.Get("created"))
	job.Set("request_submitted", r.Get("submitted"))
	job.Set("created_by", e.Auth.Id)
	job.Set("creation_completed", time.Now().UTC())
	ctx := hooks.WithProjectWorkflowMutation(e.Request.Context(), hooks.ProjectWorkflowMutationCreateJob)
	if err = app.SaveWithContext(ctx, job); err != nil {
		return "", err
	}
	allocs, err := requestAllocations(app, r.Id)
	if err != nil {
		return "", err
	}
	ac, err := app.FindCollectionByNameOrId("job_time_allocations")
	if err != nil {
		return "", err
	}
	for _, alloc := range allocs {
		n := core.NewRecord(ac)
		n.Set("job", job.Id)
		n.Set("division", alloc.Get("division"))
		n.Set("hours", alloc.Get("hours"))
		if err = app.SaveWithContext(ctx, n); err != nil {
			return "", err
		}
		if err = app.DeleteWithContext(ctx, alloc); err != nil {
			return "", err
		}
	}
	a.Set("request", "")
	a.Set("job", job.Id)
	a.Set("initial_approval", true)
	// Transferring the request establishes the first approval in this job's
	// history. Later value approvals extend this order; attachment version is
	// a separate counter for changes to this one record.
	a.Set("approval_sequence", 1)
	if err = app.SaveWithContext(ctx, a); err != nil {
		return "", err
	}
	note, err := createRequestNote(app, ctx, r, job)
	if err != nil {
		return "", err
	}
	if err = transferRequestMergeReferences(app, r, job, note); err != nil {
		return "", err
	}
	if err = app.DeleteWithContext(ctx, r); err != nil {
		return "", err
	}
	return job.Id, nil
}

// createRequestNote makes the request's notes the new job's first client note
// and returns it, or nil when the notes are blank. The request creator wrote
// them, so the note keeps that author.
func createRequestNote(app core.App, ctx context.Context, r, job *core.Record) (*core.Record, error) {
	notes := strings.TrimSpace(r.GetString("notes"))
	if notes == "" {
		return nil, nil
	}
	c, err := app.FindCollectionByNameOrId("client_notes")
	if err != nil {
		return nil, err
	}
	note := core.NewRecord(c)
	note.Set("client", job.GetString("client"))
	note.Set("job", job.Id)
	note.Set("uid", r.GetString("creator"))
	note.Set("note", notes)
	if err := app.SaveWithContext(ctx, note); err != nil {
		return nil, err
	}
	return note, nil
}
func requestDeleteHandler(app core.App) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		err := app.RunInTransaction(func(tx core.App) error {
			r, err := tx.FindRecordById("job_requests", e.Request.PathValue("id"))
			if err != nil {
				return err
			}
			// A creator can delete a request they can still edit, such as a
			// duplicate made by mistake. It holds no approval to preserve:
			// recall and rejection clear approvals. Anything else must be
			// abandoned, and only an admin can delete it.
			if requestEditable(tx, r, e.Auth) != nil {
				if err := workflowClaim(tx, e.Auth, "admin"); err != nil {
					return err
				}
				if !abandonedRequest(r) {
					return workflowError("Only abandoned requests can be deleted.")
				}
			}
			ctx := workflowContext(e.Request.Context())
			a, err := requestAttachment(tx, r.Id)
			if err != nil {
				return err
			}
			if a != nil {
				if err = tx.DeleteWithContext(ctx, a); err != nil {
					return err
				}
			}
			allocs, err := requestAllocations(tx, r.Id)
			if err != nil {
				return err
			}
			for _, a := range allocs {
				if err = tx.DeleteWithContext(ctx, a); err != nil {
					return err
				}
			}
			return tx.DeleteWithContext(ctx, r)
		})
		if err != nil {
			return err
		}
		return e.NoContent(http.StatusNoContent)
	}
}
