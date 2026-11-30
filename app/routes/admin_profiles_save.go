package routes

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"tybalt/errs"
	"tybalt/hooks"
	"tybalt/utilities"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

type saveAdminProfileWithClaimsRequest struct {
	AdminProfile map[string]any `json:"admin_profile"`
	ClaimIDs     []string       `json:"claim_ids"`
	// ProjectAuthorizationMaxValue is the project approval limit of a holder
	// of the project_authorization claim. It is saved in the same transaction
	// as the claims. The save with claims reads it; the limited save does not.
	ProjectAuthorizationMaxValue projectLimitInput `json:"project_authorization_max_value"`
}

// projectAuthorizationLimitField is the request key of the project approval
// limit and the key of its error in a refused save.
const projectAuthorizationLimitField = "project_authorization_max_value"

// projectLimitInput tells a limit that the request leaves out (keep the stored
// limit) from one that it sends as null (no limit). A value that is not a JSON
// number is kept as NotNumber, so the save can refuse it with a field error.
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

var hrLimitedEditableFields = map[string]struct{}{
	"active":                            {},
	"allow_personal_reimbursement":      {},
	"default_branch":                    {},
	"default_charge_out_rate":           {},
	"job_title":                         {},
	"mobile_phone":                      {},
	"off_rotation_permitted":            {},
	"opening_date":                      {},
	"opening_op":                        {},
	"opening_ov":                        {},
	"payroll_id":                        {},
	"personal_vehicle_insurance_expiry": {},
	"salary":                            {},
	"skip_min_time_check":               {},
	"time_sheet_expected":               {},
}

var timeOffManagerLimitedEditableFields = map[string]struct{}{
	"opening_date": {},
	"opening_op":   {},
	"opening_ov":   {},
	"payroll_id":   {},
}

func createSaveAdminProfileWithClaimsHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		hasAdminClaim, err := utilities.HasClaim(app, e.Auth, "admin")
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to check claims", err)
		}
		if !hasAdminClaim {
			return apis.NewForbiddenError("you do not have permission to save admin profiles with claims", nil)
		}

		var req saveAdminProfileWithClaimsRequest
		if err := e.BindBody(&req); err != nil {
			return e.JSON(http.StatusBadRequest, map[string]any{
				"code":    "invalid_request_body",
				"message": "invalid request body",
			})
		}

		recordID := strings.TrimSpace(e.Request.PathValue("id"))
		var savedRecord *core.Record
		err = app.RunInTransaction(func(txApp core.App) error {
			record, saveErr := saveAdminProfileWithClaims(txApp, e.Auth, recordID, req)
			if saveErr != nil {
				return saveErr
			}
			savedRecord = record
			return nil
		})
		if err != nil {
			var hookErr *errs.HookError
			if errors.As(err, &hookErr) {
				return e.JSON(hookErr.Status, hookErr)
			}
			if ve, ok := asValidationErrors(err); ok {
				return apis.NewBadRequestError("Validation error", ve)
			}
			return e.Error(http.StatusInternalServerError, "failed to save admin profile with claims", err)
		}

		status := http.StatusOK
		if recordID == "" {
			status = http.StatusCreated
		}
		return e.JSON(status, savedRecord)
	}
}

func createSaveLimitedAdminProfileHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		hasHRClaim, err := utilities.HasClaim(app, e.Auth, "hr")
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to check hr claim", err)
		}
		hasTimeOffManagerClaim, err := utilities.HasClaim(app, e.Auth, "time_off_manager")
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to check time off manager claim", err)
		}
		if !hasHRClaim && !hasTimeOffManagerClaim {
			return apis.NewForbiddenError("you do not have permission to save limited admin profile fields", nil)
		}

		recordID := strings.TrimSpace(e.Request.PathValue("id"))
		if recordID == "" {
			return e.JSON(http.StatusBadRequest, map[string]any{
				"code":    "missing_record_id",
				"message": "record id is required",
			})
		}

		var req saveAdminProfileWithClaimsRequest
		if err := e.BindBody(&req); err != nil {
			return e.JSON(http.StatusBadRequest, map[string]any{
				"code":    "invalid_request_body",
				"message": "invalid request body",
			})
		}
		if req.AdminProfile == nil {
			req.AdminProfile = map[string]any{}
		}
		if len(req.AdminProfile) == 0 {
			return e.JSON(http.StatusBadRequest, map[string]any{
				"code":    "missing_admin_profile_changes",
				"message": "at least one admin profile field change is required",
			})
		}

		if err := validateLimitedAdminProfileFields(req.AdminProfile, hasHRClaim, hasTimeOffManagerClaim); err != nil {
			return err
		}

		var savedRecord *core.Record
		err = app.RunInTransaction(func(txApp core.App) error {
			record, saveErr := saveLimitedAdminProfile(txApp, e.Auth, recordID, req.AdminProfile)
			if saveErr != nil {
				return saveErr
			}
			savedRecord = record
			return nil
		})
		if err != nil {
			var hookErr *errs.HookError
			if errors.As(err, &hookErr) {
				return e.JSON(hookErr.Status, hookErr)
			}
			if ve, ok := asValidationErrors(err); ok {
				return apis.NewBadRequestError("Validation error", ve)
			}
			return e.Error(http.StatusInternalServerError, "failed to save limited admin profile fields", err)
		}

		return e.JSON(http.StatusOK, map[string]any{
			"id":            savedRecord.Id,
			"admin_profile": limitedAdminProfileResponse(savedRecord, hasHRClaim, hasTimeOffManagerClaim),
		})
	}
}

