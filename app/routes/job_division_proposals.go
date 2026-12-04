package routes

import (
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"tybalt/errs"
	"tybalt/notifications"
	"tybalt/utilities"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/types"
)

// Division proposals (issue 226). Time entries, time amendments, expenses and
// POs are refused when their division is not on their job. Any signed-in user
// may propose that the division be added. Whoever may change the job's
// divisions (jobDivisionEditor: the manager, the alternate manager and
// procurement) accepts or declines; for them the same action adds the
// division at once. Accepting adds the division with 0 hours and deletes the
// proposal in one transaction; a decline is kept with its reason. A division
// added by any other route, such as the job editor, settles its open proposal
// as an acceptance (settleDivisionProposals). See the Division proposals
// section of descriptions/project_authorizations.md.

//go:embed job_division_proposals.sql
var divisionProposalsQuery string

const (
	divisionProposalOpen     = "Open"
	divisionProposalDeclined = "Declined"
	divisionProposalTextMax  = 1000
)

type divisionProposalRow struct {
	ID                   string   `db:"id" json:"id"`
	Job                  string   `db:"job" json:"job"`
	JobNumber            string   `db:"job_number" json:"job_number"`
	JobDescription       string   `db:"job_description" json:"job_description"`
	JobStatus            string   `db:"job_status" json:"job_status"`
	Division             string   `db:"division" json:"division"`
	DivisionCode         string   `db:"division_code" json:"division_code"`
	DivisionName         string   `db:"division_name" json:"division_name"`
	Proposer             string   `db:"proposer" json:"proposer"`
	ProposerName         string   `db:"proposer_name" json:"proposer_name"`
	Status               string   `db:"status" json:"status"`
	Decider              string   `db:"decider" json:"decider"`
	DeciderName          string   `db:"decider_name" json:"decider_name"`
	Decided              string   `db:"decided" json:"decided"`
	DeclineReason        string   `db:"decline_reason" json:"decline_reason"`
	Created              string   `db:"created" json:"created"`
	Manager              string   `db:"manager" json:"-"`
	ManagerName          string   `db:"manager_name" json:"-"`
	AlternateManager     string   `db:"alternate_manager" json:"-"`
	AlternateManagerName string   `db:"alternate_manager_name" json:"-"`
	Deciders             []string `db:"-" json:"deciders"`
	CanDecide            bool     `db:"-" json:"can_decide"`
	Message              string   `db:"-" json:"message"`
}

func registerDivisionProposalRoutes(se *core.ServeEvent, app core.App) {
	r := se.Router.Group("/api/division_proposals")
	r.Bind(apis.RequireAuth("users"))
	r.BindFunc(workflowResponseErrors)
	r.GET("", divisionProposalListHandler(app))
	r.GET("/check", divisionProposalCheckHandler(app))
	r.GET("/for_job", divisionProposalsForJobHandler(app))
	r.POST("", divisionProposalCreateHandler(app))
	r.POST("/{id}/accept", divisionProposalAcceptHandler(app))
	r.POST("/{id}/decline", divisionProposalDeclineHandler(app))
}

// divisionProposalFailure is a refusal for the user. data, when set, goes with
// it, such as the open proposal that refuses a second one.
func divisionProposalFailure(status int, code, message string, data any) *errs.HookError {
	return &errs.HookError{
		Status:  status,
		Message: message,
		Data:    map[string]errs.CodeError{"proposal": {Code: code, Message: message, Data: data}},
	}
}

// jobClosedForDivisions reports whether a job's status refuses new divisions.
func jobClosedForDivisions(job *core.Record) bool {
	status := job.GetString("status")
	return status == "Closed" || status == "Cancelled"
}

// joinOr joins names as "A, B or C".
func joinOr(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}

