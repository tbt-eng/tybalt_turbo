<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/purchase_orders.go","sha256":"a11e59022f2ddb1f7ac2a57904801fd27a5047e0aa3985c4972057b02e2212e9","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/purchase_orders.go

## A revision is an Unapproved PO that already has a number

Lines 23-29

Asked as: edit a PO after it is submitted; change an unapproved PO; PO already has a number; update PO before approval

Turbo treats a purchase order as under revision when its status is Unapproved, it has a po_number, and it is not a legacy manual entry.

## Approver lists for a second approval are built with a status

Lines 180-215

Asked as: no approver list showing; why second approver not listed; approver list empty message; second approver status unclear

When no second approval is required, the status is 'not_required'. When the requester qualifies, it is 'requester_qualifies'. When there are candidates, it is 'candidates_available'. Otherwise it is 'required_no_candidates', with the message 'Second approval is required, but no second-stage approver can final-approve this amount.'

## Second approval timeout is reported with the approver lookup

Lines 186-197

Asked as: how long second approver has first pick; approver exclusive window hours; second approval timer; how long before others can approve

The second approver lookup reports the second approval threshold, the limit column and the second-stage timeout in hours (from utilities.GetPurchaseOrderSecondStageTimeoutHours). The timeout is how long the priority second approver has exclusive access.

## Visible purchase order lookup returns nothing for hidden orders

Lines 237-256

Asked as: cannot find my purchase order; PO not showing up; purchase order missing; can't open this PO

A single purchase order lookup returns the order only if the caller may see it under the visibility rules. If the order is missing or hidden, Turbo gives the same answer: 'purchase order not found or not visible'.

## Only unapproved, unrejected purchase orders can be approved

Lines 282-298

Asked as: approve button not working; cannot approve this PO; approve fails already rejected; PO already approved error

Approving a purchase order that is not Unapproved fails with 'only unapproved purchase orders can be approved'. Approving one that is already rejected fails with 'rejected purchase orders cannot be approved'.

## Approving a purchase order fails if its kind is invalid

Lines 300-324

Asked as: approval error invalid kind; expenditure kind deleted; approve fails approval policy; kind no longer exists approving

When a purchase order is approved, Turbo works out the approval policy from its division, total and kind. If the kind no longer exists, it answers 'purchase order kind is invalid or no longer exists'. Other policy errors give 'error computing approval policy: ...'.

## Approval policy uses the total in home currency

Lines 300-326

Asked as: who needs to approve my PO; wrong approver for amount; approval limit based on currency; why my PO needs second approval

Turbo works out who may approve from the purchase order's division, kind, whether it has a job, and its approval total in home currency (EffectiveApprovalTotalHome). The policy decides whether a second approval is required.

## Invalid expenditure kind blocks approval and rejection

Lines 311-318

Asked as: cannot approve kind removed; reject fails expenditure kind; PO type no longer valid; kind invalid can't approve

If the PO's kind is invalid or no longer exists, approving or rejecting fails with 'purchase order kind is invalid or no longer exists'.

## Assigned approver may be valid through a bypass

Lines 331-334

Asked as: assigned approver not allowed; approver bypass rule; delegate can approve PO; approver not first stage

The assigned approver counts as valid for first-stage approval if they are a first-stage approver, or if the policy accepts them through a bypass for this PO's owner (IsValidFirstStageViaBypass).

## PO number is assigned when the PO becomes Active

Lines 336-351

Asked as: PO number not generated; no PO number after activation; when do I get a PO number; revision keeps old number

When a PO becomes Active and has no PO number, Turbo generates one. A PO that already has a number, such as a revision, keeps it.

## Approval errors on a failed number

Lines 341-348

Asked as: approval failed number error; could not generate PO number; PO number generation failure; approve fails on numbering

If Turbo cannot generate a PO number during approval, the approval fails with 'error generating PO number'.

## Second-stage approver can give both approvals at once

Lines 356-372

Asked as: approve both stages myself; second approver can approve alone; one person two approvals; final approver approves directly

When second approval is required and the PO has no first approval yet, a second-stage approver who approves gives both approvals. Turbo sets them as approver and second approver, and the PO becomes Active. The approver's final limit must cover the amount.

## Final approval limit check

Lines 357-363

Asked as: not enough limit to approve; approval limit too low; my limit does not cover PO; final approval amount too high

