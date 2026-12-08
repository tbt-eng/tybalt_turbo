package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"tybalt/internal/testutils"

	"github.com/pocketbase/pocketbase/tests"
)

// Issue 225 removed the clause @request.auth.admin_profiles_via_uid.active =
// true from the rules of eight collections
// (migrations/1796151405_remove_caller_active_rule_clauses.go). It checked that
// the signed-in caller is active, and a signed-in caller always is:
// deactivating a person revokes the tokens they hold.
//
// For each rule that had the clause, these tests check that the rule still
// lets through the callers it let through, and still refuses callers for its
// other reasons. They also check that a caller the rule lets through loses
// access when deactivated, because the token they hold stops working.
//
// All records and people come from the CSV fixtures. Each request runs on its
// own test app, so a write in one does not affect another. The deactivation is
// a test-time change to fixture data, made with a save as the app makes it.

type callerActiveRuleCase struct {
	name   string
	method string
	path   string
	body   map[string]any
	// setup builds the test app; nil means testutils.SetupTestApp.
	setup func(testing.TB) *tests.TestApp
	// allowed are callers the rule lets through. The first one is also
	// deactivated, holding a token.
	allowed []string
	// refused are callers the rule refuses for a reason other than account
	// status. An empty string is a request with no token.
	refused []string
	ok      int // the status an allowed caller gets
	denied  int // the status a refused caller and a revoked token get
	// list marks a list request: its filter matches one record, so an allowed
	// caller gets one item and a refused one none, both with 200.
	list bool
}

