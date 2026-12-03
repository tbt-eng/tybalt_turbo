<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/utilities/vendor_default_currency.go","sha256":"20818ea24b9dea452e8ba998a2e47c00b9ee737e36ae494f5941624c6ce1a721","model":"claude-sonnet-5-5"} -->

# Rules in app/utilities/vendor_default_currency.go

## Turbo records who changed a vendor's default currency and when

Lines 14-63

Asked as: who changed vendor currency; vendor currency change log; default_currency_set_by; when vendor currency was set

When the server sets a vendor's default currency, it also stores who changed it (default_currency_set_by) and the time (default_currency_set). It does this for a change to blank too. Only the server writes these fields, and the one-time backfill leaves them blank. The caller must still save the vendor record.

## Vendor default currency prefills new POs and expenses and warns on mismatch

Lines 14-16

Asked as: vendor currency autofill; currency wrong on new PO; currency mismatch warning; PO currency differs from vendor

A vendor's default currency prefills the currency of a new PO or expense. Turbo also raises a warning when a record's currency differs from it.

## Blank vendor default currency is allowed and clears the default

Lines 27-31

Asked as: clear vendor currency; remove default currency; blank vendor currency; vendor currency empty

Turbo accepts a blank vendor default currency (default_currency) and treats it as clearing the default. A value of only spaces counts as blank. Blank means Turbo does not know the vendor's currency; it does not mean CAD.

## Vendor default currency must exist

Lines 32-43

Asked as: invalid default currency; currency not found vendor; unknown currency for vendor; vendor currency doesn't exist

When a payables user sets a vendor's default currency to one that does not exist, Turbo refuses with 'invalid default currency'. The error on the default_currency field is 'currency not found' (not_found).

## Foreign default currency needs an exchange rate

Lines 45-54

Asked as: no exchange rate vendor; foreign currency vendor refused; vendor currency missing rate; can't save vendor currency

Turbo refuses a vendor default currency that is a foreign currency without a positive exchange rate. The message is 'invalid default currency', and the field error is 'this currency has no exchange rate yet' (missing_rate). CAD and foreign currencies with a positive rate pass. This way, a PO or expense that the default prefills can be saved.
