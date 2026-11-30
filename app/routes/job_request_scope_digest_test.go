package routes

import (
	"slices"
	"testing"
	"tybalt/internal/testseed"
)

// Approvals saved before Scope of Services hold a digest without it. A blank
// scope leaves the digest as it was, so those approvals stay current; a
// filled scope is part of what an approval covers.
func TestRequestDigestScopeOfServices(t *testing.T) {
	app := testseed.NewSeededTestApp(t)
	defer app.Cleanup()
	r, err := app.FindRecordById("job_requests", "parequest000001")
	if err != nil {
		t.Fatal(err)
	}
	if r.GetString("scope_of_services") != "" {
		t.Fatal("fixture request parequest000001 should have a blank scope")
	}
	withScope, err := requestReviewToken(app, r)
	if err != nil {
		t.Fatal(err)
	}
	// The digest before the field existed: the same rules without the field.
	fields := requestBusinessFields
	requestBusinessFields = slices.DeleteFunc(slices.Clone(fields), func(key string) bool { return key == "scope_of_services" })
	before, err := requestReviewToken(app, r)
	requestBusinessFields = fields
	if err != nil {
		t.Fatal(err)
	}
	if withScope != before {
		t.Fatal("a blank scope changed the review digest of an existing request")
	}
	// The record is changed in memory only; nothing is saved.
	r.Set("scope_of_services", "Survey the site")
	filled, err := requestReviewToken(app, r)
	if err != nil {
		t.Fatal(err)
	}
	if filled == withScope {
		t.Fatal("the review digest does not cover a filled scope")
	}
}
