<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/purchase_orders.go","sha256":"98ed05411dda7ec154360fde8c112e621079b3d0e5d94f72058f8e0941a34188","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/purchase_orders.go

## Revised purchase order definition

Lines 23-29

Asked as: revising a purchase order; edit unapproved po; po under revision; changing an approved po

Turbo treats a purchase order as under revision when its status is Unapproved, it already has a po_number, and it is not a legacy manual entry.

## Second-approver meta status values

Lines 180-215

Asked as: second approver status; why second approval required; no second approver available; second approval message

The second-approver response reports its status as 'not_required' when no second approval is needed. It reports 'requester_qualifies' when the requester can give it. It reports 'candidates_available' when eligible approvers exist. Otherwise it reports 'required_no_candidates' with the message 'Second approval is required, but no second-stage approver can final-approve this amount.'

## Owner self-approval limit for visibility

Lines 217-237

Asked as: see my own po to approve; self approve visibility; hidden po for owner approval; owner approval timeout hours

Visibility of purchase orders for owner self-approval uses the effective no-PO expense limit (EffectiveNoPOExpenseLimit). The second-stage timeout in hours comes from the purchase order second-stage setting.

## Approval and rejection save in one transaction

Lines 273-501

Asked as: approval partly saved; po changed after failed approval; approval rollback; approve save failed

Turbo approves or rejects a purchase order in a single transaction. If any check fails or the save fails, nothing changes on the purchase order.

## Approving a missing purchase order fails

Lines 274-282

Asked as: approve po not found; approve deleted purchase order; po_not_found approve; approve missing po

If the purchase order id does not exist, approval is refused with the message 'error fetching purchase order: ...' (po_not_found).

## Only unapproved, unrejected purchase orders can be approved

Lines 284-300

Asked as: approve rejected po; cannot approve po; already approved po error; approve po wrong status

Approving a purchase order that is not Unapproved fails with "only unapproved purchase orders can be approved". Approving a rejected purchase order fails with "rejected purchase orders cannot be approved". A purchase order that is already second-approved also gets the first message.

## Approval fails if the purchase order kind no longer exists

Lines 302-327

Asked as: po kind no longer exists; expenditure kind invalid approve; kind removed from po; approve po kind error

When approving or rejecting, Turbo works out the approvers from the purchase order's division, approval total, kind and owner. If the kind is invalid, Turbo refuses with "purchase order kind is invalid or no longer exists". A job-less purchase order's kind is normalised with NormalizeExpenditureKindID.

## Approval policy uses the home-currency total

Lines 302-313

Asked as: approval limit currency conversion; which approvers for po amount; po approval limit exchange; home currency approval total

Approval limits and approver pools are computed from the purchase order's approval total in home currency (EffectiveApprovalTotalHome), its division, its kind and whether it has a job. A purchase order with no job gets its kind normalized.

## PO number is generated on activation if missing

Lines 339-354

Asked as: po number missing when active; no po number after approval; generate po number activate; po number after approval

When a purchase order becomes Active and has no PO number, Turbo generates one. A revised purchase order already has a number, so it keeps it.

## Only the assigned approver can give first approval

Lines 357-383

Asked as: not authorized to approve; wrong person approving po; why can't i approve po; only assigned approver approves

For a purchase order without first approval, only its assigned approver (approver) can approve. Anyone else gets "you are not authorized to approve this purchase order". The one exception is a second-stage approver on a purchase order that needs second approval.

## Second-stage approver approves both stages at once

Lines 359-375

Asked as: approve both stages; final approve myself; skip first approval; second stage approve at once

If a purchase order needs second approval, has no first approval yet, and the caller is a second-stage approver, one action does both approvals. Turbo sets the caller as approver and second approver and activates the purchase order. The caller's limit must cover the approval total, or Turbo refuses with "you do not have sufficient approval limit to complete final approval".

## First approval checks the second-approval setup

Lines 385-409

Asked as: second approval pool empty; no priority second approver; priority approver not valid; second approval setup error

