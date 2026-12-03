<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/vendors.go","sha256":"764949f855dce67bf0d5be62b3217cdb194aab424494f6fa0f855fe1cdd97210","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/vendors.go

## Pin route changes default currency without these hooks

Lines 13-19

Asked as: pin route currency bypass; pin endpoint skips hooks; change default currency without hook; non-editors changing vendor currency

The pin route (POST /api/vendors/{id}/default_currency) makes the same change without this hook. Callers who can't edit vendors use it.

## Vendor default currency change history can't be set by the client

Lines 23-34

Asked as: who changed vendor currency; currency changed by field; client sets currency timestamp; fake currency change date

On every vendor create or update request, Turbo replaces the request's values for who changed the default currency (default_currency_set_by) and when (default_currency_set) with the stored ones. On a new vendor these are blank. A person cannot set them through a save.

## Saving a vendor without changing default currency leaves it alone

Lines 36-39

Asked as: save vendor no currency change; same currency no new record; vendor currency unchanged on save; trailing spaces currency

Turbo compares the default currency (default_currency) with the stored one after trimming spaces. When they are the same, Turbo skips the check and does not record a new person or time. On a new vendor, the stored value counts as blank.

## Changing a vendor's default currency requires sign-in

Lines 40-48

Asked as: anonymous currency change; logged out vendor currency edit; authentication is required vendor; not signed in vendor save

When a vendor save changes the default currency, to a currency or to blank, the request must come from a signed-in user. Otherwise Turbo refuses with "authentication is required".

## Vendor default currency change is validated and recorded

Lines 49-53

Asked as: vendor currency validation; invalid vendor currency rejected; record who changed currency; clearing vendor currency recorded

When a vendor save changes the default currency, Turbo checks the new value with ValidateVendorDefaultCurrency (the rules are in another file). If the check passes, Turbo records the caller and the time of the change (SetVendorDefaultCurrency). A change to blank also records them.
