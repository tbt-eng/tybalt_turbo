<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/expenseTaxes.ts","sha256":"df7c488f2b37deb27dc0610dc1851cad1b78d1f628714f1c87705c515dc4d3d3","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/expenseTaxes.ts

## Tax regime options on an expense

Lines 8-15

Asked as: tax regime options; which tax type to pick; HST or GST choice; tax dropdown list

An expense takes one of three tax regimes: HST, GST and PST (GST_PST), or No Canadian tax (NO_CAD_TAX). The editor lists them with these names.

## Expense payment types that record no taxes

Lines 29-32

Asked as: no tax on mileage; allowance has no tax; why no taxes shown; personal reimbursement tax

Allowance, Mileage and PersonalReimbursement expenses record no taxes. Every other payment type has taxes.

## Default tax regime depends on currency

Lines 34-38

Asked as: default tax for USD; currency changes tax type; why HST selected automatically; foreign currency tax default

Turbo defaults an expense to HST when its currency is CAD or empty (an empty currency counts as CAD). Any other currency defaults to No Canadian tax (NO_CAD_TAX).

## Amount fields shown for each tax regime

Lines 40-51

Asked as: which fields show for HST; GST fields missing; only subtotal showing; hidden tax boxes

HST shows Subtotal and HST. GST and PST shows Subtotal, GST/TPS and PST (TVQ/QST). No Canadian tax shows only Subtotal. The tax fields that a regime does not show must be 0.

## Amounts are worked in whole cents

Lines 53-60

Asked as: cents rounding amount; blank amount counts as zero; decimal places in amount; amount won't save decimals

Turbo converts amounts to whole cents by rounding to the nearest cent. A blank, missing or non-numeric amount counts as 0.

## Included tax rounds half a cent up

Lines 62-68

Asked as: tax included in price; how tax is calculated from total; tax off a tax-inclusive amount; half cent rounding

Turbo works out the tax in a tax-included amount as a fraction of the amount, rounded to the nearest cent with half a cent rounded up. The fractions are 13/113 for HST and 5/105 for GST. An amount of 0 or less gives 0 tax.

## Default GST and PST amounts under GST and PST

Lines 72-85

Asked as: GST auto filled wrong; PST entered first; GST calculated from total; why GST changed

Under GST and PST, Turbo cannot work out the PST from the total, so the user enters it. Turbo sets the default GST to (total − PST) × 5/105. The subtotal is what is left: total − PST − GST. HST is 0.

## Default HST and subtotal from the total

Lines 78-81

Asked as: HST auto amount; HST set from total; subtotal changed automatically; why HST appeared

Under HST, Turbo sets the default HST to 13/113 of the total. The subtotal is the total minus the HST, so the amounts add up to the total. GST and PST are 0.

## Default amounts with no Canadian tax

Lines 86-88

Asked as: no tax subtotal equals total; foreign expense no tax amounts; tax boxes all zero; international expense taxes

Under No Canadian tax, the default subtotal equals the total. HST, GST and PST are all 0.

## Subtotal follows when a tax amount changes

Lines 91-101

Asked as: subtotal changed after tax edit; subtotal jumps when I edit tax; tax change updates subtotal; subtotal recalculates itself

After a tax amount changes, the subtotal becomes the total minus the taxes of the regime. Under HST it is the total minus HST. Under GST and PST it is the total minus GST and PST. With no Canadian tax it equals the total.

## Tax amounts cannot be negative

Lines 103-127

Asked as: negative amount error; minus sign not allowed; can't enter negative tax; subtotal below zero

Turbo refuses a negative subtotal or tax amount. The message is "<field> cannot be negative.", with the field named The subtotal, HST, GST/TPS or PST (TVQ/QST).

## Tax regime must be selected

Lines 118-123

Asked as: expense won't save no tax type; missing tax type error; pick tax type to save; select tax regime error

Turbo refuses an expense with no tax regime and shows "Select the tax regime." It does not check the amounts until a regime is chosen.

## Tax fields outside the regime must be 0

Lines 126-131

Asked as: tax must be 0 error; GST field won't clear; value in wrong tax box; tax not allowed for regime

Turbo refuses a non-zero tax amount in a field that the regime does not use. The message is "<field> must be 0 with this tax regime." For example, GST must be 0 under HST.

## Subtotal and taxes must add up to the total

Lines 132-140

Asked as: amounts don't match total; subtotal plus tax off; total doesn't add up; taxes don't equal total; off by a few cents

The subtotal plus HST, GST and PST must equal the expense total exactly. If they do not, Turbo shows on the subtotal: "The subtotal and taxes add up to X, Y more (or less) than the total of Z." This check runs only when no field has the negative or must-be-0 problem.
