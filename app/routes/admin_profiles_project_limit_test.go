package routes

import (
	"encoding/json"
	"net/http"
	"testing"
	"tybalt/hooks"
	"tybalt/internal/testseed"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

// save_with_claims no longer adds or removes the two claims that a limit
// drives (po_approver, project_authorization). HR gives and takes those with
// the limits (approver_limits.go); see
// descriptions/approver_claims_and_limits.md.
//
// Fixtures: u_no_claims (admin profile r61e7f939c18ee8) holds no claims;
// Tier Two (apfxtr000000003) holds po_approver (9azfu0gh25n6mjm, props
// papfxtr2a000001) and project_authorization (paucapprover001) with a
// $1,000,000 limit (paprops00000001); Tier TwoB (apfxtr000000006) holds
// project_authorization with no limit (paucnolimit0001), the one half-set-up
// holder in the fixtures. Each test saves these through the route under test,
// and the changes are discarded with the test app.
const (
	poApproverClaimID           = "5vh881k048bboim"
	projectAuthorizationClaimID = "projectauth0001"
	noClaimsProfileID           = "r61e7f939c18ee8"
	noClaimsUID                 = "u_no_claims"
	limitHolderProfileID        = "apfxtr000000003"
	limitHolderUID              = "6bq4j0eb26631dy"
	limitHolderAssignmentID     = "paucapprover001"
	limitHolderPropsID          = "paprops00000001"
	limitHolderPOAssignmentID   = "9azfu0gh25n6mjm"
	limitHolderPOPropsID        = "papfxtr2a000001"
	noLimitHolderUID            = "t4g84hfvkt1v9j3"
	noLimitHolderAssignmentID   = "paucnolimit0001"
)

func newProjectLimitTestApp(t *testing.T) *tests.TestApp {
	t.Helper()
	app := testseed.NewSeededTestApp(t)
	t.Cleanup(app.Cleanup)
	hooks.AddHooks(app)
	AddRoutes(app)
	return app
}

// profileFor is the admin profile part of a save. These fixture profiles lack
// values that the admin_profiles collection requires, so each request sends
// them, as the editor sends every field.
func profileFor(uid string, jobTitle string) map[string]any {
	return map[string]any{
		"uid":                     uid,
		"job_title":               jobTitle,
		"default_branch":          defaultBranchID,
		"default_charge_out_rate": 50,
		"payroll_id":              map[string]string{noClaimsUID: "7101", limitHolderUID: "7102", noLimitHolderUID: "7103"}[uid],
		"skip_min_time_check":     "no",
		"work_week_hours":         40,
	}
}

func claimIDsOf(t *testing.T, app core.App, uid string) []string {
	t.Helper()
	records, err := app.FindRecordsByFilter("user_claims", "uid={:uid}", "", 0, 0, dbx.Params{"uid": uid})
	if err != nil {
		t.Fatalf("failed to load claims of %s: %v", uid, err)
	}
	ids := make([]string, 0, len(records))
	for _, record := range records {
		ids = append(ids, record.GetString("cid"))
	}
	return ids
}

func withoutClaim(ids []string, claimIDs ...string) []string {
	result := []string{}
	for _, id := range ids {
		keep := true
		for _, claimID := range claimIDs {
			if id == claimID {
				keep = false
			}
		}
		if keep {
			result = append(result, id)
		}
	}
	return result
}

func saveWithClaims(t *testing.T, app *tests.TestApp, email, profileID string, profile map[string]any, claimIDs []string) (int, map[string]any) {
	t.Helper()
	body := map[string]any{"admin_profile": profile, "claim_ids": claimIDs}
	rec := performClaimsJSONRequest(t, app, http.MethodPost, "/api/admin_profiles/"+profileID+"/save_with_claims", authTokenForEmail(t, app, email), body)
	var response map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &response)
	return rec.Code, response
}

func fieldErrorCode(response map[string]any, field string) string {
	data, _ := response["data"].(map[string]any)
	value, _ := data[field].(map[string]any)
	code, _ := value["code"].(string)
	return code
}

// limitOf returns the stored project limit of a claim assignment, or -1 for none.
func limitOf(t *testing.T, app core.App, assignmentID string) float64 {
	t.Helper()
	records, err := app.FindRecordsByFilter("project_authorization_props", "user_claim={:uc}", "", 0, 0, dbx.Params{"uc": assignmentID})
	if err != nil {
		t.Fatal(err)
	}
	if len(records) == 0 {
		return -1
	}
	return records[0].GetFloat("max_value")
}

// assignmentOf returns the id of the person's assignment of the claim, or "".
func assignmentOf(t *testing.T, app core.App, uid string, claimID string) string {
	t.Helper()
	records, err := app.FindRecordsByFilter("user_claims", "uid={:uid} && cid={:cid}", "", 0, 0, dbx.Params{"uid": uid, "cid": claimID})
	if err != nil {
		t.Fatal(err)
	}
	if len(records) == 0 {
		return ""
	}
	return records[0].Id
}