func callerActiveRuleCases() []callerActiveRuleCase {
	const (
		jobHolder     = "invoice-job@example.com" // job only
		timeHolder    = "time@test.com"           // time, kpi, rate_sheet_revise
		adminOnly     = "admin.only@example.com"  // admin only
		noClaims      = "noclaims@example.com"    // no claims
		noClaimsOther = "u_no_claims@example.com" // no claims
		requestAppr   = "tier2@poapprover.com"    // po_approver, project_authorization
		signedOut     = ""
	)
	records := func(collection string) string { return "/api/collections/" + collection + "/records" }
	one := func(collection, id string) string {
		return records(collection) + "?filter=" + url.QueryEscape("id='"+id+"'")
	}
	return []callerActiveRuleCase{
		// client_invoicing_information: any signed-in person reads; time or job
		// creates; job updates and deletes an unreferenced profile.
		{
			name: "client_invoicing_information list", method: http.MethodGet, list: true,
			path:    one("client_invoicing_information", "cwinvoice000003"),
			allowed: []string{timeHolder, noClaims}, refused: []string{signedOut},
			ok: http.StatusOK, denied: http.StatusOK,
		},
		{
			name: "client_invoicing_information view", method: http.MethodGet,
			path:    records("client_invoicing_information") + "/cwinvoice000003",
			allowed: []string{timeHolder, noClaims}, refused: []string{signedOut},
			ok: http.StatusOK, denied: http.StatusNotFound,
		},
		{
			name: "client_invoicing_information create", method: http.MethodPost,
			path:    records("client_invoicing_information"),
			body:    map[string]any{"client": workspaceClient, "contact": "cwcontact000002", "name": "Rule check", "invoicing_instructions": "Include the purchase order."},
			allowed: []string{timeHolder, jobHolder}, refused: []string{noClaimsOther, adminOnly, signedOut},
			ok: http.StatusOK, denied: http.StatusBadRequest,
		},
		{
			name: "client_invoicing_information update", method: http.MethodPatch,
			path:    records("client_invoicing_information") + "/cwinvoice000003",
			body:    map[string]any{"name": "Rule check"},
			allowed: []string{jobHolder}, refused: []string{timeHolder, adminOnly, signedOut},
			ok: http.StatusOK, denied: http.StatusNotFound,
		},
		{
			name: "client_invoicing_information delete", method: http.MethodDelete,
			path:    records("client_invoicing_information") + "/cwinvoice000003",
			allowed: []string{jobHolder}, refused: []string{timeHolder, adminOnly, signedOut},
			ok: http.StatusNoContent, denied: http.StatusNotFound,
		},
		{
			// painvoice000001 is used by jobs, so no one may delete it.
			name: "client_invoicing_information delete of a profile in use", method: http.MethodDelete,
			path:    records("client_invoicing_information") + "/painvoice000001",
			refused: []string{jobHolder},
			denied:  http.StatusNotFound,
		},

		// project_authorization_props: list and view admin only. Create and
		// update are null now, and delete has no rule.
		{
			name: "project_authorization_props list", method: http.MethodGet, list: true,
			path:    one("project_authorization_props", "paprops00000001"),
			allowed: []string{adminOnly, workflowAuthor}, refused: []string{jobHolder, requestAppr, signedOut},
			ok: http.StatusOK, denied: http.StatusOK,
		},
		{
			name: "project_authorization_props view", method: http.MethodGet,
			path:    records("project_authorization_props") + "/paprops00000001",
			allowed: []string{adminOnly}, refused: []string{jobHolder, requestAppr, signedOut},
			ok: http.StatusOK, denied: http.StatusNotFound,
		},
		{
			// paucnolimit0001 is a project_authorization claim with no limit
			// yet. Since migration 1796770672 the create and update rules are
			// null: HR sets limits through routes/approver_limits.go, so even
			// an admin is refused here.
			name: "project_authorization_props create", method: http.MethodPost,
			path:    records("project_authorization_props"),
			body:    map[string]any{"user_claim": "paucnolimit0001", "max_value": 250000},
			refused: []string{adminOnly, jobHolder, requestAppr, signedOut},
			denied:  http.StatusForbidden,
		},
		{
			name: "project_authorization_props update", method: http.MethodPatch,
			path:    records("project_authorization_props") + "/paprops00000001",
			body:    map[string]any{"max_value": 900000},
			refused: []string{adminOnly, jobHolder, requestAppr, signedOut},
			denied:  http.StatusForbidden,
		},

		// clients: job writes; delete only a client nothing refers to.
		{
			name: "clients create", method: http.MethodPost,
			path:    records("clients"),
			body:    map[string]any{"name": "Rule Check Corp"},
			allowed: []string{jobHolder}, refused: []string{timeHolder, adminOnly, signedOut},
			ok: http.StatusOK, denied: http.StatusBadRequest,
		},
		{
			name: "clients update", method: http.MethodPatch,
			path:    records("clients") + "/cwclient0000002",
			body:    map[string]any{"name": "Rule Check Renamed"},
			allowed: []string{jobHolder}, refused: []string{timeHolder, adminOnly, signedOut},
			ok: http.StatusOK, denied: http.StatusNotFound,
		},
		{
			name: "clients delete", method: http.MethodDelete,
			path:    records("clients") + "/cwclient0000002",
			allowed: []string{jobHolder}, refused: []string{timeHolder, adminOnly, signedOut},
			ok: http.StatusNoContent, denied: http.StatusNotFound,
		},
		{
			// lb0fnenkeyitsny has jobs, so no one may delete it.
			name: "clients delete of a client in use", method: http.MethodDelete,
			path:    records("clients") + "/lb0fnenkeyitsny",
			refused: []string{jobHolder},
			denied:  http.StatusNotFound,
		},

		// client_contacts: job writes; delete only a contact nothing refers to.
		{
			name: "client_contacts create", method: http.MethodPost,
			path:    records("client_contacts"),
			body:    map[string]any{"client": workspaceClient, "given_name": "Rule", "surname": "Check", "email": "rule.check@example.com"},
			allowed: []string{jobHolder}, refused: []string{timeHolder, adminOnly, signedOut},
			ok: http.StatusOK, denied: http.StatusBadRequest,
		},
		{
			name: "client_contacts update", method: http.MethodPatch,
			path:    records("client_contacts") + "/cwcontact000002",
			body:    map[string]any{"given_name": "Checked"},
			allowed: []string{jobHolder}, refused: []string{timeHolder, adminOnly, signedOut},
			ok: http.StatusOK, denied: http.StatusNotFound,
		},
		{
			name: "client_contacts delete", method: http.MethodDelete,
			path:    records("client_contacts") + "/contactdelok001",
			allowed: []string{jobHolder}, refused: []string{timeHolder, adminOnly, signedOut},
			ok: http.StatusNoContent, denied: http.StatusNotFound,
		},
		{
			// cwcontact000002 is the contact of invoicing profile cwinvoice000003.
			name: "client_contacts delete of a contact in use", method: http.MethodDelete,
			path:    records("client_contacts") + "/cwcontact000002",
			refused: []string{jobHolder},
			denied:  http.StatusNotFound,
		},

		// job_requests and its allocations: the creator, job holders, and the
		// assigned approver with project_authorization read them.
		// parequest000001 is time@test.com's request for tier2@poapprover.com.
		{
			name: "job_requests list", method: http.MethodGet, list: true,
			path:    one("job_requests", "parequest000001"),
			allowed: []string{timeHolder, jobHolder, requestAppr}, refused: []string{noClaims, adminOnly, signedOut},
			ok: http.StatusOK, denied: http.StatusOK,
		},
		{
			name: "job_requests view", method: http.MethodGet,
			path:    records("job_requests") + "/parequest000001",
			allowed: []string{timeHolder, jobHolder, requestAppr}, refused: []string{noClaims, adminOnly, signedOut},
			ok: http.StatusOK, denied: http.StatusNotFound,
		},
		{
			name: "job_request_allocations list", method: http.MethodGet, list: true,
			path:    one("job_request_allocations", "paallocation001"),
			allowed: []string{timeHolder, jobHolder, requestAppr}, refused: []string{noClaims, adminOnly, signedOut},
			ok: http.StatusOK, denied: http.StatusOK,
		},
		{
			name: "job_request_allocations view", method: http.MethodGet,
			path:    records("job_request_allocations") + "/paallocation001",
			allowed: []string{timeHolder, jobHolder, requestAppr}, refused: []string{noClaims, adminOnly, signedOut},
			ok: http.StatusOK, denied: http.StatusNotFound,
		},

		// job_attachments: a request's attachment follows the request; a job's
		// attachment is for job and admin holders and its assigned approver.
		{
			name: "job_attachments list of a request attachment", method: http.MethodGet, list: true,
			path:    one("job_attachments", "paattachment001"),
			allowed: []string{timeHolder, jobHolder, requestAppr}, refused: []string{noClaims, adminOnly, signedOut},
			ok: http.StatusOK, denied: http.StatusOK,
		},
		{
			name: "job_attachments view of a request attachment", method: http.MethodGet,
			path:    records("job_attachments") + "/paattachment001",
			allowed: []string{timeHolder, jobHolder, requestAppr}, refused: []string{noClaims, adminOnly, signedOut},
			ok: http.StatusOK, denied: http.StatusNotFound,
		},
		{
			// paahatt00000001 is on job paahnewrecent01, assigned to tier2.
			name: "job_attachments list of a job attachment", method: http.MethodGet, list: true,
			path:    one("job_attachments", "paahatt00000001"),
			allowed: []string{adminOnly, jobHolder, requestAppr}, refused: []string{timeHolder, noClaims, signedOut},
			ok: http.StatusOK, denied: http.StatusOK,
		},
		{
			name: "job_attachments view of a job attachment", method: http.MethodGet,
			path:    records("job_attachments") + "/paahatt00000001",
			allowed: []string{adminOnly, jobHolder, requestAppr}, refused: []string{timeHolder, noClaims, signedOut},
			ok: http.StatusOK, denied: http.StatusNotFound,
		},

		// jobs update: job holders, or the manager of a proposal, may edit; the
		// number never changes.
		{
			name: "jobs update by a job holder", method: http.MethodPatch,
			path:    records("jobs") + "/cjf0kt0defhq480",
			body:    map[string]any{"description": "Rule check"},
			setup:   setupJobsWithBillingFixtures,
			allowed: []string{workflowAuthor}, refused: []string{timeHolder, adminOnly, signedOut},
			ok: http.StatusOK, denied: http.StatusNotFound,
		},
		{
			// fakemanager manages cjf0kt0defhq480, a job and not a proposal, and
			// holds no job claim.
			name: "jobs update by the manager of a job", method: http.MethodPatch,
			path:    records("jobs") + "/cjf0kt0defhq480",
			body:    map[string]any{"description": "Rule check"},
			setup:   setupJobsWithBillingFixtures,
			refused: []string{"fakemanager@fakesite.xyz"},
			denied:  http.StatusNotFound,
		},
		{
			// fakemanager manages proposal pamissprop00001 and holds no job claim.
			// The fixture's status, Active, is not one a proposal may be saved
			// with, so the request also sets a valid one.
			name: "jobs update by the manager of a proposal", method: http.MethodPatch,
			path:    records("jobs") + "/pamissprop00001",
			body:    map[string]any{"description": "Rule check", "status": "In Progress"},
			setup:   setupJobsWithBillingFixtures,
			allowed: []string{"fakemanager@fakesite.xyz"}, refused: []string{timeHolder, signedOut},
			ok: http.StatusOK, denied: http.StatusNotFound,
		},
		{
			name: "jobs update of the number", method: http.MethodPatch,
			path:    records("jobs") + "/cjf0kt0defhq480",
			body:    map[string]any{"number": "99-9999"},
			setup:   setupJobsWithBillingFixtures,
			refused: []string{workflowAuthor},
			denied:  http.StatusNotFound,
		},
	}
}

