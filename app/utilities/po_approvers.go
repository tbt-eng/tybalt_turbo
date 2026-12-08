package utilities

import (
	"errors"
	"fmt"
	"strings"
	"tybalt/constants"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

// Approver represents a user who can approve purchase orders
type Approver struct {
	ID        string `db:"id" json:"id"`
	GivenName string `db:"given_name" json:"given_name"`
	Surname   string `db:"surname" json:"surname"`
}

type approverWithLimit struct {
	Approver
	LimitValue float64 `db:"limit_value"`
}

var ErrUnknownExpenditureKind = errors.New("unknown expenditure kind")

// POApproverPolicy captures eligibility and stage pools for a concrete PO
// context (division + amount + kind + hasJob).
type POApproverPolicy struct {
	SecondApprovalThreshold float64
	SecondApprovalRequired  bool
	LimitColumn             string
	FirstStageApprovers     []Approver
	SecondStageApprovers    []Approver
	eligibleApprovers       map[string]Approver
	eligibleLimits          map[string]float64
	firstStageLimits        map[string]float64
	secondStageLimits       map[string]float64
	// ownerSelfApprover is the owner of the purchase order when the owner
	// self-approval rule applies (see OwnerSelfApprovalApplies). It is set only
	// by GetPOApproverPolicyForOwner and is never added to the pools.
	ownerSelfApprover *Approver
}

func (p POApproverPolicy) IsFirstStageApprover(userID string) bool {
	_, ok := p.firstStageLimits[userID]
	return ok
}

func (p POApproverPolicy) IsSecondStageApprover(userID string) bool {
	_, ok := p.secondStageLimits[userID]
	return ok
}

func (p POApproverPolicy) HasNonZeroLimitForKind(userID string) bool {
	_, ok := p.eligibleLimits[userID]
	return ok
}

func (p POApproverPolicy) EligibleApprover(userID string) (Approver, bool) {
	a, ok := p.eligibleApprovers[userID]
	return a, ok
}

// IsValidFirstStageViaBypass reports whether the owner of a purchase order is a
// valid approver of it outside the first-stage pool. There are two cases:
//
//   - The requester exception: second approval is required and the owner has a
//     positive limit for the kind.
//   - Owner self-approval: the policy was built by GetPOApproverPolicyForOwner
//     for this owner and OwnerSelfApprovalApplies. The approval is final.
func (p POApproverPolicy) IsValidFirstStageViaBypass(approverID string, ownerID string) bool {
	approverID = strings.TrimSpace(approverID)
	ownerID = strings.TrimSpace(ownerID)
	if approverID == "" || ownerID == "" {
		return false
	}
	if approverID != ownerID {
		return false
	}
	if p.IsOwnerSelfApprover(ownerID) {
		return true
	}
	if !p.SecondApprovalRequired {
		return false
	}
	return p.HasNonZeroLimitForKind(ownerID)
}

// IsOwnerSelfApprover reports whether userID is the owner for whom the policy
// was built and the owner self-approval rule applies.
func (p POApproverPolicy) IsOwnerSelfApprover(userID string) bool {
	return p.ownerSelfApprover != nil && userID != "" && p.ownerSelfApprover.ID == userID
}

// OwnerSelfApprover returns the owner when the owner self-approval rule
// applies.
func (p POApproverPolicy) OwnerSelfApprover() (Approver, bool) {
	if p.ownerSelfApprover == nil {
		return Approver{}, false
	}
	return *p.ownerSelfApprover, true
}

func (p POApproverPolicy) LimitForSecondStageApprover(userID string) (float64, bool) {
	v, ok := p.secondStageLimits[userID]
	return v, ok
}

func (p POApproverPolicy) HasSufficientFinalLimit(userID string, amount float64) bool {
	limit, ok := p.LimitForSecondStageApprover(userID)
	return ok && limit >= amount
}

func IsSecondApprovalRequired(secondApprovalThreshold float64, amount float64) bool {
	return secondApprovalThreshold > 0 && amount > secondApprovalThreshold
}

func GetKindSecondApprovalThreshold(app core.App, kindID string) (float64, error) {
	kindID = strings.TrimSpace(kindID)
	if kindID == "" {
		return 0, fmt.Errorf("%w: blank", ErrUnknownExpenditureKind)
	}
	type result struct {
		SecondApprovalThreshold float64 `db:"second_approval_threshold"`
	}
	rows := []result{}
	if err := app.DB().NewQuery(`
		SELECT COALESCE(second_approval_threshold, 0) AS second_approval_threshold
		FROM expenditure_kinds
		WHERE id = {:kindId}
	`).Bind(dbx.Params{
		"kindId": kindID,
	}).All(&rows); err != nil {
		return 0, fmt.Errorf("error fetching expenditure kind second approval threshold: %w", err)
	}
	if len(rows) == 0 {
		return 0, fmt.Errorf("%w: %s", ErrUnknownExpenditureKind, kindID)
	}
	return rows[0].SecondApprovalThreshold, nil
}

func GetPOApproverPolicy(
	app core.App,
	division string,
	amount float64,
	kindID string,
	hasJob bool,
) (POApproverPolicy, error) {
	if strings.TrimSpace(division) == "" {
		return POApproverPolicy{}, fmt.Errorf("division is required")
	}
	kindID = strings.TrimSpace(kindID)
	if kindID == "" {
		return POApproverPolicy{}, fmt.Errorf("%w: blank", ErrUnknownExpenditureKind)
	}

	limitColumn, err := ResolvePOApproverLimitColumn(kindID, hasJob)
	if err != nil {
		return POApproverPolicy{}, err
	}

	secondApprovalThreshold, err := GetKindSecondApprovalThreshold(app, kindID)
	if err != nil {
		return POApproverPolicy{}, err
	}
	secondApprovalRequired := IsSecondApprovalRequired(secondApprovalThreshold, amount)

	// The pool joins the po_approver claim to its props and needs a limit
	// above zero, so the limit decides and the claim adds nothing. HR sets
	// the two together (routes/approver_limits.go): a somewhat circuitous
	// pairing; see descriptions/approver_claims_and_limits.md.
	query := fmt.Sprintf(`
		SELECT
			p.uid AS id,
			p.given_name,
			p.surname,
			COALESCE(pap.%s, 0) AS limit_value
		FROM profiles p
		INNER JOIN users u ON p.uid = u.id
		INNER JOIN admin_profiles ap ON ap.uid = u.id
		INNER JOIN user_claims uc ON p.uid = uc.uid
		INNER JOIN po_approver_props pap ON pap.user_claim = uc.id
		WHERE
			uc.cid = {:claimId}
			AND ap.active = 1
			AND pap.%s > 0
			AND (
				JSON_ARRAY_LENGTH(pap.divisions) = 0
				OR EXISTS (
					SELECT 1
					FROM JSON_EACH(pap.divisions)
					WHERE value = {:division}
				)
			)
		ORDER BY p.surname, p.given_name
	`, limitColumn, limitColumn)

	var eligible []approverWithLimit
	if err := app.DB().NewQuery(query).Bind(dbx.Params{
		"claimId":  constants.PO_APPROVER_CLAIM_ID,
		"division": division,
	}).All(&eligible); err != nil {
		return POApproverPolicy{}, fmt.Errorf("error finding approvers: %w", err)
	}

	policy := POApproverPolicy{
		SecondApprovalThreshold: secondApprovalThreshold,
		SecondApprovalRequired:  secondApprovalRequired,
		LimitColumn:             limitColumn,
		FirstStageApprovers:     make([]Approver, 0, len(eligible)),
		SecondStageApprovers:    make([]Approver, 0, len(eligible)),
		eligibleApprovers:       map[string]Approver{},
		eligibleLimits:          map[string]float64{},
		firstStageLimits:        map[string]float64{},
		secondStageLimits:       map[string]float64{},
	}

	for _, candidate := range eligible {
		policy.eligibleApprovers[candidate.ID] = candidate.Approver
		policy.eligibleLimits[candidate.ID] = candidate.LimitValue

		if !secondApprovalRequired {
			// Single-stage approvals are final approvals, so the selected approver
			// must be able to fully approve the amount.
			if candidate.LimitValue < amount {
				continue
			}
			policy.FirstStageApprovers = append(policy.FirstStageApprovers, candidate.Approver)
			policy.firstStageLimits[candidate.ID] = candidate.LimitValue
			continue
		}

		// Dual-stage pools are intentionally disjoint. An eligible approver whose
		// limit is below the PO amount can vet the request at the first stage. An
		// approver whose limit covers the amount gives final approval.
		if candidate.LimitValue < amount {
			policy.FirstStageApprovers = append(policy.FirstStageApprovers, candidate.Approver)
			policy.firstStageLimits[candidate.ID] = candidate.LimitValue
			continue
		}

		policy.SecondStageApprovers = append(policy.SecondStageApprovers, candidate.Approver)
		policy.secondStageLimits[candidate.ID] = candidate.LimitValue
	}

	return policy, nil
}

// GetPOApproverPolicyForOwner is GetPOApproverPolicy for a purchase order that
// ownerID owns. It also applies the owner self-approval rule, so that
// IsValidFirstStageViaBypass accepts the owner as the final approver when
// OwnerSelfApprovalApplies. The pools are the same as GetPOApproverPolicy's:
// the rule never adds the owner to the pools of other people's purchase
// orders.
func GetPOApproverPolicyForOwner(
	app core.App,
	division string,
	amount float64,
	kindID string,
	hasJob bool,
	ownerID string,
) (POApproverPolicy, error) {
	policy, err := GetPOApproverPolicy(app, division, amount, kindID, hasJob)
	if err != nil {
		return policy, err
	}
	owner, err := ownerSelfApprover(app, ownerID, kindID, hasJob, amount, policy.SecondApprovalRequired)
	if err != nil {
		return POApproverPolicy{}, err
	}
	policy.ownerSelfApprover = owner
	return policy, nil
}

// EffectiveNoPOExpenseLimit returns the no-PO expense limit when it is in
// force and positive, and 0 otherwise. An expense under this amount needs no
// purchase order. A limit of 0 means every expense needs one, and
// LIMIT_NON_PO_AMOUNTS false turns the limit off.
func EffectiveNoPOExpenseLimit(app core.App) float64 {
	if !constants.LIMIT_NON_PO_AMOUNTS {
		return 0
	}
	limit := GetNoPOExpenseLimit(app)
	if limit <= 0 {
		return 0
	}
	return limit
}

// IsUnderNoPOExpenseLimit reports whether a purchase order of a kind that
// allows owner self-approval (see isOwnerSelfApprovalKind) and of this
// home-currency amount (approval_total_home, which is total x occurrences for
// a Recurring PO) is under the no-PO expense limit. The test is strict, the
// same as the no-PO rule for expenses. It is false when no limit is in force.
func IsUnderNoPOExpenseLimit(app core.App, kindID string, hasJob bool, amount float64) bool {
	if !isOwnerSelfApprovalKind(kindID, hasJob) {
		return false
	}
	limit := EffectiveNoPOExpenseLimit(app)
	return limit > 0 && amount < limit
}

// isOwnerSelfApprovalKind reports whether the kind and job of a purchase
// order allow owner self-approval: capital with no job, or project with a
// job. The rule keys on the kind, not on the job: computer also allows a job,
// and it is excluded with or without one, as is every other kind. The kind is
// normalized first, so a blank kind is capital or project by the job, and a
// capital kind with a job (which save refuses) is read as project.
// po_visibility_base.sql repeats this test.
func isOwnerSelfApprovalKind(kindID string, hasJob bool) bool {
	switch kindIDToName[NormalizeExpenditureKindID(strings.TrimSpace(kindID), hasJob)] {
	case ExpenditureKindNameCapital:
		return !hasJob
	case ExpenditureKindNameProject:
		return hasJob
	default:
		return false
	}
}

// OwnerSelfApprovalApplies reports whether the owner of a purchase order may
// be its final approver. Company policy lets staff approve their own purchase
// under the no-PO limit: a Capital purchase that needs no PO but whose vendor
// asks for a PO number, or a Project purchase on a job, which always needs a
// PO. The owner may approve such a PO without the po_approver claim. All must
// be true:
//
//   - The kind is capital with no job, or project with a job.
//   - The amount (approval_total_home) is under the no-PO limit.
//   - Second approval is not required.
//   - The owner holds the time claim and has an active admin profile.
//
// It does not depend on po_approver, po_approver_props or divisions. Every
// surface that decides who may approve a purchase order uses this rule:
// GetPOApproverPolicyForOwner applies it, and the SQL of the pending queue
// (po_visibility_base.sql) repeats it.
func OwnerSelfApprovalApplies(
	app core.App,
	ownerID string,
	kindID string,
	hasJob bool,
	amount float64,
	secondApprovalRequired bool,
) (bool, error) {
	owner, err := ownerSelfApprover(app, ownerID, kindID, hasJob, amount, secondApprovalRequired)
	return owner != nil, err
}

// ownerSelfApprover returns the owner as an Approver when
// OwnerSelfApprovalApplies, and nil otherwise.
func ownerSelfApprover(
	app core.App,
	ownerID string,
	kindID string,
	hasJob bool,
	amount float64,
	secondApprovalRequired bool,
) (*Approver, error) {
	ownerID = strings.TrimSpace(ownerID)
	if ownerID == "" || secondApprovalRequired {
		return nil, nil
	}
	if !IsUnderNoPOExpenseLimit(app, kindID, hasJob, amount) {
		return nil, nil
	}
	return findTimeClaimActiveUser(app, ownerID)
}

// findTimeClaimActiveUser returns the user as an Approver when the user holds
// the time claim and has an active admin profile, and nil otherwise.
func findTimeClaimActiveUser(app core.App, userID string) (*Approver, error) {
	rows := []Approver{}
	if err := app.DB().NewQuery(`
		SELECT p.uid AS id, p.given_name, p.surname
		FROM profiles p
		INNER JOIN admin_profiles ap ON ap.uid = p.uid AND ap.active = 1
		WHERE p.uid = {:uid}
			AND EXISTS (
				SELECT 1
				FROM user_claims uc
				INNER JOIN claims c ON c.id = uc.cid
				WHERE uc.uid = p.uid AND c.name = 'time'
			)
		LIMIT 1
	`).Bind(dbx.Params{"uid": userID}).All(&rows); err != nil {
		return nil, fmt.Errorf("error checking owner self-approval: %w", err)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return &rows[0], nil
}

// IsOwnerSelfApprovedUnderNoPOLimit reports whether a purchase order is a
// Capital PO with no job or a Project PO with a job, that its owner approved,
// and whose approval_total_home is under the current no-PO limit. An expense
// may not exceed the total of such a PO: the allowed excess does not apply. It is worked out from the record each
// time, so no field stores it.
func IsOwnerSelfApprovedUnderNoPOLimit(app core.App, po *core.Record) bool {
	if po == nil {
		return false
	}
	ownerID := strings.TrimSpace(po.GetString("uid"))
	if ownerID == "" || strings.TrimSpace(po.GetString("approver")) != ownerID {
		return false
	}
	hasJob := strings.TrimSpace(po.GetString("job")) != ""
	return IsUnderNoPOExpenseLimit(app, po.GetString("kind"), hasJob, EffectiveApprovalTotalHome(po))
}

// IsPurchaseOrderRevision reports whether a purchase order is under revision:
// an Active purchase order sent back for approval with the number it already
// has. The SQL queries use poRevisionCondition in the routes package, and the UI
// uses isPORevision in poVisibility.ts.
func IsPurchaseOrderRevision(po *core.Record) bool {
	return po.GetString("status") == "Unapproved" &&
		strings.TrimSpace(po.GetString("po_number")) != "" &&
		!po.GetBool("legacy_manual_entry")
}