func jobTitleOf(t *testing.T, app core.App, profileID string) string {
	t.Helper()
	record, err := app.FindRecordById("admin_profiles", profileID)
	if err != nil {
		t.Fatal(err)
	}
	return record.GetString("job_title")
}

func TestSaveWithClaimsRefusesToAddLimitDrivenClaims(t *testing.T) {
	for _, claimID := range []string{poApproverClaimID, projectAuthorizationClaimID} {
		t.Run(claimID, func(t *testing.T) {
			app := newProjectLimitTestApp(t)
			code, response := saveWithClaims(t, app, "author@soup.com", noClaimsProfileID,
				profileFor(noClaimsUID, "Approver"), []string{claimID})
			if code != http.StatusBadRequest || fieldErrorCode(response, "claim_ids") != "claim_set_by_limits" {
				t.Fatalf("status = %d, body=%v; want 400 claim_set_by_limits", code, response)
			}
			if assignmentOf(t, app, noClaimsUID, claimID) != "" {
				t.Fatal("the claim was saved")
			}
			if got := jobTitleOf(t, app, noClaimsProfileID); got != "" {
				t.Fatalf("job_title = %q, want the refused save to change nothing", got)
			}
		})
	}
}

func TestSaveWithClaimsKeepsLimitDrivenClaimsLeftOut(t *testing.T) {
	app := newProjectLimitTestApp(t)
	code, response := saveWithClaims(t, app, "author@soup.com", limitHolderProfileID,
		profileFor(limitHolderUID, "Kept"),
		withoutClaim(claimIDsOf(t, app, limitHolderUID), poApproverClaimID, projectAuthorizationClaimID))
	if code != http.StatusOK {
		t.Fatalf("status = %d; body=%v", code, response)
	}
	if assignmentOf(t, app, limitHolderUID, projectAuthorizationClaimID) != limitHolderAssignmentID {
		t.Fatal("the project_authorization claim was removed")
	}
	if assignmentOf(t, app, limitHolderUID, poApproverClaimID) != limitHolderPOAssignmentID {
		t.Fatal("the po_approver claim was removed")
	}
	if got := limitOf(t, app, limitHolderAssignmentID); got != 1000000 {
		t.Fatalf("limit = %v, want 1000000", got)
	}
	if _, err := app.FindRecordById("po_approver_props", limitHolderPOPropsID); err != nil {
		t.Fatalf("the PO approver limits were removed: %v", err)
	}
	if got := jobTitleOf(t, app, limitHolderProfileID); got != "Kept" {
		t.Fatalf("job_title = %q", got)
	}
}

func TestSaveWithClaimsAcceptsHeldLimitDrivenClaims(t *testing.T) {
	app := newProjectLimitTestApp(t)
	claims := claimIDsOf(t, app, limitHolderUID)
	code, response := saveWithClaims(t, app, "author@soup.com", limitHolderProfileID,
		profileFor(limitHolderUID, "Sent"), claims)
	if code != http.StatusOK {
		t.Fatalf("status = %d; body=%v", code, response)
	}
	if assignmentOf(t, app, limitHolderUID, projectAuthorizationClaimID) != limitHolderAssignmentID {
		t.Fatal("the held claim was replaced")
	}
	if got := len(claimIDsOf(t, app, limitHolderUID)); got != len(claims) {
		t.Fatalf("claims = %d, want %d", got, len(claims))
	}
}

// The old limit key is no longer read: a holder with no limit can be saved,
// and a limit sent with the profile is not stored.
func TestSaveWithClaimsIgnoresProjectLimit(t *testing.T) {
	app := newProjectLimitTestApp(t)
	body := map[string]any{
		"admin_profile":                   profileFor(noLimitHolderUID, "Unrelated"),
		"claim_ids":                       claimIDsOf(t, app, noLimitHolderUID),
		"project_authorization_max_value": 50000,
	}
	rec := performClaimsJSONRequest(t, app, http.MethodPost, "/api/admin_profiles/apfxtr000000006/save_with_claims", authTokenForEmail(t, app, "author@soup.com"), body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body=%s", rec.Code, rec.Body.String())
	}
	if got := limitOf(t, app, noLimitHolderAssignmentID); got != -1 {
		t.Fatalf("limit = %v, want none", got)
	}
}

func TestSaveWithClaimsRefusedForNonAdmin(t *testing.T) {
	app := newProjectLimitTestApp(t)
	for _, email := range []string{"tier2@poapprover.com", "hr@example.com"} {
		code, response := saveWithClaims(t, app, email, noClaimsProfileID,
			profileFor(noClaimsUID, ""), []string{})
		if code != http.StatusForbidden {
			t.Fatalf("%s: status = %d, body=%v; want 403", email, code, response)
		}
	}
}
