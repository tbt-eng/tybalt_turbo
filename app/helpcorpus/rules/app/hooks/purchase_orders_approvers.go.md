<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/purchase_orders_approvers.go","sha256":"0abe5d3340f90949b9c5de0dee02f4a76417c761e7c69088cb9e40c0a7974e4c","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/purchase_orders_approvers.go

## PO approver divisions must be a list of text values

Lines 24-67

Asked as: divisions not an array; division validation error; approver divisions wrong format; numbers in divisions list; divisions list invalid

When a purchase order approver's limits record (po_approver_props) is saved, its divisions (divisions) must be an array of strings. Turbo refuses an invalid JSON value or a non-string item with "division validation error" and the detail "divisions must be an array of strings". Turbo refuses any other type with "divisions must be a JSON array".

## Empty or missing divisions list is allowed

Lines 29-58

Asked as: empty divisions list; no divisions on approver; approver without divisions; blank divisions allowed; leave divisions empty

When a PO approver's limits record has no divisions (null or empty), Turbo treats the list as empty and does not refuse the record for that reason.

## Each PO approver division must be active

Lines 69-73

Asked as: inactive division approver; division not active; approver division disabled; closed division on approver; division check failed save

Turbo checks every division on a PO approver's limits record with EnsureActiveDivision. The first division that fails stops the save and Turbo returns that check's error. This file does not show what makes a division count as active.

## PO approver limits need a user claim

Lines 75-84

Asked as: po approver missing user claim; approver limits blank claim; user claim empty error; no claim on approver limits; approver needs user claim

A PO approver's limits record (po_approver_props) must link to a claim assignment (user_claim). A blank value, or one with only spaces, gets "po_approver_props validation error" with the detail "user_claim is required".

## Only one limits record per claim assignment

Lines 86-114

Asked as: duplicate approver limits; limits already exist for claim; second approver limits record; claim already has approver; po approver exists for user

Each claim assignment (user_claim) can have only one PO approver limits record. If another record already uses the same user_claim, Turbo refuses the save with "po_approver_props validation error" and the detail "po_approver_props already exists for this user_claim". Saving the existing record again is allowed.

## Uniqueness check failure blocks the save

Lines 86-102

Asked as: unable to validate user claim; po approver validation failed; claim uniqueness check error; approver limits lookup failed; can't check approver claim

If Turbo cannot run the lookup that checks whether a limits record already exists for the user_claim, it refuses the save with "po_approver_props validation failed" and the detail "unable to validate user_claim uniqueness". A lookup that simply finds no record is not an error.
