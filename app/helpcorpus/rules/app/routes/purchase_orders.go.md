<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/purchase_orders.go","sha256":"b787b35c42227b0d1cdf43340748fd4bd22987f0888de51796656dfd5d27b18e","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/purchase_orders.go

## A rejected revision keeps its number but has no approval

Lines 23-29

Asked as: rejected PO still has number; revised PO not approved; PO number but no approval; rejected revision shows as unapproved

Turbo treats a purchase order as under revision when its status is Unapproved, it already has a PO number, and it is not a legacy manual entry (legacy_manual_entry). The same test is used in the queries that list purchase orders (poRevisionCondition).

## Second approval status messages for the approver lookup

Lines 180-215

Asked as: why no second approver; second approval status message; second approver needed but none; which approvers can final approve

The second-approver lookup returns a status and message. 'not_required' means second approval is not required. 'requester_qualifies' means the requester can do the second approval. 'candidates_available' means eligible second approvers exist. If none of these apply, the status is 'required_no_candidates': no second-stage approver can final-approve this amount. The lookup also returns the second-approval threshold, the limit column and the second-stage timeout in hours.

## Owner self-approval limit in visibility

Lines 217-237

Asked as: approve my own small PO; self approval limit; own expense limit for PO; approve PO I created

The visibility queries use the no-PO expense limit as the owner self-approval limit. This applies to small POs.

## Approving a missing purchase order is refused

Lines 273-282

Asked as: cannot approve missing PO; error fetching purchase order when approving; approve deleted purchase order; PO not found on approve

If the purchase order does not exist, Turbo refuses to approve it with the message 'error fetching purchase order:' followed by the error (po_not_found).

## Approval saves the purchase order, or nothing changes

Lines 273-273

Asked as: approval failed and nothing saved; error updating purchase order on approve; approval not kept after error; save failed during approval

Approval runs as one transaction. If saving the purchase order fails, Turbo shows 'error updating purchase order:' with the error and none of the approval changes are kept.

## Only unapproved purchase orders can be approved

Lines 284-300

Asked as: cannot approve rejected PO; approve PO already active; why approve button refused; approve a non-unapproved PO

Approving a purchase order that is not Unapproved is refused with "only unapproved purchase orders can be approved". A rejected purchase order is refused with "rejected purchase orders cannot be approved".

## Approval total uses home currency

Lines 302-327

Asked as: approval total in home currency; wrong approval policy amount; approval refused invalid kind; PO kind no longer exists approve

The approval policy is worked out from the PO's approval total in home currency, its division, its kind and whether it has a job. An unknown kind is refused with "purchase order kind is invalid or no longer exists".

## Unknown purchase order kind blocks approval

Lines 314-327

Asked as: approval policy error; PO kind deleted cannot approve; kind invalid when approving; error computing approval limit

If the purchase order's kind is invalid or no longer exists, approval is refused with 'purchase order kind is invalid or no longer exists'. Any other failure computing the approval policy gives 'error computing approval policy:' with the error.

## PO number is generated on activation

Lines 339-354

Asked as: PO number not assigned when active; no PO number after activation; generate number when active; revised PO number kept

When a PO becomes Active and has no PO number, Turbo generates one. A PO that already has a number, such as a revised one, keeps it.

## Combined approval by a second-stage approver

Lines 357-375

Asked as: approve both stages at once; second stage approver approves alone; one click final approval; approve as first and second approver

If a PO needs second approval, has no first approval yet, and the caller is a second-stage approver, one action records both approvals. The caller becomes approver and second approver, and the PO becomes Active. The caller needs a sufficient final approval limit, otherwise Turbo says "you do not have sufficient approval limit to complete final approval".

## First approval only by the assigned approver

Lines 376-383

Asked as: who can give first approval; not my PO to approve; not assigned approver cannot approve; approve someone else's PO

When the caller is not a second-stage approver with a sufficient limit, only the approver assigned to the PO can give first approval. Anyone else gets "you are not authorized to approve this purchase order".

## Second-approval PO needs pools and priority second approver

Lines 385-417

Asked as: cannot approve second approval PO; second approval pool empty; no priority second approver; first approval pool empty error

