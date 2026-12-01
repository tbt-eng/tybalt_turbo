<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/po_visibility_base.sql","sha256":"816dfa7f28f64ff5f7bf158fe20cc07544765b0b33958ad5ab94dabca9beb108","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/po_visibility_base.sql

## Report, legacy and PO-group claims are read from the caller's claims

Lines 67-98

Asked as: can't see closed orders; report permission for POs; super PO access; legacy PO rights; PO group access missing

Turbo checks whether the caller holds the report claim, the legacy_po_create_update claim, or the super_po or admin claim. These checks feed who can see Closed or Cancelled, legacy manual, and group purchase orders.

## Owner self-approval needs the time claim and an active admin profile

Lines 99-117

Asked as: approve my own PO; self approve button missing; can't approve my own order; self approval not showing; timesheet permission for approving

A person may approve their own small Capital or Project purchase order only when they hold the time claim and have an active admin profile (admin_profiles.active = 1). Without both, the flag may_self_approve is 0 and the self-approval path in the pending queue does not apply.

## Approver limits count only with an active admin profile

Lines 120-137

Asked as: approval limit ignored; my approver limit not working; can't approve despite limit; inactive admin profile limit; approver limit missing

A person's PO approver limits (max_amount, project_max, sponsorship_max, staff_and_social_max, media_and_event_max, computer_max and divisions) apply only if they hold the PO approver claim and their admin profile is active.

## Which limit applies to a purchase order's kind

Lines 139-172

Asked as: which limit applies to PO; wrong approval limit used; project PO limit; no limit for this type; PO kind limit

Turbo picks the approver's limit by the PO's kind: capital uses max_amount, project uses project_max, and sponsorship, staff_and_social, media_and_event and computer use their own limits. Any other kind has no limit. If the PO has no kind, it counts as project when it has a job and capital when it has none. The second-approval threshold falls back to that kind's threshold, then to 0.

## Revisions are visible to everyone; rejection reason is hidden

Lines 193-199

Asked as: rejection reason blank; who can read rejection note; revised PO visible to everyone; reason for rejecting hidden; revision visibility rules

A revision is an Unapproved purchase order that has a po_number. Any signed-in user can see it. Its rejection reason is blank for everyone except the creator, the approver and the rejector.

## Home-currency approval total falls back to the approval total

Lines 219-223

Asked as: home currency total zero; approval total wrong currency; amount in home currency missing; limit check uses which total; total falls back

The approval total in home currency is used if it is non-zero. Otherwise Turbo uses the approval total. Approval limit checks use this value.

## Currency defaults to CAD

Lines 224-229

Asked as: PO shows no currency; currency blank on order; why CAD showing; default currency; missing currency code

A purchase order with no currency shows code CAD, symbol CAD and rate 1.

## Committed expense count versus expense total

Lines 230-231

Asked as: committed expense count wrong; uncommitted expenses in total; expense total includes unposted; count of committed expenses; expenses total mismatch

The committed expenses count only includes expenses that have been committed. The expenses total sums all expenses on the purchase order, committed or not.

## Recurring occurrences remaining

Lines 232-237

Asked as: recurring payments left; occurrences remaining wrong; how many recurring left; recurring PO occurrences count; occurrences left to pay

For a Recurring purchase order, the expected occurrences are its occurrences value. The remaining occurrences are that value minus its committed expenses, never below 0. Other types show 0 for both.

## Remaining amount calculation

Lines 233-245

Asked as: how much left on PO; remaining balance purchase order; amount left after expenses; PO balance remaining; money left on order

For a Recurring purchase order, the remaining amount is the approval total minus the total of all its expenses. For other types it is the total minus all expenses. Both counts include uncommitted expenses.

## Remaining amount depends on PO type

Lines 238-245

Asked as: remaining amount recurring PO; remaining differs by PO type; balance for one-time PO; recurring remaining calculation; why remaining amount different

