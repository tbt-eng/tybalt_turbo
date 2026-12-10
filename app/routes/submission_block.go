package routes

import (
	"database/sql"
	_ "embed"
	"errors"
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

// Submission block routes (issue 143). A manager turns the block on or off
// on their own profile and chooses block_alternate, the person who receives
// their staff's time sheets and expenses while it is on. HR and admin can do
// the same for another person. These routes are the only way to change
// do_not_accept_submissions and block_alternate: the profiles update rule
// refuses both, and the server writes who set the block and when.
//
// Saving the block moves the time sheets and expenses that wait on the
// manager to block_alternate, in the same transaction. Submissions made while
// the block is on go to block_alternate at submit time
// (utilities.RouteSubmission). Turning the block off moves nothing back.
//
//	GET  /api/submission_block/{uid}   the person, hr or admin
//	POST /api/submission_block/{uid}   the person, hr or admin
func bindSubmissionBlockRoutes(app core.App, se *core.ServeEvent) {
	g := se.Router.Group("/api/submission_block")
	g.Bind(apis.RequireAuth("users"))
	g.GET("/{uid}", createGetSubmissionBlockHandler(app))
	g.POST("/{uid}", createSaveSubmissionBlockHandler(app))
}

//go:embed submission_block_candidates.sql
var submissionBlockCandidatesQuery string

type submissionBlockPerson struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type submissionBlockCandidate struct {
	ID        string `db:"id" json:"id"`
	GivenName string `db:"given_name" json:"given_name"`
	Surname   string `db:"surname" json:"surname"`
}

// submissionBlockState is a person's block. block_alternate_problem says why
// block_alternate can no longer approve ("" when it can), so a page can warn
// before anyone submits. candidates are the people who may be chosen as
// block_alternate.
type submissionBlockState struct {
	UID                       string                     `json:"uid"`
	Name                      string                     `json:"name"`
	IsApprover                bool                       `json:"is_approver"`
	DoNotAcceptSubmissions    bool                       `json:"do_not_accept_submissions"`
	AlternateManager          *submissionBlockPerson     `json:"alternate_manager"`
	BlockAlternate            *submissionBlockPerson     `json:"block_alternate"`
	BlockAlternateProblem     string                     `json:"block_alternate_problem"`
	BlockAlternateProblemText string                     `json:"block_alternate_problem_text"`
	BlockSetBy                *submissionBlockPerson     `json:"block_set_by"`
	BlockSet                  string                     `json:"block_set"`
	BlockAlternateSetBy       *submissionBlockPerson     `json:"block_alternate_set_by"`
	BlockAlternateSet         string                     `json:"block_alternate_set"`
	Candidates                []submissionBlockCandidate `json:"candidates"`
}

type submissionBlockCounts struct {
	TimeSheets int `json:"time_sheets"`
	Expenses   int `json:"expenses"`
}

// submissionBlockSaveResponse is the block after a save, with the items it
// moved to block_alternate and the items of block_alternate's own that it
// left with the manager.
type submissionBlockSaveResponse struct {
	State submissionBlockState  `json:"state"`
	Moved submissionBlockCounts `json:"moved"`
	Kept  submissionBlockCounts `json:"kept"`
}

type saveSubmissionBlockRequest struct {
	DoNotAcceptSubmissions *bool  `json:"do_not_accept_submissions"`
	BlockAlternate         string `json:"block_alternate"`
}

// requireSubmissionBlockAccess lets the person, hr and admin through.
func requireSubmissionBlockAccess(app core.App, e *core.RequestEvent, uid string) error {
	if e.Auth != nil && e.Auth.Id == uid {
		return nil
	}
	for _, claim := range []string{"hr", "admin"} {
		ok, err := utilities.HasClaim(app, e.Auth, claim)
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to check claims", err)
		}
		if ok {
			return nil
		}
	}
	return apis.NewForbiddenError("you can't change submissions for this person", nil)
}

func createGetSubmissionBlockHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		uid := strings.TrimSpace(e.Request.PathValue("uid"))
		if err := requireSubmissionBlockAccess(app, e, uid); err != nil {
			return err
		}
		state, err := loadSubmissionBlockState(app, uid)
		if err != nil {
			return submissionBlockResponseError(e, err)
		}
		return e.JSON(http.StatusOK, state)
	}
}

func createSaveSubmissionBlockHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		uid := strings.TrimSpace(e.Request.PathValue("uid"))
		if err := requireSubmissionBlockAccess(app, e, uid); err != nil {
			return err
		}
		var req saveSubmissionBlockRequest
		if err := e.BindBody(&req); err != nil || req.DoNotAcceptSubmissions == nil {
			return e.JSON(http.StatusBadRequest, map[string]any{
				"code":    "invalid_request_body",
				"message": "send do_not_accept_submissions and, when it is true, block_alternate",
			})
		}
		var response submissionBlockSaveResponse
		err := app.RunInTransaction(func(txApp core.App) error {
			moved, kept, err := saveSubmissionBlock(txApp, e.Auth.Id, uid, *req.DoNotAcceptSubmissions, strings.TrimSpace(req.BlockAlternate))
			if err != nil {
				return err
			}
			state, err := loadSubmissionBlockState(txApp, uid)
			response = submissionBlockSaveResponse{State: state, Moved: moved, Kept: kept}
			return err
		})
		if err != nil {
			return submissionBlockResponseError(e, err)
		}
		return e.JSON(http.StatusOK, response)
	}
}

func submissionBlockFieldError(status int, field string, code string, message string) error {
	return &errs.HookError{
		Status:  status,
		Message: "submission block validation error",
		Data:    map[string]errs.CodeError{field: {Code: code, Message: message}},
	}
}

func findProfileByUID(app core.App, uid string) (*core.Record, error) {
	profile, err := app.FindFirstRecordByData("profiles", "uid", uid)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, submissionBlockFieldError(http.StatusNotFound, "uid", "not_found", "This person has no profile.")
	}
	return profile, err
}

// saveSubmissionBlock turns the block of uid on or off, or changes its
// block_alternate, and moves the items that wait on uid. actorUID is who
// saved it. Turning the block on without a block_alternate uses the person's
// alternate_manager.
func saveSubmissionBlock(app core.App, actorUID string, uid string, on bool, alternateUID string) (submissionBlockCounts, submissionBlockCounts, error) {
	moved := submissionBlockCounts{}
	kept := submissionBlockCounts{}
	profile, err := findProfileByUID(app, uid)
	if err != nil {
		return moved, kept, err
	}
	wasOn := profile.GetBool("do_not_accept_submissions")
	oldAlternate := profile.GetString("block_alternate")
	now := types.NowDateTime()

	if !on {
		if alternateUID != "" {
			return moved, kept, submissionBlockFieldError(http.StatusBadRequest, "block_alternate", "block_alternate_without_block",
				"Choose who receives submissions only while submissions are blocked.")
		}
		if !wasOn {
			return moved, kept, nil
		}
		profile.Set("do_not_accept_submissions", false)
		profile.Set("block_alternate", "")
		profile.Set("block_alternate_set_by", "")
		profile.Set("block_alternate_set", "")
		profile.Set("block_notice_sent", "")
		profile.Set("block_set_by", actorUID)
		profile.Set("block_set", now)
		// The profile may hold legacy values that its field rules now refuse,
		// such as a name with a space. Only the block fields change here.
		return moved, kept, app.SaveNoValidate(profile)
	}

	if !wasOn {
		isApprover, err := utilities.HasClaimByUserID(app, uid, "tapr")
		if err != nil {
			return moved, kept, err
		}
		if !isApprover {
			return moved, kept, submissionBlockFieldError(http.StatusBadRequest, "do_not_accept_submissions", "not_an_approver",
				"Only a person who approves time sheets can block submissions.")
		}
		if alternateUID == "" {
			alternateUID = profile.GetString("alternate_manager")
		}
	}
	if alternateUID == "" {
		return moved, kept, submissionBlockFieldError(http.StatusBadRequest, "block_alternate", "required",
			"Choose who receives submissions while they are blocked.")
	}
	if wasOn && alternateUID == oldAlternate {
		return moved, kept, nil
	}
	if err := validateBlockAlternate(app, uid, alternateUID); err != nil {
		return moved, kept, err
	}

	profile.Set("do_not_accept_submissions", true)
	if !wasOn {
		profile.Set("block_set_by", actorUID)
		profile.Set("block_set", now)
	}
	profile.Set("block_alternate", alternateUID)
	profile.Set("block_alternate_set_by", actorUID)
	profile.Set("block_alternate_set", now)
	profile.Set("block_notice_sent", "")
	if err := app.SaveNoValidate(profile); err != nil {
		return moved, kept, err
	}

	previous := ""
	if wasOn {
		previous = oldAlternate
	}
	return moveBlockedItems(app, uid, alternateUID, previous)
}

