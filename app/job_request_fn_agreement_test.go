package main

import (
	"net/http"
	"testing"
	"time"
	"tybalt/routes"
	"tybalt/utilities"

	"github.com/pocketbase/pocketbase/tests"
)

// Issue 220 moves the First Nations agreement answer from the requester to the
// approver. These tests use the fixture draft parequest000001: its creator,
// time@test.com, holds neither job nor project_authorization; its selected
// approver is tier2@poapprover.com (workflowApprover); author@soup.com
// (workflowAuthor) holds job and creates the job. Its attachment is
// paattachment001. The fixture still holds the requester's answer No, as a
// draft did before the migration of issue 220; the approval replaces it.
const fnRequest = "parequest000001"
const fnRequester = "time@test.com"

// fnAction is the approve or create body with the given First Nations answer.
// An empty answer leaves the field out of the body.
func fnAction(t *testing.T, app *tests.TestApp, answer string) map[string]any {
	t.Helper()
	data := requestActionData(t, app, fnRequest)
	delete(data, "fn_agreement_answer")
	if answer != "" {
		data["fn_agreement_answer"] = answer
	}
	return data
}

func submitFnRequest(t *testing.T, app *tests.TestApp) {
	t.Helper()
	clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+fnRequest+"/submit", fnRequester, requestActionData(t, app, fnRequest), http.StatusOK)
}

// fnRecorded checks the request's answer and the attachment's who and when.
func fnRecorded(t *testing.T, app *tests.TestApp, answer, setBy string) {
	t.Helper()
	r := workflowRecord(t, app, "job_requests", fnRequest)
	a := workflowRecord(t, app, "job_attachments", "paattachment001")
	if got := r.GetString("fn_agreement_answer"); got != answer {
		t.Fatalf("answer = %q, want %q", got, answer)
	}
	if got := a.GetString("fn_agreement_set_by"); got != setBy {
		t.Fatalf("fn_agreement_set_by = %q, want %q", got, setBy)
	}
	if (setBy == "") != a.GetDateTime("fn_agreement_set").IsZero() {
		t.Fatalf("fn_agreement_set = %q with set_by %q", a.GetString("fn_agreement_set"), setBy)
	}
}

func userID(t *testing.T, app *tests.TestApp, email string) string {
	t.Helper()
	user, err := app.FindAuthRecordByEmail("users", email)
	if err != nil {
		t.Fatal(err)
	}
	return user.Id
}

// The requester submits without an answer and cannot give one. The approver
// must answer Yes or No: no answer, an empty one or another value is refused,
// and either answer is accepted. Recall and rejection clear the answer and
// its who and when, so each fresh approval needs a fresh answer.
func TestFnAgreementApproverAnswers(t *testing.T) {
	app := newWorkflowTestApp(t, true)
	approver := userID(t, app, workflowApprover)

	// The requester can no longer write the answer, in a draft or on create.
	clientSetupJSON(t, app, http.MethodPatch, "/api/job_requests/"+fnRequest, fnRequester, map[string]any{"version": 1, "request": map[string]any{"fn_agreement_answer": "Yes"}}, http.StatusBadRequest)
	clientSetupJSON(t, app, http.MethodPost, "/api/job_requests", fnRequester, map[string]any{"request": map[string]any{"description": "New", "fn_agreement_answer": "Yes"}}, http.StatusBadRequest)

	// Submission needs no answer, and clears one a draft held before issue 220.
	submitFnRequest(t, app)
	fnRecorded(t, app, "", "")

	for _, answer := range []any{nil, "", "Maybe", "yes", true} {
		data := fnAction(t, app, "")
		if answer != nil {
			data["fn_agreement_answer"] = answer
		}
		response := performJSONRequest(t, app, http.MethodPost, "/api/job_requests/"+fnRequest+"/approve", workflowToken(t, app, workflowApprover), data)
		mustStatus(t, response, http.StatusBadRequest)
		if r := workflowRecord(t, app, "job_requests", fnRequest); r.GetString("status") != "Awaiting approval" {
			t.Fatalf("approval with answer %#v changed the status to %s", answer, r.GetString("status"))
		}
	}
	fnRecorded(t, app, "", "")

	before := time.Now().UTC().Add(-time.Second)
	// A client cannot set who and when: unknown fields in the body are ignored.
	data := fnAction(t, app, "Yes")
	data["fn_agreement_set_by"] = userID(t, app, workflowAuthor)
	data["fn_agreement_set"] = "2020-01-01 00:00:00.000Z"
	clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+fnRequest+"/approve", workflowApprover, data, http.StatusOK)
	fnRecorded(t, app, "Yes", approver)
	if set := workflowRecord(t, app, "job_attachments", "paattachment001").GetDateTime("fn_agreement_set").Time(); set.Before(before) {
		t.Fatalf("fn_agreement_set = %s, want the approval time", set)
	}

	// Recall clears the answer with the approval.
	clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+fnRequest+"/recall", fnRequester, requestActionData(t, app, fnRequest), http.StatusOK)
	fnRecorded(t, app, "", "")

	// No is accepted too. A job holder's rejection then clears it.
	submitFnRequest(t, app)
	clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+fnRequest+"/approve", workflowApprover, fnAction(t, app, "No"), http.StatusOK)
	fnRecorded(t, app, "No", approver)
	reject := requestActionData(t, app, fnRequest)
	reject["rejection_reason"] = "Duplicates an existing job"
	clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+fnRequest+"/reject", workflowAuthor, reject, http.StatusOK)
	fnRecorded(t, app, "", "")
}

