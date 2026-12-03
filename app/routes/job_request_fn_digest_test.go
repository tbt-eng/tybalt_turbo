package routes

import (
	"testing"
	"tybalt/internal/testseed"
)

// Issue 220 took the First Nations agreement answer out of the review digest,
// so the job creator can change it without making the approval stale. An
// approval saved before then holds a digest with the answer. The older form
// reviewDigestWithFnAnswer must be that digest, byte for byte, and the older
// profile and proposal forms must not change, or approvals awaiting creation
// at the deploy would become stale.
func TestRequestDigestFnAgreementAnswer(t *testing.T) {
	app := testseed.NewSeededTestApp(t)
	defer app.Cleanup()
	r, err := app.FindRecordById("job_requests", "parequest000001")
	if err != nil {
		t.Fatal(err)
	}
	if r.GetString("fn_agreement_answer") == "" {
		t.Fatal("fixture request parequest000001 should hold a First Nations answer")
	}
	current, err := requestReviewToken(app, r)
	if err != nil {
		t.Fatal(err)
	}
	newForms := map[reviewDigestRule]string{}
	for _, rule := range []reviewDigestRule{reviewDigestWithFnAnswer, reviewDigestWithProfile, reviewDigestWholeProposal} {
		if newForms[rule], err = requestReviewDigest(app, r, rule); err != nil {
			t.Fatal(err)
		}
	}
	// The digests before issue 220: the same rules with the answer among the
	// request's business fields, as it was.
	fields := requestBusinessFields
	requestBusinessFields = append(append([]string{}, fields...), "fn_agreement_answer")
	oldCurrent, err1 := requestReviewToken(app, r)
	oldProfile, err2 := requestReviewDigest(app, r, reviewDigestWithProfile)
	oldProposal, err3 := requestReviewDigest(app, r, reviewDigestWholeProposal)
	requestBusinessFields = fields
	for _, err := range []error{err1, err2, err3} {
		if err != nil {
			t.Fatal(err)
		}
	}
	if newForms[reviewDigestWithFnAnswer] != oldCurrent {
		t.Fatal("reviewDigestWithFnAnswer is not the digest that approvals saved before issue 220 hold")
	}
	if newForms[reviewDigestWithProfile] != oldProfile || newForms[reviewDigestWholeProposal] != oldProposal {
		t.Fatal("issue 220 changed an older form of the digest")
	}
	if current == oldCurrent {
		t.Fatal("the current digest still holds the First Nations answer")
	}
	// The record is changed in memory only; nothing is saved.
	r.Set("fn_agreement_answer", map[string]string{"Yes": "No", "No": "Yes"}[r.GetString("fn_agreement_answer")])
	changed, err := requestReviewToken(app, r)
	if err != nil {
		t.Fatal(err)
	}
	if changed != current {
		t.Fatal("a changed First Nations answer changed the current digest")
	}
	legacy, err := requestReviewDigest(app, r, reviewDigestWithFnAnswer)
	if err != nil {
		t.Fatal(err)
	}
	if legacy == newForms[reviewDigestWithFnAnswer] {
		t.Fatal("the older form does not hold the First Nations answer")
	}
}
