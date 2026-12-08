package routes

import (
	"net/http"

	"github.com/pocketbase/pocketbase/core"
)

type projectAuthorizationLimitsRow struct {
	ID        string `db:"id" json:"id"`
	UID       string `db:"uid" json:"uid"`
	GivenName string `db:"given_name" json:"given_name"`
	Surname   string `db:"surname" json:"surname"`
	HasLimit  bool   `db:"has_limit" json:"has_limit"`
	MaxValue  int64  `db:"max_value" json:"max_value"`
}

type projectAuthorizationLimitsResponse struct {
	Items []projectAuthorizationLimitsRow `json:"items"`
}

// createGetProjectAuthorizationLimitsHandler lists each active holder of the
// project_authorization claim with their limit, for the Project Approvers
// page. Every signed-in user may read it, so staff can see who can approve a
// project value. HR saves and removes limits through approver_limits.go,
// which needs the person's uid; the collection API cannot write the props.
func createGetProjectAuthorizationLimitsHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		result := projectAuthorizationLimitsResponse{Items: []projectAuthorizationLimitsRow{}}
		// The id is the claim assignment, which keys the props record. A holder
		// with no props record has no limit and cannot approve.
		err := app.DB().NewQuery(`
			SELECT uc.id, uc.uid, p.given_name, p.surname,
				pap.id IS NOT NULL AS has_limit,
				COALESCE(pap.max_value, 0) AS max_value
			FROM user_claims uc
			JOIN claims c ON c.id = uc.cid AND c.name = 'project_authorization'
			JOIN users u ON u.id = uc.uid
			JOIN profiles p ON p.uid = u.id
			JOIN admin_profiles ap ON ap.uid = u.id AND ap.active = 1
			LEFT JOIN project_authorization_props pap ON pap.user_claim = uc.id
			ORDER BY p.surname COLLATE NOCASE, p.given_name COLLATE NOCASE, uc.id
		`).All(&result.Items)
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to load project approval limits", err)
		}
		return e.JSON(http.StatusOK, result)
	}
}
