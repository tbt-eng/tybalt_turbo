package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// Move the First Nations agreement answer from the requester to the approver
// (issue 220). The approver answers Yes or No at approval and the job creator
// may change the answer. The requester is no longer asked. The answer is not
// a secret: job_requests.fn_agreement_answer stays an ordinary field that
// everyone who can read the request can read.
//
//   - job_attachments gets fn_agreement_set_by and fn_agreement_set: who last
//     set the answer and when. The approver at approval, then the job creator
//     if they change it. The attachment keeps the approval evidence (approver,
//     time, checklist versions) and moves to the job at creation, so these do
//     too. Only the server writes them; the collection has no write rules.
//
// Requests in progress:
//
//   - A request that is not approved (Draft, Awaiting approval, Rejected or
//     Recalled) loses the requester's answer, so the approver answers fresh.
//   - A request awaiting creation keeps its answer, and who and when stay
//     blank. The job creator confirms or changes it. Its approval stays
//     valid: the review digest no longer holds the answer, and the server
//     accepts and upgrades an approval saved with the older digest, which
//     holds the answer (reviewDigestWithFnAnswer in the request routes). The
//     answer is unchanged here, so that older digest still matches.
func init() {
	m.Register(func(app core.App) error {
		attachments, err := app.FindCollectionByNameOrId("job_attachments")
		if err != nil {
			return err
		}
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		attachments.Fields.Add(&core.RelationField{
			Id:           "relation1796325490",
			Name:         "fn_agreement_set_by",
			CollectionId: users.Id,
			MaxSelect:    1,
		})
		attachments.Fields.Add(&core.DateField{
			Id:   "date1796325491",
			Name: "fn_agreement_set",
		})
		if err := app.Save(attachments); err != nil {
			return err
		}

		// Raw SQL: the workflow hooks refuse a request write outside the
		// workflow routes.
		_, err = app.DB().NewQuery("UPDATE job_requests SET fn_agreement_answer = '' WHERE status != 'Awaiting creation'").Execute()
		return err
	}, func(app core.App) error {
		attachments, err := app.FindCollectionByNameOrId("job_attachments")
		if err != nil {
			return err
		}
		attachments.Fields.RemoveByName("fn_agreement_set_by")
		attachments.Fields.RemoveByName("fn_agreement_set")
		return app.Save(attachments)
	})
}