func saveAdminProfileWithClaims(
	app core.App,
	authRecord *core.Record,
	recordID string,
	req saveAdminProfileWithClaimsRequest,
) (*core.Record, error) {
	collection, err := app.FindCollectionByNameOrId("admin_profiles")
	if err != nil {
		return nil, err
	}

	var record *core.Record
	originalUID := ""
	if recordID == "" {
		record = core.NewRecord(collection)
	} else {
		record, err = app.FindRecordById("admin_profiles", recordID)
		if err != nil {
			return nil, &errs.HookError{
				Status:  http.StatusNotFound,
				Message: "admin profile not found",
				Data: map[string]errs.CodeError{
					"id": {
						Code:    "not_found",
						Message: "admin profile not found",
					},
				},
			}
		}
		originalUID = strings.TrimSpace(record.GetString("uid"))
	}

	if req.AdminProfile == nil {
		req.AdminProfile = map[string]any{}
	}
	record.Load(req.AdminProfile)

	uid := strings.TrimSpace(record.GetString("uid"))
	if uid == "" {
		return nil, &errs.HookError{
			Status:  http.StatusBadRequest,
			Message: "admin profile validation error",
			Data: map[string]errs.CodeError{
				"uid": {
					Code:    "required",
					Message: "uid is required",
				},
			},
		}
	}
	if originalUID != "" && uid != originalUID {
		return nil, &errs.HookError{
			Status:  http.StatusBadRequest,
			Message: "admin profile validation error",
			Data: map[string]errs.CodeError{
				"uid": {
					Code:    "immutable_field",
					Message: "uid cannot be changed",
				},
			},
		}
	}

	claimIDs := normalizeDistinctRecordIDs(req.ClaimIDs)
	if err := syncUserClaims(app, uid, claimIDs); err != nil {
		return nil, err
	}
	if err := saveProjectAuthorizationLimit(app, uid, req.ProjectAuthorizationMaxValue); err != nil {
		return nil, err
	}

	if err := hooks.ProcessAdminProfile(app, &core.RecordRequestEvent{
		RequestEvent: &core.RequestEvent{App: app, Auth: authRecord},
		Record:       record,
	}); err != nil {
		return nil, err
	}

	if err := app.Save(record); err != nil {
		if ve, ok := asValidationErrors(err); ok {
			return nil, ve
		}
		return nil, err
	}

	return record, nil
}

