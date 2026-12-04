package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"tybalt/internal/testutils"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

// Division proposal fixtures (issue 226), in job_division_proposals.csv:
// job 26-9911 (jdpactive000001) is Active and job 26-9912 (jdpclosed000001)
// is Closed. Both have only division MD, Tier Two as manager and Tier TwoB as
// alternate manager. No Claims has an open proposal for division E on each.
// Tester Time's proposal for CI on 26-9911 was declined by Horace Silver,
// who holds the job claim (procurement).
const (
	dpActiveJob     = "jdpactive000001"
	dpClosedJob     = "jdpclosed000001"
	dpOpenProposal  = "jdpopen00000001"
	dpClosedOpen    = "jdpopenclosed01"
	dpDeclined      = "jdpdeclined0001"
	dpDivisionMD    = "fy4i9poneukvq9u"
	dpDivisionE     = "2n7htnnf4bokbnh"
	dpDivisionCI    = "vccd5fo56ctbigh"
	dpDivisionIM    = "2rrfy6m2c8hazjy" // inactive
	dpManager       = "tier2@poapprover.com"
	dpAlternate     = "tier2b@poapprover.com"
	dpProcurement   = "author@soup.com"
	dpProposer      = "time@test.com"
	dpOtherProposer = "noclaims@example.com"
)

func newDivisionProposalTestApp(t *testing.T) *tests.TestApp {
	t.Helper()
	app := testutils.SetupTestApp(t)
	t.Cleanup(app.Cleanup)
	return app
}

// divisionProposalRequest sends a request and returns its decoded body,
// whatever its status.
func divisionProposalRequest(t *testing.T, app *tests.TestApp, method, path, email string, body any, status int) map[string]any {
	t.Helper()
	response := performJSONRequest(t, app, method, path, workflowToken(t, app, email), body)
	mustStatus(t, response, status)
	result := map[string]any{}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode %s: %v; body=%s", path, err, response.Body.String())
	}
	return result
}

// refusal returns the code and message of a refused request.
func refusal(t *testing.T, body map[string]any) (string, string, map[string]any) {
	t.Helper()
	data, _ := body["data"].(map[string]any)
	proposal, _ := data["proposal"].(map[string]any)
	if proposal == nil {
		t.Fatalf("no proposal error in %#v", body)
	}
	extra, _ := proposal["data"].(map[string]any)
	return proposal["code"].(string), proposal["message"].(string), extra
}

func divisionOnJobCount(t *testing.T, app *tests.TestApp, job, division string) int {
	t.Helper()
	rows, err := app.FindRecordsByFilter("job_time_allocations", "job={:job} && division={:division}", "", 0, 0, dbx.Params{"job": job, "division": division})
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.GetFloat("hours") != 0 {
			t.Fatalf("added division has %v hours", row.GetFloat("hours"))
		}
	}
	return len(rows)
}

func proposalExists(t *testing.T, app *tests.TestApp, id string) bool {
	t.Helper()
	_, err := app.FindRecordById("job_division_proposals", id)
	return err == nil
}

