<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/poFirstApprover.ts","sha256":"bed4deb5f51ca36648771f262d1e4517e6f3978668bc43a523a1855dec19fd1c","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/poFirstApprover.ts

## When the PO list includes the requester

Lines 3-7

Asked as: requester on approver list; why am I listed as approver; approve my own purchase order; self approval PO; dual approval requester

The approver list for a purchase order (GET /api/purchase_orders/approvers) includes the requester when they are in the approver pool, can give final approval of a dual-required PO, or the owner self-approval rule for a small Capital or Project PO applies.

## Requester on the approver list becomes the PO approver

Lines 26-29

Asked as: approver field disappeared; approver field hidden on PO; I am set as approver automatically; PO approver filled in for me; saving my PO approved it

In the purchase order editor, Turbo checks whether the requester is on the latest approver list. If so, it hides the Approver field and sets the requester as the approver (requesterQualifies). This replaces any approver that was selected earlier. Saving never approves the PO.

## Selected PO approver is kept only while still on the list

Lines 30-30

Asked as: approver cleared after changing total; approver removed from PO; PO approver field empty; approver no longer qualifies; changed PO amount approver reset

If the requester is not on the latest approver list, the editor shows the Approver field. It keeps the selected approver only if that person is still on the list. Otherwise it clears the approver (empty). A requester who no longer qualifies, for example after the total goes up, is never left assigned.
