package routes

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strings"
	"tybalt/errs"
	"tybalt/hooks"
	"tybalt/utilities"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

// Approver limit routes. HR sets PO approver limits and divisions
// (po_approver_props) and project approval limits
// (project_authorization_props) here; admin does not.
//
// The limit drives the claim. Saving a limit for a person who has none
// creates their po_approver or project_authorization claim assignment and the
// props record together, in one transaction. Removing the approver deletes
// the assignment, and the props record goes with it by cascade. Creating and
// deleting a claim as a side effect of a limit is a somewhat circuitous way
// to handle a claim that the approval decision does not need; see
// descriptions/approver_claims_and_limits.md. The collection API cannot write
// either props collection, so these routes are the only way in.
//
//	GET    /api/approver_limits/{uid}                        hr or admin
//	POST   /api/approver_limits/{uid}/po_approver            hr
//	DELETE /api/approver_limits/{uid}/po_approver            hr
//	POST   /api/approver_limits/{uid}/project_authorization  hr
//	DELETE /api/approver_limits/{uid}/project_authorization  hr
func bindApproverLimitRoutes(app core.App, se *core.ServeEvent) {
	g := se.Router.Group("/api/approver_limits")
	g.Bind(apis.RequireAuth("users"))
	g.GET("/{uid}", createGetApproverLimitsHandler(app))
	g.POST("/{uid}/po_approver", createSavePOApproverLimitsHandler(app))
	g.DELETE("/{uid}/po_approver", createRemoveApproverHandler(app, utilities.POApproverClaimName))
	g.POST("/{uid}/project_authorization", createSaveProjectApproverLimitHandler(app))
	g.DELETE("/{uid}/project_authorization", createRemoveApproverHandler(app, utilities.ProjectAuthorizationClaimName))
}

// approverLimitsResponse is a person's approval limits. A section is null
// when the person does not hold its claim. has_limits (or has_limit) is false
// for a holder with no props record, a state that only old data can have.
type approverLimitsResponse struct {
	UID                  string                `json:"uid"`
	POApprover           *poApproverLimits     `json:"po_approver"`
	ProjectAuthorization *projectApproverLimit `json:"project_authorization"`
}

type poApproverLimits struct {
	HasLimits         bool     `json:"has_limits"`
	MaxAmount         float64  `json:"max_amount"`
	ProjectMax        float64  `json:"project_max"`
	SponsorshipMax    float64  `json:"sponsorship_max"`
	StaffAndSocialMax float64  `json:"staff_and_social_max"`
	MediaAndEventMax  float64  `json:"media_and_event_max"`
	ComputerMax       float64  `json:"computer_max"`
	Divisions         []string `json:"divisions"`
}

type projectApproverLimit struct {
	HasLimit bool    `json:"has_limit"`
	MaxValue float64 `json:"max_value"`
}

// poApproverLimitFields are the limit columns of po_approver_props, in the
// order a save sets them.
var poApproverLimitFields = []string{
	"max_amount",
	"project_max",
	"sponsorship_max",
	"staff_and_social_max",
	"media_and_event_max",
	"computer_max",
}

type savePOApproverLimitsRequest struct {
	MaxAmount         float64  `json:"max_amount"`
	ProjectMax        float64  `json:"project_max"`
	SponsorshipMax    float64  `json:"sponsorship_max"`
	StaffAndSocialMax float64  `json:"staff_and_social_max"`
	MediaAndEventMax  float64  `json:"media_and_event_max"`
	ComputerMax       float64  `json:"computer_max"`
	Divisions         []string `json:"divisions"`
}

func (r savePOApproverLimitsRequest) values() map[string]float64 {
	return map[string]float64{
		"max_amount":           r.MaxAmount,
		"project_max":          r.ProjectMax,
		"sponsorship_max":      r.SponsorshipMax,
		"staff_and_social_max": r.StaffAndSocialMax,
		"media_and_event_max":  r.MediaAndEventMax,
		"computer_max":         r.ComputerMax,
	}
}

type saveProjectApproverLimitRequest struct {
	MaxValue projectLimitInput `json:"max_value"`
}