Before first approval on a purchase order that needs second approval, Turbo checks three things. An empty second-approval pool gives "second approval pool is empty for this purchase order; contact an administrator". A missing priority second approver gives "priority second approver is required when second approval is required". A priority second approver who is not a second-stage approver gives "priority second approver is not valid for second-stage approval".

## First approval checks the first-approval pool and the assigned approver

Lines 411-425

Asked as: first approval pool empty; assigned approver missing; approver not valid first stage; first approver bypass error

If second approval is required, the first-approval pool is empty and the assigned approver is not valid via bypass, Turbo says "first approval pool is empty for this purchase order; contact an administrator". A missing assigned approver, or one who is not valid for the first stage, gives "assigned approver is not valid for first-stage approval".

## Single-approval purchase order becomes Active on first approval

Lines 427-436

Asked as: po becomes active after approval; approve po status active; waiting for second approver status; first approval stays unapproved

When no second approval is required, first approval sets the approval date and approver and makes the purchase order Active. When second approval is required, first approval leaves it Unapproved to wait for the second approver.

## Second approval completes a dual-approval purchase order

Lines 440-468

Asked as: second approval not authorized; second approver limit too low; give second approval; complete dual approval

On a first-approved purchase order that needs second approval, the second approver must be a second-stage approver, or Turbo says "you are not authorized to perform second approval on this purchase order". Their limit must cover the approval total, or Turbo says "you do not have sufficient approval limit to complete final approval". If it passes, Turbo records the second approval and activates the purchase order.

## Retry activating a first-approved single-stage purchase order

Lines 469-489

Asked as: po approved but not active; approve again stuck; retry activating po; approved po not activating

A single-approval purchase order that is first-approved but not Active can be approved again. The assigned approver must still be valid for the first stage, or Turbo says "assigned approver is not valid for first-stage approval". The caller must be the assigned approver or a first-stage approver, or Turbo says "you are not authorized to approve this purchase order". Turbo then activates it.

## Notifications after approval

Lines 531-584

Asked as: email after approval; who gets po email; group po email; approval email sent

After first approval of a purchase order that still needs second approval and has a priority second approver, Turbo emails that approver. A new purchase order in a group gets one email for the whole group. A revised purchase order, which already has a number, gets the single email. When a purchase order becomes Active and the caller is not its creator, Turbo tells the creator it is active.

## Priority second approver is notified after first approval

Lines 531-545

Asked as: email second approver after first; priority approver email; notify second approver po

When first approval completes and second approval is still needed, Turbo emails the priority second approver. A purchase order in a group without a number sends one email for the whole group.

## Creator is notified when purchase order becomes active

Lines 561-584

Asked as: tell creator po active; notify me po approved; creator notified approval

When approval makes a purchase order Active, Turbo notifies its creator, unless the approver is the creator.

## Pending purchase orders list needs a purchase order id for one record

Lines 591-644

Asked as: pending po not found; get pending po without id; po id required; pending approval lookup

Turbo lists the purchase orders the caller can approve now. Fetching one pending purchase order without an id gives "purchase order id is required". An id that is not pending for the caller gives "pending purchase order not found".

## Visible purchase orders list scopes and validation

Lines 646-704

Asked as: invalid scope list po; po list filter options; scope must be one of; po list filters

The list's scope defaults to all. Allowed scopes are all, mine, active, rejected, stale, expiring, approved_by_me_awaiting_second and group. Any other scope gives "scope must be one of: all, mine, active, rejected, stale, expiring, approved_by_me_awaiting_second, group". The group scope needs a group, stale needs stale_before, and expiring needs expiring_before. Each missing parameter gives its own error message, such as "group is required when scope=group".

## Visible list scope defaults to all

Lines 650-662

Asked as: list all pos default; trim lowercase scope; po list no filter; default po list scope

The visible purchase orders list uses scope 'all' when none is given. The scope is trimmed and lowercased. Allowed scopes are all, mine, active, rejected, stale, expiring, approved_by_me_awaiting_second and group.

## Only payables staff can list stale or expiring purchase orders

Lines 664-681

Asked as: stale po list permission; expiring pos only payables; see all stale pos; payables stale list access