// findDivisionProposalRows returns the proposals that match where, each with
// who can decide it and whether auth can.
func findDivisionProposalRows(app core.App, auth *core.Record, where, orderBy string, params dbx.Params) ([]divisionProposalRow, error) {
	rows := []divisionProposalRow{}
	query := divisionProposalsQuery + "WHERE " + where + "\nORDER BY " + orderBy
	if err := app.DB().NewQuery(query).Bind(params).All(&rows); err != nil {
		return nil, err
	}
	hasJobClaim, err := utilities.HasClaim(app, auth, "job")
	if err != nil {
		return nil, err
	}
	for i := range rows {
		r := &rows[i]
		r.Deciders = []string{}
		for _, name := range []string{r.ManagerName, r.AlternateManagerName} {
			if name != "" && (len(r.Deciders) == 0 || r.Deciders[0] != name) {
				r.Deciders = append(r.Deciders, name)
			}
		}
		r.CanDecide = hasJobClaim || r.Manager == auth.Id || r.AlternateManager == auth.Id
		if r.Status == divisionProposalOpen {
			waitingFor := append(append([]string{}, r.Deciders...), "someone in procurement")
			r.Message = fmt.Sprintf("%s has asked for division %s to be added to job %s. It is waiting for %s.",
				r.ProposerName, r.DivisionCode, r.JobNumber, joinOr(waitingFor))
		}
	}
	return rows, nil
}

// findOpenDivisionProposal returns the open proposal for a job and division,
// or nil.
func findOpenDivisionProposal(app core.App, auth *core.Record, jobID, divisionID string) (*divisionProposalRow, error) {
	rows, err := findDivisionProposalRows(app, auth, "p.job = {:job} AND p.division = {:division} AND p.status = 'Open'", "p.created",
		dbx.Params{"job": jobID, "division": divisionID})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

// openProposalExists is the refusal of a second open proposal, with the open
// one, so the page can say who asked and who can decide.
func openProposalExists(row *divisionProposalRow) error {
	return divisionProposalFailure(http.StatusConflict, "proposal_open", row.Message, row)
}

func divisionOnJob(app core.App, jobID, divisionID string) (bool, error) {
	count, err := app.CountRecords("job_time_allocations", dbx.HashExp{"job": jobID, "division": divisionID})
	return count > 0, err
}

func findProposalJob(app core.App, id string) (*core.Record, error) {
	job, err := app.FindRecordById("jobs", id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, divisionProposalFailure(http.StatusNotFound, "job_not_found", "The job was not found.", nil)
	}
	return job, err
}

// divisionNoticeData is what the three emails name: the job, the division,
// the reason of a decline, and a link.
func divisionNoticeData(app core.App, job *core.Record, divisionID, reason, path string) map[string]any {
	data := map[string]any{
		"JobNumber":      job.GetString("number"),
		"JobDescription": job.GetString("description"),
		"DivisionCode":   divisionID,
		"DivisionName":   "",
		"DeclineReason":  reason,
		"ActionURL":      notifications.BuildActionURL(app, path),
	}
	if division, err := app.FindRecordById("divisions", divisionID); err == nil {
		data["DivisionCode"] = division.GetString("code")
		data["DivisionName"] = division.GetString("name")
	}
	return data
}

// settleDivisionProposals deletes the open proposal of each division that was
// just added to job, and queues the accepted email to its proposer. actor is
// who added the division. Call it in the transaction that adds the divisions
// and send the returned notices after it commits.
func settleDivisionProposals(app core.App, job *core.Record, divisionIDs []string, actor string) ([]string, error) {
	ids := []string{}
	for _, divisionID := range divisionIDs {
		proposal, err := app.FindFirstRecordByFilter("job_division_proposals", "job = {:job} && division = {:division} && status = 'Open'",
			dbx.Params{"job": job.Id, "division": divisionID})
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if err := app.Delete(proposal); err != nil {
			return nil, err
		}
		data := divisionNoticeData(app, job, divisionID, "", "/jobs/"+job.Id+"/details")
		queued, err := queueWorkflowNotice(app, "job_division_accepted", actor, []string{proposal.GetString("proposer")},
			func(string) map[string]any { return data })
		if err != nil {
			return nil, err
		}
		ids = append(ids, queued...)
	}
	return ids, nil
}

// addDivisionToJob adds the division to the job with 0 hours unless it is
// already there, and settles its open proposal. The caller has checked who
// may do it.
func addDivisionToJob(app core.App, job *core.Record, divisionID, actor string) ([]string, error) {
	onJob, err := divisionOnJob(app, job.Id, divisionID)
	if err != nil {
		return nil, err
	}
	if !onJob {
		collection, err := app.FindCollectionByNameOrId("job_time_allocations")
		if err != nil {
			return nil, err
		}
		row := core.NewRecord(collection)
		row.Set("job", job.Id)
		row.Set("division", divisionID)
		row.Set("hours", 0)
		if err := app.Save(row); err != nil {
			return nil, err
		}
		// A division change counts as a job edit, as in the job editor.
		if err := utilities.MarkJobNotImported(app, job.Id); err != nil {
			return nil, err
		}
	}
	return settleDivisionProposals(app, job, []string{divisionID}, actor)
}

// checkAddDivision refuses a division that cannot be added to the job now.
func checkAddDivision(app core.App, job *core.Record, divisionID string) (*core.Record, error) {
	if jobClosedForDivisions(job) {
		return nil, divisionProposalFailure(http.StatusBadRequest, "job_closed",
			fmt.Sprintf("Job %s is %s, so no division can be added to it.", job.GetString("number"), strings.ToLower(job.GetString("status"))), nil)
	}
	division, err := app.FindRecordById("divisions", divisionID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, divisionProposalFailure(http.StatusBadRequest, "division_not_found", "The division was not found.", nil)
	}
	if err != nil {
		return nil, err
	}
	if !division.GetBool("active") {
		return nil, divisionProposalFailure(http.StatusBadRequest, "division_inactive",
			fmt.Sprintf("Division %s is inactive.", division.GetString("code")), nil)
	}
	return division, nil
}

// divisionProposalListHandler lists every proposal of one tab: ?status=open
// (the default) or ?status=declined. Every signed-in user sees them all.
func divisionProposalListHandler(app core.App) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		where, orderBy := "p.status = 'Open'", "p.created, p.id"
		switch e.Request.URL.Query().Get("status") {
		case "", "open":
		case "declined":
			where, orderBy = "p.status = 'Declined'", "p.decided DESC, p.id"
		default:
			return divisionProposalFailure(http.StatusBadRequest, "invalid_status", "status must be open or declined", nil)
		}
		rows, err := findDivisionProposalRows(app, e.Auth, where, orderBy, dbx.Params{})
		if err != nil {
			return err
		}
		return e.JSON(http.StatusOK, map[string]any{"items": rows})
	}
}