// projectLimitInput tells a limit that the request leaves out from one that
// it sends as null. A value that is not a JSON number is kept as NotNumber,
// so the save can refuse it with a field error.
type projectLimitInput struct {
	Sent      bool
	Value     *float64
	NotNumber bool
}

func (p *projectLimitInput) UnmarshalJSON(data []byte) error {
	p.Sent = true
	if string(bytes.TrimSpace(data)) == "null" {
		return nil
	}
	var value float64
	if err := json.Unmarshal(data, &value); err != nil {
		p.NotNumber = true
		return nil
	}
	p.Value = &value
	return nil
}

// requireApproverLimitClaim refuses a caller without one of the claims. Admin
// may read limits but not change them; HR changes them.
func requireApproverLimitClaim(app core.App, e *core.RequestEvent, action string, claims ...string) error {
	for _, claim := range claims {
		ok, err := utilities.HasClaim(app, e.Auth, claim)
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to check claims", err)
		}
		if ok {
			return nil
		}
	}
	return apis.NewForbiddenError("you do not have permission to "+action, nil)
}

func createGetApproverLimitsHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		if err := requireApproverLimitClaim(app, e, "view approval limits", "hr", "admin"); err != nil {
			return err
		}
		uid := strings.TrimSpace(e.Request.PathValue("uid"))
		if _, err := app.FindRecordById("users", uid); err != nil {
			return approverLimitsResponseError(e, personNotFoundError())
		}
		response, err := loadApproverLimits(app, uid)
		if err != nil {
			return approverLimitsResponseError(e, err)
		}
		return e.JSON(http.StatusOK, response)
	}
}

func createSavePOApproverLimitsHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		if err := requireApproverLimitClaim(app, e, "set PO approver limits", "hr"); err != nil {
			return err
		}
		uid := strings.TrimSpace(e.Request.PathValue("uid"))
		var req savePOApproverLimitsRequest
		if err := e.BindBody(&req); err != nil {
			return e.JSON(http.StatusBadRequest, map[string]any{
				"code":    "invalid_request_body",
				"message": "invalid request body",
			})
		}
		var response approverLimitsResponse
		err := app.RunInTransaction(func(txApp core.App) error {
			if err := savePOApproverLimits(txApp, e.Auth, uid, req); err != nil {
				return err
			}
			loaded, err := loadApproverLimits(txApp, uid)
			response = loaded
			return err
		})
		if err != nil {
			return approverLimitsResponseError(e, err)
		}
		return e.JSON(http.StatusOK, response)
	}
}

func createSaveProjectApproverLimitHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		if err := requireApproverLimitClaim(app, e, "set project approval limits", "hr"); err != nil {
			return err
		}
		uid := strings.TrimSpace(e.Request.PathValue("uid"))
		var req saveProjectApproverLimitRequest
		if err := e.BindBody(&req); err != nil {
			return e.JSON(http.StatusBadRequest, map[string]any{
				"code":    "invalid_request_body",
				"message": "invalid request body",
			})
		}
		var response approverLimitsResponse
		err := app.RunInTransaction(func(txApp core.App) error {
			if err := saveProjectApproverLimit(txApp, uid, req.MaxValue); err != nil {
				return err
			}
			loaded, err := loadApproverLimits(txApp, uid)
			response = loaded
			return err
		})
		if err != nil {
			return approverLimitsResponseError(e, err)
		}
		return e.JSON(http.StatusOK, response)
	}
}

// createRemoveApproverHandler deletes the person's assignment of the claim.
// The props record goes with it, by cascade, so no claim is left without a
// limit and no limit without a claim.
func createRemoveApproverHandler(app core.App, claimName string) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		if err := requireApproverLimitClaim(app, e, "remove approvers", "hr"); err != nil {
			return err
		}
		uid := strings.TrimSpace(e.Request.PathValue("uid"))
		var response approverLimitsResponse
		err := app.RunInTransaction(func(txApp core.App) error {
			assignment, err := findApproverAssignment(txApp, uid, claimName)
			if err != nil {
				return err
			}
			if assignment == nil {
				return &errs.HookError{
					Status:  http.StatusNotFound,
					Message: "this person is not an approver",
					Data: map[string]errs.CodeError{
						"uid": {Code: "not_an_approver", Message: "This person has no " + claimName + " limits to remove."},
					},
				}
			}
			if err := txApp.Delete(assignment); err != nil {
				return err
			}
			loaded, err := loadApproverLimits(txApp, uid)
			response = loaded
			return err
		})
		if err != nil {
			return approverLimitsResponseError(e, err)
		}
		return e.JSON(http.StatusOK, response)
	}
}