For a PO that needs second approval, first approval is refused in these cases. The second approval pool is empty: "second approval pool is empty for this purchase order; contact an administrator". No priority second approver is set: "priority second approver is required when second approval is required". The priority second approver is not a valid second-stage approver: "priority second approver is not valid for second-stage approval". The first approval pool is empty and the assigned approver is not valid through the bypass: "first approval pool is empty for this purchase order; contact an administrator".

## Assigned approver must be valid for first stage

Lines 419-425

Asked as: no approver assigned to PO; assigned approver invalid first stage; approver not valid for approval; PO has no approver

If no approver is assigned, or the assigned approver is not valid for first-stage approval, approval is refused with "assigned approver is not valid for first-stage approval".

## First approval activates single-stage POs

Lines 427-436

Asked as: first approval makes PO active; PO still unapproved after approve; single stage PO activated on approval; approval date recorded

After a valid first approval, Turbo records the approval date and the approver. If no second approval is required, the PO becomes Active at once. Otherwise it stays Unapproved and waits for second approval.

## Final approval of a dual-approval PO

Lines 439-468

Asked as: final approval of dual PO; second approval not allowed for me; cannot give final approval; final approver limit too low

A PO that is already first-approved and needs second approval can get final approval only from a second-stage approver. Turbo says "you are not authorized to perform second approval on this purchase order" to anyone else. The approver also needs a sufficient final limit. A PO that already has a second approval is refused with "only unapproved purchase orders can be approved". Final approval makes the PO Active.

## Second approval already given blocks a repeat approval

Lines 440-447

Asked as: already second approved PO; approve twice second approval; repeat second approval refused; second approval already done

If the purchase order is first-approved, needs second approval, and already has a second approval, approval is refused with 'only unapproved purchase orders can be approved'.

## Final approver must be second-stage and have enough limit

Lines 448-461

Asked as: not allowed final approval; final approval limit insufficient; second stage approver limit too low; cannot complete final approval

At the final stage, a user who is not a second-stage approver gets 'you are not authorized to perform second approval on this purchase order'. A second-stage approver whose limit is too low gets 'you do not have sufficient approval limit to complete final approval'.

## Single-stage PO first-approved but not activated

Lines 469-489

Asked as: first approved PO not active; activate approved PO; approved but not activated; who can activate single stage PO

A single-stage PO that is first-approved but not yet Active can be activated by its assigned approver or by any first-stage approver. Anyone else is refused with "you are not authorized to approve this purchase order". The assigned approver must still be valid for the first stage.

## Approval fails if the purchase order cannot be saved

Lines 492-498

Asked as: cannot save approved PO; approval not saved error; update failed on approve; approval changes rolled back

When Turbo cannot save the approved purchase order, it refuses with "error updating purchase order:" followed by the cause. The approval then does not take effect. The approval, activation and PO number are all part of that one save.

## Approval can be saved even if the reply shows an error

Lines 514-526

Asked as: error expanding record; approved but error shown; reply error after approval; approval saved but error

After Turbo saves an approval, it reloads the purchase order and expands its owner, approver, division and job. If that expansion fails, Turbo replies "error expanding record" (code error_expanding_record). The approval is already saved at that point. The approval notification emails are not sent in that case.

## Approval notifications

Lines 531-584

Asked as: who gets approval emails; priority approver emailed; creator notified PO active; no email for group PO

After a first approval that leaves the PO waiting for second approval, the priority second approver is emailed. A PO in a group sends one email for the whole group, unless it is a revision that already has a number. When a PO becomes Active and the approver is not its creator, the creator is told it is active. The creator gets no notice if they approved it themselves.

## Pending list shows POs the caller can approve now

Lines 591-612

Asked as: what I can approve now; pending approvals list; POs waiting for my approval; why PO not in my pending list

The pending list shows POs the caller can approve now. These are first-stage POs where the caller is the assigned approver. They also include second-stage POs, first for the priority second approver in an exclusive window, then for all eligible second approvers after the second-stage timeout.

## Single purchase order visibility

Lines 614-759

Asked as: cannot see PO; PO not found or hidden; pending PO not found; missing PO id error

A person who cannot see a PO under the visibility rules, or asks for one that does not exist, gets "purchase order not found or not visible". A pending PO that the caller cannot approve gets "pending purchase order not found". A missing id gets "purchase order id is required".

## Pending PO lookup by id

Lines 614-643

Asked as: get one pending PO; pending PO id required; PO not in my pending list; pending lookup fails

