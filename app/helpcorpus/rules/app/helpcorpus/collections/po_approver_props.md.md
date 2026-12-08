<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/po_approver_props.md","sha256":"ac67eb1b8bd3359ba3c6fda265dbbcccc24467b01e65bdf9bf32e7182325a2f0","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/po_approver_props.md

## Nobody can list PO approver limits through the API

Lines 7-9

Asked as: list approver limits; see all PO approval limits; why can't I fetch approver limits; api list purchase order limits

The po_approver_props collection (purchase order approver limits) has no list rule. Nobody can list its records through the API, except a PocketBase superuser. Turbo's own server code can still read them.

## Nobody can view one PO approver limit record through the API

Lines 11-13

Asked as: view one approver limit; open a PO limit record; get single approver limit api; cannot see my approval limit

The po_approver_props collection has no view rule. Nobody can view a single record through the API, except a PocketBase superuser. Turbo's own server code can still read it.

## Nobody can create PO approver limits through the API

Lines 15-17

Asked as: add approver limit; create PO limit via api; new purchase order approver record; cannot create approval limit

The po_approver_props collection has no create rule. Nobody can create a record through the API, except a PocketBase superuser. Turbo's own server code can still create records.

## Nobody can update PO approver limits through the API

Lines 19-21

Asked as: change my PO limit; edit approver limit amount; update approval limit api; approver limit won't save

The po_approver_props collection has no update rule. Nobody can change a record through the API, except a PocketBase superuser. Turbo's own server code can still update records.

## Nobody can delete PO approver limits through the API

Lines 23-25

Asked as: remove approver limit; delete PO limit record; approver limit disappeared after user deleted; purge approval limit

The po_approver_props collection has no delete rule. Nobody can delete a record through the API, except a PocketBase superuser. Turbo's own server code can still delete records. Records are also deleted by cascade when the linked user claim is deleted.

## PO approver limit amounts are whole numbers; max_amount is required

Lines 32-39

Asked as: decimal approval limit; pence in PO limit; max amount not accepted; limit must be whole number; too many divisions on approver

max_amount (the purchase order approval limit) is required. It and the optional limits project_max, sponsorship_max, staff_and_social_max, media_and_event_max and computer_max must be whole numbers (onlyInt). A record can list any number of divisions (maxSelect 999).

## Each user claim can have only one PO approver limit record

Lines 34-47

Asked as: two approval limits same user; duplicate PO limit for user; user already has approver limit; second approver record error

A unique index on user_claim means two po_approver_props records can't point to the same user claim. Each record must have exactly one user claim (user_claim, required, maxSelect 1). If the user claim is deleted, its record is deleted too (cascadeDelete).
