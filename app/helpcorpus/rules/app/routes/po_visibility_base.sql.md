<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/po_visibility_base.sql","sha256":"7cf880219a2ca9e0791928b8d9b3b0147680c735a7b7d03e598f95c85ae63dd1","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/po_visibility_base.sql

## Self-approval of a small Capital PO needs time claim and active profile

Lines 99-117

Asked as: approve my own PO; self approve capital PO; sign off my own PO; approve PO I created

The caller may approve their own small Capital PO only when they hold the time claim and have an active admin profile (may_self_approve). The Go rule utilities.OwnerSelfApprovalApplies is the same rule.

## Approver limit depends on the PO kind

Lines 120-172

Asked as: approval limit not showing; why no limit on PO; limit depends on PO type; PO type approval limit

Turbo picks the approver's limit from the PO's expenditure kind: capital uses max_amount, and project, sponsorship, staff_and_social, media_and_event and computer use their own maximums. If the PO has no kind, Turbo uses project when the PO has a job and capital when it has none. The second approval threshold falls back the same way, then to 0. A kind with no matching limit gives no limit, and the approver is not eligible. Only approvers whose admin profile is active get a limit.

## Approver limits count only with an active admin profile

Lines 120-137

Asked as: approver limits missing; can't see my approval limit; limit gone after profile; inactive profile approver limit

Turbo reads a caller's PO approver limits (divisions, max_amount, project_max, sponsorship_max, staff_and_social_max, media_and_event_max, computer_max) only if the caller holds the PO approver claim and the admin profile is active. Without both, the approver paths based on limits give no access.

## Second approval threshold falls back to a default kind

Lines 147-172

Asked as: second approval amount blank; no second approval threshold; which threshold applies no type; second threshold zero

If a PO has no kind, Turbo takes its second approval threshold from the kind implied by the job. That kind is project when the PO has a job and capital when it has none. If no threshold is found, the threshold is 0 and the PO needs no second approval.

## Approver limit by kind: capital, project and others

Lines 156-164

Asked as: what limit applies to PO; project versus capital limit; unknown PO type limit; limit for each PO category

The approver's limit for a PO comes from its kind: capital uses max_amount, project uses project_max, and sponsorship, staff_and_social, media_and_event and computer use their own maximums. A PO with no kind counts as project if it has a job and capital if it has none. An unknown kind gives no limit, so the approver paths that need a limit do not apply.

## Pending queue skips POs with a PO group or legacy flags

Lines 173-192

Asked as: PO missing from pending list; PO not in my queue; pending list hides PO; legacy PO not showing

The base query returns every purchase order with its flags. Each caller then shows only the rows whose visibility or pending flags are 1.

## Rejection reason on a revision is hidden from most users

Lines 193-199

Asked as: rejection reason is blank; can't see why revision rejected; reject reason empty on revision; hidden rejection comment

On a revision, the rejection reason is blank for everyone except the creator, the assigned approver and the rejector.

## Purchase order list returns remaining and print amounts

Lines 217-255

Asked as: remaining amount on PO list; print max column; how much is left on PO; PO list amount columns

Each purchase order row carries the approved amount in the home currency (approval_total_home), a remaining amount (remaining_amount) and a print maximum (print_max_amount). The row also carries the committed expense count and the total of all linked expenses.

## Covered within project budget defaults to 0

Lines 217-217

Asked as: covered within budget shows 0; project budget coverage blank; covered flag empty; budget coverage default

When a purchase order has no value for covered_within_project_budget, Turbo returns 0 (not covered).

## Home-currency approval amount falls back to approval total

Lines 219-223

Asked as: home currency total zero; approval home amount 0; limit uses wrong amount; home amount missing

Limits and thresholds compare against approval_total_home when it is non-zero. If it is 0 or empty, they use approval_total.

## Approval amount is converted to the home currency for limits

Lines 220-223

Asked as: amount in home currency; exchange rate for limit check; currency conversion approval total; limit check wrong currency

Limits and thresholds compare the home-currency approval total (approval_total_home). When it is 0 or blank, Turbo uses approval_total.

## Currency defaults to CAD

Lines 224-229

Asked as: PO currency blank; no currency shown; default currency PO; currency shows CAD