A second approval, or a combined approval, fails with 'you do not have sufficient approval limit to complete final approval' when the approver's limit does not cover the approval total.

## Single-approval purchase order is approved by its assigned approver

Lines 373-433

Asked as: who can approve my single PO; only assigned person can approve; not authorised to approve; approve PO becomes active

When no second approval is required and the PO has no first approval yet, only the assigned approver (approver) may approve it. Anyone else gets 'you are not authorized to approve this purchase order'. The approval sets the status to Active.

## Second approval needs a priority second approver and non-empty pools

Lines 382-414

Asked as: approval pool empty error; no priority second approver; second approver not set; contact admin approval pool

If second approval is required, the first approval fails with 'second approval pool is empty for this purchase order; contact an administrator' when no second-stage approver exists. It fails with 'priority second approver is required when second approval is required' when none is set. It fails with 'priority second approver is not valid for second-stage approval' when the one set cannot do second-stage approval. It fails with 'first approval pool is empty for this purchase order; contact an administrator' when the first-stage pool is empty and the assigned approver is not valid through bypass.

## Assigned approver must be valid for first-stage approval

Lines 416-422

Asked as: assigned approver invalid error; approver cannot approve first stage; wrong assigned approver; first approval refused approver

A first approval fails with 'assigned approver is not valid for first-stage approval' when the PO has no assigned approver or the approver does not qualify for the first stage. A bypass rule can also make the approver valid.

## First approval of a dual-approval PO leaves it Unapproved

Lines 424-433

Asked as: first approval but still unapproved; status after my first approval; approval waiting for second person; second approver notified

When second approval is required, the assigned approver's first approval records the approver and approval time. The PO stays Unapproved until the second approval. The priority second approver is then notified.

## Second approval by a qualified second-stage approver

Lines 437-465

Asked as: second approval refused; cannot give second approval; not authorised second approval; who can do second approval

For a first-approved PO that requires second approval, only a second-stage approver may approve. Others get 'you are not authorized to perform second approval on this purchase order'. If the PO already has a second approval, Turbo refuses with 'only unapproved purchase orders can be approved'. A valid second approval makes the PO Active.

## Second approval already given blocks another approval

Lines 437-444

Asked as: already second approved still unapproved; approve again after second approval; double approval error; approval already given

If a dual-approval PO is already first-approved and already has a second approval but is still Unapproved, approving it again fails with 'only unapproved purchase orders can be approved'.

## Wrong person cannot do second approval

Lines 445-451

Asked as: I am not second approver; wrong person second approval; second approval not allowed for me; can't second approve

On a first-approved PO that needs a second approval, a caller who is not a second-stage approver is refused with 'you are not authorized to perform second approval on this purchase order'.

## First-approved single-stage PO that is not yet active

Lines 466-486

Asked as: first approved PO not active; approved but not activated; activate approved PO; who can activate PO

A PO that was first-approved but never activated, and does not need second approval, is activated by its assigned approver or by any first-stage approver. Anyone else is refused with 'you are not authorized to approve this purchase order'. The assigned approver must be a first-stage approver or Turbo refuses with 'assigned approver is not valid for first-stage approval'.

## Single-stage first-approved PO can be activated by other approvers

Lines 467-481

Asked as: activate single stage PO; first approved PO stuck; other approvers activate PO; assigned approver invalid activation

For a first-approved PO that needs no second approval, the assigned approver must be a valid first-stage approver, or Turbo says 'assigned approver is not valid for first-stage approval'. The caller must be the assigned approver or a first-stage approver, or Turbo says 'you are not authorized to approve this purchase order'.

## Approval saves the purchase order

Lines 489-498

Asked as: approval not saved; approve failed nothing changed; save error approving PO; transaction failed approval

Approval changes are saved in one transaction. If the save fails, Turbo says 'error updating purchase order: ...' and nothing changes.

## Approval notifications

Lines 528-581

Asked as: approval email not received; who gets notified on approval; creator notified approved; email after first approval

After the first approval of a PO that needs second approval, the priority second approver gets an email asking them to approve first. For a new PO in a group, they get one email for the whole group. A revised PO gets its own email. When the PO becomes Active and the caller is not its creator, the creator is notified that it is approved.

## Group second-approval email for new purchase orders in a group

Lines 528-536

Asked as: one email for group POs; group PO email second approver; group approval notification; revised PO email

