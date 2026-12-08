<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/expense_taxes.go","sha256":"e3824f96983c391ed1eae49fcb305db0ff525f8c9f11150498b9b085d528583d","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/expense_taxes.go

## Which expense tax fields Turbo requires and clears

Lines 12-17

Asked as: tax fields required; expense tax fields missing; hst gst pst required; tax regime blank on save

The tax fields of an expense are tax_regime, subtotal, hst, gst and pst. Turbo requires them on every save of an expense whose payment type records taxes. Turbo clears them on the other payment types (Allowance, Mileage, PersonalReimbursement).

## Submit, approve and commit do not check expense taxes

Lines 12-16

Asked as: submit expense without tax check; approve expense taxes not checked; old expense no taxes; taxes missing after approval

This tax check runs when an expense is saved. Turbo does not run it when the expense is submitted, approved or committed. An expense saved before taxes existed keeps no taxes until someone saves it again.

## Expense taxes are checked against the total in whole cents

Lines 19-38

Asked as: tax total does not match; tax amounts wrong cents; subtotal plus tax mismatch; expense total tax rounding

When an expense's payment type records taxes, Turbo checks the tax regime, subtotal, HST, GST and PST against the expense total. It compares the amounts in whole cents. The check runs after cleanExpense, which sets the total for the payment types that compute it. The rules of the check are in utilities.CheckExpenseTaxes, not in this file.

## Payment types without taxes lose their tax values on save

Lines 23-29

Asked as: taxes disappeared after saving; mileage expense tax cleared; allowance lost hst; tax values reset to zero

When a person saves an expense whose payment type does not record taxes, Turbo sets the tax regime (tax_regime) to blank. Turbo also sets subtotal, hst, gst and pst to 0. The save then goes ahead with no tax check.

## Tax problems reject the save and list each field

Lines 39-48

Asked as: cannot save expense tax error; save rejected tax problem; tax error message each field; expense won't save taxes

When the tax check finds problems, Turbo refuses to save the expense. The error message is the message of the first problem found. The error also gives one problem for each field, and when a field has several problems it keeps only the first.