// saveProjectAuthorizationLimit runs after the claims are synced, in the same
// transaction. A person who holds project_authorization after the save must
// have a limit: the one in the request, or the stored one when the request
// leaves it out. Without one the save is refused, so the claim and its limit
// are never saved apart. The props hooks and the collection check the value.
// A person without the claim needs no limit, and a limit sent for them is not
// saved. When the claim is removed, its props record goes with it, because
// the relation to user_claims deletes in cascade.
func saveProjectAuthorizationLimit(app core.App, uid string, input projectLimitInput) error {
	assignment, err := app.FindFirstRecordByFilter(
		"user_claims",
		"uid = {:uid} && cid.name = 'project_authorization'",
		dbx.Params{"uid": uid},
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	props, err := app.FindFirstRecordByData("project_authorization_props", "user_claim", assignment.Id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	switch {
	case input.NotNumber:
		return projectLimitFieldError("invalid", "The project approval limit must be a number.")
	case input.Sent && input.Value == nil, !input.Sent && props == nil:
		return projectLimitFieldError("required", "A project approver needs a project approval limit.")
	case !input.Sent:
		return nil
	}

	if props == nil {
		collection, err := app.FindCollectionByNameOrId("project_authorization_props")
		if err != nil {
			return err
		}
		props = core.NewRecord(collection)
		props.Set("user_claim", assignment.Id)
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
		}
		return err
	}
	return nil
}

func projectLimitFieldError(code string, message string) error {
	return &errs.HookError{
		Status:  http.StatusBadRequest,
		Message: "admin profile validation error",
		Data: map[string]errs.CodeError{
			projectAuthorizationLimitField: {Code: code, Message: message},
		},
	}
}

func saveLimitedAdminProfile(
	app core.App,
	authRecord *core.Record,
	recordID string,
	changes map[string]any,
) (*core.Record, error) {
	record, err := app.FindRecordById("admin_profiles", recordID)
	if err != nil {
		return nil, &errs.HookError{
			Status:  http.StatusNotFound,
			Message: "admin profile not found",
			Data: map[string]errs.CodeError{
				"id": {
					Code:    "not_found",
					Message: "admin profile not found",
				},
			},
		}
	}

	for fieldName, value := range changes {
		record.Set(fieldName, value)
	}

	if err := hooks.ProcessAdminProfile(app, &core.RecordRequestEvent{
		RequestEvent: &core.RequestEvent{App: app, Auth: authRecord},
		Record:       record,
	}); err != nil {
		return nil, err
	}

	if err := app.Save(record); err != nil {
		if ve, ok := asValidationErrors(err); ok {
			return nil, ve
		}
		return nil, err
	}

	return record, nil
}

func limitedAdminProfileResponse(record *core.Record, hasHRClaim bool, hasTimeOffManagerClaim bool) map[string]any {
	response := make(map[string]any)
	for fieldName := range limitedEditableFieldSet(hasHRClaim, hasTimeOffManagerClaim) {
		response[fieldName] = record.Get(fieldName)
	}
	return response
}

func validateLimitedAdminProfileFields(changes map[string]any, hasHRClaim bool, hasTimeOffManagerClaim bool) error {
	allowedFields := limitedEditableFieldSet(hasHRClaim, hasTimeOffManagerClaim)
	for fieldName := range changes {
		if _, ok := allowedFields[fieldName]; ok {
			continue
		}
		return apis.NewForbiddenError("you do not have permission to edit one or more admin profile fields", nil)
	}

	return nil
}

func limitedEditableFieldSet(hasHRClaim bool, hasTimeOffManagerClaim bool) map[string]struct{} {
	allowedFields := make(map[string]struct{}, len(hrLimitedEditableFields)+len(timeOffManagerLimitedEditableFields))
	if hasHRClaim {
		for fieldName := range hrLimitedEditableFields {
			allowedFields[fieldName] = struct{}{}
		}
	}
	if hasTimeOffManagerClaim {
		for fieldName := range timeOffManagerLimitedEditableFields {
			allowedFields[fieldName] = struct{}{}
		}
	}
	return allowedFields
}

func normalizeDistinctRecordIDs(ids []string) []string {
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || slices.Contains(result, id) {
			continue
		}
		result = append(result, id)
	}
	return result
}

func syncUserClaims(app core.App, uid string, desiredClaimIDs []string) error {
	currentClaims, err := app.FindRecordsByFilter(
		"user_claims",
		"uid={:uid}",
		"",
		0,
		0,
		dbx.Params{"uid": uid},
	)
	if err != nil {
		return err
	}

	desiredSet := make(map[string]struct{}, len(desiredClaimIDs))
	currentByClaimID := make(map[string]*core.Record, len(currentClaims))
	for _, claimID := range desiredClaimIDs {
		desiredSet[claimID] = struct{}{}
	}
	for _, current := range currentClaims {
		currentByClaimID[strings.TrimSpace(current.GetString("cid"))] = current
	}

	for _, current := range currentClaims {
		claimID := strings.TrimSpace(current.GetString("cid"))
		if _, keep := desiredSet[claimID]; keep {
			continue
		}
		if err := app.Delete(current); err != nil {
			return err
		}
	}

	if len(desiredClaimIDs) == 0 {
		return nil
	}

	collection, err := app.FindCollectionByNameOrId("user_claims")
	if err != nil {
		return err
	}
	for _, claimID := range desiredClaimIDs {
		if _, exists := currentByClaimID[claimID]; exists {
			continue
		}
		record := core.NewRecord(collection)
		record.Set("uid", uid)
		record.Set("cid", claimID)
		if err := app.Save(record); err != nil {
			if ve, ok := asValidationErrors(err); ok {
				return ve
			}
			return err
		}
	}

	return nil
}