A PO with no currency shows code CAD, symbol CAD and rate 1.

## Recurring PO occurrence counts

Lines 230-237

Asked as: recurring PO occurrences left; occurrences remaining recurring; how many recurring left; recurring occurrence count

For Recurring POs, expected occurrences are the PO's occurrences. Remaining occurrences are that number minus committed expenses, never below 0.

## Expense counts on a PO

Lines 230-231

Asked as: committed expense count wrong; expense count differs; fewer expenses than total; expense total mismatch

Committed expense count includes only expenses with a commit. Expenses total includes all expenses on the PO. A caller may see fewer expenses than these figures show.

## Recurring PO remaining occurrences never go below zero

Lines 232-237

Asked as: recurring remaining negative; occurrences below zero; recurring PO shows minus; recurring balance negative

For a Recurring PO, remaining occurrences are the occurrences minus committed expenses, with a minimum of 0. Other PO types show 0 expected and 0 remaining.

## Remaining amount and print maximum calculations

Lines 238-255

Asked as: print max wrong; remaining amount calculation; cumulative PO print amount; how PO total is calculated

For Recurring POs, remaining amount is approval total minus all expenses. For other types it is total minus all expenses. The print maximum for a Cumulative PO is the total minus committed expenses only, rounded to 2 decimals. For other types it is the total.

## Remaining amount differs for Recurring POs

Lines 238-245

Asked as: recurring PO remaining amount; recurring balance wrong; remaining uses approval total; recurring amount left

Remaining amount is approval_total minus all expenses for a Recurring PO. For other types it is total minus all expenses, committed or not.

## Print maximum counts committed expenses on Cumulative POs only

Lines 246-255

Asked as: print maximum cumulative; why print amount lower; printable amount on PO; cumulative print limit

The print maximum for a Cumulative PO is its total minus its committed expenses, rounded to 2 decimals. For every other type it is the total. A person may print less than this amount.

## Names and labels default to blank

Lines 256-276

Asked as: vendor name missing on PO; blank job name; no kind name shown; empty client or division name

People, vendor, job, client, division, category, branch and parent PO names show as empty text when the record is missing. The kind name and label use the job-based fallback kind when the PO has no kind.

## Active purchase orders are visible to every signed-in user

Lines 279-287

Asked as: anyone can see active PO; active PO visibility; why everyone sees PO; active PO shared with all

Any authenticated user can see a purchase order whose status is Active (is_active_visible). This is wider than who can see the expenses linked to that PO.

## Who can see Closed or Cancelled purchase orders

Lines 289-311

Asked as: can't see closed PO; cancelled PO hidden; who sees closed purchase orders; closed PO access

A Closed or Cancelled PO is visible only to its creator, its first approver, its second approver, the manager or alternate manager of its job, and holders of the report claim. Expense owners do not see it unless they are in one of those groups.

## Direct visibility of Unapproved purchase orders

Lines 313-344

Asked as: can't see my unapproved PO; rejected PO still visible; who sees PO awaiting approval; creator can't see PO

The creator of an Unapproved PO always sees it, including a rejected one. The rejector sees a rejected PO they rejected. A PO that is not rejected and has no first approval is visible to its assigned approver. After the first approval and before the second, the assigned approver and the priority second approver see it.

## Eligible second approvers can see Unapproved purchase orders

Lines 346-379

Asked as: why I see PO awaiting second approval; second approver can see PO; PO waiting second approval visible; approver sees PO not mine

A PO that has its first approval, has no second approval and is not rejected is visible to a PO approver (po_approver claim) who could give the second approval. The approver's admin profile must be active. The PO division must be in the approver's divisions, or the approver's division list must be empty. The PO's second approval threshold must be above 0. The PO amount must be above the threshold. The approver's limit for the PO kind must be above the threshold and at least the amount. The timeout does not apply to visibility.

## Second-stage eligibility needs limit above threshold and covering the amount

Lines 350-379

Asked as: can I be second approver; limit must cover amount; eligible for second approval; second approval limit check

A person can be an eligible second approver only if the PO has a threshold above 0 and its approval amount is above that threshold. The person's limit must be above the threshold, and at least the approval amount (equal passes). The PO must also be approved once, not rejected and not yet second-approved.

