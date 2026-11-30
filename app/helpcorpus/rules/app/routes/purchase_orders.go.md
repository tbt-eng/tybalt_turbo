<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/purchase_orders.go","sha256":"fb07306de318c670782e0754583337e36a200642ab0d0fdf582e0a702d304399","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/purchase_orders.go

## Owner self-approval limit comes from the no-PO limit

Lines 229-230

Asked as: approve my own small PO; owner approval limit; see my own purchase order; self approve small PO

Visibility queries use the effective no-PO expense limit as the owner self-approval limit, which lets an owner see and approve a small PO.

## Only unapproved purchase orders can be approved

Lines 284-300

Asked as: cannot approve PO; approve button fails; PO already approved; approve wrong status

Approving a purchase order that is not Unapproved fails with "only unapproved purchase orders can be approved". A rejected purchase order fails with "rejected purchase orders cannot be approved".

## Rejected purchase orders cannot be approved

Lines 293-300

Asked as: approve rejected PO; rejected order approval; undo rejection to approve

Turbo refuses to approve a purchase order that already has a rejection date. The message is "rejected purchase orders cannot be approved".

## Approval policy uses the PO's own job, kind, division and owner

Lines 302-327

Asked as: who approves my PO; approver depends on division; why approver changed; PO approval total rules

Turbo works out who may approve from the purchase order's division, its approval total in home currency (the foreign-currency total is converted), its kind and whether it has a job, and its owner. A blank kind is normalized by NormalizeExpenditureKindID, so the result depends on that function. If the kind no longer exists, Turbo refuses with "purchase order kind is invalid or no longer exists".

## Approving a PO fails if its kind no longer exists

Lines 315-321

Asked as: PO kind deleted; cannot approve after kind removed; kind no longer exists; approve fails invalid kind

If the purchase order's kind is invalid or deleted, approving or rejecting it is refused with "purchase order kind is invalid or no longer exists".

## Activation assigns a PO number if missing

Lines 339-354

Asked as: PO number missing; no number after activation; PO gets its number; number assigned when active

When a purchase order becomes Active, Turbo generates a PO number if it has none. A revised purchase order keeps its existing number.

## Combined approval by a second-stage approver

Lines 357-375

Asked as: approve as both stages; second stage approves first; one approval finishes PO; final approval by senior

When second approval is required and the caller is a second-stage approver, a first approval by that caller also counts as the second approval. The purchase order becomes Active at once. The caller needs a sufficient final limit for the approval total, or Turbo refuses with "you do not have sufficient approval limit to complete final approval".

## Final approval needs sufficient limit

Lines 359-366

Asked as: not enough limit to final approve; second approver limit too low; can't do final approval; second approval not allowed

A second-stage approver whose approval limit does not cover the PO total is refused with "you do not have sufficient approval limit to complete final approval". This applies to combined approval and to second approval. A person who is not a second-stage approver gets "you are not authorized to perform second approval on this purchase order".

## Only the assigned approver can give first approval

Lines 376-383

Asked as: not my PO to approve; wrong person approving; cannot approve someone else's PO; approver not assigned

A first approval by anyone other than the assigned approver (and not a qualifying second-stage approver) fails with "you are not authorized to approve this purchase order".

## First approval checks before dual-approval POs proceed

Lines 385-409

Asked as: dual approval setup error; no priority second approver; second approval pool empty; first approval blocked second approver

When second approval is required, first approval is refused if the second pool is empty ("second approval pool is empty for this purchase order; contact an administrator"). It is refused if no priority second approver is set ("priority second approver is required when second approval is required"). It is refused if the priority second approver is not a valid second-stage approver ("priority second approver is not valid for second-stage approval").

## First pool empty and invalid assigned approver

Lines 411-425

Asked as: first approval pool empty; assigned approver invalid; approver blank on PO; no valid first approver

If second approval is required, the first pool is empty and the assigned approver is not valid via bypass, Turbo says "first approval pool is empty for this purchase order; contact an administrator". If the assigned approver is blank or not valid for the first stage, Turbo says "assigned approver is not valid for first-stage approval".

