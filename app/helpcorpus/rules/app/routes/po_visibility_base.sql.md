<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/po_visibility_base.sql","sha256":"6ddc024c85ea5f84b09baa2aa5f0a5354bff0530f094ec95de824f92f3e70976","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/po_visibility_base.sql

## Owner self-approval limit is 0 when the no-PO limit is not in force

Lines 20-21

Asked as: can't approve my own PO; self approval turned off; no PO limit approval; approve own expense blocked

The query takes ownerSelfApprovalLimit, which is the no-PO expense limit when it is in force and 0 otherwise (utilities.EffectiveNoPOExpenseLimit). A limit of 0 turns off owner self-approval in the pending queue.

## Pending is narrower than visibility

Lines 33-37

Asked as: I can see PO but can't approve; PO not in my queue; why not in pending list; see PO but no action

The pending queue lists only POs a person can act on now. Seeing a PO through visibility does not mean it is in that person's queue.

## Report, group and legacy claims drive some visibility

Lines 67-98

Asked as: can't see old POs; missing access to closed POs; why can't I see group POs; report access missing

The query reads three claims of the caller: report, legacy_po_create_update, and either super_po or admin. These claims decide who sees Closed or Cancelled POs, legacy manual POs and group POs.

## Owner self-approval needs the time claim

Lines 99-113

Asked as: approve my own small PO; need permission to self approve; own PO approval blocked; self approve permission missing

A caller may approve their own small Capital or Project PO only when they hold the time claim (may_self_approve). The query does not check that the owner has an active admin profile, because a signed-in caller is always active.

## Approver limits apply only to holders of the PO approver claim

Lines 116-132

Asked as: no approval limit shown; approver limit missing; can't approve any amount; approver rights not showing

Approver divisions and limits (max_amount, project_max, sponsorship_max, staff_and_social_max, media_and_event_max, computer_max) come from the caller's PO approver claim. A caller without that claim has no limits row, so the approver-limit paths in the visibility and pending flags never match. The query does not check that the caller is active.

## Approver limit resolves by PO kind, with job-based fallback

Lines 134-167

Asked as: which limit applies to my PO; max amount by PO type; project PO approval limit; limit for capital PO

The approver's limit comes from the PO's kind: capital uses max_amount, project uses project_max, and sponsorship, staff and social, media and event, and computer use their own maximums. Any other kind has no limit. A PO with no kind is treated as project when it has a job and as capital when it has none. The second-approval threshold takes the same fallback kind, and is 0 when none is found.

## Second-approval threshold falls back to 0

Lines 146-159

Asked as: no second approval needed; second approval threshold zero; why no second sign off; second approver not required

If the PO's kind has no second approval threshold, Turbo uses the threshold of the job-based kind (project with a job, capital without). If none is found, the threshold is 0, so no second approval applies. An unknown kind gives the approver no limit.

## Rejection reason is hidden on revisions

Lines 188-194

Asked as: rejection reason is blank; can't see why PO was rejected; rejection note missing on revision; hidden rejection reason

On a revision, the rejection reason is blank unless the viewer is the PO's creator, approver or rejector.

## Approval total in home currency falls back to approval total

Lines 215-218

Asked as: wrong amount for approval; approval total in CAD; which amount is used for threshold; home currency amount wrong

The approval total in home currency is the PO's approval_total_home when it is not 0. Otherwise it is approval_total. All threshold and limit comparisons use this amount.

## Currency defaults to CAD

Lines 219-224

Asked as: currency shows CAD; PO has no currency; default currency blank; currency missing on PO

A PO with no currency record shows code CAD, symbol CAD and rate 1.

## Remaining amount and recurring occurrences

Lines 225-240

Asked as: recurring PO occurrences left; how many occurrences remain; recurring PO balance; occurrences go negative

For a Recurring PO, the remaining amount is the approval total minus all its expenses' totals. For other types it is the PO total minus all its expenses' totals. The committed expense count includes only committed expenses. A Recurring PO's remaining occurrences are its occurrences minus the committed expenses, never below 0.

## Committed expenses count and expenses total

Lines 225-226

Asked as: committed expense count wrong; expenses total looks wrong; uncommitted expenses included; expense total mismatch

