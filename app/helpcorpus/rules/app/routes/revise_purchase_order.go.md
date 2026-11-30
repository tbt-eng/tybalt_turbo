<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/revise_purchase_order.go","sha256":"6d4c0a063727108dedc1d16d3b53d091b51eb7c34b6a847baf54fcc245254943","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/revise_purchase_order.go

## A revised purchase order keeps its PO number

Lines 1-4

Asked as: revised PO new number; does revision change PO number; keep same PO number after edit; po number changes when revising

A revision does not give the purchase order a new number. It keeps its po_number. When an approver approves the revision, Turbo re-activates the same number.

## The attachment cannot change in a revision

Lines 24-29

Asked as: replace attachment on PO; change the file after revising; swap attached document purchase order; can't update attachment revision

The revise request takes JSON, so it cannot change the attachment. The creator replaces the attachment while the revision awaits approval.

## A revision always sets the total from the request

Lines 24-41

Asked as: total reset to zero; revise PO total went to 0; leaving total empty on revision; amount wiped when editing PO

The request's total (total) is not optional like the other fields. If the request leaves it out, it reads as 0, and Turbo treats 0 as the new total. Currency, approver, second approver, job, description, scope of services, division, category and budget confirmation keep their current values when the request omits them.

## Revision request body that cannot be read is refused

Lines 48-54

Asked as: invalid request body error; revision request won't read; revise PO bad data message; broken request when revising

When Turbo cannot read the body of a revision request, it refuses the revision with the message "invalid request body" (code invalid_request_body).

## Revision is saved in one transaction and fails whole

Lines 58-249

Asked as: revision half saved; PO partly updated after error; revise failed changes lost; error updating purchase order

Turbo checks and saves a revision in one transaction. When any check or the save fails, the purchase order keeps its previous values and status. A failed save gives the code error_updating_purchase_order.

## Revising a purchase order that does not exist is refused

Lines 59-66

Asked as: PO not found revising; error fetching purchase order; can't find PO to revise; revise missing purchase order

When Turbo cannot find the purchase order for a revision, it refuses the revision with the code po_not_found. The message begins "error fetching purchase order:" and then gives the error.

## Only an Active purchase order can be revised

Lines 68-74

Asked as: revise a draft PO; edit PO that is not active; can't revise pending purchase order; revise rejected or closed PO

Turbo refuses to revise a purchase order whose status is not Active. The message is "only active purchase orders can be revised".

## Only the creator can revise a purchase order

Lines 76-82

Asked as: someone else revising my PO; colleague edit my purchase order; not my PO can't revise; only creator can change PO

Turbo refuses a revision from anyone other than the PO's creator (uid). The message is "only the creator can revise this purchase order".

## Legacy and imported purchase orders cannot be revised

Lines 84-93

Asked as: edit imported purchase order; revise legacy PO; old manual PO can't change; imported PO editing blocked

Turbo refuses to revise a purchase order that is a legacy manual entry (legacy_manual_entry) or imported (_imported). The message is "legacy purchase orders cannot be revised".

## A purchase order from a PO group cannot be revised

Lines 95-105

Asked as: PO group revision blocked; edit PO in a group; grouped purchase order change; can't edit PO from group

Turbo refuses to revise a purchase order that has a PO group (po_group). The message is "a purchase order from a PO group cannot be revised".

## A purchase order with expenses cannot be revised

Lines 107-125

Asked as: PO already has expenses; edit PO with expense claims; expenses linked to PO blocks edit; change PO that has claims

Turbo refuses to revise a purchase order if any expense uses it. The message is "this purchase order has associated expenses and cannot be revised".

## Revision that cannot read expenses or child POs fails

Lines 109-136

Asked as: can't load expenses on PO; child POs failed to load; error fetching expenses revise; revision fails looking up child POs

When Turbo cannot look up the purchase order's expenses or its child purchase orders, the revision fails with the code error_fetching_expenses or error_fetching_child_pos. The purchase order stays unchanged.

## A purchase order with child POs cannot be revised

Lines 127-143

Asked as: PO has child POs; revise parent purchase order; sub PO blocks editing; child purchase order stops change

Turbo refuses to revise a purchase order that has a child PO (parent_po) whose status is not Cancelled. Cancelled children do not block a revision. The message is "this purchase order has child purchase orders and cannot be revised".

## Job change is checked by a shared job rule

Lines 145-154

Asked as: change job on PO; switch PO to another job; job change refused; moving PO to different job

