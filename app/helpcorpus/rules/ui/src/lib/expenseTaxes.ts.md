<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/expenseTaxes.ts","sha256":"4b8ec3eb198e44c984ae637b2bf6b4d9a480a1feec49b21347fad1414483dbe2","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/expenseTaxes.ts

## Tax regime options on an expense

Lines 8-15

Asked as: tax regime options; which tax type to pick; HST or GST choice; no Canadian tax option; tax type dropdown

An expense takes one of three tax regimes: HST, GST and PST (GST_PST), or No Canadian tax (NO_CAD_TAX). The server checks the same rules in app/utilities/expense_taxes.go.

## Payment types that record no taxes

Lines 29-32

Asked as: expense has no tax; why no taxes recorded; mileage tax missing; allowance no tax fields; personal reimbursement taxes

Allowance, Mileage and PersonalReimbursement expenses record no taxes. Every other payment type records taxes.

## Default tax regime depends on currency

Lines 34-38

Asked as: default tax for currency; why HST selected automatically; USD expense tax default; foreign currency tax setting; blank currency tax

Turbo defaults a CAD expense to HST. An empty currency code counts as CAD. An expense in any other currency defaults to No Canadian tax (NO_CAD_TAX).

## Amount fields each tax regime uses

Lines 40-51

Asked as: which tax fields to fill; fields used by tax type; why HST field greyed out; tax field must be zero; unused tax boxes

HST uses the subtotal and HST. GST and PST uses the subtotal, GST and PST. No Canadian tax uses only the subtotal. The tax fields that a regime does not use must be 0.

## Amounts are worked in whole cents

Lines 53-56

Asked as: amount rounding cents; decimal places in amount; invalid number becomes zero; rounding money values; odd cent differences

Turbo converts amounts to whole cents by rounding. A value that is not a finite number counts as 0.

## Tax in a tax-included amount rounds half a cent up

Lines 62-68

Asked as: tax rounding half cent; how HST is calculated from total; penny off on tax; tax on tax-included total; rounding up tax cents

Turbo works out the tax in a total as a fraction of it (13/113 for HST, 5/105 for GST) and rounds to the nearest cent. Half a cent rounds up. A total of 0 or less has 0 tax.

## Default amounts under GST and PST

Lines 72-85

Asked as: GST auto calculated from total; how to enter PST; GST and PST default amounts; PST amount needed first; GST not calculating

Under GST and PST, Turbo cannot work out PST from the total, so the user enters it. GST is (total − PST) × 5/105. The subtotal is what remains, so the amounts add up to the total.

## Default amounts under HST

Lines 78-81

Asked as: HST filled in automatically; how HST is worked out; subtotal after HST; HST default amount; HST not showing

Under HST, Turbo works out HST as 13/113 of the total. The subtotal is the total minus HST. GST and PST are 0.

## Default amounts with no Canadian tax

Lines 86-88

Asked as: no tax subtotal equals total; foreign expense amounts; subtotal same as total; tax fields zero overseas; non-Canadian expense amounts

With No Canadian tax, the subtotal equals the total. HST, GST and PST are 0.

## Check whether taxes are still the defaults

Lines 91-101

Asked as: taxes changed from default; manual tax override; did I change tax amounts; are tax amounts still default; edited tax amounts check

Turbo compares the amounts with the ones it would fill in for the total, to see if the user has corrected nothing. Under GST and PST it takes the entered PST as given.

## Subtotal follows when a tax amount changes

Lines 103-113

Asked as: subtotal changed after tax edit; subtotal updates when tax changes; subtotal jumped; why subtotal changed; tax edit adjusts subtotal

When a tax amount changes, the subtotal becomes the total minus the taxes: minus HST under HST, minus GST and PST under GST and PST. With no Canadian tax it equals the total.

## Tax amounts cannot be negative or used outside the regime

Lines 115-144

Asked as: negative tax error; cannot be negative message; must be 0 with this tax regime; tax field error; negative subtotal not allowed

A negative amount gives "[field] cannot be negative." A tax field that the regime does not use and that is not 0 gives "[field] must be 0 with this tax regime." The field names are The subtotal, HST, GST/TPS and PST (TVQ/QST). Turbo reports these first and skips the sum check while any of them remain.

## Expense tax regime is required

Lines 135-135

Asked as: select tax regime error; tax regime missing; cannot save no tax type; tax regime required; choose tax type to save

If no tax regime is selected, Turbo refuses with "Select the tax regime."

## Subtotal and taxes must add up to the total

Lines 145-151

Asked as: subtotal and taxes do not add up; total mismatch error; amounts don't match total; add up to more than total; subtotal plus tax wrong

The subtotal plus HST, GST and PST must equal the expense total. If not, the subtotal field shows "The subtotal and taxes add up to X, Y more (or less) than the total of Z."
