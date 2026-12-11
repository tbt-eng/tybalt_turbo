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
// on their own profile and chooses cover, the person who receives
// their staff's time sheets and expenses while it is on. HR and admin can do
// the same for another person. These routes are the only way to change
// do_not_accept_submissions and cover: the profiles update rule
// refuses both, and the server writes who set the block and when.
//
// Saving the block moves the time sheets and expenses that wait on the
// manager to cover, in the same transaction. Submissions made while
// the block is on go to cover at submit time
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

// submissionBlockState is a person's block. cover_problem says why
// cover can no longer approve ("" when it can), so a page can warn
// before anyone submits. candidates are the people who may be chosen as
// cover. covering_for lists the blocked managers that this person covers
// for while this person is blocked too: Turbo refuses the submissions of
// those managers' staff, because it never follows a second block.
type submissionBlockState struct {
	UID                    string                     `json:"uid"`
	Name                   string                     `json:"name"`
	IsApprover             bool                       `json:"is_approver"`
	DoNotAcceptSubmissions bool                       `json:"do_not_accept_submissions"`
	AlternateManager       *submissionBlockPerson     `json:"alternate_manager"`
	Cover                  *submissionBlockPerson     `json:"cover"`
	CoverProblem           string                     `json:"cover_problem"`
	CoverProblemText       string                     `json:"cover_problem_text"`
	BlockSetBy             *submissionBlockPerson     `json:"block_set_by"`
	BlockSet               string                     `json:"block_set"`
	CoverSetBy             *submissionBlockPerson     `json:"cover_set_by"`
	CoverSet               string                     `json:"cover_set"`
	Candidates             []submissionBlockCandidate `json:"candidates"`
	CoveringFor            []submissionBlockPerson    `json:"covering_for"`
}

type submissionBlockCounts struct {
	TimeSheets int `json:"time_sheets"`
	Expenses   int `json:"expenses"`
}

// submissionBlockSaveResponse is the block after a save, with the items it
// moved to cover and the items of cover's own that it
// left with the manager.
type submissionBlockSaveResponse struct {
	State submissionBlockState  `json:"state"`
	Moved submissionBlockCounts `json:"moved"`
	Kept  submissionBlockCounts `json:"kept"`
}

