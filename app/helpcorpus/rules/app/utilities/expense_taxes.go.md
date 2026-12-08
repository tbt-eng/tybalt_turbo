<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/utilities/expense_taxes.go","sha256":"ff56ad0fbffd4bf9f4a49eacdbe467a400b39dc937701b936abb0457a357cdb2","model":"claude-sonnet-5-5"} -->

# Rules in app/utilities/expense_taxes.go

## Payment types that record no taxes on an expense

Lines 16-24

Asked as: mileage expense tax; allowance no tax; personal reimbursement taxes; why no tax on expense; tax missing on mileage

An expense with payment type Allowance, Mileage or PersonalReimbursement records no taxes. Every other payment type records taxes.

## How Turbo calculates the default HST on an expense

Lines 26-40

Asked as: HST calculation wrong; how much HST on expense; tax included in total; 13 percent HST amount; HST rounding

Turbo calculates the default HST as the total × 13 / 113, because the total includes the tax. It rounds to the nearest cent, and half a cent rounds up.

## Included tax is zero for a zero or negative amount

Lines 30-33

Asked as: zero amount tax; negative expense tax; tax shows zero; tax on refund; credit expense tax

When the amount is 0 or negative, the tax that Turbo calculates from a tax-included amount is 0.

## How Turbo calculates the default GST on an expense

Lines 42-46

Asked as: GST amount wrong; GST after PST; how GST is calculated; 5 percent GST expense; GST zero when PST

Turbo calculates the default GST as (total − PST) × 5 / 105. GST is charged on the price without PST. It rounds to the nearest cent, with half a cent rounded up. If the total minus the PST is 0 or less, the GST is 0.

## Taxes that the regime excludes must be 0

Lines 88-114

Asked as: tax must be 0; cannot enter GST with HST; PST not allowed; clear tax field; regime won't accept tax

With the HST regime, GST and PST must be 0. With the GST_PST regime, HST must be 0. With NO_CAD_TAX, HST, GST and PST must all be 0. Otherwise the message is "<tax> must be 0 with this tax regime."

## Expense needs a tax regime

Lines 95-97

Asked as: no tax regime; tax regime blank; pick tax type; which tax to choose; tax section empty error

When the tax regime is empty, Turbo refuses the expense taxes with "Select the tax regime." Turbo does not check the amounts in this case.

## Expense tax regime must be a known value

Lines 98-100

Asked as: unknown tax regime; wrong tax option; regime not recognized; Select HST GST/PST message; tax type invalid

A tax regime other than HST, GST_PST or NO_CAD_TAX gives the message "Select HST, GST/PST or no Canadian tax." Turbo does not check the amounts in this case.

## Expense tax amounts cannot be negative

Lines 103-109

Asked as: negative tax amount; minus HST not allowed; tax below zero; negative subtotal error; TPS or TVQ negative

Turbo refuses a negative subtotal, HST, GST or PST. The message is "The subtotal cannot be negative.", "HST cannot be negative.", "GST/TPS cannot be negative." or "PST (TVQ/QST) cannot be negative."

## Subtotal and taxes must add up to the total

Lines 115-131

Asked as: tax doesn't match total; totals don't add up; subtotal plus tax off; expense total mismatch; difference from total

Subtotal + HST + GST + PST must equal the expense total exactly. If not, Turbo refuses with "The subtotal and taxes add up to X, Y more (or less) than the total of Z." Turbo runs this check only when the regime and the amounts have no other problem.