func TestDivisionProposalProposeEmailsManagersOnly(t *testing.T) {
	app := newDivisionProposalTestApp(t)
	before := len(app.TestMailer.Messages())

	// CI was declined before; a declined division can be proposed again.
	body := divisionProposalRequest(t, app, http.MethodPost, "/api/division_proposals", dpProposer,
		map[string]any{"job": dpActiveJob, "division": dpDivisionCI}, http.StatusOK)
	if body["result"] != "proposed" {
		t.Fatalf("result = %v", body["result"])
	}
	proposal := body["proposal"].(map[string]any)
	if proposal["status"] != "Open" || proposal["proposer_name"] != "Tester Time" || proposal["can_decide"] != false {
		t.Fatalf("proposal = %#v", proposal)
	}
	if divisionOnJobCount(t, app, dpActiveJob, dpDivisionCI) != 0 {
		t.Fatal("a proposal added the division")
	}

	text := "Hello %s,\n\nTester Time has asked for division CI (Information Technology) to be added to job 26-9911. Until it is added, they cannot record time, expenses or purchase orders on this job with that division.\n\nJob: 26-9911\nDescription: Division proposal fixture\n\nAccept or decline the proposal here:\n\n%%s"
	// Procurement (Horace Silver) is never emailed.
	expectWorkflowEmails(t, app, before,
		workflowEmail{dpManager, "Division proposed: CI on job 26-9911", fmt.Sprintf(text, "Tier Two"), "/jobs/" + dpActiveJob + "/details"},
		workflowEmail{dpAlternate, "Division proposed: CI on job 26-9911", fmt.Sprintf(text, "Tier TwoB"), "/jobs/" + dpActiveJob + "/details"},
	)

	// A second proposal for the same division is refused with the first.
	body = divisionProposalRequest(t, app, http.MethodPost, "/api/division_proposals", dpOtherProposer,
		map[string]any{"job": dpActiveJob, "division": dpDivisionCI}, http.StatusConflict)
	code, message, open := refusal(t, body)
	want := "Tester Time has asked for division CI to be added to job 26-9911. It is waiting for Tier Two, Tier TwoB or someone in procurement."
	if code != "proposal_open" || message != want || open["id"] != proposal["id"] {
		t.Fatalf("second proposal: %s %q %#v", code, message, open)
	}
}

func TestDivisionProposalRefusals(t *testing.T) {
	app := newDivisionProposalTestApp(t)
	for _, tc := range []struct {
		name, job, division string
		status              int
		code, message       string
	}{
		{"open", dpActiveJob, dpDivisionE, http.StatusConflict, "proposal_open",
			"No Claims has asked for division E to be added to job 26-9911. It is waiting for Tier Two, Tier TwoB or someone in procurement."},
		{"on_job", dpActiveJob, dpDivisionMD, http.StatusBadRequest, "division_on_job", "Division MD is already on job 26-9911. Save your entry again."},
		{"inactive", dpActiveJob, dpDivisionIM, http.StatusBadRequest, "division_inactive", "Division IM is inactive."},
		{"closed", dpClosedJob, dpDivisionCI, http.StatusBadRequest, "job_closed", "Job 26-9912 is closed, so no division can be added to it."},
		{"missing_job", "missingjob00000", dpDivisionCI, http.StatusNotFound, "job_not_found", "The job was not found."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, err := app.CountRecords("job_division_proposals")
			if err != nil {
				t.Fatal(err)
			}
			body := divisionProposalRequest(t, app, http.MethodPost, "/api/division_proposals", dpProposer,
				map[string]any{"job": tc.job, "division": tc.division}, tc.status)
			if code, message, _ := refusal(t, body); code != tc.code || message != tc.message {
				t.Fatalf("got %s %q", code, message)
			}
			if after, _ := app.CountRecords("job_division_proposals"); after != before {
				t.Fatal("a refused proposal was saved")
			}
		})
	}
}

// A user who can decide adds the division at once. An open proposal for it is
// settled as accepted, and its proposer is told.
func TestDivisionProposalDeciderAddsDivision(t *testing.T) {
	app := newDivisionProposalTestApp(t)
	before := len(app.TestMailer.Messages())

	body := divisionProposalRequest(t, app, http.MethodPost, "/api/division_proposals", dpProcurement,
		map[string]any{"job": dpActiveJob, "division": dpDivisionCI}, http.StatusOK)
	if body["result"] != "added" || divisionOnJobCount(t, app, dpActiveJob, dpDivisionCI) != 1 {
		t.Fatalf("procurement add: %#v", body)
	}
	expectWorkflowEmails(t, app, before)
	if count, _ := app.CountRecords("job_division_proposals", dbx.HashExp{"job": dpActiveJob, "division": dpDivisionCI, "status": "Open"}); count != 0 {
		t.Fatal("procurement add made a proposal")
	}

	body = divisionProposalRequest(t, app, http.MethodPost, "/api/division_proposals", dpManager,
		map[string]any{"job": dpActiveJob, "division": dpDivisionE}, http.StatusOK)
	if body["result"] != "added" || divisionOnJobCount(t, app, dpActiveJob, dpDivisionE) != 1 || proposalExists(t, app, dpOpenProposal) {
		t.Fatalf("manager add: %#v", body)
	}
	expectWorkflowEmails(t, app, before, workflowEmail{dpOtherProposer, "Division added: E on job 26-9911",
		"Hello No Claims,\n\nTier Two added division E (Earth and Environmental Engineering (Group)) to job 26-9911, as you proposed. You can now save your entry again.\n\nView the job here:\n\n%s",
		"/jobs/" + dpActiveJob + "/details"})
}

