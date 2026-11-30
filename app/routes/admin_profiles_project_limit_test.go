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

// The project approval limit is saved with the claims in save_with_claims.
// Fixtures: u_no_claims (admin profile r61e7f939c18ee8) holds no claims;
// Tier Two (apfxtr000000003) holds project_authorization (paucapprover001)
// with a $1,000,000 limit (paprops00000001); Tier TwoB (apfxtr000000006)
// holds it with no limit (paucnolimit0001), the one half-set-up holder in the
// fixtures. Each test saves these profiles through the route under test, and
// the changes are discarded with the test app.
const (
	projectAuthorizationClaimID = "projectauth0001"
	noClaimsProfileID           = "r61e7f939c18ee8"
	noClaimsUID                 = "u_no_claims"
	limitHolderProfileID        = "apfxtr000000003"
	limitHolderUID              = "6bq4j0eb26631dy"
	limitHolderAssignmentID     = "paucapprover001"
	limitHolderPropsID          = "paprops00000001"
	noLimitHolderProfileID      = "apfxtr000000006"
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

func withoutClaim(ids []string, claimID string) []string {
	result := []string{}
	for _, id := range ids {
		if id != claimID {
			result = append(result, id)
		}
	}
	return result
}

// saveWithClaims posts to the route. A limit of nil leaves the key out of the
// request; limitNull sends it as null.
type limitNull struct{}

func saveWithClaims(t *testing.T, app *tests.TestApp, email, profileID string, profile map[string]any, claimIDs []string, limit any) (int, map[string]any) {
	t.Helper()
	body := map[string]any{"admin_profile": profile, "claim_ids": claimIDs}
	switch value := limit.(type) {
	case nil:
	case limitNull:
		body[projectAuthorizationLimitField] = nil
	default:
		body[projectAuthorizationLimitField] = value
	}
	rec := performClaimsJSONRequest(t, app, http.MethodPost, "/api/admin_profiles/"+profileID+"/save_with_claims", authTokenForEmail(t, app, email), body)
	var response map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &response)
	return rec.Code, response
}

func limitErrorCode(response map[string]any) string {
	data, _ := response["data"].(map[string]any)
	field, _ := data[projectAuthorizationLimitField].(map[string]any)
	code, _ := field["code"].(string)
	return code
}

// limitOf returns the stored limit of a claim assignment, or -1 for none.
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

