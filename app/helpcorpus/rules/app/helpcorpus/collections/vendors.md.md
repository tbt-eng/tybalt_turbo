<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/vendors.md","sha256":"620a7ad21ed62a5f3d976061e1c442a6c27b6db7036dc67876f02f16ae94ed06","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/vendors.md

## Any signed-in person can list vendors

Lines 7-11

Asked as: list all vendors; see vendor list; who can view suppliers; vendors not showing

Any signed-in person can list vendor records (list rule). A request without a signed-in user cannot.

## Any signed-in person can view a vendor

Lines 13-17

Asked as: open a vendor record; see vendor details; view supplier info; vendor page won't load

Any signed-in person can view one vendor record (view rule). A request without a signed-in user cannot.

## Who can create a vendor

Lines 19-27

Asked as: add a new vendor; create supplier via API; who can make vendors; time claim cannot add vendor

Only a signed-in person with the time claim or the payables admin claim (payables_admin) can create a vendor through the API. Other staff cannot. Turbo's own server code is not limited by this rule.

## Only payables admins can update a vendor

Lines 29-33

Asked as: edit vendor details; change supplier record; vendor update forbidden; can't change vendor info

Only a person with the payables admin claim (payables_admin) can update a vendor record through the API. Time-claim holders can create vendors but cannot update them. Turbo's own server code can still update vendors.

## Deleting a vendor needs payables admin and no references

Lines 35-46

Asked as: remove a vendor; vendor delete refused; supplier still in use; why can't I delete supplier

Only a person with the payables admin claim (payables_admin) can delete a vendor. Turbo refuses the delete when any purchase order or any expense still refers to the vendor.

## Vendor name rules and uniqueness

Lines 53-53

Asked as: vendor name too short; duplicate vendor name; supplier name already taken; vendor name error

A vendor must have a name of at least 3 characters (name). Two vendors cannot have the same name (unique index).

## Vendor alias is optional but unique

Lines 54-68

Asked as: vendor nickname taken; supplier short name duplicate; alias already used; blank vendor alias allowed

A vendor alias (alias) has at least 3 characters when given. Two vendors cannot share the same non-empty alias. Several vendors can have a blank alias.

## Vendor status is Active or Inactive

Lines 55-55

Asked as: vendor status value; supplier active or inactive; invalid vendor state; set vendor on hold

A vendor must have a status (status), and it is either Active or Inactive. No other value is allowed.

## Vendor default currency fields

Lines 59-61

Asked as: vendor preferred currency; supplier default money; who set vendor currency; currency for supplier invoices

A vendor can store a default currency (default_currency) from the currencies collection. It also records who set it (default_currency_set_by) and when (default_currency_set). The default currency is optional.
