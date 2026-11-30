<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/poUsage.ts","sha256":"dc08ec44f30ca3b8d89540d4c0ba9dcdcfdf16bc269e97a2cd536696ea1ac617","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/poUsage.ts

## Recurring PO occurrence usage shows used, expected and remaining

Lines 7-16

Asked as: recurring PO used occurrences; how many occurrences left; recurring purchase order remaining count; occurrences used so far

For a Recurring purchase order, Turbo shows how many committed expenses it has used. Used is the expected number of occurrences (recurring_expected_occurrences) minus the remaining number (recurring_remaining_occurrences). The server works out the counts (app/routes/po_visibility_base.sql); this code only reads them.

## No occurrence usage for other PO types or without expected number

Lines 12-12

Asked as: no occurrence count showing; recurring PO missing expected number; occurrences not showing on PO; why no occurrences on this PO

Turbo shows no occurrence usage for a purchase order that is not Recurring. It also shows none for a Recurring PO whose expected occurrences (recurring_expected_occurrences) is not above 0, such as when no number is recorded.

## Cumulative PO committed amount calculation

Lines 21-27

Asked as: cumulative PO committed amount; how much of the cumulative PO is spent; cumulative PO remaining balance; committed total on cumulative order

For a Cumulative purchase order, Turbo shows the committed amount as the PO total minus print_max_amount, in the PO currency. The server sends print_max_amount as the total less the committed expenses. Turbo rounds the result to 2 decimal places (cents).

## No committed amount for non-Cumulative POs or missing max amount

Lines 26-26

Asked as: committed amount missing on PO; no committed figure showing; cumulative PO shows no balance; committed blank on non-cumulative PO

Turbo shows no committed amount for a purchase order that is not Cumulative. It also shows none for a Cumulative PO when print_max_amount is not a finite number.
