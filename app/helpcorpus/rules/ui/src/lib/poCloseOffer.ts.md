<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/poCloseOffer.ts","sha256":"32cf66560ee791bd698b3ecb4905e4507a1c323d96e0d56cb370201535b1e7eb","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/poCloseOffer.ts

## Slow or failed lookup means no close offer

Lines 21-38

Asked as: close offer timeout; lookup too slow; no offer after commit; PO lookup failed

The lookup has a limit of 3000 ms (PO_CLOSE_OFFER_TIMEOUT_MS). If it takes longer, or any step fails, Turbo gives no offer and the page carries on as before. The commit is already done and is not affected.

## No close offer when the expense has no purchase order

Lines 45-45

Asked as: expense without PO; no purchase order on expense; why no close PO prompt; expense has no PO

When there is no PO id, Turbo makes no offer. This also applies when the expense details have no purchase_order.

## No close offer when the PO is hidden or cannot be read

Lines 46-51

Asked as: PO is hidden; can't see the purchase order; closed PO not showing; PO won't load

Turbo looks up the PO through the visible purchase order route. The comments say any signed-in user can read an Active PO, but a closed PO may be hidden. A hidden PO, or one that fails to load, gets no offer.

## Offer to close PO only for Cumulative or Recurring types

Lines 52-52

Asked as: one-time PO no close; close prompt wrong PO type; cumulative PO close offer; recurring PO close dialog

After an expense is committed, Turbo offers to close its purchase order only when the PO type is Cumulative or Recurring. One-Time and other PO types never get the offer.

## Close offer only to the PO owner or payables staff

Lines 53-53

Asked as: who can close PO; not the PO owner; close PO permission; payables admin close

Turbo offers to close the PO only to a viewer who may close it by hand. That is the PO's owner or someone with the payables_admin claim (payables staff), as the close route requires. The check is poMayBeClosedBy, defined in another file.

## No close offer while other expenses await approval or commitment

Lines 54-59

Asked as: other expenses awaiting approval; PO still has pending expenses; close blocked by expenses; can't close PO yet

Turbo asks the close_blockers route about the PO. If it returns a message, because another expense on the PO still awaits approval or commitment, Turbo makes no offer. This way nobody sees a dialog that cannot close anything.

## Page that knows only the expense finds the PO from its details

Lines 73-84

Asked as: find PO from expense; close PO from expense page; expense page PO close; PO details from expense

When a page knows only the expense, Turbo reads the expense details to find its purchase order. It then applies the same offer checks to that PO, under the same time limit.