// divisionProposalCheckHandler tells an editor what to offer beside the error
// "Division X is not on this job": whether the user can add the division
// themselves, and the open proposal for it, if there is one.
func divisionProposalCheckHandler(app core.App) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		query := e.Request.URL.Query()
		job, err := findProposalJob(app, query.Get("job"))
		if err != nil {
			return err
		}
		canDecide, _, err := jobDivisionEditor(app, e.Auth, job)
		if err != nil {
			return err
		}
		open, err := findOpenDivisionProposal(app, e.Auth, job.Id, query.Get("division"))
		if err != nil {
			return err
		}
		onJob, err := divisionOnJob(app, job.Id, query.Get("division"))
		if err != nil {
			return err
		}
		return e.JSON(http.StatusOK, map[string]any{"can_decide": canDecide, "open": open, "on_job": onJob})
	}
}

// divisionProposalsForJobHandler gives the job page the job's open proposals,
// whether the user can decide them, and the divisions that can still be
// proposed: active, not on the job and with no open proposal.
func divisionProposalsForJobHandler(app core.App) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		job, err := findProposalJob(app, e.Request.URL.Query().Get("job"))
		if err != nil {
			return err
		}
		canDecide, _, err := jobDivisionEditor(app, e.Auth, job)
		if err != nil {
			return err
		}
		rows, err := findDivisionProposalRows(app, e.Auth, "p.job = {:job} AND p.status = 'Open'", "d.code, p.id", dbx.Params{"job": job.Id})
		if err != nil {
			return err
		}
		type option struct {
			ID   string `db:"id" json:"id"`
			Code string `db:"code" json:"code"`
			Name string `db:"name" json:"name"`
		}
		divisions := []option{}
		canAdd := !jobClosedForDivisions(job)
		if canAdd {
			if err := app.DB().NewQuery(`SELECT d.id, d.code, d.name FROM divisions d
				WHERE d.active = 1
				  AND NOT EXISTS (SELECT 1 FROM job_time_allocations a WHERE a.job = {:job} AND a.division = d.id)
				  AND NOT EXISTS (SELECT 1 FROM job_division_proposals p WHERE p.job = {:job} AND p.division = d.id AND p.status = 'Open')
				ORDER BY d.code`).Bind(dbx.Params{"job": job.Id}).All(&divisions); err != nil {
				return err
			}
		}
		return e.JSON(http.StatusOK, map[string]any{"items": rows, "can_decide": canDecide, "can_add": canAdd, "divisions": divisions})
	}
}

