package main

import (
	"encoding/json"
	"net/http"
	"testing"

	"tybalt/internal/testutils"

	"github.com/pocketbase/pocketbase/tests"
)

// Deactivation of a rate sheet (POST /api/rate_sheets/{id}/deactivate). A
// sheet that a project request waiting for approval or job creation uses
// stays active, because that next step refuses an inactive sheet. Drafts,
// recalled and rejected requests are checked again at submission, so they
// don't stop it. The fixtures are rows of the seed CSV files
// (app/test_seed_data/data):
//   - rsdeactwait0001: active; rsdeactappr0001 (Awaiting approval) and
//     rsdeactdraft001 (Draft) use it
//   - rsdeactidle0001: active; rsdeactrecal001 (Recalled), rsdeactrejct001
//     (Rejected) and rsdeactdraft002 (Draft) use it
//
// rs_sheetb_r0 (active, nothing uses it) was seeded for other tests.
//
// Seeded users:
//   - invoice-job@example.com holds job, not admin
//   - noclaims@example.com holds no claims

const (
	rsDeactWaiting = "rsdeactwait0001"
	rsDeactIdle    = "rsdeactidle0001"
	rsDeactJobUser = "invoice-job@example.com"
)

type deactivateWaitingError struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    map[string]struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Count    int `json:"count"`
			Requests []struct {
				ID          string `json:"id"`
				Description string `json:"description"`
				Status      string `json:"status"`
			} `json:"requests"`
		} `json:"data"`
	} `json:"data"`
}

func deactivateRateSheet(t *testing.T, app *tests.TestApp, id, email string) (int, []byte) {
	t.Helper()
	response := performJSONRequest(t, app, http.MethodPost, "/api/rate_sheets/"+id+"/deactivate", workflowToken(t, app, email), nil)
	return response.Code, response.Body.Bytes()
}

func rateSheetActive(t *testing.T, app *tests.TestApp, id string) bool {
	t.Helper()
	return workflowRecord(t, app, "rate_sheets", id).GetBool("active")
}

func TestDeactivateRateSheet_BlockedByRequestAwaitingApproval(t *testing.T) {
	app := testutils.SetupTestApp(t)
	defer app.Cleanup()

	status, body := deactivateRateSheet(t, app, rsDeactWaiting, rsDeactJobUser)
	if status != http.StatusConflict {
		t.Fatalf("status %d, want %d; body=%s", status, http.StatusConflict, body)
	}
	if !rateSheetActive(t, app, rsDeactWaiting) {
		t.Fatal("a refused deactivation left the sheet inactive")
	}

	var got deactivateWaitingError
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	field, ok := got.Data["active"]
	if !ok {
		t.Fatalf("error has no active field: %s", body)
	}
	if got.Status != http.StatusConflict || got.Message == "" || field.Message != got.Message {
		t.Fatalf("unexpected error: %s", body)
	}
	if field.Code != "rate_sheet_requests_waiting" {
		t.Fatalf("code %q, want rate_sheet_requests_waiting", field.Code)
	}
	// Only the waiting request is named; the draft beside it is not.
	if field.Data.Count != 1 || len(field.Data.Requests) != 1 {
		t.Fatalf("want one waiting request, got %s", body)
	}
	request := field.Data.Requests[0]
	if request.ID != "rsdeactappr0001" || request.Status != "Awaiting approval" ||
		request.Description != "Rate sheet deactivate fixture: awaiting approval" {
		t.Fatalf("unexpected waiting request: %+v", request)
	}
}

// The test changes fixture data at run time: it moves the recalled request
// rsdeactrecal001 to Awaiting creation, the state after approval. A fixture
// row in that state would join the creation queue that other tests count.
func TestDeactivateRateSheet_BlockedByRequestAwaitingCreation(t *testing.T) {
	app := testutils.SetupTestApp(t)
	defer app.Cleanup()

	// Run-time change to fixture data: see the comment above.
	if _, err := app.DB().NewQuery("UPDATE job_requests SET status = 'Awaiting creation' WHERE id = 'rsdeactrecal001'").Execute(); err != nil {
		t.Fatal(err)
	}

	status, body := deactivateRateSheet(t, app, rsDeactIdle, rsDeactJobUser)
	if status != http.StatusConflict {
		t.Fatalf("status %d, want %d; body=%s", status, http.StatusConflict, body)
	}
	if !rateSheetActive(t, app, rsDeactIdle) {
		t.Fatal("a refused deactivation left the sheet inactive")
	}
	var got deactivateWaitingError
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	requests := got.Data["active"].Data.Requests
	if got.Data["active"].Data.Count != 1 || len(requests) != 1 ||
		requests[0].ID != "rsdeactrecal001" || requests[0].Status != "Awaiting creation" {
		t.Fatalf("want rsdeactrecal001 awaiting creation, got %s", body)
	}
}

func TestDeactivateRateSheet_AllowedWithOnlyDraftRecalledAndRejectedRequests(t *testing.T) {
	app := testutils.SetupTestApp(t)
	defer app.Cleanup()

	status, body := deactivateRateSheet(t, app, rsDeactIdle, rsDeactJobUser)
	if status != http.StatusOK {
		t.Fatalf("status %d, want %d; body=%s", status, http.StatusOK, body)
	}
	if rateSheetActive(t, app, rsDeactIdle) {
		t.Fatal("the sheet is still active")
	}
	var got map[string]any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if got["message"] != "rate sheet deactivated" || got["active"] != false || got["id"] != rsDeactIdle {
		t.Fatalf("unexpected response: %s", body)
	}

	// Again: the sheet is already inactive, which is not an error.
	status, body = deactivateRateSheet(t, app, rsDeactIdle, rsDeactJobUser)
	if status != http.StatusOK {
		t.Fatalf("second deactivation: status %d; body=%s", status, body)
	}
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if got["message"] != "rate sheet is already inactive" {
		t.Fatalf("unexpected response: %s", body)
	}
}

func TestDeactivateRateSheet_AllowedWhenNoRequestUsesIt(t *testing.T) {
	app := testutils.SetupTestApp(t)
	defer app.Cleanup()

	status, body := deactivateRateSheet(t, app, "rs_sheetb_r0", rsDeactJobUser)
	if status != http.StatusOK {
		t.Fatalf("status %d, want %d; body=%s", status, http.StatusOK, body)
	}
	if rateSheetActive(t, app, "rs_sheetb_r0") {
		t.Fatal("the sheet is still active")
	}
}

func TestDeactivateRateSheet_NeedsJobClaim(t *testing.T) {
	app := testutils.SetupTestApp(t)
	defer app.Cleanup()

	status, body := deactivateRateSheet(t, app, rsDeactIdle, "noclaims@example.com")
	if status != http.StatusForbidden {
		t.Fatalf("status %d, want %d; body=%s", status, http.StatusForbidden, body)
	}
	if !rateSheetActive(t, app, rsDeactIdle) {
		t.Fatal("a refused deactivation left the sheet inactive")
	}
}

func TestDeactivateRateSheet_NotFound(t *testing.T) {
	app := testutils.SetupTestApp(t)
	defer app.Cleanup()

	status, body := deactivateRateSheet(t, app, "rsnosuchsheet01", rsDeactJobUser)
	if status != http.StatusNotFound {
		t.Fatalf("status %d, want %d; body=%s", status, http.StatusNotFound, body)
	}
}