## First approval activates single-stage purchase orders

Lines 427-436

Asked as: PO stays unapproved after approval; first approve but not active; when does PO become active; approval time recorded

A first approval records the approval time and the approver. If no second approval is required, the purchase order becomes Active. If second approval is required, it stays Unapproved and waits for the second approver.

## Second (final) approval rules

Lines 439-468

Asked as: final approve stuck; second approver cannot finish; PO waiting for second sign off; complete second approval

A first-approved purchase order that needs second approval can get its final approval only from a second-stage approver with a sufficient limit. Otherwise Turbo says "you are not authorized to perform second approval on this purchase order" or "you do not have sufficient approval limit to complete final approval". A purchase order that already has a second approval fails with "only unapproved purchase orders can be approved". A successful final approval makes it Active.

## Second approval already given is refused

Lines 441-447

Asked as: approved twice; second signature already done; approve again error

If a first-approved purchase order that needs second approval already has its second approval, a new approval is refused with "only unapproved purchase orders can be approved".

## Single-stage PO first-approved but not active

Lines 469-489

Asked as: activate approved PO; PO approved but not active; activate single stage PO; who can activate PO

A single-stage purchase order that is first-approved but not Active can be activated by the assigned approver or by any first-stage approver. Anyone else gets "you are not authorized to approve this purchase order". The assigned approver must still be valid for the first stage.

## Approval notifications

Lines 531-584

Asked as: no approval email; approver not notified; creator not told PO active; email after approval

After first approval of a dual-approval purchase order with a priority second approver, Turbo emails that approver. For a new purchase order in a group, they get one email for the whole group. A revised purchase order, which already has a number, gets the single email. When a purchase order becomes Active and the approver is not its creator, Turbo notifies the creator.

## Pending PO lookup by id

Lines 617-640

Asked as: pending PO not found; cannot find PO to approve; id required pending PO

A pending purchase order the caller cannot approve now returns "pending purchase order not found". A missing id returns "purchase order id is required".

## Viewing a purchase order that is hidden or missing

Lines 635-640

Asked as: cannot open PO; PO not showing; purchase order missing; can't see the PO

Opening a purchase order that is missing or not visible to the caller fails with "purchase order not found or not visible". A pending purchase order that is not found fails with "pending purchase order not found".

## Visible purchase order list scopes

Lines 650-662

Asked as: filter my POs; PO list filter; show only active POs; list scope options

The list of visible purchase orders takes a scope: all (the default), mine, active, rejected, stale, expiring, approved_by_me_awaiting_second or group. Any other value fails with "scope must be one of: all, mine, active, rejected, stale, expiring, approved_by_me_awaiting_second, group".

## Stale and expiring lists are for payables staff

Lines 664-681

Asked as: cannot see stale POs; expiring PO list access; payables only report; no access to stale list

Only payables staff (the payables_admin claim) can list stale or expiring purchase orders. Others get "only payables staff can list stale or expiring purchase orders".

## Required parameters for list scopes

Lines 683-704

Asked as: list filter needs date; group filter missing; stale list error; expiring list needs date

Scope group needs a group ("group is required when scope=group"). Scope stale needs stale_before ("stale_before is required when scope=stale"). Scope expiring needs expiring_before ("expiring_before is required when scope=expiring").

## List limit must be a positive integer

Lines 705-716

Asked as: PO list limit wrong; limit number error; how many POs shown

An optional limit on the purchase order list must be a positive integer. Otherwise Turbo says "limit must be a positive integer". Without a limit, the list has none (0).

## A visible PO lookup returns one PO or not-found

Lines 735-755

Asked as: view single PO error; PO id missing; cannot load one PO

Viewing one visible purchase order returns "purchase order not found or not visible" when the PO is missing or the caller may not see it. A missing id returns "purchase order id is required".

## Rejection reason is required

Lines 795-826

Asked as: reject without reason; reason too short; why reject needs text

Rejecting a purchase order needs a rejection reason of at least 5 characters after trimming spaces. A missing field fails with "you must provide a rejection reason". A short reason fails with "rejection reason must be at least 5 characters".