When a first approval leaves a PO in a group waiting for second approval, and it has no PO number yet, the priority second approver gets one email for the whole group. A revised PO with a number gets the single-PO email instead.

## Pending purchase orders list

Lines 588-641

Asked as: my pending approvals; what do I need to approve; list of POs waiting for me; approvals to do

The pending list shows the purchase orders the caller can approve now. These are first-stage POs assigned to the caller and second-stage POs for which the caller is the priority second approver. After a timeout, they also include second-stage POs the caller is eligible to approve. A single pending PO that the caller cannot approve returns 'pending purchase order not found'.

## Pending purchase order by id

Lines 611-637

Asked as: pending PO not found; open pending approval by id; cannot see pending PO; pending PO lookup error

Looking up one pending purchase order needs an id. Without it Turbo says 'purchase order id is required'. If the PO is not pending for the caller, Turbo says 'pending purchase order not found'.

## Visible purchase orders list scopes

Lines 647-659

Asked as: invalid list filter; scope not recognised; allowed PO filters; wrong list scope

The visible list scope defaults to all. Allowed scopes are all, mine, active, rejected, stale, expiring, approved_by_me_awaiting_second and group. Any other value fails with 'scope must be one of: all, mine, active, rejected, stale, expiring, approved_by_me_awaiting_second, group'.

## Visible purchase order list scope defaults to all

Lines 647-650

Asked as: default PO list; list without filter; all POs by default; PO list shows everything

The visible purchase orders list uses scope 'all' when no scope is given. The scope is lower-cased and trimmed before checking.

## Stale and expiring lists are for payables staff only

Lines 661-678

Asked as: cannot see stale POs; expiring POs only for payables; payables list refused; why stale list not allowed

Only payables staff (the payables_admin claim) can list stale or expiring purchase orders. Others get 'only payables staff can list stale or expiring purchase orders' and see those POs with a label in their own list.

## Stale and expiring lists use fallback rules for others

Lines 661-663

Asked as: stale POs in my list; expiring label on my PO; company wide stale list; why I see expiring tag

Turbo describes stale and expiring purchase orders as a company-wide list only for payables staff (payables_admin). Other staff see these purchase orders with a label in their own list instead.

## Required parameters for group, stale and expiring scopes

Lines 680-701

Asked as: group filter needs group; stale date required; expiring date required; filter missing date

Scope group requires a group, or Turbo says 'group is required when scope=group'. Scope stale requires stale_before ('stale_before is required when scope=stale'). Scope expiring requires expiring_before ('expiring_before is required when scope=expiring').

## List limit must be a positive integer

Lines 702-713

Asked as: limit on PO list; list row limit error; maximum results number; only positive limit

The optional limit on the visible list must be a positive integer, or Turbo says 'limit must be a positive integer'. Without a limit, the list is not capped.

## Single visible purchase order lookup

Lines 729-752

Asked as: cannot open this purchase order; PO not visible to me; view PO not found; missing PO id

Opening a PO the caller cannot see, or one that does not exist, returns 'purchase order not found or not visible'. A missing id returns 'purchase order id is required'.

## Visible purchase order lookup requires an id

Lines 732-738

Asked as: open PO without id; view PO needs id; blank PO lookup; id missing for purchase order

Looking up a visible purchase order with no id gives 'purchase order id is required'.

## Search list of purchase orders

Lines 758-774

Asked as: search purchase orders; find POs I can see; PO search results; search all my POs

The searchable purchase orders list returns the purchase orders that the caller may see under the visibility rules, for any scope.

## Rejection reason is required and needs 5 characters

Lines 791-823

Asked as: reject without reason; rejection reason too short; why reject needs reason; reason minimum length

Rejecting a PO without a rejection_reason field fails with 'you must provide a rejection reason'. A reason shorter than 5 characters after trimming fails with 'rejection reason must be at least 5 characters'.

## Rejection without a rejection_reason field

Lines 791-814

Asked as: reject request refused; rejecting with no reason; reject form broken; reason field missing

A rejection request without a rejection_reason field, or with an unreadable body, is refused with 'you must provide a rejection reason'.

## Rejection reason needs 5 characters after trimming

Lines 816-823

Asked as: reason too short after spaces; trim rejection reason; short rejection note; saved reason text