// validateBlockAlternate refuses a block_alternate who can't receive
// submissions: the manager themselves, an inactive person, a person without
// tapr or a person who is blocked themselves.
func validateBlockAlternate(app core.App, managerUID string, alternateUID string) error {
	if alternateUID == managerUID {
		return submissionBlockFieldError(http.StatusBadRequest, "block_alternate", "block_alternate_self",
			"Choose another person. A manager can't cover for themselves.")
	}
	if _, err := app.FindRecordById("users", alternateUID); err != nil {
		return submissionBlockFieldError(http.StatusBadRequest, "block_alternate", "not_found", "This person doesn't exist.")
	}
	problem, err := utilities.BlockAlternateProblem(app, alternateUID)
	if err != nil {
		return err
	}
	codes := map[string]string{
		utilities.BlockAlternateInactive: "block_alternate_not_active",
		utilities.BlockAlternateNoTapr:   "block_alternate_not_approver",
		utilities.BlockAlternateBlocked:  "block_alternate_blocked",
	}
	if code, ok := codes[problem]; ok {
		return submissionBlockFieldError(http.StatusBadRequest, "block_alternate", code,
			"Choose another person: "+utilities.BlockAlternateProblemText(problem)+".")
	}
	return nil
}

// pendingFilter matches a submitted item that is not yet approved, rejected
// or committed.
const pendingFilter = `submitted = true && approved = "" && rejected = "" && committed = ""`

// moveBlockedItems gives the pending items of a blocked manager to
// alternateUID. It moves the items that wait on the manager directly, and,
// when block_alternate changed from previousUID, the items that an earlier
// move or redirect gave to previousUID. Items assigned to previousUID for
// other reasons, such as previousUID's own staff, stay. alternateUID's own
// items go to, or stay with, the manager, because nobody approves their own
// work; kept counts them. Items that wait on the manager because the manager
// covers for another blocked manager stay too: they belong to that block.
//
// An expense that a bookkeeper entered for someone else goes to the
// bookkeeper, not to a manager, so it never moves.
func moveBlockedItems(app core.App, managerUID string, alternateUID string, previousUID string) (submissionBlockCounts, submissionBlockCounts, error) {
	moved := submissionBlockCounts{}
	kept := submissionBlockCounts{}
	for _, collection := range []string{"time_sheets", "expenses"} {
		filter := pendingFilter + ` && ((approver = {:manager} && reassigned_from = "")`
		params := dbx.Params{"manager": managerUID}
		if previousUID != "" && previousUID != alternateUID {
			filter += ` || (approver = {:previous} && reassigned_from = {:manager})`
			params["previous"] = previousUID
		}
		filter += `)`
		if collection == "expenses" {
			filter += ` && (creator = "" || creator = uid)`
		}
		records, err := app.FindRecordsByFilter(collection, filter, "", 0, 0, params)
		if err != nil {
			return moved, kept, err
		}
		for _, record := range records {
			count := &moved
			if record.GetString("uid") == alternateUID {
				count = &kept
				if record.GetString("approver") == managerUID {
					count.add(collection)
					continue
				}
				record.Set("approver", managerUID)
				record.Set("reassigned_from", "")
			} else {
				record.Set("approver", alternateUID)
				record.Set("reassigned_from", managerUID)
			}
			// Only the approver changes; legacy values elsewhere in the
			// record must not stop the move.
			if err := app.SaveNoValidate(record); err != nil {
				return moved, kept, err
			}
			count.add(collection)
		}
	}
	return moved, kept, nil
}

func (c *submissionBlockCounts) add(collection string) {
	if collection == "time_sheets" {
		c.TimeSheets++
	} else {
		c.Expenses++
	}
}

func submissionBlockPersonFor(app core.App, uid string) *submissionBlockPerson {
	if uid == "" {
		return nil
	}
	return &submissionBlockPerson{ID: uid, Name: utilities.UserDisplayName(app, uid)}
}

func dateString(record *core.Record, field string) string {
	value := record.GetDateTime(field)
	if value.IsZero() {
		return ""
	}
	return value.String()
}

func loadSubmissionBlockState(app core.App, uid string) (submissionBlockState, error) {
	state := submissionBlockState{UID: uid, Candidates: []submissionBlockCandidate{}}
	profile, err := findProfileByUID(app, uid)
	if err != nil {
		return state, err
	}
	state.Name = utilities.ProfileDisplayName(profile)
	state.IsApprover, err = utilities.HasClaimByUserID(app, uid, "tapr")
	if err != nil {
		return state, err
	}
	state.DoNotAcceptSubmissions = profile.GetBool("do_not_accept_submissions")
	state.AlternateManager = submissionBlockPersonFor(app, profile.GetString("alternate_manager"))
	state.BlockAlternate = submissionBlockPersonFor(app, profile.GetString("block_alternate"))
	state.BlockSetBy = submissionBlockPersonFor(app, profile.GetString("block_set_by"))
	state.BlockSet = dateString(profile, "block_set")
	state.BlockAlternateSetBy = submissionBlockPersonFor(app, profile.GetString("block_alternate_set_by"))
	state.BlockAlternateSet = dateString(profile, "block_alternate_set")
	if state.DoNotAcceptSubmissions {
		state.BlockAlternateProblem, err = utilities.BlockAlternateProblem(app, profile.GetString("block_alternate"))
		if err != nil {
			return state, err
		}
		state.BlockAlternateProblemText = utilities.BlockAlternateProblemText(state.BlockAlternateProblem)
	}
	if err := app.DB().NewQuery(submissionBlockCandidatesQuery).Bind(dbx.Params{"uid": uid}).All(&state.Candidates); err != nil {
		return state, err
	}
	return state, nil
}