The committed expenses count (committed_expenses_count) counts only expenses with a committed value. The expenses total (expenses_total) sums all expenses on the PO, committed or not, and is 0 when there are none.

## Remaining amount of Recurring POs uses approval total

Lines 228-240

Asked as: remaining amount on recurring PO; how much is left on PO; PO remaining balance wrong; recurring PO remaining value

For a Recurring PO, remaining amount is approval_total minus all expenses. For other types it is total minus all expenses. Remaining occurrences never go below 0.

## Maximum printable amount for a PO

Lines 241-250

Asked as: how much can I print; maximum amount to print; print amount for vendor; PO print limit

The most a person can print for the vendor is the PO total, rounded to 2 decimals. For a Cumulative PO it is the total minus the committed expenses only.

## Print maximum for Cumulative POs subtracts committed expenses

Lines 245-250

Asked as: cumulative PO print amount; cumulative PO printing total; print amount minus expenses; cumulative print limit wrong

For a Cumulative PO, the maximum printable amount is the total minus committed expenses only, rounded to 2 decimals. For other types it is the PO total.

## Each PO row carries who and what names for display

Lines 251-269

Asked as: names missing on PO list; approver name blank; PO list shows no names; blank job description on PO

Each row shows the names of the creator, approvers, rejector, canceller and closer, and the parent PO number, vendor name and alias, job number and description, client, division, category and branch. A name is blank when the record is missing.

## Kind name falls back to job-based kind

Lines 270-271

Asked as: PO kind is blank; kind shows empty; no kind on PO; PO type missing

When a PO has a blank kind, Turbo shows the Project kind if it has a job and the Capital kind if not.

## Active purchase orders are visible to everyone signed in

Lines 274-282

Asked as: anyone can see active PO; why can I see this PO; active PO visible to all; everyone sees open PO

Any signed-in user can see a purchase order whose status is Active (is_active_visible). Turbo applies no other test to Active POs.

## Who sees Closed or Cancelled purchase orders

Lines 284-306

Asked as: can't see closed PO; cancelled PO missing; who can view closed POs; closed PO not showing

A Closed or Cancelled purchase order is visible to its creator, its first approver and its second approver. It is also visible to the job's manager and alternate manager, and to holders of the report claim. Expense owners get no access unless they are also one of these people.

## Closed or Cancelled PO also visible to job managers

Lines 290-301

Asked as: job manager can't see PO; manager closed PO access; alternate manager cancelled PO; manager can't view cancelled job PO

For a job-linked PO, the job's manager (manager) and alternate manager (alternate_manager) can see it once it is Closed or Cancelled. Unrelated POs are not shown to them.

## Who sees an Unapproved purchase order directly

Lines 308-339

Asked as: can't see my unapproved PO; rejected PO still showing; who sees PO awaiting approval; unapproved PO visibility

The creator always sees their own Unapproved PO, including a rejected one, so they can read the rejection and resubmit. The rejector sees a rejected PO they acted on. For a PO that is not rejected, the assigned first approver sees it before first approval. After first approval and before second approval, the first approver and the priority second approver see it.

## Rejected PO visible to its creator and rejector

Lines 316-339

Asked as: I rejected PO and can't find it; rejected PO disappeared; can't see PO I rejected; creator loses rejected PO

The creator of an Unapproved PO always sees it, including after rejection. The rejector (rejector) also sees a rejected PO they rejected.

## Direct unapproved visibility depends on approval stage

Lines 322-335

Asked as: only approver sees PO; who sees PO after first approval; PO visibility by approval stage; why others can't see unapproved PO

While a PO is not rejected and not yet first-approved, only its assigned approver sees it directly. After first approval and before second approval, the first approver (approver) and the priority second approver (priority_second_approver) see it directly.

## Eligible second approvers see Unapproved POs awaiting second approval

Lines 341-374

Asked as: second approver can't see PO; PO waiting second sign-off; why I can't see PO to approve; can't find PO needing second approval

A holder of the PO approver claim sees an Unapproved, non-rejected PO that has its first approval and no second approval when all of the following hold. Their divisions list is empty or contains the PO's division. They have a limit for the PO's kind. The kind's second-approval threshold is above 0. The PO's approval total (home currency when set) is above the threshold. Their limit is above the threshold and at least the approval total. This check has no timeout.