func projectAssignmentOf(t *testing.T, app core.App, uid string) string {
	t.Helper()
	records, err := app.FindRecordsByFilter("user_claims", "uid={:uid} && cid={:cid}", "", 0, 0, dbx.Params{"uid": uid, "cid": projectAuthorizationClaimID})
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

func TestSaveWithClaimsAddsProjectClaimAndLimitTogether(t *testing.T) {
	app := newProjectLimitTestApp(t)
	code, response := saveWithClaims(t, app, "author@soup.com", noClaimsProfileID,
		profileFor(noClaimsUID, "Approver"),
		[]string{projectAuthorizationClaimID}, 250000)
	if code != http.StatusOK {
		t.Fatalf("status = %d; body=%v", code, response)
	}
	assignment := projectAssignmentOf(t, app, noClaimsUID)
	if assignment == "" {
		t.Fatal("the claim was not saved")
	}
	if got := limitOf(t, app, assignment); got != 250000 {
		t.Fatalf("limit = %v, want 250000", got)
	}
	if got := jobTitleOf(t, app, noClaimsProfileID); got != "Approver" {
		t.Fatalf("job_title = %q", got)
	}
	// The Project Approvers page reads the same value.
	for _, row := range readProjectAuthorizationLimits(t, app, authTokenForEmail(t, app, "u_no_claims@example.com")).Items {
		if row.ID == assignment {
			if !row.HasLimit || row.MaxValue != 250000 {
				t.Fatalf("limits row = %+v", row)
			}
			return
		}
	}
	t.Fatal("the new approver is not on the limits list")
}

func TestSaveWithClaimsRefusesProjectClaimWithoutLimit(t *testing.T) {
	for _, tc := range []struct {
		name  string
		limit any
	}{
		{"left out", nil},
		{"null", limitNull{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newProjectLimitTestApp(t)
			code, response := saveWithClaims(t, app, "author@soup.com", noClaimsProfileID,
				profileFor(noClaimsUID, "Approver"),
				[]string{projectAuthorizationClaimID}, tc.limit)
			if code != http.StatusBadRequest || limitErrorCode(response) != "required" {
				t.Fatalf("status = %d, body=%v; want 400 with a required limit", code, response)
			}
			if projectAssignmentOf(t, app, noClaimsUID) != "" {
				t.Fatal("the claim was saved without a limit")
			}
			if got := jobTitleOf(t, app, noClaimsProfileID); got != "" {
				t.Fatalf("job_title = %q, want the refused save to change nothing", got)
			}
		})
	}
}

func TestSaveWithClaimsRefusesInvalidProjectLimit(t *testing.T) {
	for _, tc := range []struct {
		name  string
		limit any
	}{
		{"zero", 0},
		{"negative", -5},
		{"cents", 1.5},
		{"too large", 9007199254740992.0 * 2},
		{"text", "250000"},
		{"object", map[string]any{"max_value": 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newProjectLimitTestApp(t)
			code, response := saveWithClaims(t, app, "author@soup.com", noClaimsProfileID,
				profileFor(noClaimsUID, "Approver"),
				[]string{projectAuthorizationClaimID}, tc.limit)
			if code != http.StatusBadRequest || limitErrorCode(response) != "invalid" {
				t.Fatalf("status = %d, body=%v; want 400 with an invalid limit", code, response)
			}
			if projectAssignmentOf(t, app, noClaimsUID) != "" {
				t.Fatal("the claim was saved with an invalid limit")
			}
			if got := jobTitleOf(t, app, noClaimsProfileID); got != "" {
				t.Fatalf("job_title = %q", got)
			}
		})
	}

	// A holder keeps the stored limit when a new one is refused.
	app := newProjectLimitTestApp(t)
	code, response := saveWithClaims(t, app, "author@soup.com", limitHolderProfileID,
		profileFor(limitHolderUID, ""), claimIDsOf(t, app, limitHolderUID), 0)
	if code != http.StatusBadRequest || limitErrorCode(response) != "invalid" {
		t.Fatalf("status = %d, body=%v", code, response)
	}
	if got := limitOf(t, app, limitHolderAssignmentID); got != 1000000 {
		t.Fatalf("limit = %v, want 1000000", got)
	}
}

func TestSaveWithClaimsChangesExistingProjectLimit(t *testing.T) {
	app := newProjectLimitTestApp(t)
	claims := claimIDsOf(t, app, limitHolderUID)

	code, response := saveWithClaims(t, app, "author@soup.com", limitHolderProfileID,
		profileFor(limitHolderUID, ""), claims, 300000)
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

	// A save that leaves the limit out keeps the stored one.
	code, response = saveWithClaims(t, app, "author@soup.com", limitHolderProfileID,
		profileFor(limitHolderUID, "Kept"), claims, nil)
	if code != http.StatusOK {
		t.Fatalf("status = %d; body=%v", code, response)
	}
	if got := limitOf(t, app, limitHolderAssignmentID); got != 300000 {
		t.Fatalf("limit = %v, want 300000", got)
	}
}

func TestSaveWithClaimsRemovingProjectClaimRemovesLimit(t *testing.T) {
	app := newProjectLimitTestApp(t)
	// A limit sent for a person without the claim is not saved.
	code, response := saveWithClaims(t, app, "author@soup.com", limitHolderProfileID,
		profileFor(limitHolderUID, ""),
		withoutClaim(claimIDsOf(t, app, limitHolderUID), projectAuthorizationClaimID), 400000)
	if code != http.StatusOK {
		t.Fatalf("status = %d; body=%v", code, response)
	}
	if projectAssignmentOf(t, app, limitHolderUID) != "" {
		t.Fatal("the claim was not removed")
	}
	if _, err := app.FindRecordById("project_authorization_props", limitHolderPropsID); err == nil {
		t.Fatal("the limit record outlived its claim")
	}
	if count, _ := app.CountRecords("project_authorization_props", dbx.HashExp{"max_value": 400000}); count != 0 {
		t.Fatal("a limit was saved for a person without the claim")
	}
}

func TestSaveWithClaimsHalfSetUpHolderMustGetALimit(t *testing.T) {
	app := newProjectLimitTestApp(t)
	claims := claimIDsOf(t, app, noLimitHolderUID)

	// An unrelated edit is refused until the holder has a limit.
	code, response := saveWithClaims(t, app, "author@soup.com", noLimitHolderProfileID,
		profileFor(noLimitHolderUID, "Unrelated"), claims, nil)
	if code != http.StatusBadRequest || limitErrorCode(response) != "required" {
		t.Fatalf("status = %d, body=%v; want 400 with a required limit", code, response)
	}
	if got := jobTitleOf(t, app, noLimitHolderProfileID); got != "" {
		t.Fatalf("job_title = %q", got)
	}

	code, response = saveWithClaims(t, app, "author@soup.com", noLimitHolderProfileID,
		profileFor(noLimitHolderUID, "Unrelated"), claims, 50000)
	if code != http.StatusOK {
		t.Fatalf("status = %d; body=%v", code, response)
	}
	if got := limitOf(t, app, noLimitHolderAssignmentID); got != 50000 {
		t.Fatalf("limit = %v, want 50000", got)
	}
	if got := jobTitleOf(t, app, noLimitHolderProfileID); got != "Unrelated" {
		t.Fatalf("job_title = %q", got)
	}
}

func TestSaveWithClaimsProjectLimitRefusedForNonAdmin(t *testing.T) {
	app := newProjectLimitTestApp(t)
	code, response := saveWithClaims(t, app, "tier2@poapprover.com", noLimitHolderProfileID,
		profileFor(noLimitHolderUID, ""), claimIDsOf(t, app, noLimitHolderUID), 50000)
	if code != http.StatusForbidden {
		t.Fatalf("status = %d, body=%v; want 403", code, response)
	}
	if got := limitOf(t, app, noLimitHolderAssignmentID); got != -1 {
		t.Fatalf("limit = %v, want none", got)
	}
}