type saveSubmissionBlockRequest struct {
	DoNotAcceptSubmissions *bool  `json:"do_not_accept_submissions"`
	Cover                  string `json:"cover"`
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
				"message": "send do_not_accept_submissions and, when it is true, cover",
			})
		}
		var response submissionBlockSaveResponse
		err := app.RunInTransaction(func(txApp core.App) error {
			moved, kept, err := saveSubmissionBlock(txApp, e.Auth.Id, uid, *req.DoNotAcceptSubmissions, strings.TrimSpace(req.Cover))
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
		// A person who covers for a blocked manager is now blocked too, so
		// that manager's staff can't submit. Tell HR and the manager now, not
		// at the first refused submission. The notice goes once per manager.
		for _, covered := range response.State.CoveringFor {
			notifySubmissionRefused(app, &utilities.SubmissionRefusal{
				ManagerUID:  covered.ID,
				ManagerName: covered.Name,
				CoverUID:    uid,
				Problem:     utilities.CoverBlocked,
			})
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
// cover, and moves the items that wait on uid. actorUID is who
// saved it. Turning the block on without a cover uses the person's
// alternate_manager.
func saveSubmissionBlock(app core.App, actorUID string, uid string, on bool, coverUID string) (submissionBlockCounts, submissionBlockCounts, error) {
	moved := submissionBlockCounts{}
	kept := submissionBlockCounts{}
	profile, err := findProfileByUID(app, uid)
	if err != nil {
		return moved, kept, err
	}
	wasOn := profile.GetBool("do_not_accept_submissions")
	oldCover := profile.GetString("cover")
	now := types.NowDateTime()

	if !on {
		if coverUID != "" {
			return moved, kept, submissionBlockFieldError(http.StatusBadRequest, "cover", "cover_without_block",
				"Choose who receives submissions only while submissions are blocked.")
		}
		if !wasOn {
			return moved, kept, nil
		}
		profile.Set("do_not_accept_submissions", false)
		profile.Set("cover", "")
		profile.Set("cover_set_by", "")
		profile.Set("cover_set", "")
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
		if coverUID == "" {
			coverUID = profile.GetString("alternate_manager")
		}
	}
	if coverUID == "" {
		return moved, kept, submissionBlockFieldError(http.StatusBadRequest, "cover", "required",
			"Choose who receives submissions while they are blocked.")
	}
	if wasOn && coverUID == oldCover {
		return moved, kept, nil
	}
	if err := validateCover(app, uid, coverUID); err != nil {
		return moved, kept, err
	}

	profile.Set("do_not_accept_submissions", true)
	if !wasOn {
		profile.Set("block_set_by", actorUID)
		profile.Set("block_set", now)
	}
	profile.Set("cover", coverUID)
	profile.Set("cover_set_by", actorUID)
	profile.Set("cover_set", now)
	profile.Set("block_notice_sent", "")
	if err := app.SaveNoValidate(profile); err != nil {
		return moved, kept, err
	}

	previous := ""
	if wasOn {
		previous = oldCover
	}
	return moveBlockedItems(app, uid, coverUID, previous)
}

// validateCover refuses a cover who can't receive
// submissions: the manager themselves, an inactive person, a person without
// tapr or a person who is blocked themselves.
func validateCover(app core.App, managerUID string, coverUID string) error {
	if coverUID == managerUID {
		return submissionBlockFieldError(http.StatusBadRequest, "cover", "cover_self",
			"Choose another person. A manager can't cover for themselves.")
	}
	if _, err := app.FindRecordById("users", coverUID); err != nil {
		return submissionBlockFieldError(http.StatusBadRequest, "cover", "not_found", "This person doesn't exist.")
	}
	problem, err := utilities.CoverProblem(app, coverUID)
	if err != nil {
		return err
	}
	codes := map[string]string{
		utilities.CoverInactive: "cover_not_active",
		utilities.CoverNoTapr:   "cover_not_approver",
		utilities.CoverBlocked:  "cover_blocked",
	}
	if code, ok := codes[problem]; ok {
		return submissionBlockFieldError(http.StatusBadRequest, "cover", code,
			"Choose another person: "+utilities.CoverProblemText(problem)+".")
	}
	return nil
}

// pendingFilter matches a submitted item that is not yet approved, rejected
// or committed.
const pendingFilter = `submitted = true && approved = "" && rejected = "" && committed = ""`

// moveBlockedItems gives the pending items of a blocked manager to
// coverUID. It moves the items that wait on the manager directly, and,
// when cover changed from previousUID, the items that an earlier
// move or redirect gave to previousUID. Items assigned to previousUID for
// other reasons, such as previousUID's own staff, stay. Nobody approves
// their own work, so coverUID's own items don't move to coverUID: those that
// wait on the manager stay there, and kept counts them; those that
// previousUID holds stay with previousUID, who can approve them, and are not
// counted. Items that wait on the manager because the manager
// covers for another blocked manager stay too, for as long as that block is
// on with this manager as its cover: they belong to that block.
//
// An expense that a bookkeeper entered for someone else goes to the
// bookkeeper, not to a manager, so it never moves.
func moveBlockedItems(app core.App, managerUID string, coverUID string, previousUID string) (submissionBlockCounts, submissionBlockCounts, error) {
	moved := submissionBlockCounts{}
	kept := submissionBlockCounts{}
	coversForCache := map[string]bool{}
	for _, collection := range []string{"time_sheets", "expenses"} {
		filter := pendingFilter + ` && (approver = {:manager}`
		params := dbx.Params{"manager": managerUID}
		if previousUID != "" && previousUID != coverUID {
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
			// An item that this manager holds as the cover of another blocked
			// manager belongs to that block and stays: Turbo never follows a
			// second block. Once that manager has turned the block off or
			// chosen another cover, the item is this manager's to approve and
			// moves like the rest.
			if origin := record.GetString("reassigned_from"); origin != "" && record.GetString("approver") == managerUID {
				held, err := coversFor(app, managerUID, origin, coversForCache)
				if err != nil {
					return moved, kept, err
				}
				if held {
					continue
				}
			}
			if record.GetString("uid") == coverUID {
				if record.GetString("approver") == managerUID {
					kept.add(collection)
				}
				continue
			}
			record.Set("approver", coverUID)
			record.Set("reassigned_from", managerUID)
			// Only the approver changes; legacy values elsewhere in the
			// record must not stop the move.
			if err := app.SaveNoValidate(record); err != nil {
				return moved, kept, err
			}
			moved.add(collection)
		}
	}
	return moved, kept, nil
}

// coversFor reports whether coverUID is now the cover of managerUID's active
// block. cache holds the answers by managerUID for one move.
func coversFor(app core.App, coverUID string, managerUID string, cache map[string]bool) (bool, error) {
	if held, ok := cache[managerUID]; ok {
		return held, nil
	}
	held := false
	profile, err := app.FindFirstRecordByData("profiles", "uid", managerUID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	if err == nil {
		held = profile.GetBool("do_not_accept_submissions") && profile.GetString("cover") == coverUID
	}
	cache[managerUID] = held
	return held, nil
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
	state := submissionBlockState{UID: uid, Candidates: []submissionBlockCandidate{}, CoveringFor: []submissionBlockPerson{}}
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
	state.Cover = submissionBlockPersonFor(app, profile.GetString("cover"))
	state.BlockSetBy = submissionBlockPersonFor(app, profile.GetString("block_set_by"))
	state.BlockSet = dateString(profile, "block_set")
	state.CoverSetBy = submissionBlockPersonFor(app, profile.GetString("cover_set_by"))
	state.CoverSet = dateString(profile, "cover_set")
	if state.DoNotAcceptSubmissions {
		state.CoverProblem, err = utilities.CoverProblem(app, profile.GetString("cover"))
		if err != nil {
			return state, err
		}
		state.CoverProblemText = utilities.CoverProblemText(state.CoverProblem)
		covered, err := app.FindRecordsByFilter("profiles", "do_not_accept_submissions = true && cover = {:uid}", "surname,given_name,uid", 0, 0, dbx.Params{"uid": uid})
		if err != nil {
			return state, err
		}
		for _, other := range covered {
			state.CoveringFor = append(state.CoveringFor, submissionBlockPerson{ID: other.GetString("uid"), Name: utilities.ProfileDisplayName(other)})
		}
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
// manager's cover when the manager is blocked
// (utilities.RouteSubmission). Otherwise it goes to the manager, whatever
// approver the draft holds: a draft saved under an earlier manager, or
// redirected and then recalled, must not go to a person who is no longer
// the manager and may be blocked. A bookkeeper-entered expense goes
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
	if record.GetString("approver") == managerUID && record.GetString("reassigned_from") == "" {
		return next, 0, nil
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
// manager's cover can't approve. It runs after the refused
// submission's transaction, so the mark it sets is kept. When no notice goes
// out, it removes the mark so that a later refusal sends one.
func notifySubmissionRefused(app core.App, refusal *utilities.SubmissionRefusal) {
	claimed, err := utilities.ClaimBlockNotice(app, refusal.ManagerUID)
	if err != nil {
		app.Logger().Error("error marking the submission block notice", "manager_uid", refusal.ManagerUID, "error", err)
		return
	}
	if !claimed {
		return
	}
	created, err := notifications.QueueCoverUnavailableNotifications(app, refusal.ManagerUID, refusal.CoverUID, refusal.Problem)
	if err != nil {
		app.Logger().Error("error queueing the submission block notice", "manager_uid", refusal.ManagerUID, "error", err)
	}
	if err != nil || created == 0 {
		// Nobody was told, so the next refused submission must try again.
		if clearErr := utilities.ClearBlockNotice(app, refusal.ManagerUID); clearErr != nil {
			app.Logger().Error("error clearing the submission block notice mark", "manager_uid", refusal.ManagerUID, "error", clearErr)
		}
	}
}
