<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/po_visibility_base.sql","sha256":"76e41bcdf23f803638289b2267a525e7e508827648318238ba070315454b1d28","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/po_visibility_base.sql

## Pending queue is narrower than visibility

Lines 21-35

Asked as: PO not in my queue; can see PO but no approve; visible but not pending; why isn't PO in my list

A person can see more purchase orders than the pending queue shows. Visibility answers who may inspect a PO. The pending queue lists only the POs that the person can act on now.

## Linked expenses follow separate visibility rules

Lines 41-58

Asked as: expense count doesn't match list; missing expenses on PO page; can't see all expenses; fewer expenses than count

Opening a purchase order does not show all of its linked expenses. Expense visibility has its own rules. The committed expense count on a PO can exceed the number of expenses that a person sees on the PO page.

## Report claim holders are flagged in the PO visibility base

Lines 65-75

Asked as: report access closed POs; see cancelled purchase orders; reporting role closed PO; report user can't see PO

Turbo checks whether the signed-in user holds the report claim (has_report_claim). Report claim holders can see Closed and Cancelled purchase orders. The Closed/Cancelled rule applies the flag.

## Legacy PO and PO group claims are looked up for the caller

Lines 76-95

Asked as: legacy manual PO missing; who can see legacy POs; super po access; admin can't see group PO

Turbo checks whether the caller holds the legacy_po_create_update claim (has_legacy_po_create_update_claim). It also checks for the super_po or admin claim (has_po_group_claim). These flags decide who sees legacy manual POs and PO group members.

## Approver limits count only for active admin profiles

Lines 98-115

Asked as: approver limit disappeared; deactivated approver no limit; inactive admin profile approver; approver lost approval rights

A person's approver limits and divisions apply only if they hold the PO approver claim and their admin profile is active. Otherwise they have no approver limits.

## Approver limit depends on the expenditure kind

Lines 125-150

Asked as: can't approve this PO type; approval limit wrong for type; project max not working; capital PO limit

Turbo picks the approver's limit from the PO kind: capital uses max_amount, project uses project_max, sponsorship, staff_and_social, media_and_event and computer use their own maximums. An unknown kind gives no limit, so the approver can't act. When the PO has no kind, a PO with a job counts as project and a PO without a job counts as capital. The same fallback chooses the second approval threshold, which is 0 if none is found.

## Kind-less PO uses job to pick the limit and threshold

Lines 129-149

Asked as: PO has no kind; blank expenditure kind; no kind approval limit; no job PO threshold

When a PO has no expenditure kind, Turbo treats it as 'project' if it has a job and as 'capital' if it has no job. It uses that kind to find the approver limit. It also uses it to find the second approval threshold. If no threshold is found, the threshold is 0, so the PO has no second stage.

## Purchase order list returns one row per purchase order

Lines 153-156

Asked as: duplicate rows in PO list; purchase order list repeats; same PO listed twice; visible list shows repeats

Turbo builds the purchase order list from one row per purchase order (purchase_orders), with computed flags that the visible and pending lists use to choose which rows to show. The visible list (/api/purchase_orders/visible) and the pending queue (/api/purchase_orders/pending) both use this query.

## Revisions are visible to everyone but hide the rejection reason

Lines 171-177

Asked as: rejection reason blank; can see rejected revision; who sees rejection note; revision shows no reason

A revision is an Unapproved PO that has a po_number. Any signed-in user can see it. Only its creator, approver and rejector see its rejection reason (rejection_reason); for everyone else it is blank. Visibility does not make the PO actionable.

## Zero covered-within-budget defaults when empty

Lines 195-195

Asked as: covered within budget zero; empty budget field shows 0; covered budget blank

A PO with no value in covered_within_project_budget shows 0 for that field.

## Approval total in home currency falls back to approval total

Lines 198-201

Asked as: home currency total zero; approval total wrong currency; approval amount in home currency

Turbo compares approval limits against the home-currency approval total (approval_total_home). When that is 0 or empty, it uses approval_total.

## Currency defaults to CAD

Lines 202-207

Asked as: PO shows CAD; no currency on purchase order; currency missing on PO

A PO without a currency shows code CAD, symbol CAD and rate 1.

## Committed expense count and expense total

Lines 208-209

Asked as: committed count mismatch; expense total higher than count; uncommitted expenses counted

The committed expense count includes only expenses that have been committed. The expenses total sums every linked expense, committed or not. The count can be larger than the expense list a viewer can see.

## Recurring PO occurrence counts

Lines 210-215

Asked as: remaining occurrences wrong; recurring PO occurrences zero; how many occurrences left

A Recurring PO's expected occurrences are its occurrences value. Its remaining occurrences are that value minus its committed expenses, never below 0. Other PO types show 0 for both.

## Remaining amount calculation

Lines 216-223

Asked as: remaining balance wrong; how much left on PO; amount left after expenses

For a Recurring PO, remaining_amount is its approval total minus the total of all its expenses. For One-Time and Cumulative POs, it is the PO total minus the total of all its expenses. The expenses include uncommitted ones.

## Maximum printable amount

Lines 224-233

Asked as: how much can I print; print maximum amount; printable PO amount limit