The stale and expiring scopes are company-wide lists for payables staff (the payables_admin claim). Others get "only payables staff can list stale or expiring purchase orders". Everyone else sees these purchase orders with a label in their own list.

## Group, stale and expiring scopes need parameters

Lines 683-704

Asked as: group required po list; stale_before missing; expiring_before required; po list parameter missing

Scope group requires a group, scope stale requires stale_before, and scope expiring requires expiring_before. Otherwise Turbo refuses with 'group is required when scope=group', 'stale_before is required when scope=stale' or 'expiring_before is required when scope=expiring'.

## Purchase order list limit must be positive

Lines 705-716

Asked as: po list limit; limit must be positive; cap number of pos; list limit error

An optional limit on the visible purchase orders list must be a positive integer. Zero, a negative number or text gives "limit must be a positive integer". Without a limit, the list is not capped.

## Single purchase order view respects visibility

Lines 732-759

Asked as: po not visible; cannot open purchase order; purchase order not found view; view one po access

Viewing one purchase order requires an id. A purchase order that does not exist, or that the caller cannot see, gives "purchase order not found or not visible".

## Rejection needs a reason of at least 5 characters

Lines 794-826

Asked as: reject without reason; rejection reason too short; reason minimum characters; rejection reason length

Rejecting a purchase order without a rejection_reason gives "you must provide a rejection reason". A reason that is blank, or under 5 characters after trimming, gives "rejection reason must be at least 5 characters".

## Rejection message when reason missing

Lines 795-808

Asked as: rejection_reason missing; reject request no reason; reject field missing

If the request has no rejection_reason field, Turbo refuses with 'you must provide a rejection reason'.

## Rejecting a purchase order that does not exist fails

Lines 834-842

Asked as: reject deleted po; po not found reject; reject missing purchase order

If the purchase order cannot be found, rejection is refused with 'error fetching purchase order: ...' (po_not_found).

## Purchase order rejection conditions

Lines 844-860

Asked as: reject approved po; rejected again; cannot reject po status; reject wrong status po

Only an Unapproved purchase order that is not already rejected can be rejected. A rejected one gives "rejected purchase orders cannot be rejected again". A purchase order that is not Unapproved gives "only unapproved purchase orders can be rejected".

## Rejection fails if the purchase order kind no longer exists

Lines 862-885

Asked as: reject po kind gone; reject expenditure kind invalid; reject kind error

Rejection computes the approval policy from the purchase order's kind, division and home-currency total. If the kind is invalid or gone, Turbo refuses with 'purchase order kind is invalid or no longer exists'.

## Who can reject a purchase order

Lines 887-908

Asked as: who can reject po; reject approved waiting second approval; not authorized reject; reject as approver

A first-stage approver, a second-stage approver, or the assigned approver who is valid via bypass can reject. Anyone else gets "you are not authorized to reject this purchase order". A first-approved purchase order that is waiting for second approval can still be rejected, because it is not yet Active.

## Rejection records details and notifies the creator

Lines 910-967

Asked as: rejection notification creator; rejected by date reason; po rejected email fails; rejection details recorded

Rejecting sets the rejected date, the reason and the rejector. Turbo then sends the creator a po_rejected notification. If the notification fails, the rejection still stands.

## Cancelling a missing purchase order fails

Lines 982-990

Asked as: cancel po not found; cancel deleted purchase order; cancel missing po

If the purchase order cannot be found, cancellation is refused with 'error fetching purchase order: ...' (po_not_found).

## Creator can cancel a rejected revision

Lines 992-1004

Asked as: cancel rejected revision; delete rejected revised po; only creator cancel; cancel rejected po number

A rejected revision keeps its PO number and has no approval. It is not Active, so the Active check does not apply. Only its creator can cancel it. Anyone else gets "only the creator can cancel a rejected revision".

## Cancelling a purchase order: who and which status

Lines 1005-1033

Asked as: cancel active po; cancel purchase order not allowed; payables cancel po; who can cancel po

Only an Active purchase order can be cancelled, or Turbo says "only active purchase orders can be cancelled". Its owner or payables staff (the payables_admin claim) may cancel it. Others get "you are not authorized to cancel this purchase order".

## Purchase order with expenses cannot be cancelled