Turbo omits the job from the request to keep the current job. Otherwise it checks the new job with hooks.RevisionJobChangeRefusal and refuses with that function's code and message. This file does not show what that function allows.

## Budget confirmation changes only with a new job

Lines 155-162

Asked as: budget confirmation won't change; covered within budget checkbox stuck; change budget flag same job; confirm budget can't toggle

Turbo refuses a revision that changes covered_within_project_budget while the job stays the same. The message is "the budget confirmation can change only with a new job". A new job sets the confirmation to true only if the request says true; otherwise it is false.

## Omitted revision fields keep their current values

Lines 164-221

Asked as: fields cleared on revision; revision wiped my description; omitted fields reset; revise PO lost details

Turbo keeps the current description, scope of services, division, category and currency when the request leaves the field out. The total is not optional: the request's total always replaces the current one. The approver and priority second approver also change only when the request sends them.

## A new job clears the category

Lines 176-183

Asked as: category vanished after job change; new job removes category; category blank after switching job; category reset when changing job

When the job changes, Turbo clears the category unless the request sets one. The request's category overrides it.

## A revision must change something

Lines 184-199

Asked as: revise with no changes; nothing changed revision error; save same PO again; revision makes no difference

Turbo refuses a revision that leaves the total, currency, job, description, scope of services, division and category all the same. The message is "a revision must change the total, currency, job, description, scope of services, division or category". Turbo compares currencies by their effective code (utilities.EffectiveCurrencyCode). Changing only the approver does not count as a change.

## Currency change compares effective currency codes

Lines 186-190

Asked as: currency change not detected; same currency different spelling; currency looks same revision; currency code comparison revise

Turbo decides whether a revision changes the currency by comparing the effective currency code (utilities.EffectiveCurrencyCode) of the new and the old value, not the raw text. A request that differs only in a way that gives the same effective code does not count as a change.

## Revision checks division and approvers

Lines 201-238

Asked as: revision validation failed approver; division not allocated to job; approver rejected on revise; PO validation error on edit

A revision fails if the division is not active (hooks.EnsureActiveDivision). Turbo also runs the purchase order validation (hooks.ValidatePurchaseOrder) against the new job, division, category and approvers. That validation checks the division is allocated to the job when the job or division changes. This file does not show its other rules.

## New job with no budget confirmation sets it to false

Lines 206-209

Asked as: new job budget confirmation false; budget confirmed unticked after job change; job changed budget flag off; confirmation reset on new job

When a revision changes the job, Turbo sets the budget confirmation (covered_within_project_budget) to true only if the request sends true. If the request omits it or sends false, the value is false.

## A revision returns the PO to Unapproved for new approval

Lines 216-240

Asked as: PO back to unapproved; revision needs approval again; approval cleared after edit; status reset after revising

A saved revision sets the purchase order to Unapproved and clears its approved, second_approval and second_approver fields. The PO keeps its po_number. Turbo clears any rejection fields and recomputes the approval totals (hooks.CleanPurchaseOrder). The change and the status reset happen in one transaction.

## Approver and second approver change only when sent

Lines 216-225

Asked as: approver changed by accident; second approver removed on edit; approval date cleared; approver not kept when revising

A revision changes the approver (approver) or the priority second approver (priority_second_approver) only when the request includes them. Turbo trims spaces from them. Turbo always clears the approval date (approved), the second approval (second_approval) and the second approver (second_approver).

## Revision requires an active division

Lines 233-235

Asked as: inactive division revision; division closed can't revise; revise PO division disabled; division not active error

After it cleans the purchase order, Turbo checks that the division of the revision is active (hooks.EnsureActiveDivision). An inactive division stops the revision.

## Revision failing validation shows 'Validation error' with field details

Lines 263-264

Asked as: validation error revising PO; field errors on revision; revise form won't accept; revision rejected field problems

When a revision fails the field validation, Turbo refuses it with the message 'Validation error' and lists the errors for each field. Turbo does not save the revision.

## Revision returns the saved purchase order

Lines 269-281

Asked as: what does revise return; show updated PO after edit; revised PO response; get saved PO after change

After a successful revision, Turbo returns the saved purchase order.

## The approver is notified after a revision

Lines 274-279

Asked as: approver not notified of revision; email after revising PO; approver alert on edit; notification sent after revise

After a revision is saved, Turbo sends the approver a revision approval notification immediately, if the PO has an approver. If the notification fails, the revision still stands.
