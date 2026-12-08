package routes

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/pocketbase/pocketbase/tests"
)

// HR sets approval limits through /api/approver_limits, and the limit drives
// the claim. Fixtures as in admin_profiles_project_limit_test.go, plus
// hr@example.com (hr only), author@soup.com (admin and po_approver, not hr),
// the active divisions hcd86z57zjty6jo and fy4i9poneukvq9u and the inactive
// division apkev2ow1zjtm7w. Each test runs on its own test app, so its writes
// are discarded with it.

const (
	hrEmail    = "hr@example.com"
	adminEmail = "author@soup.com"
)

func approverLimitsPath(uid string, section string) string {
	path := "/api/approver_limits/" + uid
	if section != "" {
		path += "/" + section
	}
	return path
}

func approverLimitsRequest(t *testing.T, app *tests.TestApp, email, method, path string, body any) (int, map[string]any) {
	t.Helper()
	token := ""
	if email != "" {
		token = authTokenForEmail(t, app, email)
	}
	rec := performClaimsJSONRequest(t, app, method, path, token, body)
	var response map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &response)
	return rec.Code, response
}

func poLimitsBody() map[string]any {
	return map[string]any{
		"max_amount":           2500,
		"project_max":          1000,
		"sponsorship_max":      0,
		"staff_and_social_max": 300,
		"media_and_event_max":  0,
		"computer_max":         0,
		"divisions":            []string{"hcd86z57zjty6jo"},
	}
}

func TestApproverLimitsAccess(t *testing.T) {
	app := newProjectLimitTestApp(t)
	for _, tc := range []struct {
		name, email, method, section string
		body                         any
		status                       int
	}{
		{"read signed out", "", http.MethodGet, "", nil, http.StatusUnauthorized},
		{"read no claims", "u_no_claims@example.com", http.MethodGet, "", nil, http.StatusForbidden},
		{"read hr", hrEmail, http.MethodGet, "", nil, http.StatusOK},
		{"read admin", adminEmail, http.MethodGet, "", nil, http.StatusOK},
		{"save po admin", adminEmail, http.MethodPost, "po_approver", poLimitsBody(), http.StatusForbidden},
		{"save project admin", adminEmail, http.MethodPost, "project_authorization", map[string]any{"max_value": 5000}, http.StatusForbidden},
		{"remove po admin", adminEmail, http.MethodDelete, "po_approver", nil, http.StatusForbidden},
		{"remove project admin", adminEmail, http.MethodDelete, "project_authorization", nil, http.StatusForbidden},
		{"save project approver", "tier2@poapprover.com", http.MethodPost, "project_authorization", map[string]any{"max_value": 5000}, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			uid := limitHolderUID
			code, response := approverLimitsRequest(t, app, tc.email, tc.method, approverLimitsPath(uid, tc.section), tc.body)
			if code != tc.status {
				t.Fatalf("status = %d, want %d; body=%v", code, tc.status, response)
			}
		})
	}
	// The refused writes changed nothing.
	if got := limitOf(t, app, limitHolderAssignmentID); got != 1000000 {
		t.Fatalf("limit = %v, want 1000000", got)
	}
	if assignmentOf(t, app, limitHolderUID, poApproverClaimID) != limitHolderPOAssignmentID {
		t.Fatal("a refused remove deleted the po_approver claim")
	}
}

func TestApproverLimitsRead(t *testing.T) {
	app := newProjectLimitTestApp(t)
	code, response := approverLimitsRequest(t, app, hrEmail, http.MethodGet, approverLimitsPath(limitHolderUID, ""), nil)
	if code != http.StatusOK {
		t.Fatalf("status = %d; body=%v", code, response)
	}
	po, _ := response["po_approver"].(map[string]any)
	if po == nil || po["has_limits"] != true || po["max_amount"] != float64(2500) {
		t.Fatalf("po_approver = %v", response["po_approver"])
	}
	project, _ := response["project_authorization"].(map[string]any)
	if project == nil || project["has_limit"] != true || project["max_value"] != float64(1000000) {
		t.Fatalf("project_authorization = %v", response["project_authorization"])
	}

	code, response = approverLimitsRequest(t, app, hrEmail, http.MethodGet, approverLimitsPath(noClaimsUID, ""), nil)
	if code != http.StatusOK || response["po_approver"] != nil || response["project_authorization"] != nil {
		t.Fatalf("a person with no limits: status = %d; body=%v", code, response)
	}

	// The half-set-up holder shows the claim without a limit.
	_, response = approverLimitsRequest(t, app, hrEmail, http.MethodGet, approverLimitsPath(noLimitHolderUID, ""), nil)
	project, _ = response["project_authorization"].(map[string]any)
	if project == nil || project["has_limit"] != false {
		t.Fatalf("half-set-up holder = %v", response)
	}

	code, _ = approverLimitsRequest(t, app, hrEmail, http.MethodGet, approverLimitsPath("nosuchuser0000", ""), nil)
	if code != http.StatusNotFound {
		t.Fatalf("unknown person: status = %d, want 404", code)
	}
}