// divisionProposalCreateHandler proposes a division for a job. For a user who
// can decide, it adds the division at once instead, with no proposal and no
// email. The result is "added" or "proposed".
func divisionProposalCreateHandler(app core.App) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		var body struct {
			Job      string `json:"job"`
			Division string `json:"division"`
		}
		if err := e.BindBody(&body); err != nil {
			return divisionProposalFailure(http.StatusBadRequest, "invalid_request_body", "invalid request body", nil)
		}
		var response map[string]any
		var noticeIDs []string
		err := app.RunInTransaction(func(tx core.App) error {
			job, err := findProposalJob(tx, body.Job)
			if err != nil {
				return err
			}
			division, err := checkAddDivision(tx, job, body.Division)
			if err != nil {
				return err
			}
			onJob, err := divisionOnJob(tx, job.Id, division.Id)
			if err != nil {
				return err
			}
			if onJob {
				return divisionProposalFailure(http.StatusBadRequest, "division_on_job",
					fmt.Sprintf("Division %s is already on job %s. Save your entry again.", division.GetString("code"), job.GetString("number")), nil)
			}
			canDecide, _, err := jobDivisionEditor(tx, e.Auth, job)
			if err != nil {
				return err
			}
			if canDecide {
				if status, err := checkDivisionOnlyEdit(tx, job); err != nil {
					if hookErr, ok := err.(*errs.HookError); ok {
						return hookErr
					}
					return divisionProposalFailure(status, "job_not_editable", err.Error(), nil)
				}
				if noticeIDs, err = addDivisionToJob(tx, job, division.Id, e.Auth.Id); err != nil {
					return err
				}
				response = map[string]any{"result": "added"}
				return nil
			}
			open, err := findOpenDivisionProposal(tx, e.Auth, job.Id, division.Id)
			if err != nil {
				return err
			}
			if open != nil {
				return openProposalExists(open)
			}
			collection, err := tx.FindCollectionByNameOrId("job_division_proposals")
			if err != nil {
				return err
			}
			proposal := core.NewRecord(collection)
			proposal.Set("job", job.Id)
			proposal.Set("division", division.Id)
			proposal.Set("proposer", e.Auth.Id)
			proposal.Set("status", divisionProposalOpen)
			if err := tx.Save(proposal); err != nil {
				return err
			}
			// Procurement is never emailed: the list and its count are its queue.
			data := divisionNoticeData(tx, job, division.Id, "", "/jobs/"+job.Id+"/details")
			if noticeIDs, err = queueWorkflowNotice(tx, "job_division_proposed", e.Auth.Id,
				[]string{job.GetString("manager"), job.GetString("alternate_manager")},
				func(string) map[string]any { return data }); err != nil {
				return err
			}
			row, err := findOpenDivisionProposal(tx, e.Auth, job.Id, division.Id)
			if err != nil {
				return err
			}
			response = map[string]any{"result": "proposed", "proposal": row}
			return nil
		})
		if err != nil {
			var hookErr *errs.HookError
			if !errors.As(err, &hookErr) {
				// The unique index refuses a proposal made at the same moment
				// as another for the same job and division.
				if open, findErr := findOpenDivisionProposal(app, e.Auth, body.Job, body.Division); findErr == nil && open != nil {
					return openProposalExists(open)
				}
			}
			return err
		}
		sendWorkflowNotices(app, noticeIDs)
		return e.JSON(http.StatusOK, response)
	}
}