For a Recurring PO, the remaining amount is the approval total minus the total of all linked expenses. For One-Time and Cumulative POs, it is the PO total minus the total of all linked expenses. The expenses counted are all linked expenses, committed or not.

## Maximum printable amount for a purchase order

Lines 246-255

Asked as: how much can I print; printable amount for vendor; cumulative PO print amount; vendor print total wrong; print amount rounding

The most a person can print for the vendor is the total, less committed expenses for a Cumulative purchase order. It is rounded to 2 decimals. Uncommitted expenses are not subtracted.

## Missing names display as blank

Lines 256-274

Asked as: name missing on PO; blank vendor name; empty job name; client name not showing; error when name missing

When a related person, vendor, job, client, division, category, branch or parent PO is missing, its name shows as an empty string instead of failing.

## Kind name and label fall back to job-based kind

Lines 275-276

Asked as: kind blank on purchase order; PO type shows wrong label; project or capital label; missing kind name; kind label empty

When a purchase order has a blank kind, Turbo shows the kind as Project if the PO has a job and Capital if it has no job. Kind name and label come from that fallback kind.

## Active purchase orders are visible to everyone signed in

Lines 279-287

Asked as: anyone can see active PO; why can I see this order; active PO visibility; active orders shown to all; who sees active orders

Any signed-in user can see a purchase order whose status is Active (is_active_visible). Seeing the purchase order does not mean the person can see all of its linked expenses, which follow their own rules.

## Who can see Closed or Cancelled purchase orders

Lines 289-311

Asked as: can't see closed PO; cancelled order missing; I see my expense not the PO; closed purchase order hidden; who sees cancelled orders

A Closed or Cancelled purchase order is visible only to its creator, its first approver, its second approver, the job's manager or alternate manager, and holders of the report claim. Expense owners do not see it unless they are in one of these groups. A person can therefore see their own expense but not its closed PO.

## Who sees an Unapproved purchase order directly

Lines 313-344

Asked as: who sees my draft PO; rejected PO still visible; approver can't see unapproved PO; who views unapproved orders; creator sees pending order

The creator always sees their own Unapproved purchase order, including a rejected one. The rejector sees a rejected one they rejected. While it is not rejected and not yet first-approved, the assigned approver sees it. After first approval and before second approval, the first approver and the priority second approver see it.

## Eligible second approvers can see awaiting-second-approval purchase orders

Lines 346-379

Asked as: second approval PO not visible; who can give second approval; awaiting second approval list; second approver can't see PO; PO waiting for second sign off

An Unapproved purchase order that is not rejected, has its first approval and lacks a second approval is visible to a PO approver (the po_approver claim) who could give the second approval. This requires all of these: the PO's division is in the approver's divisions (an empty list means any division), the approver has a limit for the PO's kind, and the kind's second-approval threshold is above 0. The approval amount (home currency if set) must be above the threshold, the approver's limit must be above the threshold, and the limit must cover the full amount. The timeout does not apply to this visibility.

## Revision visibility flag

Lines 381-388

Asked as: revision looks deleted; rejected revision disappeared; PO vanished after resubmit; revised PO missing from list; resubmitted order hidden

A revision stays visible while it waits for approval again, so it does not look deleted. This does not change who can act on it.

## Legacy manual purchase orders need the legacy claim

Lines 390-396

Asked as: legacy PO not showing; manually entered old PO; imported legacy order access; old manual order hidden; legacy claim needed

A purchase order entered manually from legacy data (legacy_manual_entry = 1) is visible to holders of the legacy_po_create_update claim.

## Group purchase orders are visible to super_po and admin holders

Lines 398-405

Asked as: PO group orders hidden; see all group purchase orders; group PO not visible; admin can't see group orders; group order access

Holders of the super_po or admin claim can see every purchase order that belongs to a PO group (po_group), in any status.

## Pending queue is narrower than visibility

Lines 407-416

Asked as: I can see but not approve; not in my approval queue; visible but not pending; why PO not in my list; can view not action

