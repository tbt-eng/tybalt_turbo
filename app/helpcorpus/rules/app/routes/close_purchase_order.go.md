<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/close_purchase_order.go","sha256":"62880853f5d6ef4c8cb0c2d72d610be2bb412a1e3a3a04dfb12bed590826a3b0","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/close_purchase_order.go

## Close is all or nothing

Lines 22-106

Asked as: close fails halfway; partial close changes; purchase order changed despite error; rollback on failed close

Turbo runs the close checks and the save in one transaction. When any check fails or the save fails, the purchase order does not change.

## Closing a missing purchase order is refused

Lines 23-31

Asked as: purchase order not found; cannot find PO to close; po_not_found error; missing purchase order close

When Turbo cannot find the purchase order that a person asks to close, it refuses. The message begins "error fetching purchase order:" and the code is po_not_found.

## Permission check runs before the other close checks

Lines 33-36

Asked as: why permission error before checks; authorization checked first; close order of checks; who can close check order

When a person closes a purchase order, Turbo checks first whether that person may close it (owner or payables admin). Only then does it check the PO type, the committed expenses, the status and the pending expenses.

## One-Time purchase orders cannot be closed manually

Lines 38-46

Asked as: cannot close one-time PO; close one-time order; one-time order won't close; manually close one time

Turbo refuses to close a One-Time purchase order by hand. It says "One-Time purchase orders may be cancelled but not manually closed".

## Closing needs a committed expense

Lines 48-65

Asked as: close PO with no expenses; no expense to close PO; why can't I close empty PO; close needs an expense

Closing a purchase order by hand requires at least one committed expense on it. Without one, Turbo says "only cumulative or recurring purchase orders with at least one associated expense may be closed manually. Cancel the purchase order instead."

## Only Active purchase orders can be closed

Lines 67-74

Asked as: cannot close draft PO; close PO not active; closing cancelled purchase order; status stops PO closing

Turbo refuses to close a purchase order whose status is not Active. It says "only active purchase orders can be closed". This check runs after the One-Time and committed-expense checks.

## Pending expenses block manual closure

Lines 76-89

Asked as: expenses stop PO closing; pending expense blocks close; why close button refused; waiting expenses prevent closing

Turbo refuses to close a purchase order while it has pending expenses. It gives a message that names the blockers. The refusal happens inside the closing transaction.

## Closing sets closed time, closer and status

Lines 91-94

Asked as: who closed the PO; closed date on purchase order; record closer of PO; status changes to closed

A successful close sets the purchase order's closed time to now. It records the person who closed it (closer) and sets the status to Closed.

## Closed purchase order is returned after closing

Lines 122-127

Asked as: what comes back after close; updated PO after closing; closed PO response data; PO details after close

After a successful close, Turbo returns the purchase order as it is now saved in the database, with status Closed.

## Who may close a purchase order

Lines 135-153

Asked as: who is allowed to close PO; payables admin close rights; which staff can close; PO closing permissions

The owner of the purchase order (its uid) may close it. A holder of the payables admin claim (payables_admin) may also close it. Anyone else gets "you are not authorized to close purchase orders".

## Owner closes own purchase order without payables claim

Lines 136-138

Asked as: close my own PO; owner closing own order; I created this PO can I close; own purchase order close without claim

The person whose purchase order it is (uid) may close it without any claim. Turbo checks the payables admin claim (payables_admin) only for other people. The owner then goes through the same later close rules.

## Close permission refused for other staff

Lines 139-151

Asked as: cannot close someone else's PO; not authorized to close; colleague's PO close denied; close PO as other staff

A person who does not own the purchase order and lacks the payables admin claim (payables_admin) cannot close it. Turbo says "you are not authorized to close purchase orders".

## Close blockers check for the UI

Lines 155-183

Asked as: why close button missing; show blockers for PO; close button greyed out; check if PO can close

A separate route returns the pending-expense message for a purchase order, or an empty message when nothing blocks. Only people who may close the purchase order can read it. Others get the same "you are not authorized to close purchase orders" refusal. Turbo's UI offers closing after a commit only when the message is empty.

## What counts as a pending expense

Lines 185-208

Asked as: which expenses hold up PO; draft expense blocks close; recalled expense still blocking; approved expense stops closing

An expense blocks closure when it is submitted, not committed and not rejected. Approved expenses that are not yet committed also block. Drafts and recalled expenses do not block.

## Approver with no name still blocks

Lines 195-227

Asked as: approver name missing; blank approver blocks close; approver profile missing; unknown approver PO close

If an approver's name is blank or the profile is missing, the message lists "an approver whose name is unavailable". The expense still blocks closure.

## Pending expense message wording

Lines 213-235

Asked as: awaiting approval message; approved not committed message; why expenses awaiting approval; what does blocking message mean

Expenses awaiting approval give "This PO has one or more expenses awaiting approval by" followed by the approver names, separated by commas. Approved expenses not yet committed give "This PO has one or more approved expenses awaiting commitment." When both apply, both sentences appear, approval first.