// loadOpenDivisionProposal loads a proposal that a decider acts on, with its
// job, and checks that it is still open and that auth may decide it. The
// first decider to act settles it; a second gets a clean refusal.
func loadOpenDivisionProposal(app core.App, auth *core.Record, id string) (*core.Record, *core.Record, error) {
	proposal, err := app.FindRecordById("job_division_proposals", id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, divisionProposalFailure(http.StatusNotFound, "proposal_settled",
			"This proposal was already accepted, or it no longer exists.", nil)
	}
	if err != nil {
		return nil, nil, err
	}
	if proposal.GetString("status") != divisionProposalOpen {
		return nil, nil, divisionProposalFailure(http.StatusConflict, "proposal_declined", "This proposal was already declined.", nil)
	}
	job, err := findProposalJob(app, proposal.GetString("job"))
	if err != nil {
		return nil, nil, err
	}
	canDecide, _, err := jobDivisionEditor(app, auth, job)
	if err != nil {
		return nil, nil, err
	}
	if !canDecide {
		return nil, nil, divisionProposalFailure(http.StatusForbidden, "not_a_decider",
			"Only the job's manager, its alternate manager or procurement can decide this proposal.", nil)
	}
	return proposal, job, nil
}

// divisionProposalAcceptHandler adds the proposed division to the job with 0
// hours and deletes the proposal, in one transaction. A job that was closed
// or cancelled, or a division made inactive, since the proposal is refused:
// the decider declines it instead.
func divisionProposalAcceptHandler(app core.App) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		var noticeIDs []string
		err := app.RunInTransaction(func(tx core.App) error {
			proposal, job, err := loadOpenDivisionProposal(tx, e.Auth, e.Request.PathValue("id"))
			if err != nil {
				return err
			}
			if status, err := checkDivisionOnlyEdit(tx, job); err != nil {
				if hookErr, ok := err.(*errs.HookError); ok {
					return hookErr
				}
				return divisionProposalFailure(status, "job_not_editable", err.Error(), nil)
			}
			if _, err := checkAddDivision(tx, job, proposal.GetString("division")); err != nil {
				var hookErr *errs.HookError
				if errors.As(err, &hookErr) {
					return divisionProposalFailure(hookErr.Status, hookErr.Data["proposal"].Code, hookErr.Message+" Decline the proposal instead.", nil)
				}
				return err
			}
			noticeIDs, err = addDivisionToJob(tx, job, proposal.GetString("division"), e.Auth.Id)
			return err
		})
		if err != nil {
			return err
		}
		sendWorkflowNotices(app, noticeIDs)
		return e.JSON(http.StatusOK, map[string]any{"result": "accepted"})
	}
}

// divisionProposalDeclineHandler declines an open proposal with a reason,
// which the proposer is sent. The declined proposal is kept.
func divisionProposalDeclineHandler(app core.App) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		var body struct {
			Reason string `json:"reason"`
		}
		if err := e.BindBody(&body); err != nil {
			return divisionProposalFailure(http.StatusBadRequest, "invalid_request_body", "invalid request body", nil)
		}
		reason := strings.TrimSpace(body.Reason)
		var noticeIDs []string
		err := app.RunInTransaction(func(tx core.App) error {
			proposal, job, err := loadOpenDivisionProposal(tx, e.Auth, e.Request.PathValue("id"))
			if err != nil {
				return err
			}
			if reason == "" {
				return divisionProposalFailure(http.StatusBadRequest, "reason_required", "Enter why you decline the proposal.", nil)
			}
			if len([]rune(reason)) > divisionProposalTextMax {
				return divisionProposalFailure(http.StatusBadRequest, "reason_too_long", "The reason is too long.", nil)
			}
			proposal.Set("status", divisionProposalDeclined)
			proposal.Set("decider", e.Auth.Id)
			proposal.Set("decided", types.NowDateTime())
			proposal.Set("decline_reason", reason)
			if err := tx.Save(proposal); err != nil {
				return err
			}
			data := divisionNoticeData(tx, job, proposal.GetString("division"), reason, "/division-proposals?status=declined")
			noticeIDs, err = queueWorkflowNotice(tx, "job_division_declined", e.Auth.Id, []string{proposal.GetString("proposer")},
				func(string) map[string]any { return data })
			return err
		})
		if err != nil {
			return err
		}
		sendWorkflowNotices(app, noticeIDs)
		return e.JSON(http.StatusOK, map[string]any{"result": "declined"})
	}
}