## Second-stage eligibility needs division, threshold and limit

Lines 351-371

Asked as: not eligible for second approval; division blocks my approval; my limit too low for second approval; second approval eligibility

An approver is eligible for second approval only if their divisions list is empty or includes the PO's division. The PO's approval total (home currency when set) must exceed the kind's second approval threshold, which must be above 0. The approver's limit for the kind must be above the threshold and at least the approval total.

## Revisions are visible to everyone signed in

Lines 376-383

Asked as: revised PO looks deleted; resubmitted PO missing; PO disappeared after edit; PO gone while awaiting approval

A revised PO is an Unapproved PO that has a po_number. Any signed-in user can see it, so it does not look deleted while it waits for approval again. This does not make it actionable.

## Legacy manual POs are visible to the legacy claim

Lines 385-391

Asked as: legacy PO not showing; manual entry PO hidden; old manual PO access; legacy claim PO visibility

A PO entered manually in the legacy way (legacy_manual_entry = 1) is visible to holders of the legacy_po_create_update claim.

## Super PO and admin see group POs in every status

Lines 393-400

Asked as: group PO not visible; admin can't see group PO; super PO sees all group POs; unapproved group PO access

Holders of the super_po or admin claim see every purchase order that belongs to a PO group, in any status. This lets group creators follow the unapproved and closed ones, which belong to the staff member they were created for.

## Stage 1 pending queue for the assigned approver

Lines 410-459

Asked as: PO not in my approval queue; approval queue empty; where to find POs to approve; PO missing from to-approve list

An Unapproved, non-rejected PO with no first approval appears in its assigned approver's pending queue when the approver's limit applies. The approver's divisions must be empty or include the PO's division, and the approver must have a limit for the PO's kind. A PO below the second-approval threshold needs no further check. A PO above the threshold appears only if the approver's limit is above 0 and below the approval total. The PO's own requester, if also the approver, still sees it with any limit above 0.

## Rejected POs are never pending

Lines 411-413

Asked as: rejected PO still in queue; rejected PO in pending list; why rejected PO to approve; rejected PO shows as pending

A PO appears in the pending queue only if it is Unapproved and not rejected.

## Stage 1 approver needs division and a covering limit

Lines 414-459

Asked as: first approval PO not listed; division stops PO in queue; approver limit too low to see PO; PO missing from my first approval

The assigned first approver sees the PO in their pending queue only if their divisions list is empty or includes the PO's division and they have a limit for the kind. Single-stage POs (amount not above the threshold) qualify. A dual-stage PO qualifies when the approver's limit is above 0 but below the amount. The requester also qualifies on a dual-stage PO when their own limit is above 0.

## Owner self-approval of a small Capital or Project PO

Lines 460-485

Asked as: approve my own small PO; self approve capital PO; my own project PO in queue; owner approval small PO

A creator who is also the assigned approver sees their own PO in the pending queue without holding the PO approver claim. They need the time claim. The PO must be Capital with no job, or Project or Capital with a job. Its approval total must be strictly below the no-PO expense limit, and that limit must be above 0. It must not need a second approval, which means the total is not above the kind's threshold. Computer and other kinds are excluded.

## Owner self-approval conditions

Lines 470-484

Asked as: why can't approve my own PO; owner approval Computer PO; self approval below no PO limit; own PO needs second approval

An owner who is the assigned approver can approve their own PO only with the time claim. The PO must be a Capital PO with no job, or a Project or Capital kind PO with a job. Its amount must be below the no-PO limit (which must be above 0), and it must not need a second approval. Other kinds, such as Computer, are excluded.

## Stage 2 priority second approver pending queue

Lines 486-491

Asked as: PO waiting for my sign off; second approver queue; PO after first approval queue; priority second approver list

After first approval and before second approval, a non-rejected Unapproved PO appears in the pending queue of its priority second approver.

## Stage 2 fallback queue after timeout

Lines 492-516

Asked as: second approval timeout; approval stuck too long; others can approve after timeout; PO waiting too long for second approval

Once the first approval is older than the timeout in hours, any eligible second approver sees the PO in their pending queue. The approver must be eligible by division, kind limit and threshold. The PO total must be above the threshold. Their limit must be above the threshold and at least the total. Before the timeout only the priority second approver sees it.
