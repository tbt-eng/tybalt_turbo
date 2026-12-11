package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/types"
)

// Route time and expenses to a covering approver when a manager blocks
// submissions (issue 143).
//
// profiles.cover is the person who receives the submissions of a
// blocked manager's staff. The other new profile fields are written only by
// the server: who last turned the block on or off and when, who last chose
// cover and when, and when HR and the manager were last told that
// cover can no longer approve (so the notice goes once).
//
// time_sheets.reassigned_from and expenses.reassigned_from name the blocked
// manager that an item was moved or redirected away from.
//
// The block fields change only through the submission block route
// (routes/submission_block.go), so the profiles update rule refuses them.
// They are hidden too: any signed-in user can view a profile, and who covers,
// who set the block and when are for the person, HR and admin, who read them
// through that route. do_not_accept_submissions stays readable, as before.
//
// do_not_accept_submissions came from legacy Tybalt, and Turbo never read it.
// A block now needs a cover, which no profile has yet, and a block
// without one refuses the submissions of the manager's staff. So this turns
// every existing block off. A manager who wants it turns it on again.
var submissionBlockProfileUpdateRule = `@request.auth.id != "" &&
uid = @request.auth.id &&
@request.body.uid:changed = false &&
// the submission block fields change only through the submission block route
@request.body.do_not_accept_submissions:changed = false &&
@request.body.cover:changed = false &&
@request.body.block_set_by:changed = false &&
@request.body.block_set:changed = false &&
@request.body.cover_set_by:changed = false &&
@request.body.cover_set:changed = false &&
@request.body.block_notice_sent:changed = false`

const submissionBlockPreviousProfileUpdateRule = `@request.auth.id != "" &&
uid = @request.auth.id &&
@request.body.uid:changed = false`

var submissionBlockEmails = []projectWorkflowEmail{
	{"sbaltunavail001", "submission_cover_unavailable", "Tells HR and a blocked manager that the person covering for the manager can no longer approve",
		"{{.ManagerName}}'s staff can't submit time sheets or expenses",
		`Hello {{.RecipientName}},

{{.ManagerName}} isn't accepting submissions. {{.CoverName}} covers for {{.ManagerName}}, but can't approve now: {{.Reason}}.

Until someone chooses a new person to cover, {{.ManagerName}}'s staff can't submit time sheets or expenses. Turbo refuses them and tells the staff to contact HR.

{{.ActionURL}}`},
}

var submissionBlockProfileFields = []string{
	"cover",
	"block_set_by",
	"block_set",
	"cover_set_by",
	"cover_set",
	"block_notice_sent",
}

func init() {
	m.Register(func(app core.App) error {
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}

		profiles, err := app.FindCollectionByNameOrId("profiles")
		if err != nil {
			return err
		}
		profiles.Fields.Add(
			&core.RelationField{Id: "relation1796944024", Name: "cover", Hidden: true, CollectionId: users.Id, MaxSelect: 1},
			&core.RelationField{Id: "relation1796944025", Name: "block_set_by", Hidden: true, CollectionId: users.Id, MaxSelect: 1},
			&core.DateField{Id: "date1796944026", Name: "block_set", Hidden: true},
			&core.RelationField{Id: "relation1796944027", Name: "cover_set_by", Hidden: true, CollectionId: users.Id, MaxSelect: 1},
			&core.DateField{Id: "date1796944028", Name: "cover_set", Hidden: true},
			&core.DateField{Id: "date1796944029", Name: "block_notice_sent", Hidden: true},
		)
		profiles.UpdateRule = types.Pointer(submissionBlockProfileUpdateRule)
		if err := app.Save(profiles); err != nil {
			return err
		}

		for i, name := range []string{"time_sheets", "expenses"} {
			collection, err := app.FindCollectionByNameOrId(name)
			if err != nil {
				return err
			}
			id := "relation1796944030"
			if i == 1 {
				id = "relation1796944031"
			}
			collection.Fields.Add(&core.RelationField{Id: id, Name: "reassigned_from", CollectionId: users.Id, MaxSelect: 1})
			if err := app.Save(collection); err != nil {
				return err
			}
		}

		if _, err := app.DB().NewQuery("UPDATE profiles SET do_not_accept_submissions = 0 WHERE do_not_accept_submissions = 1").Execute(); err != nil {
			return err
		}

		return replaceProjectWorkflowEmails(app, nil, submissionBlockEmails)
	}, func(app core.App) error {
		if err := replaceProjectWorkflowEmails(app, submissionBlockEmails, nil); err != nil {
			return err
		}
		for _, name := range []string{"time_sheets", "expenses"} {
			collection, err := app.FindCollectionByNameOrId(name)
			if err != nil {
				return err
			}
			collection.Fields.RemoveByName("reassigned_from")
			if err := app.Save(collection); err != nil {
				return err
			}
		}
		profiles, err := app.FindCollectionByNameOrId("profiles")
		if err != nil {
			return err
		}
		for _, name := range submissionBlockProfileFields {
			profiles.Fields.RemoveByName(name)
		}
		profiles.UpdateRule = types.Pointer(submissionBlockPreviousProfileUpdateRule)
		return app.Save(profiles)
	})
}