Asking for one pending purchase order needs an id, or Turbo says 'purchase order id is required'. If the purchase order is not in the user's pending list, Turbo says 'pending purchase order not found'.

## Visible purchase order scopes

Lines 650-662

Asked as: invalid PO list filter; scope not allowed; list filter options; which PO scopes exist

The list of visible POs accepts the scopes all, mine, active, rejected, stale, expiring, approved_by_me_awaiting_second and group. The default is all. Any other scope is refused with "scope must be one of: all, mine, active, rejected, stale, expiring, approved_by_me_awaiting_second, group".

## Stale and expiring lists are for payables staff

Lines 664-681

Asked as: stale POs not showing; expiring POs not visible; only payables can see stale; why stale filter refused

Only payables staff (the payables_admin claim) can list the stale or expiring scope. Others get "only payables staff can list stale or expiring purchase orders" and see these POs with a label in their own list.

## Required parameters for list scopes

Lines 683-704

Asked as: group scope needs group; stale list missing date; expiring list needs date; list filter required field

scope=group needs a group: "group is required when scope=group". scope=stale needs stale_before: "stale_before is required when scope=stale". scope=expiring needs expiring_before: "expiring_before is required when scope=expiring".

## List limit must be a positive integer

Lines 705-716

Asked as: PO list limit invalid; limit must be number; how many POs per page; negative limit on list

A limit that is not a whole number above zero is refused with "limit must be a positive integer". With no limit, the list has no limit.

## Visible PO lookup returns not found when hidden

Lines 732-759

Asked as: cannot open PO by id; PO id not found; hidden PO lookup fails; view single PO not found

Fetching one purchase order needs an id ('purchase order id is required'). If it does not exist or the user may not see it, Turbo says 'purchase order not found or not visible'. The two cases cannot be told apart.

## Searchable purchase orders list

Lines 761-777

Asked as: search my purchase orders; list POs I can see; PO search results; find purchase orders

The search list returns the purchase orders that the signed-in user may see under the visibility rules, with scope 'all'.

## Missing rejection reason is refused

Lines 783-808

Asked as: reject without reason; rejection body unreadable; reject request missing field; cannot reject no reason

A rejection request with no rejection_reason field, or a body that cannot be read, is refused with 'you must provide a rejection reason'.

## Rejection reason required

Lines 794-826

Asked as: reason needed to reject; reject PO requires reason; short rejection reason; reason too short

Rejecting a PO needs a rejection reason in the request. A missing field gets "you must provide a rejection reason". A reason shorter than 5 characters, after trimming spaces, gets "rejection reason must be at least 5 characters".

## Rejection reason needs five characters

Lines 819-826

Asked as: rejection reason too short; reason spaces trimmed; minimum reason length; five characters rejection

After trimming spaces, the rejection reason must be at least 5 characters. Otherwise Turbo says 'rejection reason must be at least 5 characters'. The reason is saved as typed, not trimmed.

## Rejecting a missing purchase order or unknown kind

Lines 833-885

Asked as: reject missing PO; reject PO invalid kind; reject fetch error; reject deleted purchase order

Rejecting a purchase order that does not exist gives 'error fetching purchase order:' and the error. An invalid kind gives 'purchase order kind is invalid or no longer exists'.

## Only unapproved, not-yet-rejected POs can be rejected

Lines 844-860

Asked as: reject PO twice; already rejected again; cannot reject active PO; reject non unapproved PO

A PO that is already rejected is refused with "rejected purchase orders cannot be rejected again". A PO that is not Unapproved is refused with "only unapproved purchase orders can be rejected".

## Who can reject a purchase order

Lines 887-908

Asked as: who can reject PO; reject first approved PO; not allowed to reject; reject as approver

A first-stage approver, the assigned approver who is valid through the bypass, or a qualified second-stage approver can reject. Anyone else is refused with "you are not authorized to reject this purchase order". A first-approved PO that needs second approval can still be rejected until it is Active.

## Rejection records and notifies the creator

Lines 910-967

Asked as: rejection recorded who rejected; creator told PO rejected; rejection time and reason; notify creator on reject

Rejecting records the time, the reason and the rejector. Turbo then notifies the PO's creator. If the notice fails, the rejection still stands.

## Rejection notification failure does not undo rejection

Lines 950-967

Asked as: rejection email failed; creator not notified rejection; rejected but no email; notification error after reject

