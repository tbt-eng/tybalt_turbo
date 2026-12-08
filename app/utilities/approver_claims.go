package utilities

import "slices"

// Limit-driven claims. po_approver and project_authorization each mark a
// person who has approval limits (po_approver_props and
// project_authorization_props, keyed by the claim assignment). The limit is
// the real authority, and the claim only flags the approver. So nobody manages
// these two claims as claims: HR sets a limit and the server gives the claim
// with it, and HR removes the approver and the claim goes, its limit with it
// by cascade (routes/approver_limits.go). Every other path that assigns claims
// keeps out of them. This is a somewhat circuitous way to handle a claim that
// the schema needs but the approval decision does not; see
// descriptions/approver_claims_and_limits.md.
const (
	POApproverClaimName           = "po_approver"
	ProjectAuthorizationClaimName = "project_authorization"
)

// LimitDrivenClaimNames lists the claims that only the approver limit routes
// may give or take.
var LimitDrivenClaimNames = []string{POApproverClaimName, ProjectAuthorizationClaimName}

// IsLimitDrivenClaim reports whether a claim name is one that a limit drives.
func IsLimitDrivenClaim(name string) bool {
	return slices.Contains(LimitDrivenClaimNames, name)
}
