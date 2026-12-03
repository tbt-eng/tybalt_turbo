<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/vendors.sql","sha256":"44ce028e7bf5fc2e2b67d532c15f00dc35629b22fb0b9ae535b834927792ace5","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/vendors.sql

## Vendor default currency is blank when unknown

Lines 12-15

Asked as: default currency blank; vendor currency missing; no currency on vendor; unknown vendor currency

The vendors list shows a vendor's default currency (default_currency) as blank when Turbo does not know it. It also shows who last set it (default_currency_set_by), their name and when (default_currency_set). Each of these is blank when not set.

## Name of person who set default currency

Lines 14-20

Asked as: who set vendor currency; name of currency setter; who changed default currency; currency set by whom

The name of the person who last set a vendor's default currency is their given name and surname from their profile, trimmed. It is blank when nobody has set it or no profile matches.

## Vendor referenced flag counts any expense or PO

Lines 18-18

Asked as: cannot delete vendor; vendor delete refused; vendor shows zero but locked; vendor in use flag

A vendor is marked referenced when any expense or any purchase order uses it, whatever the status or commit state. This differs from the counts, which cover only committed expenses and Active POs. The flag matches the vendors deleteRule, so the UI can show when a delete will be refused. A vendor can show 0 in both counts and still be referenced.

## Vendor list counts only committed expenses

Lines 24-28

Asked as: expenses count wrong; vendor expense count low; uncommitted expenses not counted; why expense count is zero

The vendors list counts a vendor's expenses (expenses_count) only when the expense is committed (committed is not blank). Uncommitted expenses are not in the count.

## Vendor list counts only Active purchase orders

Lines 32-36

Asked as: PO count wrong; vendor purchase order count; closed POs not counted; purchase orders count zero

The vendors list counts a vendor's purchase orders (purchase_orders_count) only when their status is Active. POs in other statuses are not in the count.

## Vendors list can show one vendor and is sorted by name

Lines 37-38

Asked as: vendor list shows all; filter vendor by id; vendors sorted alphabetically; show single vendor

The vendors list returns every vendor when no id is given or the id is blank. With an id it returns only that vendor. Results are sorted by vendor name.