For a Cumulative PO, the print maximum is the PO total minus its committed expenses, rounded to 2 decimals. For other types it is the PO total. Staff may print less than this amount.

## Missing names, vendor, job, client and branch show blank

Lines 234-252

Asked as: name blank on PO; vendor field empty; client shows nothing; branch missing on PO

When a person, parent PO, vendor, job, client, division, category or branch is missing, Turbo shows an empty text for it. The name fields use given name plus surname.

## PO shows its parent PO number, or blank

Lines 241-241

Asked as: child PO parent number; parent PO blank; which parent PO

Turbo shows the number of the parent PO (parent_po_number) for a child PO. It shows a blank when the PO has no parent.

## Division, category and group fields shown with blanks

Lines 248-255

Asked as: division code empty; category name missing; po group field blank

Turbo shows a blank division code, division name or category name when the PO has none. It returns po_group as stored.

## Display kind falls back to job-based kind

Lines 253-254

Asked as: kind shows project; blank kind shows capital; kind label wrong on PO

When a PO has a blank kind, Turbo shows the kind name and label of 'project' if the PO has a job. Without a job, it shows 'capital'.

## Active purchase orders are visible to every signed-in user

Lines 257-265

Asked as: can see active PO everyone; why can I see this PO; active purchase order visibility

Any signed-in user can see a purchase order whose status is Active (is_active_visible). Seeing the PO does not mean the person can see every expense linked to it, because expense visibility follows its own rules.

## Closed or Cancelled PO visibility is limited to participants

Lines 267-289

Asked as: can't see closed PO; cancelled PO missing; closed purchase order access

Only the PO creator, the approver, the second approver, the job's manager, the job's alternate manager and holders of the report claim can see a Closed or Cancelled PO. Expense owners can't see it unless they also fit one of these groups.

## Who sees an Unapproved PO directly

Lines 291-322

Asked as: who can see unapproved PO; rejected PO still visible; approver can't see my PO; creator sees rejected PO

The creator always sees their own Unapproved PO, including a rejected one. The rejector sees a rejected PO they rejected. While the PO is not rejected and has no first approval, the assigned approver sees it. After first approval and before second approval, the first approver and the priority second approver see it.

## Second-stage eligible approvers can see Unapproved POs

Lines 324-357

Asked as: second approver can't see PO; approver can see PO awaiting second approval; second approval visibility

An Unapproved PO that is not rejected, has its first approval and lacks its second approval is also visible to an approver who could give the second approval. The approver needs an active admin profile and the PO approver claim. The division must be in the approver's list, and an empty list means all divisions. The kind's second approval threshold must be above 0, and the approval total (home currency when set) must exceed it. The approver's limit for the PO kind must be above the threshold and at least the approval total. The timeout is not checked for visibility.

## Revision visibility flag

Lines 359-366

Asked as: revision still shows after reapproval; old PO looks deleted; revised PO disappears

A revision stays visible while it is approved again, so that it does not look deleted.

## Legacy manual POs are visible to legacy claim holders

Lines 368-374

Asked as: legacy PO not showing; manual legacy entry visibility; legacy claim can't see PO

A PO entered manually as legacy (legacy_manual_entry = 1) is visible to holders of the legacy PO create/update claim (legacy_po_create_update).

## PO group members are visible to super_po and admin holders

Lines 376-383

Asked as: group PO not visible; super po can't see members; unapproved group PO hidden

Holders of the super_po or admin claim can see any PO that belongs to a PO group (po_group), in every status. Without this the people who create groups could not see unapproved or closed members.

## Pending queue: first-stage approver

Lines 392-441

Asked as: PO not in approval queue; why isn't PO pending for me; nothing to approve; need to approve PO

An Unapproved PO that is not rejected and has no first approval is pending for its assigned approver only. The approver needs an active admin profile, the PO approver claim, and a limit for the PO kind. The PO division must be in their division list, and an empty list means all divisions. The PO also needs one of three cases. In the dual-stage case, the threshold is above 0, the amount is above it, and the approver's limit is above 0 but below the amount. In the requester exception, the threshold is above 0, the amount is above it, the approver is the PO creator, and their limit is above 0. In the single-stage case, the second-approval threshold is not triggered.

## Pending queue: priority second approver

Lines 442-447

Asked as: priority approver not seeing PO; second approver queue missing; priority second approver pending

After first approval and before second approval, an Unapproved, not-rejected PO is pending for its priority second approver (priority_second_approver). No limit or division check applies to this person.

## Pending queue: second-stage fallback after timeout

Lines 448-476

Asked as: PO stuck awaiting second approval; timeout second approver pending; PO not moving to another approver

An Unapproved PO with first approval and no second approval also becomes pending for any eligible second approver once the approval time is older than the timeout in hours (timeoutHours). Eligibility needs the PO approver claim, an active admin profile, a matching division (an empty list means all), a threshold above 0 and an amount above it. The approver's limit must be above the threshold and at least the amount.

## Kind name and label fall back to job-based kind

Lines 493-496

Asked as: kind name blank; kind label shows project; expenditure kind label wrong

When a PO has a blank kind, Turbo shows the expenditure kind 'project' if the PO has a job and 'capital' if it has none, for the kind name and label.
