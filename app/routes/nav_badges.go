package routes

import (
	"net/http"
	"strings"
	"tybalt/utilities"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

const (
	navTimeSheetsPendingHref     = "/time/sheets/pending"
	navExpensesPendingHref       = "/expenses/pending"
	navPurchaseOrdersPendingHref = "/pos/pending"
	navExpenseCommitQueueHref    = "/reports/expense/queue"
	navExpenseSettlementHref     = "/expenses/settlement"
	navExpenseUncommitQueueHref  = "/expenses/uncommit-requests"
	navAbsorbProposalsHref       = "/absorb/proposals"
	navDivisionProposalsHref     = "/division-proposals"
)

var navPendingPurchaseOrdersCountQuery string

func init() {
	navPendingPurchaseOrdersCountQuery = strings.ReplaceAll(`
		WITH visibility_base AS (
		__PO_VISIBILITY_BASE__
		)
		SELECT COUNT(*)
		FROM visibility_base
		WHERE is_unapproved_actionable_now = 1
	`, poVisibilityBaseToken, poVisibilityBaseQuery)
}

func countNavRows(app core.App, query string, params dbx.Params) (int, error) {
	var count int
	err := app.DB().NewQuery(query).Bind(params).Row(&count)
	return count, err
}

func createGetNavBadgesHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		if e.Auth == nil {
			return e.Error(http.StatusUnauthorized, "unauthorized", nil)
		}

		counts := map[string]int{}
		if err := addProjectWorkflowBadges(app, e.Auth, counts); err != nil {
			return err
		}
		userID := e.Auth.Id

		timeSheetsPendingCount, err := countNavRows(app, `
			SELECT COUNT(*)
			FROM (
				SELECT te.tsid
				FROM time_entries te
				INNER JOIN time_sheets ts ON te.tsid = ts.id
				WHERE ts.approver = {:uid}
				  AND ts.approved = ''
				GROUP BY te.tsid
			)
		`, dbx.Params{"uid": userID})
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to count pending time sheets", err)
		}
		counts[navTimeSheetsPendingHref] = timeSheetsPendingCount

		expensesPendingCount, err := countNavRows(
			app,
			buildCountQuery(wherePending),
			dbx.Params{"auth": userID},
		)
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to count pending expenses", err)
		}
		counts[navExpensesPendingHref] = expensesPendingCount

		purchaseOrdersPendingCount, err := countNavRows(
			app,
			navPendingPurchaseOrdersCountQuery,
			purchaseOrderVisibilityParams(app, userID, "all", "", "", 0),
		)
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to count pending purchase orders", err)
		}
		counts[navPurchaseOrdersPendingHref] = purchaseOrdersPendingCount

		hasCommit, err := utilities.HasClaim(app, e.Auth, "commit")
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to check commit claim", err)
		}
		if hasCommit {
			commitQueueCount, err := countNavRows(app, `
				SELECT COUNT(*)
				FROM expenses e
				LEFT JOIN currencies cur ON cur.id = e.currency
				WHERE e.submitted = 1
				  AND e.committed = ''
				  AND e.approved != ''
				  AND e.rejected = ''
				  AND NOT (
				    COALESCE(cur.code, 'CAD') != 'CAD'
				    AND e.payment_type IN ('OnAccount', 'CorporateCreditCard')
				    AND COALESCE(e.settled, '') = ''
				  )
			`, dbx.Params{})
			if err != nil {
				return e.Error(http.StatusInternalServerError, "failed to count expense commit queue", err)
			}
			counts[navExpenseCommitQueueHref] = commitQueueCount
		}

		hasPayablesAdmin, err := utilities.HasClaim(app, e.Auth, "payables_admin")
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to check payables_admin claim", err)
		}
		if hasPayablesAdmin {
			settlementCount, err := countNavRows(app, `
				SELECT COUNT(*)
				FROM expenses e
				LEFT JOIN currencies cur ON cur.id = e.currency
				WHERE (`+expenseSettlementQueueCondition+`)
				  AND COALESCE(e.settled, '') = ''
			`, dbx.Params{})
			if err != nil {
				return e.Error(http.StatusInternalServerError, "failed to count expense settlement queue", err)
			}
			counts[navExpenseSettlementHref] = settlementCount
		}

		hasAdmin, err := utilities.HasClaim(app, e.Auth, "admin")
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to check admin claim", err)
		}
		if hasAdmin {
			uncommitRequestsCount, err := countNavRows(app, `
				SELECT COUNT(*)
				FROM expense_uncommit_requests
				WHERE status = 'pending'
			`, dbx.Params{})
			if err != nil {
				return e.Error(http.StatusInternalServerError, "failed to count expense uncommit requests", err)
			}
			counts[navExpenseUncommitQueueHref] = uncommitRequestsCount
		}

		hasAbsorb, err := utilities.HasClaim(app, e.Auth, "absorb")
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to check absorb claim", err)
		}
		if hasAbsorb {
			absorbProposalsCount, err := countNavRows(app, `
				SELECT COUNT(*)
				FROM absorb_proposals
				WHERE status = 'pending'
			`, dbx.Params{})
			if err != nil {
				return e.Error(http.StatusInternalServerError, "failed to count absorb proposals", err)
			}
			counts[navAbsorbProposalsHref] = absorbProposalsCount
		}

		// Open division proposals this user can decide: every one for
		// procurement, else those on the jobs they manage or are the alternate
		// manager of.
		hasJob, err := utilities.HasClaim(app, e.Auth, "job")
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to check job claim", err)
		}
		divisionProposalsCount, err := countNavRows(app, `
			SELECT COUNT(*)
			FROM job_division_proposals p
			JOIN jobs j ON j.id = p.job
			WHERE p.status = 'Open'
			  AND ({:all} OR j.manager = {:uid} OR j.alternate_manager = {:uid})
		`, dbx.Params{"all": hasJob, "uid": userID})
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to count division proposals", err)
		}
		counts[navDivisionProposalsHref] = divisionProposalsCount

		return e.JSON(http.StatusOK, counts)
	}
}