// The answer is not a secret: the requester is not asked, but every viewer of
// the request reads the answer once the approver has given it, with who set
// it and when. Before approval it is empty for everyone.
func TestFnAgreementVisibleToViewers(t *testing.T) {
	app := newWorkflowTestApp(t, true)
	approver := userID(t, app, workflowApprover)
	submitFnRequest(t, app)
	viewers := []string{fnRequester, workflowApprover, workflowAuthor}

	for _, email := range viewers {
		detail := clientSetupJSON(t, app, http.MethodGet, "/api/job_requests/"+fnRequest, email, nil, http.StatusOK)
		fn, _ := detail["fn_agreement"].(map[string]any)
		if fn == nil || fn["answer"] != "" || fn["set_by"] != nil || fn["set"] != "" {
			t.Fatalf("%s before approval: fn_agreement = %#v", email, detail["fn_agreement"])
		}
	}

	clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+fnRequest+"/approve", workflowApprover, fnAction(t, app, "Yes"), http.StatusOK)
	for _, email := range viewers {
		detail := clientSetupJSON(t, app, http.MethodGet, "/api/job_requests/"+fnRequest, email, nil, http.StatusOK)
		fn, _ := detail["fn_agreement"].(map[string]any)
		setBy, _ := fn["set_by"].(map[string]any)
		if fn["answer"] != "Yes" || setBy["id"] != approver || fn["set"] == "" {
			t.Fatalf("%s after approval: fn_agreement = %#v", email, detail["fn_agreement"])
		}
		if detail["request"].(map[string]any)["fn_agreement_answer"] != "Yes" {
			t.Fatalf("%s: the request record does not hold the answer", email)
		}
	}
}

// A client cannot write the answer or its who and when through the
// collection API: neither collection has write rules.
func TestFnAgreementCollectionWritesRefused(t *testing.T) {
	app := newWorkflowTestApp(t, true)
	for _, email := range []string{fnRequester, workflowAuthor, workflowApprover} {
		token := workflowToken(t, app, email)
		response := performJSONRequest(t, app, http.MethodPatch, "/api/collections/job_requests/records/"+fnRequest, token, map[string]any{"fn_agreement_answer": "Yes"})
		if response.Code < 400 {
			t.Fatalf("%s wrote the answer through the collection API: %d", email, response.Code)
		}
		response = performJSONRequest(t, app, http.MethodPatch, "/api/collections/job_attachments/records/paattachment001", token, map[string]any{"fn_agreement_set_by": userID(t, app, email), "fn_agreement_set": "2020-01-01 00:00:00.000Z"})
		if response.Code < 400 {
			t.Fatalf("%s wrote who and when through the collection API: %d", email, response.Code)
		}
	}
	fnRecorded(t, app, "No", "")
}

