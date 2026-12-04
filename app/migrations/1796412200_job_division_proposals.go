package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

const jobDivisionProposalsCollectionID = "pbc_jobdivprops"

var jobDivisionProposalEmails = []projectWorkflowEmail{
	{"jdivproposed000", "job_division_proposed", "Asks a job's manager and alternate manager to add a proposed division",
		"Division proposed: {{.DivisionCode}} on job {{.JobNumber}}",
		`Hello {{.RecipientName}},

{{.UserName}} has asked for division {{.DivisionCode}} ({{.DivisionName}}) to be added to job {{.JobNumber}}. Until it is added, they cannot record time, expenses or purchase orders on this job with that division.

Job: {{.JobNumber}}
Description: {{.JobDescription}}

Accept or decline the proposal here:

{{.ActionURL}}`},
	{"jdivaccepted000", "job_division_accepted", "Tells the proposer that their division is now on the job",
		"Division added: {{.DivisionCode}} on job {{.JobNumber}}",
		`Hello {{.RecipientName}},

{{.UserName}} added division {{.DivisionCode}} ({{.DivisionName}}) to job {{.JobNumber}}, as you proposed. You can now save your entry again.

View the job here:

{{.ActionURL}}`},
	{"jdivdeclined000", "job_division_declined", "Tells the proposer that their division proposal was declined and why",
		"Division declined: {{.DivisionCode}} on job {{.JobNumber}}",
		`Hello {{.RecipientName}},

{{.UserName}} declined your proposal to add division {{.DivisionCode}} ({{.DivisionName}}) to job {{.JobNumber}} for the following reason:

{{.DeclineReason}}

View your declined proposals here:

{{.ActionURL}}`},
}

// Add division proposals (issue 226).
//
// Any signed-in user proposes that a division be added to a job. The job's
// manager, its alternate manager or a holder of the job claim accepts or
// declines it. Accepting adds the division and deletes the proposal in one
// transaction, so there is no Accepted status. A declined proposal is kept
// with who declined it, when and why.
//
// Every signed-in user may list and view proposals. Only the routes under
// /api/division_proposals write them, so create, update and delete have no
// API rules.
//
// The partial unique index allows one open proposal for a job and division.
// Declined rows are outside it, so a declined division can be proposed again.
//
// The three emails are switched on in app_config, as other workflow emails
// are, because a template without its flag is never sent.
func init() {
	m.Register(func(app core.App) error {
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		jobs, err := app.FindCollectionByNameOrId("jobs")
		if err != nil {
			return err
		}
		divisions, err := app.FindCollectionByNameOrId("divisions")
		if err != nil {
			return err
		}

		signedIn := `@request.auth.id != ""`
		proposals := core.NewBaseCollection("job_division_proposals")
		proposals.Id = jobDivisionProposalsCollectionID
		proposals.ListRule = &signedIn
		proposals.ViewRule = &signedIn
		proposals.Fields.Add(
			&core.RelationField{Name: "job", CollectionId: jobs.Id, MaxSelect: 1, Required: true, CascadeDelete: true},
			&core.RelationField{Name: "division", CollectionId: divisions.Id, MaxSelect: 1, Required: true},
			&core.RelationField{Name: "proposer", CollectionId: users.Id, MaxSelect: 1, Required: true},
			&core.SelectField{Name: "status", Values: []string{"Open", "Declined"}, MaxSelect: 1, Required: true},
			&core.RelationField{Name: "decider", CollectionId: users.Id, MaxSelect: 1},
			&core.DateField{Name: "decided"},
			&core.TextField{Name: "decline_reason", Max: 1000},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)
		proposals.AddIndex("idx_job_division_proposals_open", true, "job, division", "status = 'Open'")
		proposals.AddIndex("idx_job_division_proposals_status", false, "status", "")
		if err := app.Save(proposals); err != nil {
			return err
		}

		return replaceProjectWorkflowEmails(app, nil, jobDivisionProposalEmails)
	}, func(app core.App) error {
		if err := replaceProjectWorkflowEmails(app, jobDivisionProposalEmails, nil); err != nil {
			return err
		}
		collection, err := app.FindCollectionByNameOrId(jobDivisionProposalsCollectionID)
		if err != nil {
			return nil
		}
		return app.Delete(collection)
	})
}
