<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/vendor_default_currency.go","sha256":"8ad5538bec16d5eec53a787d28e63fbb456df26097257dbabfff4afcc1bddd33","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/vendor_default_currency.go

## Who can pin a vendor's default currency from the editors

Lines 37-39

Asked as: pin default currency; any user set vendor currency; no payables access needed; vendor currency without permission

Any signed-in user can pin a default currency (default_currency) on a vendor from the PO and expense editors. Turbo does not require the payables staff access that editing a vendor needs. A request with no signed-in user gets "authentication is required".

## Pinning a vendor default currency needs expense editing on

Lines 40-46

Asked as: expense editing off; can't pin currency expenses disabled; expenses editing disabled error; currency locked while editing off

Turbo refuses to pin a vendor's default currency while expense editing is switched off. It returns the error ErrExpensesEditingDisabled from the utilities package; this file does not show its message text.

## Pinning a default currency requires a currency

Lines 52-61

Asked as: currency is required; blank currency error; empty currency field; choose a currency to pin

If the currency is blank or only spaces, Turbo refuses with "currency is required". The field message is "choose a currency to pin".

## This route never clears a default currency

Lines 52-106

Asked as: clear vendor default currency; remove pinned currency; unset default currency; blank out vendor currency

The route only pins a currency, and a blank currency is refused. Only the vendor editor clears a default. A successful pin returns the vendor's ID, default currency, who set it and when it was set.

## Vendor must exist to pin a default currency

Lines 66-75

Asked as: vendor not found; unknown vendor id; pin currency wrong vendor; no such vendor

If no vendor has the given ID, Turbo refuses with "vendor not found".

## Only an active vendor can get a pinned default currency

Lines 76-84

Asked as: inactive vendor currency; vendor not active error; pin currency on inactive vendor; only active vendors currency

Turbo refuses to pin a default currency when the vendor's status is not Active. The message is "vendor is not active", and the field message is "only an active vendor can get a default currency here".

## Pinned currency must pass the vendor default currency check

Lines 85-87

Asked as: currency check failed; currency not valid for vendor; currency has no rate; pinned currency rejected

Turbo checks the currency with ValidateVendorDefaultCurrency before it saves. The route's own comment says the currency must exist and be CAD or have a positive rate. Turbo refuses the pin if the check fails.

## Pinning records who set the default and when

Lines 88-95

Asked as: who set vendor currency; record currency change time; vendor currency audit trail; when was default currency set

When the currency differs from the vendor's current default, Turbo sets the vendor's default currency and records the caller (default_currency_set_by) and the time (default_currency_set) through SetVendorDefaultCurrency. It saves the vendor, and the check and save run in one transaction.

## Pinning the current default changes nothing

Lines 89-93

Asked as: same default currency again; repin existing currency; currency already set no change; saving same currency twice

If the currency is the same as the vendor's current default, Turbo does not save. The record of who set it and when stays as it was. The request still succeeds.
