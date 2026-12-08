package routes

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"tybalt/hooks"
	"tybalt/internal/testseed"

	"github.com/pocketbase/pocketbase/tests"
)

const projectAuthorizationLimitsPath = "/api/project_authorization/limits"

func TestProjectAuthorizationLimitsAccess(t *testing.T) {
	app := testseed.NewSeededTestApp(t)
	t.Cleanup(app.Cleanup)
	hooks.AddHooks(app)
	AddRoutes(app)

	for _, tc := range []struct {
		name, email string
		status      int
	}{
		{"anonymous", "", http.StatusUnauthorized},
		{"no claims", "u_no_claims@example.com", http.StatusOK},
		{"holder", "tier2@poapprover.com", http.StatusOK},
		{"admin", "author@soup.com", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token := ""
			if tc.email != "" {
				token = authTokenForEmail(t, app, tc.email)
			}
			rec := performClaimsJSONRequest(t, app, http.MethodGet, projectAuthorizationLimitsPath, token, nil)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tc.status, rec.Body.String())
			}
		})
	}
}

// Fixtures: Tier Two holds the claim with a $1,000,000 limit, Tier TwoB holds
// it with no limit, and Inactive TierTwoB holds it with a limit but has an
// inactive admin profile.
func TestProjectAuthorizationLimitsData(t *testing.T) {
	app := testseed.NewSeededTestApp(t)
	t.Cleanup(app.Cleanup)
	hooks.AddHooks(app)
	AddRoutes(app)
	token := authTokenForEmail(t, app, "u_no_claims@example.com")

	body := readProjectAuthorizationLimits(t, app, token)
	rows := map[string]projectAuthorizationLimitsRow{}
	for _, row := range body.Items {
		rows[row.ID] = row
	}
	if len(rows) != 2 {
		t.Fatalf("items = %+v, want the two active holders", body.Items)
	}
	set := rows["paucapprover001"]
	if !set.HasLimit || set.MaxValue != 1000000 || set.GivenName != "Tier" || set.Surname != "Two" {
		t.Fatalf("holder with a limit = %+v", set)
	}
	unset, ok := rows["paucnolimit0001"]
	if !ok || unset.HasLimit || unset.MaxValue != 0 || unset.GivenName != "Tier" || unset.Surname != "TwoB" {
		t.Fatalf("holder without a limit = %+v (found %v)", unset, ok)
	}
	if _, exists := rows["paucinactive001"]; exists {
		t.Fatal("inactive holder was included")
	}
	if body.Items[0].ID != "paucapprover001" {
		t.Fatalf("items are not sorted by surname: %+v", body.Items)
	}

	rec := performClaimsJSONRequest(t, app, http.MethodGet, projectAuthorizationLimitsPath, token, nil)
	// uid is sent: HR saves and removes a limit by the person's uid.
	if set.UID != limitHolderUID {
		t.Fatalf("holder uid = %q", set.UID)
	}
	for _, privateField := range []string{"email", "payroll_id", "salary", "user_claim"} {
		if strings.Contains(rec.Body.String(), `"`+privateField+`"`) {
			t.Fatalf("response contains unrelated field %s", privateField)
		}
	}
}

// Reading the limits must not open the props collection or accept writes.
func TestProjectAuthorizationLimitsReadOnly(t *testing.T) {
	app := testseed.NewSeededTestApp(t)
	t.Cleanup(app.Cleanup)
	hooks.AddHooks(app)
	AddRoutes(app)
	token := authTokenForEmail(t, app, "u_no_claims@example.com")

	for _, method := range []string{http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete} {
		rec := performClaimsJSONRequest(t, app, method, projectAuthorizationLimitsPath, token, map[string]any{"max_value": 999999})
		if rec.Code < 400 {
			t.Fatalf("limits endpoint accepted %s: %d", method, rec.Code)
		}
	}
	write := performClaimsJSONRequest(t, app, http.MethodPatch, "/api/collections/project_authorization_props/records/paprops00000001", token, map[string]any{"max_value": 999999})
	if write.Code < 400 {
		t.Fatalf("non-admin could edit a limit: %d %s", write.Code, write.Body.String())
	}
	list := performClaimsJSONRequest(t, app, http.MethodGet, "/api/collections/project_authorization_props/records", token, nil)
	if list.Code == http.StatusOK && !strings.Contains(list.Body.String(), `"items":[]`) {
		t.Fatalf("non-admin could list limits: %s", list.Body.String())
	}
	props, err := app.FindRecordById("project_authorization_props", "paprops00000001")
	if err != nil {
		t.Fatal(err)
	}
	if props.GetInt("max_value") != 1000000 {
		t.Fatalf("limit changed to %d", props.GetInt("max_value"))
	}
}

func readProjectAuthorizationLimits(t *testing.T, app *tests.TestApp, token string) projectAuthorizationLimitsResponse {
	t.Helper()
	rec := performClaimsJSONRequest(t, app, http.MethodGet, projectAuthorizationLimitsPath, token, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body=%s", rec.Code, rec.Body.String())
	}
	var body projectAuthorizationLimitsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body
}