## Only unapproved, unrejected purchase orders can be rejected

Lines 844-860

Asked as: reject again; cannot reject approved PO; reject already rejected

A rejected purchase order fails with "rejected purchase orders cannot be rejected again". A purchase order that is not Unapproved fails with "only unapproved purchase orders can be rejected".

## Who can reject a purchase order

Lines 887-967

Asked as: who can decline PO; reject button missing; not allowed to decline

A first-stage approver, the assigned approver valid by bypass, or a qualified second-stage approver can reject. Others get "you are not authorized to reject this purchase order". A purchase order with first approval but no activation can still be rejected. A rejection records the time, the reason and the rejector, and Turbo notifies the creator.

## Rejecting a purchase order records who, when and why

Lines 910-967

Asked as: rejection record; who rejected my PO; rejection email sent

A successful rejection sets the rejected time, the rejection reason and the rejector (the caller). The status stays Unapproved. Turbo then sends the creator a rejection notification (po_rejected). If that notification fails, the rejection still stands.

## Rejected revision can be cancelled by its creator

Lines 992-1004

Asked as: cancel rejected revision; delete rejected change; withdraw rejected revision

A rejected revision of a purchase order can be cancelled even though it is not Active. Only its creator can do it, or Turbo says "only the creator can cancel a rejected revision".

## Cancelling a purchase order

Lines 1005-1059

Asked as: cancel PO; stop active PO; cannot cancel PO

Only an Active purchase order can be cancelled ("only active purchase orders can be cancelled"). Its owner or payables staff (the payables_admin claim) can cancel it. Anyone else gets "you are not authorized to cancel this purchase order". Cancelling sets status Cancelled and records the time and the canceller.

## Cancelling checks authority before expenses

Lines 1005-1034

Asked as: cancel someone else's PO; cancel not allowed; cancel draft PO

For a normal purchase order, only the owner or payables staff (the payables_admin claim) may cancel it. Others get "you are not authorized to cancel this purchase order". The PO must be Active, or the message is "only active purchase orders can be cancelled".

## A PO with expenses cannot be cancelled

Lines 1036-1054

Asked as: PO has expenses cancel; cancel blocked by expense; expense stops cancel

A purchase order with any associated expense, committed or not, cannot be cancelled. Turbo says "this purchase order has associated expenses and cannot be cancelled".

## Cancelling a PO sets status, time and canceller

Lines 1056-1059

Asked as: who cancelled PO; cancelled PO record; cancellation details

A cancelled purchase order gets status Cancelled, the cancellation time and the person who cancelled it (canceller).

## Convert to Cumulative: status and type

Lines 1123-1140

Asked as: make PO cumulative; convert one-time to cumulative; change PO type cumulative

Only an Active purchase order, or one closed automatically by the system, can be converted to Cumulative. Imported purchase orders closed by the system are refused. Only One-Time purchase orders can be converted. The messages are "only active or automatically closed purchase orders can be converted to Cumulative" and "only One-Time purchase orders can be converted to Cumulative".

## Imported closed POs cannot be converted

Lines 1123-1131

Asked as: imported PO convert; closed PO cannot convert; imported closed order

A Closed purchase order counts as closed by the system only if it is not imported (_imported). An imported closed PO cannot be converted and gets "only active or automatically closed purchase orders can be converted to Cumulative".

## Only payables staff can convert to Cumulative

Lines 1142-1157

Asked as: who can make cumulative; convert PO permission; no rights to convert

Converting a purchase order to Cumulative needs the payables_admin claim (payables staff). Others get "you are not authorized to convert this purchase order to Cumulative".

## Conversion blocked when expenses exceed the PO total

Lines 1159-1178

Asked as: expenses over PO total; convert blocked by expenses; too much spent to convert

Conversion is refused if the expenses of the purchase order, committed or not, total more than the PO total, compared in whole cents. Turbo says "the expenses of this purchase order total more than the purchase order total, so it can't be Cumulative. Reduce or remove an expense first".

## Converting an auto-closed PO reopens it

Lines 1180-1204

Asked as: reopen closed PO; auto closed PO reopen; closed PO back to active

