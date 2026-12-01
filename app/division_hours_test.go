package main

import (
	"net/http"
	"testing"

	"tybalt/internal/testutils"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/tests"
)

// Issue #219 hides division hours. Turbo no longer takes hours on a job or a
// project request: a division already on the record keeps its stored hours,
// and a new division gets 0. The checks on time, POs and expenses ask only
// whether the division is on the job, so a division with 0 hours counts.

// divisionHours returns the stored hours of each division row of a job or a
// request, by division id, with the row id, so a test can see that a kept
// row was not replaced.
func divisionHours(t *testing.T, app *tests.TestApp, collection, field, owner string) map[string][2]any {
	t.Helper()
	rows, err := app.FindRecordsByFilter(collection, field+"={:owner}", "", 0, 0, dbx.Params{"owner": owner})
	if err != nil {
		t.Fatal(err)
	}
	result := map[string][2]any{}
	for _, row := range rows {
		result[row.GetString("division")] = [2]any{row.Id, row.GetFloat("hours")}
	}
	return result
}

func TestJobSaveKeepsStoredDivisionHours(t *testing.T) {
	// cjf0kt0defhq480 has CI (vccd5fo56ctbigh) with 10 hours in the CSV
	// fixture, row 3ow5t15le0ajqz9. author@soup.com holds the job claim.
	app := setupJobsWithBillingFixtures(t)
	defer app.Cleanup()
	const jobID = "cjf0kt0defhq480"
	// A full job save that sends other hours for CI and adds MD with hours.
	clientSetupJSON(t, app, http.MethodPut, "/api/jobs/"+jobID, "author@soup.com", map[string]any{
		"job":         map[string]any{"description": "Division hours test"},
		"allocations": []map[string]any{{"division": "vccd5fo56ctbigh", "hours": 99}, {"division": "fy4i9poneukvq9u", "hours": 5}},
	}, http.StatusOK)
	got := divisionHours(t, app, "job_time_allocations", "job", jobID)
	if len(got) != 2 || got["vccd5fo56ctbigh"] != [2]any{"3ow5t15le0ajqz9", float64(10)} {
		t.Fatalf("the save changed the stored CI row: %#v", got)
	}
	if got["fy4i9poneukvq9u"][1] != float64(0) {
		t.Fatalf("a new division saved %v hours, want 0", got["fy4i9poneukvq9u"][1])
	}
	// Sending the same divisions with other hours changes nothing.
	before := divisionHours(t, app, "job_time_allocations", "job", jobID)
	clientSetupJSON(t, app, http.MethodPut, "/api/jobs/"+jobID, "author@soup.com", map[string]any{
		"job":         map[string]any{"description": "Division hours test again"},
		"allocations": []map[string]any{{"division": "fy4i9poneukvq9u", "hours": 7}, {"division": "vccd5fo56ctbigh"}},
	}, http.StatusOK)
	if after := divisionHours(t, app, "job_time_allocations", "job", jobID); len(after) != 2 || after["vccd5fo56ctbigh"] != before["vccd5fo56ctbigh"] || after["fy4i9poneukvq9u"] != before["fy4i9poneukvq9u"] {
		t.Fatalf("an unchanged division list replaced rows or hours: %#v, was %#v", after, before)
	}
	// Removing a division deletes only its row.
	clientSetupJSON(t, app, http.MethodPut, "/api/jobs/"+jobID, "author@soup.com", map[string]any{
		"job":         map[string]any{"description": "Division hours test removed"},
		"allocations": []map[string]any{{"division": "vccd5fo56ctbigh"}},
	}, http.StatusOK)
	if after := divisionHours(t, app, "job_time_allocations", "job", jobID); len(after) != 1 || after["vccd5fo56ctbigh"] != before["vccd5fo56ctbigh"] {
		t.Fatalf("removing MD changed the CI row: %#v", after)
	}
}

func TestJobCreateSavesZeroDivisionHours(t *testing.T) {
	app := testutils.SetupTestApp(t)
	defer app.Cleanup()
	// Build a new job from the pcactivedated01 CSV fixture, without seeding data.
	fixture, err := app.FindRecordById("jobs", "pcactivedated01")
	if err != nil {
		t.Fatal(err)
	}
	job := map[string]any{"project_value": fixture.GetFloat("project_value")}
	for _, field := range []string{"description", "client", "contact", "manager", "branch", "location", "project_award_date", "project_completion_date", "rate_sheet", "status"} {
		job[field] = fixture.GetString(field)
	}
	result := clientSetupJSON(t, app, http.MethodPost, "/api/jobs", "author@soup.com", map[string]any{
		"job":         job,
		"allocations": []map[string]any{{"division": "fy4i9poneukvq9u", "hours": 10}, {"division": "vccd5fo56ctbigh"}},
	}, http.StatusOK)
	jobID, _ := result["id"].(string)
	got := divisionHours(t, app, "job_time_allocations", "job", jobID)
	if len(got) != 2 || got["fy4i9poneukvq9u"][1] != float64(0) || got["vccd5fo56ctbigh"][1] != float64(0) {
		t.Fatalf("a new job saved division hours: %#v", got)
	}
}