func savePOApproverLimits(app core.App, auth *core.Record, uid string, req savePOApproverLimitsRequest) error {
	values := req.values()
	for _, field := range poApproverLimitFields {
		value := values[field]
		if value < 0 || math.IsNaN(value) || math.IsInf(value, 0) {
			return &errs.HookError{
				Status:  http.StatusBadRequest,
				Message: "po approver limits validation error",
				Data: map[string]errs.CodeError{
					field: {Code: "invalid", Message: "A limit must be zero or more."},
				},
			}
		}
	}

	assignment, err := ensureApproverAssignment(app, uid, utilities.POApproverClaimName)
	if err != nil {
		return err
	}
	props, err := app.FindFirstRecordByData("po_approver_props", "user_claim", assignment.Id)
	if errors.Is(err, sql.ErrNoRows) {
		collection, findErr := app.FindCollectionByNameOrId("po_approver_props")
		if findErr != nil {
			return findErr
		}
		props = core.NewRecord(collection)
		props.Set("user_claim", assignment.Id)
	} else if err != nil {
		return err
	}
	for _, field := range poApproverLimitFields {
		props.Set(field, values[field])
	}
	divisions := req.Divisions
	if divisions == nil {
		divisions = []string{}
	}
	props.Set("divisions", divisions)

	// Request hooks do not fire on app.Save, so run the division and
	// duplicate checks of the collection's request hook here.
	if err := hooks.ProcessPOApproverProps(app, &core.RecordRequestEvent{
		RequestEvent: &core.RequestEvent{App: app, Auth: auth},
		Record:       props,
	}); err != nil {
		return err
	}
	if err := app.Save(props); err != nil {
		if ve, ok := asValidationErrors(err); ok {
			return ve
		}
		return err
	}
	return nil
}

// saveProjectApproverLimit sets the project approval limit. propsGuard
// (hooks/project_workflow_guards.go) is a model hook, so it runs on this save
// and checks the value; its refusal comes back as a max_value field error.
func saveProjectApproverLimit(app core.App, uid string, input projectLimitInput) error {
	switch {
	case input.NotNumber:
		return projectLimitFieldError("invalid", "The project approval limit must be a number.")
	case !input.Sent || input.Value == nil:
		return projectLimitFieldError("required", "A project approver needs a project approval limit.")
	}

	assignment, err := ensureApproverAssignment(app, uid, utilities.ProjectAuthorizationClaimName)
	if err != nil {
		return err
	}
	props, err := app.FindFirstRecordByData("project_authorization_props", "user_claim", assignment.Id)
	if errors.Is(err, sql.ErrNoRows) {
		collection, findErr := app.FindCollectionByNameOrId("project_authorization_props")
		if findErr != nil {
			return findErr
		}
		props = core.NewRecord(collection)
		props.Set("user_claim", assignment.Id)
	} else if err != nil {
		return err
	} else if props.GetFloat("max_value") == *input.Value {
		return nil
	}
	props.Set("max_value", *input.Value)
	if err := app.Save(props); err != nil {
		var hookErr *errs.HookError
		if errors.As(err, &hookErr) {
			return projectLimitFieldError("invalid", hookErr.Message)
		}
		if ve, ok := asValidationErrors(err); ok {
			if fieldErr, ok := ve["max_value"]; ok {
				return projectLimitFieldError("invalid", fieldErr.Error())
			}
			return ve
		}
		return err
	}
	return nil
}

func projectLimitFieldError(code string, message string) error {
	return &errs.HookError{
		Status:  http.StatusBadRequest,
		Message: "project approval limit validation error",
		Data: map[string]errs.CodeError{
			"max_value": {Code: code, Message: message},
		},
	}
}

func personNotFoundError() error {
	return &errs.HookError{
		Status:  http.StatusNotFound,
		Message: "person not found",
		Data: map[string]errs.CodeError{
			"uid": {Code: "not_found", Message: "person not found"},
		},
	}
}