After a rejection the creator is notified (po_rejected) with the number and reason. If the notification fails, the error is only logged and the rejection stands.

## Cancelling a missing purchase order

Lines 981-990

Asked as: cancel missing PO; cancel deleted purchase order; cancel fetch error; cancel PO not found

Cancelling a purchase order that does not exist is refused with 'error fetching purchase order:' and the error.

## Cancelling a rejected revision

Lines 992-1004

Asked as: cancel rejected revision; delete rejected PO revision; cancel revision creator only; rejected revision cancel refused

A rejected revision keeps its PO number and has no approval. Only its creator can cancel it: "only the creator can cancel a rejected revision". The Active status check does not apply to it.

## Rejected revision can only be cancelled by its creator

Lines 995-1004

Asked as: cancel rejected revision not active; someone else cancel revision; only creator cancels revision; revision cancellation refused

A rejected revision can be cancelled even though it is not Active. Anyone but its creator gets 'only the creator can cancel a rejected revision'.

## Who can cancel a purchase order

Lines 1005-1033

Asked as: who can cancel PO; cancel not authorized; payables cancel PO; cancel active PO

Only an Active PO can be cancelled: "only active purchase orders can be cancelled". The creator or payables staff (the payables_admin claim) can cancel it. Anyone else gets "you are not authorized to cancel this purchase order".

## Only active POs can be cancelled

Lines 1006-1033

Asked as: cancel non active PO; why cannot cancel PO; only active PO cancel; cancel PO status refused

Any other purchase order must be Active to be cancelled. Otherwise Turbo says 'only active purchase orders can be cancelled'. The owner or a payables_admin holder (payables staff) may cancel; others get 'you are not authorized to cancel this purchase order'.

## PO with expenses cannot be cancelled

Lines 1036-1054

Asked as: cancel PO with expenses; PO has expenses cannot cancel; expenses block cancellation; linked expense stops cancel

A PO with any expenses linked to it is refused with "this purchase order has associated expenses and cannot be cancelled".

## Cancelling sets status and who cancelled

Lines 1056-1059

Asked as: cancelled PO status; who cancelled PO; cancel time recorded; PO marked cancelled

A cancelled PO gets the status Cancelled, with the time and the person who cancelled it.

## Cancelling fails if the purchase order cannot be saved

Lines 1061-1087

Asked as: cancel failed save error; cancelled PO not saved; cancel error updating; status after failed cancel

When Turbo cannot save the cancelled purchase order, it refuses with "error updating purchase order:" followed by the cause. The status stays as it was. After a successful cancellation, Turbo returns the reloaded purchase order.

## Convert to Cumulative: missing PO and wrong type

Lines 1112-1140

Asked as: convert PO to cumulative missing; convert non one-time PO; cumulative conversion wrong type; convert PO fetch error

Converting a purchase order that does not exist gives 'error fetching purchase order:' and the error. A purchase order that is not One-Time gets 'only One-Time purchase orders can be converted to Cumulative'.

## Converting a One-Time PO to Cumulative: eligibility

Lines 1123-1157

Asked as: convert one-time to cumulative; who can convert PO; cannot convert closed PO; conversion status not allowed

Only payables staff (the payables_admin claim) can convert a PO. The PO must be Active, or Closed by the system. An imported PO that was closed by the system is refused. Other statuses get "only active or automatically closed purchase orders can be converted to Cumulative". Only One-Time POs can be converted: "only One-Time purchase orders can be converted to Cumulative". Others get "you are not authorized to convert this purchase order to Cumulative".

## Conversion refused if expenses exceed PO total

Lines 1159-1178

Asked as: expenses exceed PO total; cumulative conversion refused expenses; reduce expense before convert; expenses more than PO total

If the PO's expenses, committed or not, total more than the PO total in whole cents, conversion is refused. An equal total passes. The message is "the expenses of this purchase order total more than the purchase order total, so it can't be Cumulative. Reduce or remove an expense first".

## Converting a system-closed PO reopens it

Lines 1180-1204

Asked as: reopen system closed PO; closed PO convert no room; cumulative reopens PO; closed by system PO conversion

A PO that was closed by the system needs committed expenses below the PO total, and an equal total is refused. The message is "committed expenses already use the full purchase order total, so there is no room for another invoice". On success the PO becomes Active again and the closer, the closed date and the closed-by-system flag are cleared. The type becomes Cumulative.