A rejection reason shorter than 5 characters after trimming spaces is refused with 'rejection reason must be at least 5 characters'. The saved reason is the original text, not trimmed.

## Only unapproved, not-yet-rejected POs can be rejected

Lines 841-857

Asked as: cannot reject again; already rejected PO; reject approved PO; reject first approved PO

Rejecting a PO that is already rejected fails with 'rejected purchase orders cannot be rejected again'. Rejecting a PO that is not Unapproved fails with 'only unapproved purchase orders can be rejected'. A first-approved PO that is still Unapproved can still be rejected.

## Rejecting fails if the kind is invalid

Lines 859-881

Asked as: reject fails kind error; rejecting deleted kind; reject PO invalid type; kind gone reject

When a PO is rejected, an expenditure kind that no longer exists gives 'purchase order kind is invalid or no longer exists'.

## Who can reject a purchase order

Lines 883-963

Asked as: who can reject PO; reject button missing; not allowed to reject; rejection notification failed

A first-stage approver, a second-stage approver, or the assigned approver valid through bypass may reject. Anyone else gets 'you are not authorized to reject this purchase order'. A rejection records the time, the reason and the rejector, and notifies the creator. If the notification fails, the rejection still stands.

## Rejecting records who, when and why

Lines 906-917

Asked as: who rejected my PO; rejection date and reason; record of rejection; PO stays unapproved after reject

A rejection sets the rejected time, the rejection reason and the rejector (the caller). The PO stays Unapproved.

## Rejection notifies the creator

Lines 946-963

Asked as: creator told about rejection; rejection email sent; notify creator rejected; rejection email failed

After a rejection Turbo sends the PO creator the po_rejected notification with the reason. If the notification fails, the rejection still stands and the error is only logged.

## Rejected revision can be cancelled by its creator

Lines 988-1000

Asked as: cancel rejected revision; delete rejected revision; who can cancel rejected PO; only creator cancel revision

A revision that was rejected can be cancelled only by its creator, even though it is not Active. Otherwise Turbo says 'only the creator can cancel a rejected revision'.

## Cancelling checks for expenses even for a rejected revision

Lines 988-1050

Asked as: cancel rejected PO with expenses; expenses block cancel; uncommitted expense cancel; cancel check expenses

The expense check applies to rejected revisions too, after the creator check. Any expense linked to the PO, committed or not, blocks cancellation.

## Cancelling a purchase order

Lines 1002-1055

Asked as: cancel my purchase order; how to cancel PO; cancel fails not authorised; cancelled PO record

Only an Active PO can be cancelled, or Turbo says 'only active purchase orders can be cancelled'. Its creator or payables staff (the payables_admin claim) may cancel it. Anyone else gets 'you are not authorized to cancel this purchase order'. Cancelling sets the status to Cancelled and records the time and the canceller.

## Cancel is for active purchase orders only

Lines 1002-1030

Asked as: cannot cancel PO; only active POs cancel; who may cancel PO; cancel button error

Apart from a rejected revision, only an Active purchase order can be cancelled. Otherwise Turbo says 'only active purchase orders can be cancelled'. The owner or payables staff (payables_admin) may cancel; others get 'you are not authorized to cancel this purchase order'.

## Cancel authority: owner or payables staff

Lines 1011-1029

Asked as: cancel someone else's PO; payables cancel PO; not owner cancel; cancel active PO rights

A person who is not the PO's owner can cancel an Active PO only with the payables staff claim (payables_admin). Others get 'you are not authorized to cancel this purchase order'.

## PO with expenses cannot be cancelled

Lines 1032-1050

Asked as: cannot cancel PO with expenses; expenses stop cancellation; PO has expense error; delete PO with expense

A PO with any associated expense cannot be cancelled. Turbo says 'this purchase order has associated expenses and cannot be cancelled'.

## Cancelling a PO is saved with who and when

Lines 1052-1055

Asked as: who cancelled PO; cancelled date recorded; record of cancellation; cancel timestamp

Cancelling sets the status to Cancelled, the cancelled time and the canceller (the caller).

## Cancel failure to save is not mapped to a status

Lines 1057-1062

Asked as: cancel save failed; cancel error message; PO cancellation not saved; error updating purchase order

If saving a cancelled purchase order fails, Turbo gives the message 'error updating purchase order'.

## Converting a One-Time PO to Cumulative: status and type