Lines 1036-1066

Asked as: cancel po with expenses; po has expenses cannot cancel; linked expense blocks cancel; cancel po expense error

If any expense is linked to the purchase order, cancelling fails with "this purchase order has associated expenses and cannot be cancelled". On success, the status becomes Cancelled, with the cancel time and canceller recorded.

## Cancelling records who and when

Lines 1056-1059

Asked as: cancelled po record; who cancelled purchase order; cancel time po; cancelled by

A cancelled purchase order gets status Cancelled, a cancelled time and the canceller.

## Converting a missing purchase order fails

Lines 1113-1121

Asked as: convert po not found; cumulative conversion missing po; convert deleted purchase order

If the purchase order cannot be found, conversion to Cumulative is refused with 'error fetching purchase order: ...' (po_not_found).

## Converting a One-Time purchase order to Cumulative: eligibility

Lines 1123-1157

Asked as: convert to cumulative permission; why can't convert one-time po; only payables convert; cumulative conversion eligibility

Only payables staff (the payables_admin claim) can convert. The purchase order must be Active, or Closed by the system and not imported. Otherwise Turbo says "only active or automatically closed purchase orders can be converted to Cumulative". Only a One-Time purchase order qualifies, or Turbo says "only One-Time purchase orders can be converted to Cumulative". Non-payables staff get "you are not authorized to convert this purchase order to Cumulative".

## Conversion to Cumulative sets type

Lines 1123-1131

Asked as: change po type cumulative; make po cumulative; one-time to cumulative; po type change

A successful conversion changes the purchase order type to Cumulative. Imported purchase orders closed by the system cannot be converted.

## Converting a PO imported and closed is refused

Lines 1124-1131

Asked as: imported po convert; closed imported po cumulative; system closed imported po; convert imported purchase order

A Closed purchase order qualifies for conversion only if it was closed by the system and was not imported. Imported POs are refused with 'only active or automatically closed purchase orders can be converted to Cumulative'.

## Conversion refused if expenses exceed the total

Lines 1159-1178

Asked as: expenses more than po total; cumulative expenses too high; reduce expense before cumulative; expenses exceed po total

A Cumulative purchase order allows no excess. If its expenses, committed or not, total more than the purchase order total (compared in cents), conversion fails. The message is "the expenses of this purchase order total more than the purchase order total, so it can't be Cumulative. Reduce or remove an expense first".

## Converting a system-closed purchase order reopens it

Lines 1180-1204

Asked as: reopen closed po; system closed po reactivate; closed po active again; convert closed po reopen

For a purchase order closed by the system, committed expenses must be below the total, compared in cents. If they equal or exceed it, Turbo says "committed expenses already use the full purchase order total, so there is no room for another invoice". Otherwise it becomes Active again with the closer and closed date cleared. The type is then set to Cumulative.

## Conversion needs room for another invoice

Lines 1180-1196

Asked as: no room for invoice; po fully used cumulative; committed expenses full po; po total used up

Converting a system-closed purchase order is refused when committed expenses are equal to or above the total, with the message 'committed expenses already use the full purchase order total, so there is no room for another invoice'. Amounts are compared in whole cents.

## Parent purchase order number format and numbering limit

Lines 1244-1251

Asked as: po number format; how po numbers generated; po number 5000 reserved; unable to generate po number

A new parent purchase order number is YYMM-NNNN, using the current year and month. Turbo takes the highest existing number for that month below 5000 and adds one. Numbers from 5000 up are reserved for manual or imported POs and are never auto-generated. If no unused number is left under 5000, Turbo fails with "unable to generate a unique PO number".

## Child purchase order number suffix

Lines 1254-1319

Asked as: child po number; 99 child po limit; sub po numbering; child purchase order suffix

A child purchase order's number is its parent's number plus a two-digit suffix, starting at 01 and rising from the highest existing child. The limit is 99 children per parent. Turbo refuses with "maximum number of child POs reached (99)". It also fails if the parent is missing or has no PO number.

## Parent PO number generation steps

Lines 1321-1383

Asked as: next po number skipped; po number sequence; highest po number month; po numbering steps