func TestCallerActiveRuleClausesRemoved(t *testing.T) {
	for _, c := range callerActiveRuleCases() {
		t.Run(c.name, func(t *testing.T) {
			for _, email := range c.allowed {
				t.Run("allows "+email, func(t *testing.T) {
					app := c.newApp(t)
					c.expect(t, app, callerToken(t, app, email), true)
				})
			}
			for _, email := range c.refused {
				name := email
				if name == "" {
					name = "signed out"
				}
				t.Run("refuses "+name, func(t *testing.T) {
					app := c.newApp(t)
					token := ""
					if email != "" {
						token = callerToken(t, app, email)
					}
					c.expect(t, app, token, false)
				})
			}
			if len(c.allowed) == 0 {
				return
			}
			t.Run("refuses deactivated "+c.allowed[0], func(t *testing.T) {
				app := c.newApp(t)
				token := callerToken(t, app, c.allowed[0])
				deactivateUser(t, app, c.allowed[0])
				c.expect(t, app, token, false)
				// The token itself is refused, not only by the rule.
				mustStatus(t, performJSONRequest(t, app, http.MethodPost, "/api/collections/users/auth-refresh", token, nil), http.StatusUnauthorized)
			})
		})
	}
}

func (c callerActiveRuleCase) newApp(t *testing.T) *tests.TestApp {
	t.Helper()
	var app *tests.TestApp
	if c.setup != nil {
		app = c.setup(t)
	} else {
		app = testutils.SetupTestApp(t)
	}
	t.Cleanup(app.Cleanup)
	return app
}

