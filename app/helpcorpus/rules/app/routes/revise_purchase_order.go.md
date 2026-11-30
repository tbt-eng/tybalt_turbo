<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/revise_purchase_order.go","sha256":"615842b6d952a38aafc14ac39de6c99593d483147b39351e8e97284e5ebc0e7f","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/revise_purchase_order.go

## Purchase order revision keeps its PO number and returns to Unapproved

Lines 1-4

Asked as: revise active purchase order; po number stays same; edit approved PO again; reapprove same po number

Revising an Active purchase order is done by its creator. The purchase order returns to Unapproved in the same transaction (status). It keeps its po_number, so approving it again re-activates the same number.

## A revision can change only some purchase order fields

Lines 24-41

Asked as: change PO total; edit purchase order fields; can I change attachment; replace PO attachment

A revision can change the total, currency, job, description, scope of services, division or category. It can also set the approver, the priority second approver and the budget confirmation (covered_within_project_budget). It does not change the attachment, because the route takes JSON; the creator replaces the attachment while the revision awaits approval.

## Revision is all-or-nothing and notifies the approver

Lines 58-283

Asked as: approver notified of revision; revision email to approver; notification not sent; revised PO alert

Turbo saves the revision in one transaction. After a successful save, if the purchase order has an approver, Turbo sends that approver an immediate revision approval notification. If the notification fails, the revision still stands.

## Only active purchase orders can be revised

Lines 68-74

Asked as: cannot edit PO status; PO not active; edit pending PO refused; why can't I change draft PO

Turbo refuses to revise a purchase order whose status is not Active. It shows "only active purchase orders can be revised".

## Only the creator can revise a purchase order

Lines 76-82

Asked as: someone else's purchase order; edit colleague's PO; not my PO can't change; only creator edits PO

Turbo refuses a revision from anyone other than the person who created the purchase order (uid). It shows "only the creator can revise this purchase order".

## Legacy and imported purchase orders cannot be revised

Lines 84-93

Asked as: imported PO cannot edit; legacy PO edit blocked; old manual PO change; import purchase order locked

Turbo refuses to revise a purchase order that is a legacy manual entry (legacy_manual_entry) or imported (_imported). It shows "legacy purchase orders cannot be revised".

## Purchase orders from a PO group cannot be revised

Lines 95-105

Asked as: PO group edit blocked; grouped purchase order change; can't edit PO from group; group PO locked

Turbo refuses to revise a purchase order that has a PO group (po_group). It shows "a purchase order from a PO group cannot be revised".

## A purchase order with expenses cannot be revised

Lines 107-125

Asked as: PO has expenses; expense linked to PO edit; change PO with claims; PO already used by expense

Turbo refuses to revise a purchase order if any expense uses it. It shows "this purchase order has associated expenses and cannot be revised".

## A purchase order with child POs cannot be revised

Lines 127-143

Asked as: PO has child orders; sub PO blocks edit; cancelled child PO still blocking; child purchase order locks parent

Turbo refuses to revise a purchase order that has a child PO whose status is not Cancelled. Cancelled child POs do not block it. It shows "this purchase order has child purchase orders and cannot be revised".

## Job change is checked before a revision

Lines 145-154

Asked as: move PO to another job; change job on PO; job change refused; why can't I switch job

When the revision sets a job, Turbo asks hooks.RevisionJobChangeRefusal whether the purchase order may move to that job. If that check refuses, Turbo shows its code and message. This file does not state the rules of that check.

## Budget confirmation changes only with a new job

Lines 155-162

Asked as: budget confirmation won't change; covered within budget stuck; change budget flag same job; within project budget toggle

A revision that keeps the same job cannot change the budget confirmation (covered_within_project_budget). Turbo shows "the budget confirmation can change only with a new job". Sending the same value as the current one is allowed.

## Omitted fields keep their current values

Lines 164-192

Asked as: fields cleared on revision; description disappeared after edit; division reset when editing; spaces in scope counted as change

A revision keeps the current description, scope of services, division, category and currency when the request leaves them out. The total is not optional, so Turbo always takes the total from the request. Turbo trims spaces from the division, category, currency and job. It stores the scope of services in its normalized form (NormalizeScopeOfServices), so spaces alone do not count as a change.

## A new job resets budget confirmation and category

Lines 178-211

Asked as: category cleared after job change; new job resets budget; job switch wiped category; budget flag reset on new job

When the job changes, Turbo sets the budget confirmation to true only if the request sends true, and otherwise to false. It also clears the category unless the request sets one.

## A revision must change something

Lines 186-201

Asked as: save with no changes; revision nothing changed; update button does nothing; no change error PO

Turbo refuses a revision that leaves the total, currency, job, description, scope of services, division and category all unchanged. It shows "a revision must change the total, currency, job, description, scope of services, division or category". Turbo compares currencies by their effective currency code (EffectiveCurrencyCode).

## Revision re-checks approvers and division

Lines 203-240

Asked as: PO save fails approver check; division not active on PO; division not allocated to job; revision validation error

Before saving, Turbo runs the purchase order cleaning (CleanPurchaseOrder), which recomputes the approval totals and clears any rejection fields. It also requires an active division (EnsureActiveDivision) and validates the purchase order (ValidatePurchaseOrder). The validation checks the approvers and, when the job or division changes, that the division is allocated to the job. The revision is not saved if a check fails.

## Revision returns the purchase order to Unapproved

Lines 216-227

Asked as: PO back to unapproved after edit; approval removed after change; second approver cleared; new approver on revised PO

A saved revision sets the status to Unapproved and clears the approval (approved), the second approval and the second approver. The purchase order keeps its PO number. The creator may name a new approver and a new priority second approver in the same request.
