package hooks

import (
	"net/http"
	"tybalt/errs"
	"tybalt/utilities"

	"github.com/pocketbase/pocketbase/core"
)

// addLimitDrivenClaimGuards refuses writes through the collection API to
// user_claims rows of po_approver and project_authorization. Those claims come
// and go only with the limits that HR sets (routes/approver_limits.go), so an
// admin cannot leave a claim without a limit through
// /api/collections/user_claims. Server code that saves with app.Save is not a
// request, so these hooks do not fire for it. A superuser keeps the dashboard
// as an escape hatch. This is a somewhat circuitous way to keep a claim and
// its limit together; see descriptions/approver_claims_and_limits.md.
func addLimitDrivenClaimGuards(app core.App) {
	app.OnRecordCreateRequest("user_claims").BindFunc(func(e *core.RecordRequestEvent) error {
		if err := refuseLimitDrivenClaimWrite(e, e.Record.GetString("cid")); err != nil {
			return AnnotateHookError(app, e, err)
		}
		return e.Next()
	})
	app.OnRecordUpdateRequest("user_claims").BindFunc(func(e *core.RecordRequestEvent) error {
		// Check the claim before and after, so a row cannot move into or out
		// of a limit-driven claim.
		for _, cid := range []string{e.Record.Original().GetString("cid"), e.Record.GetString("cid")} {
			if err := refuseLimitDrivenClaimWrite(e, cid); err != nil {
				return AnnotateHookError(app, e, err)
			}
		}
		return e.Next()
	})
	app.OnRecordDeleteRequest("user_claims").BindFunc(func(e *core.RecordRequestEvent) error {
		if err := refuseLimitDrivenClaimWrite(e, e.Record.GetString("cid")); err != nil {
			return AnnotateHookError(app, e, err)
		}
		return e.Next()
	})
}

func refuseLimitDrivenClaimWrite(e *core.RecordRequestEvent, cid string) error {
	if e.HasSuperuserAuth() || cid == "" {
		return nil
	}
	claim, err := e.App.FindRecordById("claims", cid)
	if err != nil {
		// An unknown claim is not limit-driven; the save's own checks refuse it.
		return nil
	}
	name := claim.GetString("name")
	if !utilities.IsLimitDrivenClaim(name) {
		return nil
	}
	return &errs.HookError{
		Status:  http.StatusForbidden,
		Message: name + " is given and removed by setting approval limits, not as a claim",
		Data: map[string]errs.CodeError{
			"cid": {
				Code:    "claim_set_by_limits",
				Message: name + " is given and removed by setting approval limits, not as a claim.",
			},
		},
	}
}
