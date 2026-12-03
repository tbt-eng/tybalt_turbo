package migrations_test

import (
	"testing"

	"tybalt/internal/testseed"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

const fnAgreementApproverMigration = "1796325490_fn_agreement_approver.go"

// Issue 220: the migration adds who and when to the attachment and clears
// the answer of every request that is not approved. A request awaiting creation keeps its answer, with blank who and
// when, and its saved approval is not touched. It runs here against the
// seeded fixtures; the seeded template ran it before the fixtures were
// loaded, so the fixture requests hold the answers the CSV files give them
// (No, the requester's answer from before issue 220).
//
// The test changes fixture data at run time: it gives three fixture drafts
// the other statuses, and one of them the answer Yes, before the migration
// runs:
//   - parequestabs001: Awaiting creation, Yes (kept)
//   - rsdraftreq00001: Recalled (cleared)
//   - rsdraftreq00002: Rejected (cleared)
//
// parequest000001 stays a Draft and paovrlimit00001 is Awaiting approval in
// the fixtures; both are cleared.
func TestFnAgreementApproverMigration(t *testing.T) {
	app := testseed.NewSeededTestApp(t)
	defer app.Cleanup()

	var migration *core.Migration
	for _, item := range core.AppMigrations.Items() {
		if item.File == fnAgreementApproverMigration {
			migration = item
		}
	}
	if migration == nil {
		t.Fatal("First Nations answer migration must be registered")
	}

	// Run-time change to fixture data: see the comment above.
	for _, query := range []string{
		"UPDATE job_requests SET status = 'Awaiting creation', fn_agreement_answer = 'Yes' WHERE id = 'parequestabs001'",
		"UPDATE job_requests SET status = 'Recalled' WHERE id = 'rsdraftreq00001'",
		"UPDATE job_requests SET status = 'Rejected' WHERE id = 'rsdraftreq00002'",
	} {
		if _, err := app.DB().NewQuery(query).Execute(); err != nil {
			t.Fatal(err)
		}
	}
	tokens := func() map[string]string {
		rows := []struct {
			ID          string `db:"id"`
			ReviewToken string `db:"review_token"`
		}{}
		if err := app.DB().NewQuery("SELECT id, review_token FROM job_attachments").All(&rows); err != nil {
			t.Fatal(err)
		}
		result := map[string]string{}
		for _, row := range rows {
			result[row.ID] = row.ReviewToken
		}
		return result
	}
	before := tokens()

	// The fields already exist, and Up sets them again without change, so Up
	// runs the clearing on the fixtures.
	if err := migration.Up(app); err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"parequestabs001": "Yes",
		"rsdraftreq00001": "",
		"rsdraftreq00002": "",
		"parequest000001": "",
		"paovrlimit00001": "",
	}
	for id, answer := range want {
		var got string
		if err := app.DB().NewQuery("SELECT fn_agreement_answer FROM job_requests WHERE id = {:id}").Bind(dbx.Params{"id": id}).Row(&got); err != nil {
			t.Fatal(err)
		}
		if got != answer {
			t.Errorf("%s: answer %q, want %q", id, got, answer)
		}
	}
	var answered int
	if err := app.DB().NewQuery("SELECT COUNT(*) FROM job_requests WHERE fn_agreement_answer != '' AND status != 'Awaiting creation'").Row(&answered); err != nil {
		t.Fatal(err)
	}
	if answered != 0 {
		t.Errorf("%d requests that are not approved keep an answer", answered)
	}

	// Saved approvals keep their digests, and who and when start blank.
	after := tokens()
	for id, token := range before {
		if after[id] != token {
			t.Errorf("attachment %s: review token changed", id)
		}
	}
	var setBy int
	if err := app.DB().NewQuery("SELECT COUNT(*) FROM job_attachments WHERE fn_agreement_set_by != '' OR fn_agreement_set != ''").Row(&setBy); err != nil {
		t.Fatal(err)
	}
	if setBy != 0 {
		t.Errorf("%d attachments got who or when from the migration", setBy)
	}

	attachments, err := app.FindCollectionByNameOrId("job_attachments")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"fn_agreement_set_by", "fn_agreement_set"} {
		if attachments.Fields.GetByName(name) == nil {
			t.Errorf("job_attachments has no %s field", name)
		}
	}
}
