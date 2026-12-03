<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/vendors_api.go","sha256":"38769af018cdf9b7b16374f3dd9c2a33e5e5c8023ab0bd5326fd224f9532bdb5","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/vendors_api.go

## Vendor default currency is blank when unknown

Lines 32-36

Asked as: vendor currency empty; blank default currency; vendor currency missing; currency warning on expense; prefilled currency wrong

A vendor's default currency (default_currency) is blank when Turbo does not know it. The PO and expense editors prefill a new record with it and warn when the record's currency differs. The vendor's default currency is returned with each vendor.

## Who last set a vendor's default currency

Lines 32-39

Asked as: who changed vendor currency; vendor currency changed by; default currency history; who set vendor currency; when currency was set

Each vendor shows who last changed its default currency (default_currency_set_by, default_currency_set_by_name) and when (default_currency_set). These three fields are blank for a default currency that was backfilled.

## Vendor referenced flag blocks deletion

Lines 40-44

Asked as: cannot delete vendor; vendor delete refused; vendor in use; delete supplier used; vendor linked to purchase order

A vendor is marked referenced (referenced) when any expense or purchase order uses it. Turbo's vendors delete rule refuses to delete a referenced vendor. Each vendor also shows its expense count and purchase order count.

## Vendor lookup by id returns an error when missing

Lines 60-65

Asked as: vendor not found; cannot find vendor by id; vendor id returns error; missing supplier id; single vendor lookup

When a vendor id is given and no vendor matches, Turbo answers "vendor not found". When it matches, Turbo returns that single vendor.

## Vendor list returns all vendors when no id is given

Lines 60-71

Asked as: list all vendors; show every supplier; vendor list empty; get all vendors; vendor usage counts

When no vendor id is given, Turbo returns the full list of vendors from the vendors query, each with its name, alias, default currency and usage counts.