func submissionBlockResponseError(e *core.RequestEvent, err error) error {
	var hookErr *errs.HookError
	if errors.As(err, &hookErr) {
		return e.JSON(hookErr.Status, hookErr)
	}
	return e.Error(http.StatusInternalServerError, "failed to save the submission block", err)
}

// routeExpenseSubmission sets the approver of an expense that is being
// submitted. An expense that goes to the submitter's manager goes to the
// manager's block_alternate when the manager is blocked
// (utilities.RouteSubmission). An expense redirected earlier and then
// recalled goes back to the manager once the block is off. Otherwise the
// approver that the draft save set stays. A bookkeeper-entered expense goes
// to its creator and is not routed. On failure it returns the status to
// answer with; a refusal is a *utilities.SubmissionRefusal.
func routeExpenseSubmission(app core.App, record *core.Record) (utilities.SubmissionRoute, int, error) {
	uid := record.GetString("uid")
	route := utilities.SubmissionRoute{Approver: record.GetString("approver")}
	if creator := record.GetString("creator"); creator != "" && creator != uid {
		return route, 0, nil
	}
	profile, err := app.FindFirstRecordByData("profiles", "uid", uid)
	if err != nil {
		return route, http.StatusBadRequest, &CodeError{Code: "no_profile_found_for_uid", Message: "no profile found for uid"}
	}
	managerUID := profile.GetString("manager")
	next, err := utilities.RouteSubmission(app, uid, managerUID)
	if err != nil {
		return route, http.StatusInternalServerError, err
	}
	if next.Redirected {
		record.Set("approver", next.Approver)
		record.Set("reassigned_from", next.ReassignedFrom)
		return next, 0, nil
	}
	if !next.Blocked && record.GetString("reassigned_from") == "" {
		return route, 0, nil
	}
	active, err := utilities.IsUserActive(app, managerUID)
	if err != nil {
		return route, http.StatusInternalServerError, err
	}
	if !active {
		return route, http.StatusBadRequest, &CodeError{Code: "approver_not_active", Message: "the approver (your manager) is not an active user"}
	}
	hasTapr, err := utilities.HasClaimByUserID(app, managerUID, "tapr")
	if err != nil {
		return route, http.StatusInternalServerError, err
	}
	if !hasTapr {
		return route, http.StatusBadRequest, &CodeError{Code: "unqualified_approver", Message: "the approver must have the tapr claim"}
	}
	record.Set("approver", managerUID)
	record.Set("reassigned_from", "")
	return next, 0, nil
}

// submissionRouteResponse tells the submitter where their item went, so the
// page can say so when the manager's block sent it to someone else.
func submissionRouteResponse(app core.App, route utilities.SubmissionRoute) map[string]any {
	response := map[string]any{
		"approver":      route.Approver,
		"approver_name": utilities.UserDisplayName(app, route.Approver),
		"redirected":    route.Redirected,
	}
	if route.Redirected {
		response["manager"] = route.ReassignedFrom
		response["manager_name"] = utilities.UserDisplayName(app, route.ReassignedFrom)
	}
	return response
}

// notifySubmissionRefused tells HR and the blocked manager, once, that the
// manager's block_alternate can't approve. It runs after the refused
// submission's transaction, so the mark it sets is kept.
func notifySubmissionRefused(app core.App, refusal *utilities.SubmissionRefusal) {
	claimed, err := utilities.ClaimBlockNotice(app, refusal.ManagerUID)
	if err != nil {
		app.Logger().Error("error marking the submission block notice", "manager_uid", refusal.ManagerUID, "error", err)
		return
	}
	if !claimed {
		return
	}
	if err := notifications.QueueBlockAlternateUnavailableNotifications(app, refusal.ManagerUID, refusal.AlternateUID, refusal.Problem); err != nil {
		app.Logger().Error("error queueing the submission block notice", "manager_uid", refusal.ManagerUID, "error", err)
	}
}
