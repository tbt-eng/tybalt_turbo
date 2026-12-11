package routes

import (
	"net/http"
	"tybalt/utilities"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

type userDefaultsResponse struct {
	DefaultDivision            string `json:"default_division" db:"default_division"`
	DefaultRole                string `json:"default_role" db:"default_role"`
	DefaultBranch              string `json:"default_branch" db:"default_branch"`
	DefaultExpensePaymentType  string `json:"default_expense_payment_type" db:"default_expense_payment_type"`
	AllowPersonalReimbursement bool   `json:"allow_personal_reimbursement" db:"allow_personal_reimbursement"`
	// The user's own submission block, for the banner that stays on while
	// they block submissions (routes/submission_block.go). Cover is the id of
	// the person who covers and CoverName their name; both are blank while
	// the block is off.
	DoNotAcceptSubmissions bool   `json:"do_not_accept_submissions" db:"do_not_accept_submissions"`
	Cover                  string `json:"cover" db:"cover"`
	CoverName              string `json:"cover_name" db:"cover_name"`
	// CoverProblem says in plain words why the cover can't approve now, so
	// the banner can warn that the user's staff can't submit. Blank when the
	// cover can approve or the block is off.
	CoverProblem string `json:"cover_problem" db:"-"`
}

func createGetUserDefaultsHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		userID := e.Auth.Id

		result := userDefaultsResponse{}
		err := app.DB().NewQuery(`
			SELECT
				COALESCE(p.default_division, '') AS default_division,
				COALESCE(p.default_role, '') AS default_role,
				COALESCE(p.default_expense_payment_type, '') AS default_expense_payment_type,
				COALESCE(ap.default_branch, '') AS default_branch,
				COALESCE(ap.allow_personal_reimbursement, 0) AS allow_personal_reimbursement,
				COALESCE(p.do_not_accept_submissions, 0) AS do_not_accept_submissions,
				COALESCE(p.cover, '') AS cover,
				TRIM(COALESCE(cp.given_name, '') || ' ' || COALESCE(cp.surname, '')) AS cover_name
			FROM users u
			LEFT JOIN profiles p ON p.uid = u.id
			LEFT JOIN profiles cp ON cp.uid = p.cover AND p.cover != ''
			LEFT JOIN admin_profiles ap ON ap.uid = u.id
			WHERE u.id = {:uid}
			LIMIT 1
		`).Bind(dbx.Params{
			"uid": userID,
		}).One(&result)
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to load user defaults", err)
		}
		if result.DoNotAcceptSubmissions {
			problem, err := utilities.CoverProblem(app, result.Cover)
			if err != nil {
				return e.Error(http.StatusInternalServerError, "failed to load user defaults", err)
			}
			result.CoverProblem = utilities.CoverProblemText(problem)
		}

		return e.JSON(http.StatusOK, result)
	}
}