// findApproverAssignment returns the person's assignment of the claim, or nil.
func findApproverAssignment(app core.App, uid string, claimName string) (*core.Record, error) {
	assignment, err := app.FindFirstRecordByFilter(
		"user_claims",
		"uid = {:uid} && cid.name = {:claim}",
		dbx.Params{"uid": uid, "claim": claimName},
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return assignment, err
}

// ensureApproverAssignment returns the person's assignment of the claim, and
// creates it when they have none: setting a limit is what gives the claim.
func ensureApproverAssignment(app core.App, uid string, claimName string) (*core.Record, error) {
	if _, err := app.FindRecordById("users", uid); err != nil {
		return nil, personNotFoundError()
	}
	assignment, err := findApproverAssignment(app, uid, claimName)
	if err != nil || assignment != nil {
		return assignment, err
	}
	claim, err := app.FindFirstRecordByData("claims", "name", claimName)
	if err != nil {
		return nil, err
	}
	collection, err := app.FindCollectionByNameOrId("user_claims")
	if err != nil {
		return nil, err
	}
	assignment = core.NewRecord(collection)
	assignment.Set("uid", uid)
	assignment.Set("cid", claim.Id)
	if err := app.Save(assignment); err != nil {
		return nil, err
	}
	return assignment, nil
}

func loadApproverLimits(app core.App, uid string) (approverLimitsResponse, error) {
	response := approverLimitsResponse{UID: uid}

	poAssignment, err := findApproverAssignment(app, uid, utilities.POApproverClaimName)
	if err != nil {
		return response, err
	}
	if poAssignment != nil {
		limits := &poApproverLimits{Divisions: []string{}}
		props, err := app.FindFirstRecordByData("po_approver_props", "user_claim", poAssignment.Id)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return response, err
		}
		if props != nil {
			limits.HasLimits = true
			limits.MaxAmount = props.GetFloat("max_amount")
			limits.ProjectMax = props.GetFloat("project_max")
			limits.SponsorshipMax = props.GetFloat("sponsorship_max")
			limits.StaffAndSocialMax = props.GetFloat("staff_and_social_max")
			limits.MediaAndEventMax = props.GetFloat("media_and_event_max")
			limits.ComputerMax = props.GetFloat("computer_max")
			if divisions := props.GetStringSlice("divisions"); divisions != nil {
				limits.Divisions = divisions
			}
		}
		response.POApprover = limits
	}

	paAssignment, err := findApproverAssignment(app, uid, utilities.ProjectAuthorizationClaimName)
	if err != nil {
		return response, err
	}
	if paAssignment != nil {
		limit := &projectApproverLimit{}
		props, err := app.FindFirstRecordByData("project_authorization_props", "user_claim", paAssignment.Id)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return response, err
		}
		if props != nil {
			limit.HasLimit = true
			limit.MaxValue = props.GetFloat("max_value")
		}
		response.ProjectAuthorization = limit
	}
	return response, nil
}

func approverLimitsResponseError(e *core.RequestEvent, err error) error {
	var hookErr *errs.HookError
	if errors.As(err, &hookErr) {
		return e.JSON(hookErr.Status, hookErr)
	}
	if ve, ok := asValidationErrors(err); ok {
		return apis.NewBadRequestError("Validation error", ve)
	}
	return e.Error(http.StatusInternalServerError, "failed to save approval limits", err)
}

// limitDrivenClaimIDs maps the id of each limit-driven claim to its name.
func limitDrivenClaimIDs(app core.App) (map[string]string, error) {
	result := map[string]string{}
	for _, name := range utilities.LimitDrivenClaimNames {
		claim, err := app.FindFirstRecordByData("claims", "name", name)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		result[claim.Id] = name
	}
	return result, nil
}

// limitDrivenClaimError refuses a claim change that only the approver limit
// routes may make.
func limitDrivenClaimError(field string, claimName string) error {
	return &errs.HookError{
		Status:  http.StatusBadRequest,
		Message: "claim validation error",
		Data: map[string]errs.CodeError{
			field: {
				Code:    "claim_set_by_limits",
				Message: claimName + " is given and removed by setting approval limits, not as a claim.",
			},
		},
	}
}