func (c callerActiveRuleCase) expect(t *testing.T, app *tests.TestApp, token string, allowed bool) {
	t.Helper()
	var body any
	if c.body != nil {
		body = c.body
	}
	response := performJSONRequest(t, app, c.method, c.path, token, body)
	want := c.denied
	if allowed {
		want = c.ok
	}
	if response.Code != want {
		t.Fatalf("%s %s = %d, want %d; body=%s", c.method, c.path, response.Code, want, response.Body.String())
	}
	if !c.list {
		return
	}
	var page struct {
		TotalItems int `json:"totalItems"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	wantItems := 0
	if allowed {
		wantItems = 1
	}
	if page.TotalItems != wantItems {
		t.Fatalf("%s %s listed %d records, want %d", c.method, c.path, page.TotalItems, wantItems)
	}
}

func callerToken(t testing.TB, app *tests.TestApp, email string) string {
	t.Helper()
	user, err := app.FindAuthRecordByEmail("users", email)
	if err != nil {
		t.Fatal(err)
	}
	token, err := user.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// deactivateUser makes the person's admin profile inactive with a save, as
// the app does, so the hook revokes the tokens they hold.
func deactivateUser(t testing.TB, app *tests.TestApp, email string) {
	t.Helper()
	user, err := app.FindAuthRecordByEmail("users", email)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := app.FindFirstRecordByData("admin_profiles", "uid", user.Id)
	if err != nil {
		t.Fatal(err)
	}
	deactivateAdminProfile(t, app, profile.Id)
}

// deactivateAdminProfile makes an admin profile inactive with a save, as the
// app does, so the hook revokes the tokens its user holds.
func deactivateAdminProfile(t testing.TB, app *tests.TestApp, id string) {
	t.Helper()
	profile, err := app.FindRecordById("admin_profiles", id)
	if err != nil {
		t.Fatal(err)
	}
	profile.Set("active", false)
	if err := app.Save(profile); err != nil {
		t.Fatal(err)
	}
}
