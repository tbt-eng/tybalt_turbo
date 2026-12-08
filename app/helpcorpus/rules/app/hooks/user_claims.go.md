<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/user_claims.go","sha256":"44b7947d75400eec2a49d5c5112e88571e4d9879cff606da5aaae2a476d851c5","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/user_claims.go

## Limit-driven claims cannot be added, changed or removed through the user claims API

Lines 11-67

Asked as: cannot add po_approver claim; claim set by limits error; can't give project_authorization claim; user claim refused limits; claim_set_by_limits

Turbo refuses to create, update or delete a user claim record (user_claims) for a limit-driven claim through the collection API. The claims named in the comment are po_approver and project_authorization; utilities.IsLimitDrivenClaim decides which names count. The message is "<claim name> is given and removed by setting approval limits, not as a claim", and the error is on the claim field (cid, code claim_set_by_limits). HR gives and removes these claims by setting approval limits.

## Superusers can still change limit-driven claims; server code is not blocked

Lines 11-47

Asked as: superuser change approver claim; admin override limit claim; dashboard edit limit-driven claim; superuser bypass claim check; server code save claim

A superuser is not refused when they create, update or delete a limit-driven user claim, so the dashboard works as an escape hatch. Turbo's own server code that saves with app.Save is not a request, so these guards do not run for it. A request with no claim set (empty cid) is not refused by this check.

## Moving a user claim into or out of a limit-driven claim is refused

Lines 26-35

Asked as: move claim to po_approver; switch user claim type; change claim to project_authorization; update claim refused limits; reassign claim approval limit

When a user claim record is updated through the API, Turbo checks both the old claim and the new claim. If either one is limit-driven, it refuses the update with the message "<claim name> is given and removed by setting approval limits, not as a claim". A row therefore cannot be switched into or out of po_approver or project_authorization.

## Unknown claim ids are not refused by the limit guard

Lines 48-56

Asked as: unknown claim id accepted; claim id does not exist; missing claim error; invalid claim id save; nonexistent claim update

If the claim id does not match any claim, the limit guard lets the write continue and does not refuse it. The save's own checks refuse the unknown claim. Only a claim that exists and is limit-driven triggers the refusal.