Lines 1119-1136

Asked as: make PO cumulative; convert one-time PO; change PO type; closed PO convert cumulative

Only Active POs, or POs closed automatically by the system, can be converted. Otherwise Turbo says 'only active or automatically closed purchase orders can be converted to Cumulative'. Imported POs closed by the system are refused. Only One-Time POs convert, or Turbo says 'only One-Time purchase orders can be converted to Cumulative'.

## Convert uses committed total only for automatic closures

Lines 1119-1127

Asked as: imported PO cannot convert; convert closed imported PO; system closed PO convert; active PO conversion

An imported PO closed by the system is not treated as automatically closed, so it cannot be converted. Active POs are converted without the committed-total check.

## Only payables staff can convert to Cumulative

Lines 1138-1153

Asked as: who can convert to cumulative; convert not allowed; cumulative needs payables; convert permission refused

Converting a PO to Cumulative requires the payables_admin claim. Others get 'you are not authorized to convert this purchase order to Cumulative'.

## Conversion refused when expenses exceed the PO total

Lines 1155-1174

Asked as: expenses more than PO total; cannot make cumulative; reduce expense before convert; expenses exceed total

Conversion to Cumulative fails when the expenses of the PO, committed or not, total more than the PO total. Totals are compared in whole cents. A total equal to the PO total is allowed. Turbo says 'the expenses of this purchase order total more than the purchase order total, so it can't be Cumulative. Reduce or remove an expense first'.

## Convert to Cumulative compares totals in whole cents

Lines 1168-1192

Asked as: convert total rounding; cents comparison expenses; equal total convert refused; convert closed PO cents

The conversion compares expense totals with the PO total in whole cents. Expenses over the total refuse the conversion. For an automatically closed PO, committed expenses equal to or above the total also refuse it (the equal case is refused).

## Converting an automatically closed PO reopens it

Lines 1176-1200

Asked as: reopen closed PO; no room for invoice; closed PO back to active; convert closed PO full

When a system-closed PO is converted, its committed expenses must be below the PO total. If they equal or exceed it, Turbo says 'committed expenses already use the full purchase order total, so there is no room for another invoice'. Otherwise the PO becomes Active again, with its closed time, closer and closed-by-system flag cleared, and its type becomes Cumulative.

## Reopened PO needs room under total

Lines 1176-1192

Asked as: reopen one-time PO no room; full PO total reopen; closed PO no room left; invoice room limit

When an automatically closed One-Time PO is converted, committed expenses must stay below the PO total. If they equal or exceed it, Turbo says 'committed expenses already use the full purchase order total, so there is no room for another invoice'.

## Conversion changes type to Cumulative

Lines 1193-1200

Asked as: PO type after convert; cleared closed date; convert sets cumulative; reopened PO becomes active

A successful conversion sets the type to Cumulative. For an automatically closed PO it also sets the status to Active and clears the closed time, the closer and closed_by_system.

## Parent PO number format and numbering range

Lines 1240-1247

Asked as: how PO numbers are made; PO number format; number range for POs; PO number 5000 reserved

A parent PO number has the form YYMM-NNNN. Turbo uses the current year and month, and takes the next number after the highest one in that month. Automatic numbers stay below 5000, which is reserved for manual and imported numbers. If no free number is left, Turbo says 'unable to generate a unique PO number'.

## Child PO number format and limit

Lines 1249-1300

Asked as: child PO number format; sub PO number suffix; child number from parent; suffix digits PO

A child PO number is its parent's number plus a two-digit suffix starting at 01, such as 2401-0001-01. The suffix is the highest existing suffix plus one. The parent must exist and have a PO number. A parent allows at most 99 children.

## Child PO number suffix runs 01 to 99

Lines 1249-1315

Asked as: maximum child POs; 99 child limit; too many child POs; child PO suffix limit

A child PO number is its parent's number plus a two-digit suffix, one higher than the highest suffix already issued. The parent must exist and have a PO number. Above 99 Turbo refuses: 'maximum number of child POs reached (99)'.

## Child PO number needs a numbered parent

Lines 1250-1300

Asked as: child PO no number; parent has no number; child number missing; parent missing for child

A child PO's number is its parent's number plus a suffix, starting at 01 and rising by one. If the parent is missing or has no number, no number is generated.

## Parent PO numbers run from 0001 to 4999 each month