## Division restriction on approver paths

Lines 362-369

Asked as: division blocks approval; PO from other division; approve PO different division; division restriction approvals

An approver whose division list is empty may act on POs of any division. Otherwise the PO's division must be in the list. This applies to the first approval, the second approval and the second-stage fallback.

## Revisions are visible to every signed-in user

Lines 381-388

Asked as: can see revision of PO; revised PO visible to everyone; revision visibility; revised PO shown to all

A revision is an Unapproved PO that has a po_number. Any authenticated user can see it while it is approved again. This does not change who can act on it.

## Legacy manual POs are visible to legacy claim holders

Lines 390-396

Asked as: legacy PO not visible; manual PO visibility; legacy claim PO access; legacy manual entry access

A PO created as a legacy manual entry is visible to holders of the legacy_po_create_update claim.

## PO group members are visible to super_po and admin holders

Lines 398-405

Asked as: grouped PO not showing; super PO visibility; PO group visible to admin; PO group access

A PO that belongs to a PO group is visible, in every status, to holders of the super_po or admin claim.

## Stage 1 pending queue: assigned approver with a sufficient limit

Lines 415-463

Asked as: why PO in my pending queue; assigned approver first approval; approval queue and limit; first approval pending list

An Unapproved, non-rejected PO with no first approval is actionable by its assigned approver. The approver's division must match, or their division list must be empty. The approver must have a limit for the kind. If the amount does not exceed the second approval threshold, or there is no threshold, any limit is enough. If the amount exceeds the threshold, the limit must be above 0 and below the amount.

## Pending queue excludes rejected POs

Lines 416-419

Asked as: rejected PO still in queue; remove rejected from queue; rejected PO in approvals; queue shows rejected PO

Only Unapproved POs that are not rejected appear in the pending queue. A rejected PO leaves every approver's queue.

## Dual-stage first approver needs a positive limit below the amount

Lines 438-446

Asked as: first approver can't approve; two stage limit too low; limit below PO amount; first approval blocked by limit

On a PO that needs a second approval, the assigned first approver acts in the pending queue only if their limit is above 0 and below the approval amount. The requester exception is a separate rule.

## Requester can still do the first approval on a dual-stage PO

Lines 447-454

Asked as: creator approving own two approval PO; I created PO can approve first; requester first approval; own PO first approval

When a PO needs two approvals, the amount exceeds the threshold, and the assigned first approver is also the creator, the PO is actionable for them with any limit above 0. This covers a limit that is at or above the amount.

## Stage 1 approver of a single-stage PO needs only a limit

Lines 455-462

Asked as: approve PO no second approval; single approval limit exists; first approver single stage; approve without second approver

The assigned first approver can act on a PO that triggers no second approval if the division fits and a limit exists for the kind. The limit value itself is not compared to the amount. A PO triggers second approval when its threshold is above 0 and its approval amount is above that threshold.

## Owner can approve their own small Capital PO

Lines 465-484

Asked as: approve my own capital PO; owner self approval no job; approve own PO without claim; self approval small capital

The creator is the assigned approver, holds the time claim and has an active admin profile. The PO is Capital with no job. The amount is below the no-PO expense limit, and that limit must be above 0. The amount must not need a second approval. Then the PO is actionable for the owner without a po_approver claim.

## Stage 2 priority second approver queue

Lines 485-490

Asked as: priority second approver PO; second approver queue after first; PO waiting for my second approval; second approval queue

After the first approval, a PO with no second approval and no rejection is actionable by its priority second approver straight away.

## Stage 2 fallback queue opens after the timeout

Lines 491-515

Asked as: timeout second approval other approvers; PO waiting second approval timeout; fallback approver can act; other approvers after timeout

After the timeout, other eligible approvers can act. The first approval must be older than timeoutHours. The approver must match the division, have a threshold above 0, have an amount above the threshold, and have a limit above the threshold and at least the amount.

## Second-stage timeout compares the first approval time

Lines 491-495

Asked as: approval time timeout hours; when fallback approvers see PO; how long before others approve; timeout after first approval

The fallback queue opens when the first approval time (approved) is earlier than now minus timeoutHours hours. Until then only the priority second approver sees the PO in the pending queue.