func TestManagerDivisionSaveKeepsStoredHours(t *testing.T) {
	// pawflegacy00001 has MD (fy4i9poneukvq9u) with 10 hours in the CSV
	// fixture, row pawflegacyalloc. Its manager saves divisions only.
	app := newWorkflowTestApp(t, false)
	assignAllocationManager(t, app, "manager")
	clientSetupJSON(t, app, http.MethodPut, "/api/jobs/"+legacyWorkflowJob, allocationManagerEmail, allocationBody(allocationRow("fy4i9poneukvq9u", 99), allocationRow("vccd5fo56ctbigh", 7)), http.StatusOK)
	got := divisionHours(t, app, "job_time_allocations", "job", legacyWorkflowJob)
	if len(got) != 2 || got["fy4i9poneukvq9u"] != [2]any{"pawflegacyalloc", float64(10)} || got["vccd5fo56ctbigh"][1] != float64(0) {
		t.Fatalf("manager save did not keep stored hours and add 0: %#v", got)
	}
	// Hours that are fractional or negative are ignored, not refused.
	for _, hours := range []float64{1.5, -1} {
		clientSetupJSON(t, app, http.MethodPut, "/api/jobs/"+legacyWorkflowJob, allocationManagerEmail, allocationBody(allocationRow("fy4i9poneukvq9u", hours), allocationRow("vccd5fo56ctbigh", hours)), http.StatusOK)
		if after := divisionHours(t, app, "job_time_allocations", "job", legacyWorkflowJob); after["fy4i9poneukvq9u"] != got["fy4i9poneukvq9u"] || after["vccd5fo56ctbigh"] != got["vccd5fo56ctbigh"] {
			t.Fatalf("hours %v changed stored rows: %#v", hours, after)
		}
	}
}

func TestRequestDivisionsKeepStoredHoursThroughCreation(t *testing.T) {
	// parequest000001 is a CSV fixture draft by time@test.com with CB
	// (0vqgq5fktoen3rr) at 10 hours, row paallocation001. This test edits it
	// through the save API, then submits, approves and creates the job.
	app := newWorkflowTestApp(t, true)
	const id = "parequest000001"
	const creator = "time@test.com"
	clientSetupJSON(t, app, http.MethodPatch, "/api/job_requests/"+id, creator, map[string]any{
		"version":     1,
		"request":     map[string]any{},
		"allocations": []map[string]any{{"division": "0vqgq5fktoen3rr", "hours": 99}, {"division": "fy4i9poneukvq9u", "hours": 0.25}},
	}, http.StatusOK)
	got := divisionHours(t, app, "job_request_allocations", "request", id)
	if len(got) != 2 || got["0vqgq5fktoen3rr"] != [2]any{"paallocation001", float64(10)} || got["fy4i9poneukvq9u"][1] != float64(0) {
		t.Fatalf("request save did not keep stored hours and add 0: %#v", got)
	}
	clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+id+"/submit", creator, requestActionData(t, app, id), http.StatusOK)
	clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+id+"/approve", workflowApprover, requestActionData(t, app, id), http.StatusOK)
	result := clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+id+"/create", workflowAuthor, requestActionData(t, app, id), http.StatusOK)
	jobID, _ := result["job_id"].(string)
	job := divisionHours(t, app, "job_time_allocations", "job", jobID)
	if len(job) != 2 || job["0vqgq5fktoen3rr"][1] != float64(10) || job["fy4i9poneukvq9u"][1] != float64(0) {
		t.Fatalf("job creation did not copy the request's hours: %#v", job)
	}
}

// zerohoursalloc1 in the CSV fixture puts CI (vccd5fo56ctbigh) on
// test_job_w_rs with 0 hours.
func TestZeroHourDivisionPassesDivisionCheck(t *testing.T) {
	token, err := testutils.GenerateRecordToken("users", "time@test.com")
	if err != nil {
		t.Fatal(err)
	}
	app := testutils.SetupTestApp(t)
	defer app.Cleanup()
	kind, err := app.FindFirstRecordByFilter("expenditure_kinds", "name = {:name}", dbx.Params{"name": "project"})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, path string
		body       map[string]any
	}{
		{"time entry", "/api/collections/time_entries/records", map[string]any{
			"uid": "rzr98oadsp9qc11", "time_type": "sdyfl3q7j7ap849", "date": "2024-09-02", "division": "vccd5fo56ctbigh",
			"description": "time on a division with 0 hours", "hours": 1, "job": "test_job_w_rs", "role": "tbgoiwwwfj8cvju",
		}},
		{"purchase order", "/api/collections/purchase_orders/records", map[string]any{
			"uid": "rzr98oadsp9qc11", "date": "2024-09-01", "division": "vccd5fo56ctbigh", "description": "PO on a division with 0 hours",
			"payment_type": "Expense", "total": 123.45, "vendor": "2zqxtsmymf670ha", "approver": "etysnrlup2f6bak",
			"status": "Unapproved", "type": "One-Time", "job": "test_job_w_rs", "kind": kind.Id,
		}},
		{"expense", "/api/collections/expenses/records", map[string]any{
			"uid": "rzr98oadsp9qc11", "date": "2024-09-01", "division": "vccd5fo56ctbigh", "description": "allowance on a division with 0 hours",
			"payment_type": "Allowance", "allowance_types": []string{"Breakfast"}, "total": 0, "job": "test_job_w_rs", "kind": kind.Id,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := performJSONRequest(t, app, http.MethodPost, tc.path, token, tc.body)
			mustStatus(t, response, http.StatusOK)
		})
	}
}