// The job creator sees the approver's answer and may change it. The change
// keeps the approval, reaches the job and records the creator; leaving the
// answer records nothing new. Who and when survive the request's deletion on
// the transferred attachment and show on the job details.
//
// A creation checklist with the question fn_agreement_correct, as the owner
// will add in production, is saved at run time: request_checklists rows come
// from the migrations, not the CSV fixtures, and the tests save their
// approval checklist the same way (newWorkflowTestApp).
func TestFnAgreementCreatorChangesAnswer(t *testing.T) {
	app := newWorkflowTestApp(t, true)
	approver, creator := userID(t, app, workflowApprover), userID(t, app, workflowAuthor)
	submitFnRequest(t, app)
	clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+fnRequest+"/approve", workflowApprover, fnAction(t, app, "No"), http.StatusOK)
	approval := workflowRecord(t, app, "job_attachments", "paattachment001")
	approvedToken := approval.GetString("review_token")

	questions := []map[string]string{}
	for _, key := range []string{"no_known_conflict", "no_executive_restriction", "no_duplicate_work", "pdf_sufficient", "rate_sheet_correct", "allocations_complete", "fn_agreement_correct"} {
		questions = append(questions, map[string]string{"key": key, "text": "Statement " + key})
	}
	if err := saveRequestChecklist(app, utilities.RequestChecklistScopeCreation, 3, questions); err != nil {
		t.Fatal(err)
	}
	// The creator must send an answer, and must tick the new box.
	clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+fnRequest+"/create", workflowAuthor, fnAction(t, app, ""), http.StatusBadRequest)
	unticked := fnAction(t, app, "Yes")
	unticked["checklist_answers"].(map[string]any)["fn_agreement_correct"] = false
	clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+fnRequest+"/create", workflowAuthor, unticked, http.StatusBadRequest)
	fnRecorded(t, app, "No", approver)

	// A changed answer is not part of the review digest: the page the creator
	// loaded stays current.
	result := clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+fnRequest+"/create", workflowAuthor, fnAction(t, app, "Yes"), http.StatusOK)
	jobID, _ := result["job_id"].(string)
	job := workflowRecord(t, app, "jobs", jobID)
	if !job.GetBool("fn_agreement") {
		t.Fatal("the creator's answer did not reach the job")
	}
	a := workflowRecord(t, app, "job_attachments", "paattachment001")
	if a.GetString("job") != jobID || a.GetString("fn_agreement_set_by") != creator || !a.GetDateTime("fn_agreement_set").Time().After(approval.GetDateTime("fn_agreement_set").Time()) {
		t.Fatalf("the transferred attachment does not record the creator's change: %#v", a.PublicExport())
	}
	if a.GetString("approver") != approver || a.GetString("approved") != approval.GetString("approved") || a.GetString("review_token") != approvedToken || a.GetInt("creation_checklist_version") != 3 {
		t.Fatal("the creator's change altered the approval")
	}
	details := clientSetupJSON(t, app, http.MethodGet, "/api/jobs/"+jobID+"/details", fnRequester, nil, http.StatusOK)
	if details["fn_agreement"] != true || details["fn_agreement_set_by_name"] == "" || details["fn_agreement_set"] == "" {
		t.Fatalf("job details: fn_agreement=%v set_by_name=%v set=%v", details["fn_agreement"], details["fn_agreement_set_by_name"], details["fn_agreement_set"])
	}
}

// A creator who leaves the approver's answer records nothing: the approver
// stays the one who set it, and the job gets the approver's answer.
func TestFnAgreementCreatorKeepsAnswer(t *testing.T) {
	app := newWorkflowTestApp(t, true)
	approver := userID(t, app, workflowApprover)
	submitFnRequest(t, app)
	clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+fnRequest+"/approve", workflowApprover, fnAction(t, app, "Yes"), http.StatusOK)
	set := workflowRecord(t, app, "job_attachments", "paattachment001").GetString("fn_agreement_set")
	result := clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+fnRequest+"/create", workflowAuthor, fnAction(t, app, "Yes"), http.StatusOK)
	jobID, _ := result["job_id"].(string)
	if !workflowRecord(t, app, "jobs", jobID).GetBool("fn_agreement") {
		t.Fatal("the approver's answer did not reach the job")
	}
	a := workflowRecord(t, app, "job_attachments", "paattachment001")
	if a.GetString("fn_agreement_set_by") != approver || a.GetString("fn_agreement_set") != set {
		t.Fatal("an unchanged answer changed who and when")
	}
}

// An approval saved before issue 220 holds the older digest, with the answer,
// and blank who and when, as the migration leaves a request awaiting
// creation. The server upgrades its digest when it starts (and, in these
// tests, before each request), and the creator can then change the answer
// without a new approval.
func TestFnAgreementApprovalSavedBeforeIssue220(t *testing.T) {
	app := newWorkflowTestApp(t, true)
	submitFnRequest(t, app)
	clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+fnRequest+"/approve", workflowApprover, fnAction(t, app, "No"), http.StatusOK)
	legacy, err := routes.RequestLegacyReviewTokenForTest(app, fnRequest, "fn_answer")
	if err != nil {
		t.Fatal(err)
	}
	// Changes the fixture at run time: the attachment gets the older digest
	// and blank who and when, as an approval saved before issue 220.
	execSQL(t, app, "UPDATE job_attachments SET review_token = '"+legacy+"', fn_agreement_set_by = '', fn_agreement_set = '' WHERE id = 'paattachment001'")
	if err := routes.UpgradeLegacyRequestApprovalsForTest(app); err != nil {
		t.Fatal(err)
	}
	saved := workflowRecord(t, app, "job_attachments", "paattachment001").GetString("review_token")
	if saved == legacy || saved != requestActionData(t, app, fnRequest)["review_token"] {
		t.Fatal("the upgrade did not save the current digest")
	}
	result := clientSetupJSON(t, app, http.MethodPost, "/api/job_requests/"+fnRequest+"/create", workflowAuthor, fnAction(t, app, "Yes"), http.StatusOK)
	jobID, _ := result["job_id"].(string)
	if !workflowRecord(t, app, "jobs", jobID).GetBool("fn_agreement") {
		t.Fatal("the creator's answer did not reach the job")
	}
	if got := workflowRecord(t, app, "job_attachments", "paattachment001").GetString("fn_agreement_set_by"); got != userID(t, app, workflowAuthor) {
		t.Fatalf("fn_agreement_set_by = %q, want the creator", got)
	}
}
