<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/purchase_orders.go","sha256":"0a3ac6e3a291c103335f385f8c0e9713a109f6961cbc0f1e88f955a699d0d3ac","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/purchase_orders.go

## Approval total equals total except on recurring POs

Lines 30-70

Asked as: approval total wrong; approval total differs from total; recurring PO approval amount; occurrences set to zero

Turbo sets a purchase order's approval total (approval_total) to its total and occurrences to 0. For a Recurring PO, Turbo replaces them with the values from CalculateRecurringPurchaseOrderTotalValue. One-Time and Cumulative POs have their end date and frequency cleared.

## Purchase order currency defaults to parent's, then home currency

Lines 72-84

Asked as: purchase order currency blank; PO currency not filled in; currency missing on PO; PO defaults wrong currency

When a purchase order has a blank currency, Turbo copies the currency of its parent PO if it has one. If the currency is still blank, Turbo uses the home currency.

## Foreign currency without an exchange rate is refused

Lines 86-107

Asked as: foreign currency refused; PO exchange rate missing; can't save PO in euros; currency has no rate

When a purchase order's currency is foreign and has no positive exchange rate, Turbo refuses it with 'selected foreign currency is missing an exchange rate'. An unknown currency gives 'referenced currency not found'.