Lines 1317-1379

Asked as: PO numbers monthly range; which PO number next; numbers below 5000; no free PO number

Turbo numbers a parent PO as YYMM-NNNN, taking the next number after the highest in the month. It skips numbers already used and only uses numbers below 5000. If none is free it fails with 'unable to generate a unique PO number'.

## Parent PO numbers start after the last one in the month

Lines 1317-1378

Asked as: next PO number in month; unable to generate PO number; PO number already used; manual PO number range

A new parent PO number is YYMM- plus four digits. Turbo takes the highest auto-generated number for the month (below 5000) and adds one, skipping numbers already in use. Numbers from 5000 up are reserved for manual or imported POs. If none is free below 5000, Turbo says 'unable to generate a unique PO number'.

## Approver lookup requires valid inputs

Lines 1381-1449

Asked as: approver lookup invalid amount; approver check missing division; has job not true false; approver search errors

The approver lookup needs a numeric amount ('Amount must be a valid number'), a division ('division is required') and a kind. A has_job value must be a boolean ('has_job must be a valid boolean'). The kind defaults to the capital expenditure kind. Unknown kinds fail with 'kind is invalid or no longer exists'.

## Approver lookup defaults the kind

Lines 1381-1450

Asked as: default kind for approvers; no kind chosen approver; approver lookup no job; which kind is used

The approver lookup uses the default capital expenditure kind when no kind is given, and treats has_job as false when it is missing. The kind is then adjusted for whether the PO has a job.

## Recurring PO approvers use the total value

Lines 1452-1478

Asked as: recurring PO approver total; recurring amount approvers; who approves recurring PO; recurring total value

For a Recurring PO, the approver lookup multiplies the amount by the number of payments between the dates, and finds approvers for that total. Invalid dates or frequency return 'invalid_recurrence' field errors.

## Recurring approver lookup reports bad dates

Lines 1462-1477

Asked as: recurring dates wrong; recurring frequency error; invalid recurrence dates; recurring form error

If a recurring PO's dates or frequency are invalid, the lookup answers with the field errors, with code invalid_recurrence, so they show by the inputs.

## Foreign currency amounts are converted for approver lookup

Lines 1480-1493

Asked as: foreign currency approvers; convert currency for approval; exchange rate approver; currency approver amount

The approver lookup converts the amount to home currency with the currency's exchange rate. An invalid currency fails with 'currency is invalid or no longer exists'. A foreign currency with no rate fails with 'selected foreign currency is missing an exchange rate'.

## Currency must be valid for approver lookup

Lines 1480-1492

Asked as: currency not valid; no exchange rate for currency; foreign currency error; currency missing rate

An unknown currency gives 'currency is invalid or no longer exists'. A foreign currency with no exchange rate gives 'selected foreign currency is missing an exchange rate'.

## Approver lookup fails for an unknown kind

Lines 1495-1513

Asked as: unknown kind approvers; kind not found lookup; expenditure kind missing; approver lookup kind error

If the expenditure kind does not exist, the approver lookup says 'kind is invalid or no longer exists'.

## Second approver lookup

Lines 1515-1537

Asked as: who can second approve list; second approver list empty; no second approver available; contact admin second approver

The second-approver lookup returns the second-stage approvers that can final-approve the amount. If the requester is himself a second-stage approver and second approval is required, the list is empty so the UI can select the requester. If second approval is required, the requester does not qualify, and nobody qualifies, Turbo says 'no second-stage approvers can final-approve this amount; contact an administrator'.

## Qualifying requester gets an empty second approver list

Lines 1516-1522

Asked as: I am second approver list; requester can approve list empty; assign myself second approval; no second approver needed

When the requester can give the second approval and it is required, the approver list is empty so the form assigns the requester themselves.

## Second approver lookup with no eligible approver

Lines 1525-1531

Asked as: no second approvers exist; second approver not found; nobody can final approve; second approval none available

If second approval is required, the requester does not qualify and no second-stage approver exists, Turbo says 'no second-stage approvers can final-approve this amount; contact an administrator'.

## First approver lookup can add the requester

Lines 1539-1546

Asked as: add me to first approvers; requester in approver list; first approver list missing me; my limit approver list

The first-approver lookup returns the first-stage approvers. If second approval is required and the requester is not a first-stage approver but has a non-zero limit for the kind, the requester is added to the list.
