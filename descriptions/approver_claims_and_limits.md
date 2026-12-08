# Approver claims and limits

## The conundrum

Two kinds of approver each have a claim and a limit:

| Claim                   | Limit record                  | Holds                                         |
| ----------------------- | ----------------------------- | --------------------------------------------- |
| `po_approver`           | `po_approver_props`           | a PO limit for each kind of PO, and divisions |
| `project_authorization` | `project_authorization_props` | the largest project value the person approves |

The limit record does not point at the person. It points at the claim
assignment: `user_claim` is a unique, required relation to `user_claims`, with
cascade delete.

The limit is the real authority. The claim adds nothing to the approval
decision:

- The PO approver pool (`utilities/po_approvers.go`, `GetPOApproverPolicy`)
  joins the claim to its props and needs a limit above zero.
- `utilities.ProjectAuthorizationLimit` finds the claim only to find the props.
  A holder with no props is refused.

So a claim without a limit grants nothing, and a limit cannot exist without a
claim.

## Why the claims still exist

The claim is the cheap "is this person an approver" flag, and much code reads
it:

- PocketBase rules. The job request collections check
  `cid.name ?= 'project_authorization'`. The `users` view rule shows
  `po_approver` holders to other users.
- Go checks. About a dozen `HasClaim(..., "project_authorization")` calls in
  `routes/job_*.go` and `routes/client_usage.go` decide who sees a request, its
  queues and its badges.
- SQL. The PO visibility queries, the Project Approvers list
  (`routes/project_authorization_limits.go`) and the Help chat facts
  (`helpchat/facts.go`) join through the claim.
- The UI. Navigation and tabs test `claims.includes(...)`.

## The awkward states

Two records for one fact allow states that mean nothing or mislead:

- A claim with no limit. The person shows as an approver in some places and
  cannot approve. The fixtures keep one (`paucnolimit0001`).
- A claim added or removed as a claim, by someone who never sees the limit.
- One fact managed in two steps: before this change an admin gave the claim
  and then set the limit, and a save could fail between the two.

## Why we did not remove the claims

Removing them means keying both props collections by `uid`, rewriting each rule
and check above to test for a props record, and migrating the data. That is
many rules, about a dozen Go checks, several SQL queries and the UI gates, all
on the approval paths. The risk is high and the gain is small, so we kept the
claims.

## The workaround: the limit drives the claim

Nobody manages the two claims as claims any more. HR manages the limits, and the
claim follows:

- Setting limits gives the claim. `POST /api/approver_limits/{uid}/po_approver`
  and `POST /api/approver_limits/{uid}/project_authorization` create the
  `user_claims` assignment, if it is missing, and the props record in one
  transaction (`routes/approver_limits.go`).
- Removing the approver removes the claim. `DELETE` on the same paths deletes the
  assignment, and the props record goes with it by cascade.
- `GET /api/approver_limits/{uid}` reads both limits, for HR and admin.
- HR (the `hr` claim) owns this. Admin alone is refused. A person who holds both
  keeps it through `hr`.
- Admin is locked out of the claims:
  - `save_with_claims` keeps the assignments of the two claims that exist, and
    refuses to add one (`claim_set_by_limits` on `claim_ids`).
  - `/api/claims/{id}/bulk_assign` refuses the two claims.
  - A request hook (`hooks/user_claims.go`) refuses collection API writes of
    `user_claims` rows for the two claims. A superuser can still use the
    dashboard.
  - Migration `1796770672_approver_limits_owned_by_hr.go` sets the create and
    update rules of both props collections to null.
- The UI hides the two claims from the claim pickers and shows them as chips that
  cannot be removed. Approver status in the editor comes from the limits.

This is circuitous: a claim is created and deleted as a side effect of a limit.
The code says so wherever it happens and points here.

Removing a claim while the person is named on open work breaks nothing. A
pending PO or a submitted request stays with them until its creator changes the
approver or recalls it.

## A clean design

- Key both props collections by `uid` (unique), not by the claim assignment.
- Test for a props record wherever the code now tests for the claim: rules
  (`@request.auth.po_approver_props_via_uid.id != ''`), `HasClaim` calls and
  SQL joins.
- Drop the two claims, and their `user_claims` rows, after a data migration.

That takes a schema migration with a data copy, a rewrite of every rule and
check listed above, and tests for each approval path.

## Open question: self-edit

An HR holder who is also an approver can set their own limits, as admins could
before. There is no check against it. Should HR be refused when the `uid` is
their own?
