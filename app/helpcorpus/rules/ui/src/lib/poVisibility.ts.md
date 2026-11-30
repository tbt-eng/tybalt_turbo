<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/poVisibility.ts","sha256":"d97e62d6ea344f0abaff30453a0e1fbb52402e29cbe36024b86ab5fb54140bce","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/poVisibility.ts

## Purchase order list scopes and date filters

Lines 4-86

Asked as: filter purchase orders by date; stale purchase orders; expiring POs list; limit number of POs shown

Turbo lists visible purchase orders by scope: all, mine, active, rejected, stale, expiring, approved_by_me_awaiting_second or group. The date passed in applies only to two scopes: it is stale_before for stale and expiring_before for expiring. For other scopes the date is ignored. An optional limit caps the number of results.

## What counts as a purchase order revision

Lines 14-26

Asked as: resubmitted PO for approval; PO sent back for approval; changed approved PO again; revision of existing PO number

Turbo treats a purchase order as a revision when its status is Unapproved, it already has a PO number (po_number) and it is not a legacy manual entry (legacy_manual_entry). A revision is an Active PO sent back for approval and keeps its PO number. An Unapproved PO without a PO number is not a revision.

## Who a revised purchase order waits on

Lines 28-44

Asked as: who is my PO waiting on; rejected PO stuck with; PO waiting for second approval; who needs to act on PO

For a revision, Turbo shows who must act next. If the PO is rejected, it waits on its creator (or "The creator" if no name), to resubmit or cancel it. If it is approved but not yet second-approved, it waits on the priority second approver (or "A second approver") for second approval. Otherwise it waits on the approver (or "The approver") for first approval.

## Scope of Services and revisable flag on a single PO

Lines 61-65

Asked as: missing scope of services; revisable flag on PO; scope field empty on PO; why PO details show no scope

Turbo sets the revisable flag and sends scope_of_services only when one purchase order is fetched by id, not in lists. Scope of Services is sent only when it is filled in.

## Who may close or cancel a purchase order

Lines 108-113

Asked as: who can close a PO; cancel someone else's purchase order; finalise PO cancellation; payables admin close PO

Only an Active purchase order can be closed or cancelled. The PO's owner or payables staff (payables_admin claim) may do either. Closing and cancelling are final. The server makes the same checks.

## Cancel is unavailable once a PO has committed expenses

Lines 114-118

Asked as: cancel button missing on PO; can't cancel PO with expenses; PO has expense so no cancel; uncommitted expense blocks cancel

The Cancel action is offered only when the PO has no committed expenses. The lists know only the committed count, so the server also refuses to cancel a PO with an expense that is not yet committed.

## Manual close needs a non-One-Time PO with a committed expense

Lines 119-123

Asked as: close PO manually not working; one-time PO cannot be closed; close recurring PO early; manual close button unavailable

Only a Recurring or Cumulative PO (not One-Time) with at least one committed expense can be closed by hand, by its owner or payables staff while it is Active. The server checks pending expenses and says what remains.