func TestDivisionProposalAccept(t *testing.T) {
	app := newDivisionProposalTestApp(t)
	path := "/api/division_proposals/" + dpOpenProposal + "/accept"

	body := divisionProposalRequest(t, app, http.MethodPost, path, dpProposer, nil, http.StatusForbidden)
	if code, _, _ := refusal(t, body); code != "not_a_decider" {
		t.Fatalf("non-decider: %s", code)
	}
	if !proposalExists(t, app, dpOpenProposal) || divisionOnJobCount(t, app, dpActiveJob, dpDivisionE) != 0 {
		t.Fatal("a refused accept changed the job")
	}

	before := len(app.TestMailer.Messages())
	divisionProposalRequest(t, app, http.MethodPost, path, dpProcurement, nil, http.StatusOK)
	if proposalExists(t, app, dpOpenProposal) || divisionOnJobCount(t, app, dpActiveJob, dpDivisionE) != 1 {
		t.Fatal("accept did not add the division and delete the proposal")
	}
	job, err := app.FindRecordById("jobs", dpActiveJob)
	if err != nil || job.GetBool("_imported") {
		t.Fatal("accept did not mark the job for writeback")
	}
	expectWorkflowEmails(t, app, before, workflowEmail{dpOtherProposer, "Division added: E on job 26-9911",
		"Hello No Claims,\n\nHorace Silver added division E (Earth and Environmental Engineering (Group)) to job 26-9911, as you proposed. You can now save your entry again.\n\nView the job here:\n\n%s",
		"/jobs/" + dpActiveJob + "/details"})

	// The first decider settles it; a second action fails cleanly.
	for _, action := range []string{"accept", "decline"} {
		body = divisionProposalRequest(t, app, http.MethodPost, "/api/division_proposals/"+dpOpenProposal+"/"+action, dpManager,
			map[string]any{"reason": "late"}, http.StatusNotFound)
		if code, _, _ := refusal(t, body); code != "proposal_settled" {
			t.Fatalf("second %s: %s", action, code)
		}
	}
	if divisionOnJobCount(t, app, dpActiveJob, dpDivisionE) != 1 {
		t.Fatal("a second accept added the division again")
	}
}

func TestDivisionProposalAcceptRefusedOnClosedJob(t *testing.T) {
	app := newDivisionProposalTestApp(t)
	body := divisionProposalRequest(t, app, http.MethodPost, "/api/division_proposals/"+dpClosedOpen+"/accept", dpManager, nil, http.StatusBadRequest)
	if code, message, _ := refusal(t, body); code != "job_closed" || message != "Job 26-9912 is closed, so no division can be added to it. Decline the proposal instead." {
		t.Fatalf("got %s %q", code, message)
	}
	if !proposalExists(t, app, dpClosedOpen) || divisionOnJobCount(t, app, dpClosedJob, dpDivisionE) != 0 {
		t.Fatal("a refused accept changed the job")
	}
	// Closing a job leaves its proposals for a decider to decline.
	divisionProposalRequest(t, app, http.MethodPost, "/api/division_proposals/"+dpClosedOpen+"/decline", dpAlternate,
		map[string]any{"reason": "The job is closed"}, http.StatusOK)
}

