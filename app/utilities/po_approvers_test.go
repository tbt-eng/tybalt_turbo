package utilities

import (
	"testing"
	"tybalt/internal/testseed"
)

// Fixture users (app/test_seed_data/data):
//   - selfapprove0001 holds only the time claim and has an active admin profile.
//   - selfapprnotime1 has an active admin profile and no claims.
//   - etysnrlup2f6bak (Fatty Maclean) holds po_approver.
const (
	selfApproveUser  = "selfapprove0001"
	noTimeClaimUser  = "selfapprnotime1"
	capitalKindName  = ExpenditureKindNameCapital
	fixtureDivision  = "vccd5fo56ctbigh"
	defaultNoPOLimit = 100.0
)

func TestOwnerSelfApprovalApplies(t *testing.T) {
	app := testseed.NewSeededTestApp(t)
	defer app.Cleanup()
	if err := ValidateExpenditureKindsConfig(app); err != nil {
		t.Fatalf("failed to load expenditure kinds config: %v", err)
	}
	capitalID := kindNameToID[capitalKindName]
	projectID := kindNameToID[ExpenditureKindNameProject]
	sponsorshipID := kindNameToID[ExpenditureKindNameSponsorship]
	computerID := kindNameToID[ExpenditureKindNameComputer]

	cases := []struct {
		name           string
		owner          string
		kind           string
		hasJob         bool
		amount         float64
		secondRequired bool
		want           bool
	}{
		{"capital under the limit", selfApproveUser, capitalID, false, 99.99, false, true},
		{"blank kind without a job is capital", selfApproveUser, "", false, 50, false, true},
		{"at the limit", selfApproveUser, capitalID, false, defaultNoPOLimit, false, false},
		{"over the limit", selfApproveUser, capitalID, false, 150, false, false},
		{"project with a job under the limit", selfApproveUser, projectID, true, 99.99, false, true},
		{"blank kind with a job is project", selfApproveUser, "", true, 50, false, true},
		{"capital with a job is project", selfApproveUser, capitalID, true, 50, false, true},
		{"project with a job at the limit", selfApproveUser, projectID, true, defaultNoPOLimit, false, false},
		{"project with a job over the limit", selfApproveUser, projectID, true, 150, false, false},
		{"project without a job", selfApproveUser, projectID, false, 50, false, false},
		{"computer with a job", selfApproveUser, computerID, true, 50, false, false},
		{"computer without a job", selfApproveUser, computerID, false, 50, false, false},
		{"project with a job and second approval required", selfApproveUser, projectID, true, 50, true, false},
		{"project with a job, owner without the time claim", noTimeClaimUser, projectID, true, 50, false, false},
		{"sponsorship kind", selfApproveUser, sponsorshipID, false, 50, false, false},
		{"second approval required", selfApproveUser, capitalID, false, 50, true, false},
		{"owner without the time claim", noTimeClaimUser, capitalID, false, 50, false, false},
		{"no owner", "", capitalID, false, 50, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := OwnerSelfApprovalApplies(app, tc.owner, tc.kind, tc.hasJob, tc.amount, tc.secondRequired)
			if err != nil {
				t.Fatalf("OwnerSelfApprovalApplies error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("OwnerSelfApprovalApplies = %v, want %v", got, tc.want)
			}
		})
	}
}

// The rule needs a positive no-PO limit. This test changes the expenses
// app_config row at test time to set the limit to 0, which means every expense
// needs a PO, so no Capital PO is under it.
func TestOwnerSelfApprovalNeedsPositiveNoPOLimit(t *testing.T) {
	app := testseed.NewSeededTestApp(t)
	defer app.Cleanup()
	if err := ValidateExpenditureKindsConfig(app); err != nil {
		t.Fatalf("failed to load expenditure kinds config: %v", err)
	}
	upsertExpensesConfig(t, app, `{"no_po_expense_limit":0}`)

	if EffectiveNoPOExpenseLimit(app) != 0 {
		t.Fatalf("EffectiveNoPOExpenseLimit = %v, want 0", EffectiveNoPOExpenseLimit(app))
	}
	got, err := OwnerSelfApprovalApplies(app, selfApproveUser, kindNameToID[capitalKindName], false, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	if got {
		t.Fatal("owner self-approval must not apply when the no-PO limit is 0")
	}
}

func TestGetPOApproverPolicyForOwner(t *testing.T) {
	app := testseed.NewSeededTestApp(t)
	defer app.Cleanup()
	if err := ValidateExpenditureKindsConfig(app); err != nil {
		t.Fatalf("failed to load expenditure kinds config: %v", err)
	}
	capitalID := kindNameToID[capitalKindName]

	policy, err := GetPOApproverPolicyForOwner(app, fixtureDivision, 50, capitalID, false, selfApproveUser)
	if err != nil {
		t.Fatal(err)
	}
	if !policy.IsValidFirstStageViaBypass(selfApproveUser, selfApproveUser) {
		t.Fatal("the owner should be a valid approver of their own small Capital PO")
	}
	if policy.IsFirstStageApprover(selfApproveUser) {
		t.Fatal("owner self-approval must not add the owner to the first-stage pool")
	}
	if policy.IsValidFirstStageViaBypass(noTimeClaimUser, noTimeClaimUser) {
		t.Fatal("the rule applies only to the owner the policy was built for")
	}
	if owner, ok := policy.OwnerSelfApprover(); !ok || owner.ID != selfApproveUser {
		t.Fatalf("OwnerSelfApprover = %+v, %v", owner, ok)
	}

	// A small Project PO on a job: the owner is a valid approver, outside the
	// pool.
	projectPolicy, err := GetPOApproverPolicyForOwner(app, fixtureDivision, 50, kindNameToID[ExpenditureKindNameProject], true, selfApproveUser)
	if err != nil {
		t.Fatal(err)
	}
	if !projectPolicy.IsValidFirstStageViaBypass(selfApproveUser, selfApproveUser) {
		t.Fatal("the owner should be a valid approver of their own small Project PO on a job")
	}
	if projectPolicy.IsFirstStageApprover(selfApproveUser) {
		t.Fatal("owner self-approval must not add the owner to the first-stage pool of a Project PO")
	}

	// The same purchase order owned by someone else does not make the user an
	// approver.
	other, err := GetPOApproverPolicyForOwner(app, fixtureDivision, 50, capitalID, false, "rzr98oadsp9qc11")
	if err != nil {
		t.Fatal(err)
	}
	if other.IsValidFirstStageViaBypass(selfApproveUser, "rzr98oadsp9qc11") {
		t.Fatal("a user must not approve the small Capital PO of someone else")
	}

	// GetPOApproverPolicy never applies the rule.
	plain, err := GetPOApproverPolicy(app, fixtureDivision, 50, capitalID, false)
	if err != nil {
		t.Fatal(err)
	}
	if plain.IsValidFirstStageViaBypass(selfApproveUser, selfApproveUser) {
		t.Fatal("GetPOApproverPolicy must not apply owner self-approval")
	}
}
