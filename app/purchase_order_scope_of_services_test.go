package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"tybalt/internal/testutils"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/tests"
)

// The fixture POs poscope00000001 (Active, One-Time) and poscope00000002
// (Active, Cumulative parent) store this scope of services. They use vendor
// mmgxrnn144767x7, which the vendor tests do not count. It has line breaks
// and runs of spaces, which must survive every save and read.
const scopeFixtureText = "Supply and install:\n  - 2 pumps     (model A)\n  - 1 controller\n\nTerms:  net 30"

func scopeTestRequest(t *testing.T, app *tests.TestApp, method, path string, body any, token string, wantStatus int) string {
	t.Helper()
	payload := ""
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		payload = string(b)
	}
	response := performTestAPIRequest(t, app, method, path, strings.NewReader(payload),
		map[string]string{"Authorization": token})
	if response.Code != wantStatus {
		t.Fatalf("%s %s: status %d, want %d: %s", method, path, response.Code, wantStatus, response.Body.String())
	}
	return response.Body.String()
}

func scopeTestPOScope(t *testing.T, app *tests.TestApp, id string) string {
	t.Helper()
	po, err := app.FindRecordById("purchase_orders", id)
	if err != nil {
		t.Fatal(err)
	}
	return po.GetString("scope_of_services")
}