## Second approver list for the requester

Lines 1180-1548

Asked as: no second approvers available; second approver list empty; requester chosen as second approver; no one can final approve amount

If the requester can do second-stage approval and second approval is required, the list of second approvers is empty. The form then selects the requester automatically. If second approval is required, the requester does not qualify and no one is eligible, the lookup is refused. The message is "no second-stage approvers can final-approve this amount; contact an administrator". The response also tells whether second approval is required and why.

## Conversion needs room left on a system-closed PO

Lines 1180-1196

Asked as: no room for invoice; system closed PO full; committed expenses equal total; cannot convert closed PO full

For a purchase order closed by the system, Turbo compares committed expenses with the total in whole cents. If committed expenses are equal to or above the total, conversion is refused with 'committed expenses already use the full purchase order total, so there is no room for another invoice'.

## Conversion reopens a system-closed PO

Lines 1197-1204

Asked as: convert closed PO active again; clear closed flags on convert; system closed PO reopened; conversion sets cumulative

Converting a system-closed purchase order sets its status to Active and clears closed, closer and closed_by_system. It then sets the type to Cumulative. An Active one only changes type.

## Parent PO number format

Lines 1238-1251

Asked as: PO number format; how PO numbers are made; PO number below 5000; no unique PO number left

An auto-generated PO number is YYMM-NNNN, taken from the current year and month. Numbering continues from the highest number this month below 5000. Numbers from 5000 up are reserved for manual or imported POs. If no number below 5000 is free, Turbo says it cannot generate a unique PO number.

## Child PO number format

Lines 1253-1320

Asked as: child PO number; revision suffix number; PO number suffix; too many child POs

A child PO's number is its parent's number plus a two-digit suffix from 01. The suffix is one more than the highest existing child suffix. The parent must exist and have a number. The maximum is 99 children per parent.

## Parent PO number generation details

Lines 1323-1383

Asked as: parent PO number count; PO number already used; monthly PO numbering; duplicate PO number

Parent PO numbers only count parent POs for the current month with numbers below 5000. Turbo checks that the new number is not already used.

## Approver lookup query requirements

Lines 1385-1453

Asked as: approver lookup amount invalid; division required approver; kind required approver list; has job not boolean

The approver list needs a valid numeric amount: "Amount must be a valid number". A has_job value that is not a boolean gets "has_job must be a valid boolean". A missing division gets "division is required". A missing kind gets "kind is required". The default kind is the Capital expenditure kind.

## Approver lookup for recurring POs

Lines 1456-1482

Asked as: recurring PO approvers; recurring PO total value; invalid recurrence dates; recurring frequency error

For a Recurring PO, Turbo works out the payment count and the total value from the dates and frequency, and finds approvers for that total. Bad dates or frequency return "invalid_recurrence" with field errors.

## Approver lookup converts foreign currency

Lines 1484-1497

Asked as: foreign currency approver amount; exchange rate missing PO; currency not recognised approval; convert currency for approvers

The approver amount is converted to home currency with the exchange rate. An unknown currency gets "currency is invalid or no longer exists". A foreign currency with no rate gets "selected foreign currency is missing an exchange rate".

## Approver lookup recurring and currency errors

Lines 1484-1524

Asked as: currency invalid approver lookup; no exchange rate for currency; zero exchange rate error; unknown kind approver lookup

An invalid currency gives 'currency is invalid or no longer exists'. A foreign currency with no rate (zero or less) gives 'selected foreign currency is missing an exchange rate'. An unknown kind gives 'kind is invalid or no longer exists'.

## Second approver list is empty when requester qualifies

Lines 1526-1548

Asked as: second approver list empty; requester picked automatically; no approvers exist second stage; no second approvers for amount

If second approval is required and the requester is a second-stage approver, the list comes back empty so the UI picks the requester. If second approval is required, the requester does not qualify and no approvers exist, Turbo says 'no second-stage approvers can final-approve this amount; contact an administrator'.

## First approver list adds the requester or owner

Lines 1550-1566

Asked as: requester added to first approvers; self approve small PO; owner added as approver; first approver list includes me

The first approver list adds the requester when second approval is required, the requester is not already in the pool, and the requester has a non-zero limit for this kind. A requester outside the pool who can self-approve a small Capital or Project PO is added too, marked as self-approval.
