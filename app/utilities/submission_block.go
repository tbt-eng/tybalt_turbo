package utilities

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

// Submission block (issue 143). A manager who is away turns on
// do_not_accept_submissions on their own profile, or HR or admin does it for
// them, and chooses cover: the person who receives the time sheets
// and expenses of the manager's staff while the block is on. Turbo sets the
// approver of each item to cover when it is submitted, and moves
// the items that already wait on the manager when the block is saved. Who may
// approve is still decided by the approver field alone.

// Reasons that cover can't approve. Empty means it can.
const (
	CoverMissing  = "missing"
	CoverInactive = "inactive"
	CoverNoTapr   = "no_tapr"
	CoverBlocked  = "blocked"
	CoverSelf     = "self"
)

// SubmissionRefusedCode is the error code of a submission refused because
// the manager is blocked and their cover can't approve.
const SubmissionRefusedCode = "manager_blocked_cover_unavailable"

// CoverProblemText says in plain words why cover can't
// approve.
func CoverProblemText(problem string) string {
	switch problem {
	case CoverMissing:
		return "no one is chosen to cover"
	case CoverInactive:
		return "they are no longer active"
	case CoverNoTapr:
		return "they can no longer approve time sheets"
	case CoverBlocked:
		return "they aren't accepting submissions themselves"
	case CoverSelf:
		return "a manager can't cover for themselves"
	}
	return ""
}

// CoverProblem returns why coverUID can't receive submissions
// now, or "" when they can. They must be active, hold tapr and not be blocked
// themselves. This is the check at submit time; a save of the block also
// refuses the manager themselves.
func CoverProblem(app core.App, coverUID string) (string, error) {
	if coverUID == "" {
		return CoverMissing, nil
	}
	active, err := IsUserActive(app, coverUID)
	if err != nil {
		return "", err
	}
	if !active {
		return CoverInactive, nil
	}
	hasTapr, err := HasClaimByUserID(app, coverUID, "tapr")
	if err != nil {
		return "", err
	}
	if !hasTapr {
		return CoverNoTapr, nil
	}
	blocked, err := IsSubmissionBlocked(app, coverUID)
	if err != nil {
		return "", err
	}
	if blocked {
		return CoverBlocked, nil
	}
	return "", nil
}

// IsSubmissionBlocked reports whether uid has the block on. A user with no
// profile is not blocked.
func IsSubmissionBlocked(app core.App, uid string) (bool, error) {
	profile, err := app.FindFirstRecordByData("profiles", "uid", uid)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return profile.GetBool("do_not_accept_submissions"), nil
}

// SubmissionRoute is where a submission goes.
type SubmissionRoute struct {
	// Approver receives the item.
	Approver string
	// Blocked is true when the manager has the block on.
	Blocked bool
	// Redirected is true when Approver is the manager's cover.
	// ReassignedFrom is then the manager.
	Redirected     bool
	ReassignedFrom string
}

// SubmissionRefusal is the error RouteSubmission returns when the manager is
// blocked and their cover can't approve. Turbo never follows the
// cover of a blocked cover.
type SubmissionRefusal struct {
	ManagerUID  string
	ManagerName string
	CoverUID    string
	Problem     string
}

func (r *SubmissionRefusal) Error() string {
	name := r.ManagerName
	if name == "" {
		name = "Your manager"
	}
	return fmt.Sprintf("%s isn't accepting submissions and the person covering for them can't approve right now. Please contact HR.", name)
}

// RouteSubmission decides the approver of an item that submitterUID submits
// and that would go to managerUID. When the manager has the block on, the
// item goes to their cover, except:
//   - the cover's own item stays with the manager, because nobody
//     approves their own work;
//   - the manager's own item is not covered by their block;
//   - when the cover can't approve, the submission is refused with
//     a *SubmissionRefusal.
func RouteSubmission(app core.App, submitterUID string, managerUID string) (SubmissionRoute, error) {
	route := SubmissionRoute{Approver: managerUID}
	if managerUID == "" || managerUID == submitterUID {
		return route, nil
	}
	profile, err := app.FindFirstRecordByData("profiles", "uid", managerUID)
	if errors.Is(err, sql.ErrNoRows) {
		return route, nil
	}
	if err != nil {
		return route, err
	}
	if !profile.GetBool("do_not_accept_submissions") {
		return route, nil
	}
	route.Blocked = true
	coverUID := profile.GetString("cover")
	if coverUID == submitterUID {
		return route, nil
	}
	problem, err := CoverProblem(app, coverUID)
	if err != nil {
		return route, err
	}
	if problem != "" {
		return route, &SubmissionRefusal{
			ManagerUID:  managerUID,
			ManagerName: ProfileDisplayName(profile),
			CoverUID:    coverUID,
			Problem:     problem,
		}
	}
	// The cover can approve now, so a later problem is a new one: HR and the
	// manager are told again.
	if !profile.GetDateTime("block_notice_sent").IsZero() {
		if err := ClearBlockNotice(app, managerUID); err != nil {
			return route, err
		}
	}
	route.Approver = coverUID
	route.Redirected = true
	route.ReassignedFrom = managerUID
	return route, nil
}

// ProfileDisplayName is "Given Surname".
func ProfileDisplayName(profile *core.Record) string {
	if profile == nil {
		return ""
	}
	return strings.TrimSpace(profile.GetString("given_name") + " " + profile.GetString("surname"))
}

// UserDisplayName is the name on uid's profile, or "" when they have none.
func UserDisplayName(app core.App, uid string) string {
	if uid == "" {
		return ""
	}
	profile, err := app.FindFirstRecordByData("profiles", "uid", uid)
	if err != nil {
		return ""
	}
	return ProfileDisplayName(profile)
}

// ClaimBlockNotice marks that HR and the blocked manager were told that the
// manager's cover can't approve. It returns true for the one caller
// that should send the notice: the mark is set only where it was blank, in one
// statement, so two refused submissions at once send one notice. Saving a new
// cover, turning the block off, a submission that the cover receives, or a
// notice that could not be sent clears the mark (ClearBlockNotice).
func ClaimBlockNotice(app core.App, managerUID string) (bool, error) {
	result, err := app.DB().NewQuery(`
		UPDATE profiles
		SET block_notice_sent = {:now}
		WHERE uid = {:uid}
		  AND do_not_accept_submissions = 1
		  AND COALESCE(block_notice_sent, '') = ''
	`).Bind(dbx.Params{
		"uid": managerUID,
		"now": time.Now().UTC().Format("2006-01-02 15:04:05.000Z"),
	}).Execute()
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected == 1, nil
}

// ClearBlockNotice removes the mark that ClaimBlockNotice set, so the next
// refused submission tells HR and the manager again.
func ClearBlockNotice(app core.App, managerUID string) error {
	_, err := app.DB().NewQuery(`
		UPDATE profiles
		SET block_notice_sent = ''
		WHERE uid = {:uid}
	`).Bind(dbx.Params{"uid": managerUID}).Execute()
	return err
}