func TestDivisionProposalDecline(t *testing.T) {
	app := newDivisionProposalTestApp(t)
	path := "/api/division_proposals/" + dpOpenProposal + "/decline"

	body := divisionProposalRequest(t, app, http.MethodPost, path, dpAlternate, map[string]any{"reason": "  "}, http.StatusBadRequest)
	if code, _, _ := refusal(t, body); code != "reason_required" {
		t.Fatalf("blank reason: %s", code)
	}
	divisionProposalRequest(t, app, http.MethodPost, path, dpProposer, map[string]any{"reason": "no"}, http.StatusForbidden)

	before := len(app.TestMailer.Messages())
	divisionProposalRequest(t, app, http.MethodPost, path, dpAlternate, map[string]any{"reason": " Use MD on this job "}, http.StatusOK)
	proposal, err := app.FindRecordById("job_division_proposals", dpOpenProposal)
	if err != nil {
		t.Fatal("a declined proposal was not kept")
	}
	if proposal.GetString("status") != "Declined" || proposal.GetString("decider") != "t4g84hfvkt1v9j3" ||
		proposal.GetDateTime("decided").IsZero() || proposal.GetString("decline_reason") != "Use MD on this job" {
		t.Fatalf("declined proposal = %#v", proposal.PublicExport())
	}
	if divisionOnJobCount(t, app, dpActiveJob, dpDivisionE) != 0 {
		t.Fatal("decline added the division")
	}
	expectWorkflowEmails(t, app, before, workflowEmail{dpOtherProposer, "Division declined: E on job 26-9911",
		"Hello No Claims,\n\nTier TwoB declined your proposal to add division E (Earth and Environmental Engineering (Group)) to job 26-9911 for the following reason:\n\nUse MD on this job\n\nView your declined proposals here:\n\n%s",
		"/division-proposals?status=declined"})

	for _, action := range []string{"accept", "decline"} {
		body = divisionProposalRequest(t, app, http.MethodPost, "/api/division_proposals/"+dpOpenProposal+"/"+action, dpManager,
			map[string]any{"reason": "again"}, http.StatusConflict)
		if code, _, _ := refusal(t, body); code != "proposal_declined" {
			t.Fatalf("%s after decline: %s", action, code)
		}
	}
	// The declined division can be proposed again.
	divisionProposalRequest(t, app, http.MethodPost, "/api/division_proposals", dpOtherProposer,
		map[string]any{"job": dpActiveJob, "division": dpDivisionE}, http.StatusOK)
}

// Adding a division in the job editor settles its open proposal as accepted.
func TestDivisionProposalSettledByJobEditor(t *testing.T) {
	app := newDivisionProposalTestApp(t)
	before := len(app.TestMailer.Messages())
	clientSetupJSON(t, app, http.MethodPut, "/api/jobs/"+dpActiveJob, dpProcurement,
		allocationBody(allocationRow(dpDivisionMD, 0), allocationRow(dpDivisionE, 0)), http.StatusOK)
	if proposalExists(t, app, dpOpenProposal) || divisionOnJobCount(t, app, dpActiveJob, dpDivisionE) != 1 {
		t.Fatal("the job editor did not settle the proposal")
	}
	if !proposalExists(t, app, dpDeclined) {
		t.Fatal("the job editor removed a declined proposal")
	}
	expectWorkflowEmails(t, app, before, workflowEmail{dpOtherProposer, "Division added: E on job 26-9911",
		"Hello No Claims,\n\nHorace Silver added division E (Earth and Environmental Engineering (Group)) to job 26-9911, as you proposed. You can now save your entry again.\n\nView the job here:\n\n%s",
		"/jobs/" + dpActiveJob + "/details"})
}