func TestHRSetsProjectLimitAndGivesClaim(t *testing.T) {
	app := newProjectLimitTestApp(t)
	code, response := approverLimitsRequest(t, app, hrEmail, http.MethodPost,
		approverLimitsPath(noClaimsUID, "project_authorization"), map[string]any{"max_value": 250000})
	if code != http.StatusOK {
		t.Fatalf("status = %d; body=%v", code, response)
	}
	assignment := assignmentOf(t, app, noClaimsUID, projectAuthorizationClaimID)
	if assignment == "" {
		t.Fatal("the claim was not created with the limit")
	}
	if got := limitOf(t, app, assignment); got != 250000 {
		t.Fatalf("limit = %v, want 250000", got)
	}
	project, _ := response["project_authorization"].(map[string]any)
	if project == nil || project["max_value"] != float64(250000) {
		t.Fatalf("response = %v", response)
	}
	// The Project Approvers page reads the same value, with the uid that the
	// save and remove routes take.
	found := false
	for _, row := range readProjectAuthorizationLimits(t, app, authTokenForEmail(t, app, "u_no_claims@example.com")).Items {
		if row.ID == assignment {
			found = row.HasLimit && row.MaxValue == 250000 && row.UID == noClaimsUID
		}
	}
	if !found {
		t.Fatal("the new approver is not on the limits list")
	}
}

func TestHRChangesProjectLimit(t *testing.T) {
	app := newProjectLimitTestApp(t)
	code, response := approverLimitsRequest(t, app, hrEmail, http.MethodPost,
		approverLimitsPath(limitHolderUID, "project_authorization"), map[string]any{"max_value": 300000})
	if code != http.StatusOK {
		t.Fatalf("status = %d; body=%v", code, response)
	}
	props, err := app.FindRecordById("project_authorization_props", limitHolderPropsID)
	if err != nil {
		t.Fatalf("the limit record was replaced: %v", err)
	}
	if got := props.GetFloat("max_value"); got != 300000 {
		t.Fatalf("limit = %v, want 300000", got)
	}

	// The half-set-up holder gets a limit on the assignment they have.
	code, response = approverLimitsRequest(t, app, hrEmail, http.MethodPost,
		approverLimitsPath(noLimitHolderUID, "project_authorization"), map[string]any{"max_value": 50000})
	if code != http.StatusOK {
		t.Fatalf("status = %d; body=%v", code, response)
	}
	if got := limitOf(t, app, noLimitHolderAssignmentID); got != 50000 {
		t.Fatalf("limit = %v, want 50000", got)
	}
}

func TestHRProjectLimitRefusals(t *testing.T) {
	for _, tc := range []struct {
		name string
		body map[string]any
		code string
	}{
		{"left out", map[string]any{}, "required"},
		{"null", map[string]any{"max_value": nil}, "required"},
		{"zero", map[string]any{"max_value": 0}, "invalid"},
		{"negative", map[string]any{"max_value": -5}, "invalid"},
		{"cents", map[string]any{"max_value": 1.5}, "invalid"},
		{"too large", map[string]any{"max_value": 9007199254740992.0 * 2}, "invalid"},
		{"text", map[string]any{"max_value": "250000"}, "invalid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newProjectLimitTestApp(t)
			code, response := approverLimitsRequest(t, app, hrEmail, http.MethodPost,
				approverLimitsPath(noClaimsUID, "project_authorization"), tc.body)
			if code != http.StatusBadRequest || fieldErrorCode(response, "max_value") != tc.code {
				t.Fatalf("status = %d, body=%v; want 400 %s", code, response, tc.code)
			}
			if assignmentOf(t, app, noClaimsUID, projectAuthorizationClaimID) != "" {
				t.Fatal("the claim was saved without a valid limit")
			}
		})
	}

	app := newProjectLimitTestApp(t)
	code, _ := approverLimitsRequest(t, app, hrEmail, http.MethodPost,
		approverLimitsPath("nosuchuser0000", "project_authorization"), map[string]any{"max_value": 5})
	if code != http.StatusNotFound {
		t.Fatalf("unknown person: status = %d, want 404", code)
	}
}

