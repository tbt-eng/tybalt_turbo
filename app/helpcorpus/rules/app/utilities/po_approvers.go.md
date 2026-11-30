<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/utilities/po_approvers.go","sha256":"89802856fe35451a6da8b91cc8f39be6e989b4e4e270bf1c28831124656e7f4b","model":"claude-sonnet-5-5"} -->

# Rules in app/utilities/po_approvers.go

## Owner self-approval is final and never joins the approver lists

Lines 13-22

Asked as: owner approves own PO; self approval final; my PO added to approvers; self_approval option

When owner self-approval applies, the owner is accepted as the final approver of their own PO. Turbo does not add the owner to the approver lists of other people's POs. The screen offers the owner as a choice (self_approval) rather than assigning them.

## First-stage and second-stage membership checks

Lines 49-57

Asked as: first stage approver check; second stage approver not listed; who can do stage two; approver pool membership

Turbo treats a person as a first-stage approver only if the person is in the first-stage pool. Turbo treats a person as a second-stage approver only if the person is in the second-stage pool. These checks use the pools built for that PO's division, amount, kind and job.

## Eligible approver check uses the kind's limit

Lines 59-67

Asked as: eligible for division kind; requester exception limit; zero limit for kind; not eligible to approve

A person counts as having a non-zero limit for the PO kind only if the person is eligible for that division, kind and job context. Turbo uses this check for the requester exception.

## Owner may approve own PO as requester exception

Lines 69-92

Asked as: approve my own PO; I am the requester approver; my own purchase order approval; owner first stage approval

The owner of a PO can be accepted as first-stage approver of their own PO outside the first-stage list. This applies when a second approval is required and the owner has a limit above 0 for the kind. It applies only if the approver is the owner.

## Requester exception applies only to the owner as approver

Lines 76-84

Asked as: approver outside first stage; blank approver id; owner ID missing; requester exception false

A person can be a valid approver outside the first-stage pool only if that person is the PO owner. Turbo returns false if the approver ID or owner ID is blank.

## Final approver must have a limit covering the amount

Lines 109-117

Asked as: final approver limit too low; cannot give final approval; second approver limit short; limit does not cover amount

A person has a sufficient final limit only if they are in the second-stage list and their limit is greater than or equal to the PO amount.

## Second approval needed only above the kind's threshold

Lines 119-121

Asked as: when is second approval needed; threshold for second approval; PO needs two approvals; equal to threshold one approval

A purchase order needs a second approval when its expenditure kind has a second approval threshold above 0 and the PO amount is strictly greater than that threshold. A PO equal to the threshold needs only one approval. A threshold of 0 or none means no second approval (IsSecondApprovalRequired).

## Unknown or blank expenditure kind is refused

Lines 123-145

Asked as: expenditure kind blank error; kind not found; no threshold set; unknown kind on PO

Looking up a kind's second approval threshold fails when the kind is blank or does not exist (unknown expenditure kind). A kind with no threshold set counts as 0.

## Approver list needs a division and an expenditure kind

Lines 154-160

Asked as: division is required error; no division on PO; approver list empty no kind; cannot find approvers

Turbo cannot work out who may approve a purchase order when the division is blank (error "division is required") or the expenditure kind is blank (unknown expenditure kind).

## Who is eligible to approve a purchase order

Lines 173-205

Asked as: who can approve my PO; list of possible approvers; approver not showing up; approvers sorted by surname

An eligible approver is a person with the PO approver claim (PO_APPROVER_CLAIM_ID) and an active admin profile. Their limit for this PO's kind and job case must be above 0. Their divisions list must be empty (all divisions) or include the PO's division. The list is sorted by surname, then given name.

## Approver must have a limit above zero for the PO kind

Lines 173-221

Asked as: approver has no limit; limit empty for kind; approver shows zero limit; limit missing from approver

Every approver on the list carries a limit for the PO's kind (limit_value, from the po_approver_props record). Turbo records that limit for every eligible approver, whichever pool the approver ends up in. An approver with a zero or empty limit for the kind is never eligible.

## Two-stage PO: approver with a lower limit only vets first

Lines 219-245

Asked as: approver can only first vet; lower limit approver; cannot give final sign off; first stage only approver

When a purchase order needs second approval, an eligible approver whose limit is below the PO amount goes to the first-stage pool (FirstStageApprovers). Such an approver cannot give the final approval. An approver whose limit covers the amount goes to the second-stage pool instead.

## Single-approval PO: approver limit must cover the amount

Lines 223-232

Asked as: single approval limit too low; one approver not enough money; limit equal to amount approve; approver cannot approve large PO

When a PO needs no second approval, only eligible approvers whose limit is at least the PO amount can approve it. An approver whose limit equals the amount qualifies. Approvers with a lower limit are left out.

## Two-stage approval: separate first and second approver lists

Lines 234-245

Asked as: split approver lists; two stage approvers separated; first and second approvers; who approves at each stage

When a PO needs a second approval, eligible approvers split into two lists with no overlap. Those whose limit is below the amount can approve at the first stage. Those whose limit is at least the amount give the final approval (second stage).

## Owner self-approval rule is applied only for the owner's own PO

Lines 256-274

Asked as: owner added to policy pools; self approver in policy; owner self approval policy; policy for owner's PO

GetPOApproverPolicyForOwner builds the same pools as the plain policy. It then adds the owner as a self-approver only if the owner self-approval rule applies. The owner is never added to the approver pools.

## Effective no-PO expense limit and when it is off

Lines 276-289

Asked as: no PO expense limit; expense without PO allowed; non PO limit turned off; LIMIT_NON_PO_AMOUNTS setting

The no-PO expense limit is 0 (every expense needs a PO) when the LIMIT_NON_PO_AMOUNTS setting is off, or when the configured limit is 0 or less. Otherwise it is the configured limit.

## Small PO test is strict and Capital without a job only

Lines 291-304

Asked as: small PO under limit; PO just under no PO limit; capital PO with job; amount equal to limit

A PO counts as under the no-PO limit only if it has no job, its kind is Capital, and its home-currency amount (approval_total_home, total times occurrences for a Recurring PO) is strictly less than the limit. An amount equal to the limit is not under it. It is never under when no limit is in force.

## Owner self-approval conditions for small Capital POs

Lines 306-350

Asked as: approve my own small PO; self approve capital PO; no second approval self approve; owner approval conditions small

An owner may approve their own PO only when all of these hold. The PO is Capital with no job. Its home-currency total is strictly under the no-PO expense limit. No second approval is required. The owner has the time claim and an active admin profile. The PO approver claim, its limits and divisions do not matter.

## Owner self-approval needs time claim and active admin profile

Lines 352-375

Asked as: cannot approve own PO; no time claim self approve; inactive admin self approval; owner cannot self approve

The owner qualifies for self-approval only if they hold the time claim and have an active admin profile. Otherwise they cannot approve their own PO this way.

## Self-approved small PO cannot be exceeded by expenses

Lines 377-392

Asked as: expense exceeds self approved PO; expenses over PO total; extra expenses on small PO; allowed excess not applied

For a PO the owner approved themselves, where the total is under the current no-PO limit, an expense may not exceed the PO total. The usual allowed excess does not apply. Turbo works this out from the record each time and stores nothing.

## Purchase order under revision definition

Lines 394-402

Asked as: PO is being revised; unapproved PO with number; edit PO after numbering; legacy manual PO revision

A PO is under revision when its status is Unapproved, it already has a PO number, and it is not a legacy manual entry (legacy_manual_entry).