func TestDivisionProposalLists(t *testing.T) {
	app := newDivisionProposalTestApp(t)
	find := func(items []any, id string) map[string]any {
		for _, item := range items {
			if row := item.(map[string]any); row["id"] == id {
				return row
			}
		}
		t.Fatalf("%s not listed", id)
		return nil
	}

	open := divisionProposalRequest(t, app, http.MethodGet, "/api/division_proposals", dpProposer, nil, http.StatusOK)["items"].([]any)
	if len(open) != 2 {
		t.Fatalf("open items = %d", len(open))
	}
	row := find(open, dpOpenProposal)
	if row["can_decide"] != false || row["proposer_name"] != "No Claims" || row["job_number"] != "26-9911" || row["division_code"] != "E" {
		t.Fatalf("open row = %#v", row)
	}
	if deciders := row["deciders"].([]any); len(deciders) != 2 || deciders[0] != "Tier Two" || deciders[1] != "Tier TwoB" {
		t.Fatalf("deciders = %#v", deciders)
	}
	for _, email := range []string{dpProcurement, dpManager} {
		items := divisionProposalRequest(t, app, http.MethodGet, "/api/division_proposals?status=open", email, nil, http.StatusOK)["items"].([]any)
		if find(items, dpOpenProposal)["can_decide"] != true {
			t.Fatalf("%s cannot decide", email)
		}
	}

	declined := divisionProposalRequest(t, app, http.MethodGet, "/api/division_proposals?status=declined", dpOtherProposer, nil, http.StatusOK)["items"].([]any)
	row = find(declined, dpDeclined)
	if len(declined) != 1 || row["decider_name"] != "Horace Silver" || row["decline_reason"] != "Use MD for this work" || row["message"] != "" {
		t.Fatalf("declined = %#v", declined)
	}
	divisionProposalRequest(t, app, http.MethodGet, "/api/division_proposals?status=accepted", dpProposer, nil, http.StatusBadRequest)

	check := divisionProposalRequest(t, app, http.MethodGet, "/api/division_proposals/check?job="+dpActiveJob+"&division="+dpDivisionE, dpProposer, nil, http.StatusOK)
	if check["can_decide"] != false || check["on_job"] != false || check["open"].(map[string]any)["id"] != dpOpenProposal {
		t.Fatalf("check = %#v", check)
	}
	check = divisionProposalRequest(t, app, http.MethodGet, "/api/division_proposals/check?job="+dpActiveJob+"&division="+dpDivisionCI, dpManager, nil, http.StatusOK)
	if check["can_decide"] != true || check["open"] != nil {
		t.Fatalf("check = %#v", check)
	}

	forJob := divisionProposalRequest(t, app, http.MethodGet, "/api/division_proposals/for_job?job="+dpActiveJob, dpProposer, nil, http.StatusOK)
	if forJob["can_decide"] != false || forJob["can_add"] != true || len(forJob["items"].([]any)) != 1 {
		t.Fatalf("for_job = %#v", forJob)
	}
	for _, item := range forJob["divisions"].([]any) {
		switch item.(map[string]any)["id"] {
		case dpDivisionMD, dpDivisionE, dpDivisionIM:
			t.Fatalf("for_job offers %v", item)
		}
	}
	closed := divisionProposalRequest(t, app, http.MethodGet, "/api/division_proposals/for_job?job="+dpClosedJob, dpManager, nil, http.StatusOK)
	if closed["can_decide"] != true || closed["can_add"] != false || len(closed["divisions"].([]any)) != 0 || len(closed["items"].([]any)) != 1 {
		t.Fatalf("closed for_job = %#v", closed)
	}
}

// Every signed-in user reads proposals through the API; only the routes write.
func TestDivisionProposalCollectionRules(t *testing.T) {
	app := newDivisionProposalTestApp(t)
	list := clientSetupJSON(t, app, http.MethodGet, "/api/collections/job_division_proposals/records", dpProposer, nil, http.StatusOK)
	if list["totalItems"] != float64(3) {
		t.Fatalf("list = %#v", list)
	}
	path := "/api/collections/job_division_proposals/records"
	mustStatus(t, performJSONRequest(t, app, http.MethodPost, path, workflowToken(t, app, dpProcurement),
		map[string]any{"job": dpActiveJob, "division": dpDivisionCI, "proposer": "f2j5a8vk006baub", "status": "Open"}), http.StatusForbidden)
	mustStatus(t, performJSONRequest(t, app, http.MethodPatch, path+"/"+dpOpenProposal, workflowToken(t, app, dpProcurement),
		map[string]any{"status": "Declined"}), http.StatusForbidden)
	mustStatus(t, performJSONRequest(t, app, http.MethodDelete, path+"/"+dpOpenProposal, workflowToken(t, app, dpProcurement), nil), http.StatusForbidden)
}