For a purchase order closed by the system, conversion needs committed expenses below the PO total. If they equal or exceed it, Turbo says "committed expenses already use the full purchase order total, so there is no room for another invoice". Otherwise the purchase order becomes Active again, with closed, closer and closed_by_system cleared, and its type becomes Cumulative.

## Convert to Cumulative blocked when no room remains

Lines 1180-1196

Asked as: no room for invoice; PO full can't convert; budget used up convert

When Turbo converts an automatically closed PO, committed expenses must be below the PO total, compared in whole cents. If they equal or exceed it, Turbo refuses with "committed expenses already use the full purchase order total, so there is no room for another invoice".

## Child PO number format

Lines 1253-1320

Asked as: child PO number; sub PO numbering; suffix on PO number

A child purchase order gets its parent's number plus a two-digit suffix, starting at -01 and rising by one after the highest existing child. Number generation fails if the parent is not found or has no number. It also fails past 99 children for one parent.

## PO number format

Lines 1323-1383

Asked as: PO number sequence; new PO number format; why PO number skips

Turbo numbers a new purchase order YYMM-NNNN from the current year and month. It takes the highest number of that month below 5000 and adds one, skipping numbers in use. Numbers from 5000 up are reserved for manual or imported purchase orders. If none is free below 5000, number generation fails.

## Parent PO numbers skip 5000 and above

Lines 1323-1382

Asked as: no PO number free; unable to generate number; PO number error

Turbo numbers new parent POs from the highest number this month below 5000, plus one, and skips any number in use. Numbers from 5000 up are reserved for manual or imported POs. If none below 5000 is free, it fails with "unable to generate a unique PO number".

## Approver lookup requires valid inputs

Lines 1385-1453

Asked as: approver lookup fails; find approvers error; has job invalid

Looking up approvers needs a numeric amount ("Amount must be a valid number"), a division ("division is required") and a kind ("kind is required"). has_job must be a valid boolean ("has_job must be a valid boolean"). The kind defaults to the default Capital expenditure kind.

## Recurring PO approver lookup uses total value

Lines 1456-1482

Asked as: recurring PO approver; recurring total value approval; recurrence error approver

For a Recurring purchase order, the approver lookup uses the total value over all payments, calculated from the amount, start date, end date and frequency. Date or frequency errors come back as "invalid_recurrence" field errors.

## Approver lookup converts foreign currency

Lines 1484-1497

Asked as: foreign currency approver; no exchange rate PO; currency error on PO

The approver lookup multiplies the amount by the currency rate to get the home-currency amount. An unknown currency fails with "currency is invalid or no longer exists". A foreign currency without an exchange rate fails with "selected foreign currency is missing an exchange rate".

## Second approver lookup for the requester

Lines 1526-1548

Asked as: requester is approver; no second approver list; nobody can final approve

When second approval is required and the requester is a second-stage approver, the second approver list comes back empty, and the UI selects the requester. If second approval is required, the requester does not qualify and no candidate exists, Turbo says "no second-stage approvers can final-approve this amount; contact an administrator".

## Approver lookup for second approvers when requester qualifies

Lines 1526-1542

Asked as: empty second approver list; assign myself second approval; no candidates second approval

When the requester is a second-stage approver and second approval is required, the second approver list is empty and the UI assigns the requester. If it is required, the requester does not qualify and no candidates exist, Turbo says "no second-stage approvers can final-approve this amount; contact an administrator".

## First approver list extras

Lines 1550-1566

Asked as: add myself as approver; outside approver pool; requester in approver list

If second approval is required and the requester is outside the first-stage pool but has a non-zero limit for the kind, the requester is added to the first approver list. A requester outside the pool may also choose themself for a small Capital purchase order, which is flagged as self-approval.

## Owner self-approval offered for small Capital POs

Lines 1550-1564

Asked as: self approve capital PO; approve my own capital order; own purchase order approve option

A requester outside the first-stage approver pool may be added to the first approver list as a self-approver, flagged for the UI, if the policy allows owner self-approval. The requester is also added if second approval is required and they have a non-zero limit for the kind.