func TestPurchaseOrderScopeOfServices(t *testing.T) {
	// time@test.com is rzr98oadsp9qc11, the owner of the poscope fixtures.
	owner, err := testutils.GenerateRecordToken("users", "time@test.com")
	if err != nil {
		t.Fatal(err)
	}
	// author@soup.com is f2j5a8vk006baub, the owner of Unapproved PO gal6e5la2fa4rpn.
	author, err := testutils.GenerateRecordToken("users", "author@soup.com")
	if err != nil {
		t.Fatal(err)
	}

	capitalKindID := func(t *testing.T, app *tests.TestApp) string {
		t.Helper()
		kind, err := app.FindFirstRecordByFilter("expenditure_kinds", "name = {:name}", dbx.Params{"name": "capital"})
		if err != nil {
			t.Fatal(err)
		}
		return kind.Id
	}

	t.Run("create saves the scope with its line breaks and spaces", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		t.Cleanup(app.Cleanup)
		body := scopeTestRequest(t, app, http.MethodPost, "/api/collections/purchase_orders/records", map[string]any{
			"uid":                      "rzr98oadsp9qc11",
			"date":                     "2024-09-01",
			"division":                 "vccd5fo56ctbigh",
			"description":              "test purchase order",
			"scope_of_services":        scopeFixtureText,
			"payment_type":             "Expense",
			"total":                    1234.56,
			"vendor":                   "2zqxtsmymf670ha",
			"approver":                 "etysnrlup2f6bak",
			"priority_second_approver": "6bq4j0eb26631dy",
			"status":                   "Unapproved",
			"type":                     "One-Time",
			"kind":                     capitalKindID(t, app),
		}, owner, http.StatusOK)
		var created struct{ ID string }
		if err := json.Unmarshal([]byte(body), &created); err != nil {
			t.Fatal(err)
		}
		if got := scopeTestPOScope(t, app, created.ID); got != scopeFixtureText {
			t.Fatalf("scope_of_services = %q, want %q", got, scopeFixtureText)
		}
	})

	t.Run("create without a scope leaves it blank", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		t.Cleanup(app.Cleanup)
		body := scopeTestRequest(t, app, http.MethodPost, "/api/collections/purchase_orders/records", map[string]any{
			"uid":                      "rzr98oadsp9qc11",
			"date":                     "2024-09-01",
			"division":                 "vccd5fo56ctbigh",
			"description":              "test purchase order",
			"payment_type":             "Expense",
			"total":                    1234.56,
			"vendor":                   "2zqxtsmymf670ha",
			"approver":                 "etysnrlup2f6bak",
			"priority_second_approver": "6bq4j0eb26631dy",
			"status":                   "Unapproved",
			"type":                     "One-Time",
			"kind":                     capitalKindID(t, app),
		}, owner, http.StatusOK)
		if !strings.Contains(body, `"scope_of_services":""`) {
			t.Fatalf("want a blank scope, got %s", body)
		}
	})

	t.Run("update saves a new scope and refuses one over 5000 characters", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		t.Cleanup(app.Cleanup)
		path := "/api/collections/purchase_orders/records/gal6e5la2fa4rpn"
		scopeTestRequest(t, app, http.MethodPatch, path, map[string]any{"scope_of_services": scopeFixtureText}, author, http.StatusOK)
		if got := scopeTestPOScope(t, app, "gal6e5la2fa4rpn"); got != scopeFixtureText {
			t.Fatalf("scope_of_services = %q, want %q", got, scopeFixtureText)
		}

		body := scopeTestRequest(t, app, http.MethodPatch, path, map[string]any{"scope_of_services": strings.Repeat("x", 5001)}, author, http.StatusBadRequest)
		if !strings.Contains(body, `"scope_of_services":{"code":"validation_max_text_constraint"`) {
			t.Fatalf("want a length error on scope_of_services, got %s", body)
		}
		if got := scopeTestPOScope(t, app, "gal6e5la2fa4rpn"); got != scopeFixtureText {
			t.Fatalf("a refused update changed the scope to %q", got)
		}

		scopeTestRequest(t, app, http.MethodPatch, path, map[string]any{"scope_of_services": ""}, author, http.StatusOK)
		if got := scopeTestPOScope(t, app, "gal6e5la2fa4rpn"); got != "" {
			t.Fatalf("scope_of_services = %q, want it cleared", got)
		}
	})

	t.Run("the visible PO returns the scope, and the list leaves it out", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		t.Cleanup(app.Cleanup)
		// Any signed-in user can see an Active PO, so the details and print
		// pages of another user's PO get the scope too.
		body := scopeTestRequest(t, app, http.MethodGet, "/api/purchase_orders/visible/poscope00000001", nil, author, http.StatusOK)
		var row struct {
			ScopeOfServices string `json:"scope_of_services"`
		}
		if err := json.Unmarshal([]byte(body), &row); err != nil {
			t.Fatal(err)
		}
		if row.ScopeOfServices != scopeFixtureText {
			t.Fatalf("scope_of_services = %q, want %q", row.ScopeOfServices, scopeFixtureText)
		}

		list := scopeTestRequest(t, app, http.MethodGet, "/api/purchase_orders/visible?scope=active", nil, author, http.StatusOK)
		if !strings.Contains(list, `"poscope00000001"`) {
			t.Fatalf("the active list must include the fixture PO: %s", list)
		}
		if strings.Contains(list, "scope_of_services") {
			t.Fatal("the PO list must not carry the scope of services")
		}
	})

	t.Run("a child PO must have its parent's scope", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		t.Cleanup(app.Cleanup)
		child := func(scope string) map[string]any {
			return map[string]any{
				"parent_po":                "poscope00000002",
				"uid":                      "rzr98oadsp9qc11",
				"date":                     "2024-09-01",
				"division":                 "vccd5fo56ctbigh",
				"description":              "Cumulative parent with a scope of services",
				"scope_of_services":        scope,
				"payment_type":             "OnAccount",
				"total":                    1234.56,
				"vendor":                   "mmgxrnn144767x7",
				"approver":                 "etysnrlup2f6bak",
				"priority_second_approver": "6bq4j0eb26631dy",
				"status":                   "Unapproved",
				"type":                     "One-Time",
				"job":                      "cjf0kt0defhq480",
				"category":                 "t5nmdl188gtlhz0",
				"kind":                     "prj0kind0000001",
			}
		}
		for _, scope := range []string{"", "a different scope"} {
			body := scopeTestRequest(t, app, http.MethodPost, "/api/collections/purchase_orders/records", child(scope), owner, http.StatusBadRequest)
			if !strings.Contains(body, `"scope_of_services":{"code":"value_mismatch"`) {
				t.Fatalf("scope %q: want value_mismatch on scope_of_services, got %s", scope, body)
			}
		}
		body := scopeTestRequest(t, app, http.MethodPost, "/api/collections/purchase_orders/records", child(scopeFixtureText), owner, http.StatusOK)
		var created struct{ ID string }
		if err := json.Unmarshal([]byte(body), &created); err != nil {
			t.Fatal(err)
		}
		if got := scopeTestPOScope(t, app, created.ID); got != scopeFixtureText {
			t.Fatalf("child scope_of_services = %q, want the parent's", got)
		}
	})
}