func TestHRRemovesProjectApprover(t *testing.T) {
	app := newProjectLimitTestApp(t)
	code, response := approverLimitsRequest(t, app, hrEmail, http.MethodDelete,
		approverLimitsPath(limitHolderUID, "project_authorization"), nil)
	if code != http.StatusOK || response["project_authorization"] != nil {
		t.Fatalf("status = %d; body=%v", code, response)
	}
	if assignmentOf(t, app, limitHolderUID, projectAuthorizationClaimID) != "" {
		t.Fatal("the claim was not removed")
	}
	if _, err := app.FindRecordById("project_authorization_props", limitHolderPropsID); err == nil {
		t.Fatal("the limit record outlived its claim")
	}
	// The other approver claim stays.
	if assignmentOf(t, app, limitHolderUID, poApproverClaimID) != limitHolderPOAssignmentID {
		t.Fatal("removing the project approver removed the PO approver")
	}

	code, response = approverLimitsRequest(t, app, hrEmail, http.MethodDelete,
		approverLimitsPath(limitHolderUID, "project_authorization"), nil)
	if code != http.StatusNotFound || fieldErrorCode(response, "uid") != "not_an_approver" {
		t.Fatalf("second remove: status = %d, body=%v; want 404 not_an_approver", code, response)
	}
}

func TestHRSetsPOApproverLimitsAndGivesClaim(t *testing.T) {
	app := newProjectLimitTestApp(t)
	code, response := approverLimitsRequest(t, app, hrEmail, http.MethodPost,
		approverLimitsPath(noClaimsUID, "po_approver"), poLimitsBody())
	if code != http.StatusOK {
		t.Fatalf("status = %d; body=%v", code, response)
	}
	assignment := assignmentOf(t, app, noClaimsUID, poApproverClaimID)
	if assignment == "" {
		t.Fatal("the claim was not created with the limits")
	}
	props, err := app.FindFirstRecordByData("po_approver_props", "user_claim", assignment)
	if err != nil {
		t.Fatalf("the limits were not saved: %v", err)
	}
	if props.GetFloat("max_amount") != 2500 || props.GetFloat("staff_and_social_max") != 300 {
		t.Fatalf("limits = %v", props.FieldsData())
	}
	if divisions := props.GetStringSlice("divisions"); len(divisions) != 1 || divisions[0] != "hcd86z57zjty6jo" {
		t.Fatalf("divisions = %v", divisions)
	}

	// A second save updates the same record, and no divisions means all.
	body := poLimitsBody()
	body["max_amount"] = 5000
	body["divisions"] = []string{}
	code, response = approverLimitsRequest(t, app, hrEmail, http.MethodPost,
		approverLimitsPath(noClaimsUID, "po_approver"), body)
	if code != http.StatusOK {
		t.Fatalf("status = %d; body=%v", code, response)
	}
	updated, err := app.FindRecordById("po_approver_props", props.Id)
	if err != nil {
		t.Fatalf("the limits record was replaced: %v", err)
	}
	if updated.GetFloat("max_amount") != 5000 || len(updated.GetStringSlice("divisions")) != 0 {
		t.Fatalf("limits = %v", updated.FieldsData())
	}
}

func TestHRPOApproverLimitRefusals(t *testing.T) {
	for _, tc := range []struct {
		name  string
		edit  func(map[string]any)
		field string
		code  string
	}{
		{"inactive division", func(b map[string]any) { b["divisions"] = []string{"apkev2ow1zjtm7w"} }, "divisions", "not_active"},
		{"negative", func(b map[string]any) { b["computer_max"] = -1 }, "computer_max", "invalid"},
		{"no capital limit", func(b map[string]any) { b["max_amount"] = 0 }, "max_amount", "validation_required"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newProjectLimitTestApp(t)
			body := poLimitsBody()
			tc.edit(body)
			code, response := approverLimitsRequest(t, app, hrEmail, http.MethodPost,
				approverLimitsPath(noClaimsUID, "po_approver"), body)
			if code != http.StatusBadRequest || fieldErrorCode(response, tc.field) != tc.code {
				t.Fatalf("status = %d, body=%v; want 400 %s %s", code, response, tc.field, tc.code)
			}
			if assignmentOf(t, app, noClaimsUID, poApproverClaimID) != "" {
				t.Fatal("the claim was saved with refused limits")
			}
		})
	}
}