A purchase order appears in a person's pending queue only if it is Unapproved and not rejected, and one of the stage 1, owner self-approval, stage 2 priority or stage 2 fallback paths applies. Being able to see a purchase order does not make it pending for that person.

## Pending queue shows only unapproved, not-rejected purchase orders

Lines 415-419

Asked as: rejected PO still in queue; approved PO in pending list; PO left my queue; pending list shows old order; actionable orders only

A purchase order is actionable now only if its status is Unapproved and it is not rejected. Once rejected, it leaves every approver's pending queue.

## Stage 1 pending: the assigned approver

Lines 416-463

Asked as: PO waiting for my approval; first approval pending for me; why my approval list is empty; assigned approver pending; stage one approval queue

A first-stage purchase order is pending for its assigned approver if its division is in their divisions (an empty list means any division) and they have a limit for its kind. If the amount is within the second-approval threshold (or there is no threshold), it is pending for them regardless of their limit. If the amount is above a positive threshold, it is pending only when their limit is above 0 and below the amount. If the creator is the assigned approver, a limit above 0 is enough, even if it covers the amount.

## Single-stage approval needs division match and a limit

Lines 421-463

Asked as: approval not showing division; approver division missing; no limit so no approval; single stage approval queue; division match for approval

A first-stage approver sees a PO in pending only if their approver division list is empty or includes the PO's division, and a limit exists for the PO's kind. In single-stage cases (no threshold, or amount not above it) no further limit comparison is made.

## Dual-stage first approver needs a positive limit below the amount

Lines 438-454

Asked as: amount too big for my limit; first approval over my limit; can't approve large PO; limit below amount; dual stage approval amount

When the amount is above the second approval threshold, the assigned first approver acts only with a limit above 0 that is below the full amount. The creator who is the assigned approver also qualifies with any limit above 0.

## Owner approves their own small Capital or Project PO

Lines 465-490

Asked as: approve my own PO without claim; self approve small order; I created it can I approve; own capital PO approval; owner approval without approver claim

A creator who is also the assigned approver can act on their own first-stage PO without the PO approver claim. They need the time claim and an active admin profile. The PO must be a Capital PO with no job, or a Project PO with a job (a capital kind with a job counts as project). Its amount must be below the no-PO expense limit, which must be in force, and above no positive second-approval threshold. Computer and other kinds are excluded.

## Owner self-approval requires amount under the no-PO limit

Lines 475-490

Asked as: self approve over limit; no-PO limit self approval; own PO amount too high; owner approval amount limit; self approval cap

The owner of a PO who is also its assigned approver sees it in the pending queue only when the approval total (home currency when set) is strictly below the no-PO expense limit, and that limit is above 0. When the limit is 0 (not in force), the path never applies.

## Owner self-approval kinds: Capital without job, Project or Capital with job

Lines 479-482

Asked as: self approve computer PO; which PO types I approve myself; self approval kind excluded; owner approval project types; can't self approve computer order

Owner self-approval applies to a Capital PO with no job, or a PO with a job whose kind is Project or Capital. Computer and all other kinds are excluded, with or without a job.

## Owner self-approval excluded when a second approval is needed

Lines 485-489

Asked as: self approve needs second approval; owner approval threshold exceeded; still needs second approver; self approval over second threshold; owner approval blocked by threshold

Owner self-approval does not apply when the kind's second approval threshold is above 0 and the approval total exceeds it. Equal to the threshold still qualifies.

## Stage 2 priority second approver acts first

Lines 491-496

Asked as: who approves second; priority second approver; second approval waiting for me; next approver after first approval; second stage approver first

After first approval and before second approval, a non-rejected Unapproved purchase order is pending for its priority second approver.

## Stage 2 fallback after timeout

Lines 497-522

Asked as: priority approver did not act; approval timed out who else; second approval after timeout; others can approve after delay; fallback second approver

Once the timeout hours have passed since first approval (timeoutHours), other eligible second approvers can also act on the purchase order. They must meet the same division, threshold and limit conditions as for second-stage visibility.