Parent numbers come from the highest existing number in the current YYMM prefix, ignoring children and numbers of 5000 or more. Turbo counts up from there and skips any number already used.

## Approver lookup requires a valid amount, division and kind

Lines 1385-1453

Asked as: approver lookup amount invalid; kind is required approver; has job boolean error; approver lookup division required

Looking up approvers needs a numeric amount, or Turbo says "Amount must be a valid number". has_job must be a valid boolean. The division is required. The kind defaults to the capital expenditure kind, and an empty kind gives "kind is required". An unknown kind gives "kind is invalid or no longer exists".

## Approver lookup defaults and amount in home currency

Lines 1385-1497

Asked as: approver lookup default kind; exchange rate missing amount; foreign currency approver lookup; approver lookup defaults

The approver lookup defaults the kind to the capital expenditure kind and has_job to false. Turbo multiplies the amount by the currency's exchange rate. A foreign currency without a rate is refused with 'selected foreign currency is missing an exchange rate'. An unknown currency gets 'currency is invalid or no longer exists'.

## Approver lookup computes the total for recurring purchase orders

Lines 1456-1482

Asked as: recurring po approvers total; invalid recurrence po; recurring payment count; recurring po total value

For a Recurring purchase order, Turbo works out the payment count and total value from the amount, start date, end date and frequency, then finds approvers for that total. A bad recurrence returns an invalid_recurrence error with field messages.

## Approver lookup converts foreign currency to home currency

Lines 1484-1497

Asked as: convert currency approval; no exchange rate po; currency conversion approvers; foreign currency approval total

The amount is multiplied by the currency's exchange rate. An unknown currency gives "currency is invalid or no longer exists". A foreign currency with no rate (zero or less) gives "selected foreign currency is missing an exchange rate".

## Approver lookup rejects a bad currency

Lines 1484-1496

Asked as: currency invalid approver; exchange rate zero; currency removed approver lookup; bad currency approval

If the currency is invalid or gone, the approver lookup fails with 'currency is invalid or no longer exists'. A foreign currency with no exchange rate (rate 0 or below) fails with 'selected foreign currency is missing an exchange rate'.

## Approver lookup rejects bad kind

Lines 1505-1524

Asked as: kind unknown approvers; kind no longer exists lookup; invalid expenditure kind lookup; approver lookup bad kind

The approver lookup refuses an unknown kind with 'kind is invalid or no longer exists'.

## Second approver candidates

Lines 1526-1548

Asked as: who can give second approval; no second approvers list; empty second approver list; second approver candidates

The second-approver lookup returns second-stage approvers. If the requester is eligible and second approval is required, the list is empty, so the UI picks the requester itself. If second approval is required, the requester does not qualify and nobody can final-approve the amount, Turbo says "no second-stage approvers can final-approve this amount; contact an administrator".

## Second-approval request needs no approvers when requester qualifies

Lines 1526-1534

Asked as: I can give second approval; requester second stage; auto assign myself second approver; requester qualifies second approval

When the requester is a second-stage approver and second approval is required, Turbo returns an empty second-approver list. The editor then assigns the requester automatically. The meta status is 'requester_qualifies'.

## Second pool empty message in approver lookup

Lines 1536-1542

Asked as: no second stage approvers; nobody can final approve; contact administrator second approver; second approver pool empty

When second approval is required, the requester does not qualify and no second-stage approvers exist, Turbo refuses with 'no second-stage approvers can final-approve this amount; contact an administrator'.

## First approver candidates include extra requesters

Lines 1550-1565

Asked as: why extra approver listed; requester added to approvers; non-zero limit approver; first approver list extra

The first-approver list holds first-stage approvers. When second approval is required, a requester outside that pool who has a non-zero limit for the kind is added. A requester outside the pool may also be added as owner self-approver for a small Capital or Project purchase order.

## Owner self-approval adds requester as first approver

Lines 1551-1563

Asked as: approve my own po; self approval small po; owner can approve own; requester approver added

A requester outside the first-approver pool is added to the list when they may approve their own small Capital or Project purchase order. A requester with a non-zero limit who is outside the pool is added when second approval is required.