func TestHRRemovesPOApprover(t *testing.T) {
	app := newProjectLimitTestApp(t)
	code, response := approverLimitsRequest(t, app, hrEmail, http.MethodDelete,
		approverLimitsPath(limitHolderUID, "po_approver"), nil)
	if code != http.StatusOK || response["po_approver"] != nil {
		t.Fatalf("status = %d; body=%v", code, response)
	}
	if assignmentOf(t, app, limitHolderUID, poApproverClaimID) != "" {
		t.Fatal("the claim was not removed")
	}
	if _, err := app.FindRecordById("po_approver_props", limitHolderPOPropsID); err == nil {
		t.Fatal("the limits record outlived its claim")
	}
	if got := limitOf(t, app, limitHolderAssignmentID); got != 1000000 {
		t.Fatal("removing the PO approver removed the project approver")
	}
}

// bulk_assign and the collection API cannot give or take the two claims, and
// the collection API cannot write either props collection, even for an admin.
func TestLimitDrivenClaimsCannotBeWrittenDirectly(t *testing.T) {
	app := newProjectLimitTestApp(t)
	adminToken := authTokenForEmail(t, app, adminEmail)
	for _, claimID := range []string{poApproverClaimID, projectAuthorizationClaimID} {
		rec := performClaimsJSONRequest(t, app, http.MethodPost, "/api/claims/"+claimID+"/bulk_assign", adminToken,
			map[string]any{"uids": []string{noClaimsUID}})
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("bulk_assign %s: status = %d; body=%s", claimID, rec.Code, rec.Body.String())
		}
		if assignmentOf(t, app, noClaimsUID, claimID) != "" {
			t.Fatalf("bulk_assign gave %s", claimID)
		}
	}

	for _, tc := range []struct {
		name, method, path string
		body               any
	}{
		{"create po_approver claim", http.MethodPost, "/api/collections/user_claims/records", map[string]any{"uid": noClaimsUID, "cid": poApproverClaimID}},
		{"create project claim", http.MethodPost, "/api/collections/user_claims/records", map[string]any{"uid": noClaimsUID, "cid": projectAuthorizationClaimID}},
		{"delete project claim", http.MethodDelete, "/api/collections/user_claims/records/" + limitHolderAssignmentID, nil},
		{"delete po_approver claim", http.MethodDelete, "/api/collections/user_claims/records/" + limitHolderPOAssignmentID, nil},
		{"move a claim to po_approver", http.MethodPatch, "/api/collections/user_claims/records/uc_author_time_001", map[string]any{"cid": poApproverClaimID}},
		{"move po_approver to another claim", http.MethodPatch, "/api/collections/user_claims/records/" + limitHolderPOAssignmentID, map[string]any{"cid": "rpuh5vwzvagchjd"}},
		{"create project props", http.MethodPost, "/api/collections/project_authorization_props/records", map[string]any{"user_claim": noLimitHolderAssignmentID, "max_value": 5000}},
		{"update project props", http.MethodPatch, "/api/collections/project_authorization_props/records/" + limitHolderPropsID, map[string]any{"max_value": 5000}},
		{"update po props", http.MethodPatch, "/api/collections/po_approver_props/records/" + limitHolderPOPropsID, map[string]any{"max_amount": 99999}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := performClaimsJSONRequest(t, app, tc.method, tc.path, adminToken, tc.body)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want 403; body=%s", rec.Code, rec.Body.String())
			}
		})
	}
	if assignmentOf(t, app, noClaimsUID, poApproverClaimID) != "" || assignmentOf(t, app, noClaimsUID, projectAuthorizationClaimID) != "" {
		t.Fatal("a refused create saved a claim")
	}
	if assignmentOf(t, app, limitHolderUID, projectAuthorizationClaimID) != limitHolderAssignmentID ||
		assignmentOf(t, app, limitHolderUID, poApproverClaimID) != limitHolderPOAssignmentID {
		t.Fatal("a refused delete removed a claim")
	}
	if got := limitOf(t, app, limitHolderAssignmentID); got != 1000000 {
		t.Fatalf("limit = %v", got)
	}

	// Other claims still go through the collection API for an admin.
	rec := performClaimsJSONRequest(t, app, http.MethodPost, "/api/collections/user_claims/records", adminToken,
		map[string]any{"uid": noClaimsUID, "cid": corporateClaimID})
	if rec.Code != http.StatusOK {
		t.Fatalf("an ordinary claim was refused: %d %s", rec.Code, rec.Body.String())
	}
}