// The partial unique index allows one open proposal for a job and division.
func TestDivisionProposalOpenIndex(t *testing.T) {
	app := newDivisionProposalTestApp(t)
	collection, err := app.FindCollectionByNameOrId("job_division_proposals")
	if err != nil {
		t.Fatal(err)
	}
	save := func(division, status string) error {
		r := core.NewRecord(collection)
		r.Set("job", dpActiveJob)
		r.Set("division", division)
		r.Set("proposer", "rzr98oadsp9qc11")
		r.Set("status", status)
		return app.Save(r)
	}
	if err := save(dpDivisionE, "Open"); err == nil {
		t.Fatal("a second open proposal was saved")
	}
	if err := save(dpDivisionCI, "Declined"); err != nil {
		t.Fatalf("a second declined proposal was refused: %v", err)
	}
}

func TestDivisionProposalKeepsUsers(t *testing.T) {
	app := newDivisionProposalTestApp(t)
	// No Claims proposed. Tier TwoB, who is in no project authorization
	// record, declines a proposal here and is then kept as its decider.
	divisionProposalRequest(t, app, http.MethodPost, "/api/division_proposals/"+dpClosedOpen+"/decline", dpAlternate,
		map[string]any{"reason": "The job is closed"}, http.StatusOK)
	for _, id := range []string{"4ssj9f1yg250o9y", "t4g84hfvkt1v9j3"} {
		user, err := app.FindRecordById("users", id)
		if err != nil {
			t.Fatal(err)
		}
		if err := app.Delete(user); err == nil || !strings.Contains(err.Error(), "user identity is retained in division proposals") {
			t.Fatalf("delete of %s: %v", id, err)
		}
	}
}

// A job editor form that loaded before a proposal was accepted cannot remove
// the accepted division: its save replaces the whole list, so it is refused
// when the stored divisions differ from the divisions it loaded.
func TestDivisionProposalSurvivesStaleJobEditorSave(t *testing.T) {
	app := newDivisionProposalTestApp(t)
	// The manager's form loaded with MD only. Then procurement accepts E.
	divisionProposalRequest(t, app, http.MethodPost, "/api/division_proposals/"+dpOpenProposal+"/accept", dpProcurement, nil, http.StatusOK)

	save := func(loaded []string, status int, divisions ...string) map[string]any {
		rows := []map[string]any{}
		for _, division := range divisions {
			rows = append(rows, map[string]any{"division": division})
		}
		return divisionProposalRequest(t, app, http.MethodPut, "/api/jobs/"+dpActiveJob, dpManager,
			map[string]any{"allocations": rows, "loaded_divisions": loaded}, status)
	}

	// The old form adds CI to what it loaded; its list has no E.
	body := save([]string{dpDivisionMD}, http.StatusConflict, dpDivisionMD, dpDivisionCI)
	data, _ := body["data"].(map[string]any)
	field, _ := data["allocations"].(map[string]any)
	if field["code"] != "divisions_changed" {
		t.Fatalf("stale save: %#v", body)
	}
	if divisionOnJobCount(t, app, dpActiveJob, dpDivisionE) != 1 || divisionOnJobCount(t, app, dpActiveJob, dpDivisionCI) != 0 {
		t.Fatal("a refused stale save changed the divisions")
	}

	// A stale form that asks for what is already stored changes nothing and passes.
	save([]string{dpDivisionMD}, http.StatusOK, dpDivisionMD, dpDivisionE)

	// The reloaded form saves, in any order of the loaded list.
	save([]string{dpDivisionE, dpDivisionMD}, http.StatusOK, dpDivisionMD, dpDivisionE, dpDivisionCI)
	if divisionOnJobCount(t, app, dpActiveJob, dpDivisionE) != 1 || divisionOnJobCount(t, app, dpActiveJob, dpDivisionCI) != 1 {
		t.Fatal("a current save did not change the divisions")
	}
}
