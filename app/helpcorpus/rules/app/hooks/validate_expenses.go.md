<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/validate_expenses.go","sha256":"3a803cbf25245dcc59534ec45f1a49b1daee00761e3077c8389ecafed5024f57","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/validate_expenses.go

## Expense without a PO is treated as One-Time for limit checks

Lines 21-23

Asked as: expense without purchase order; no PO attached; one-time limit check; PO type missing

When no purchase order record is provided, Turbo treats the PO type as One-Time (poType). The PO date and end date checks and the PO total limits do not apply.

## Expense on a PO with an unreadable PO date is refused

Lines 34-50

Asked as: PO date unreadable; purchase order date error; can't read PO date; bad PO date

When Turbo cannot read the date (date) of the expense's purchase order, it refuses the expense with the message "error parsing purchase order date". This is an error on the purchase_order field.

## Expense on a Recurring PO with an unreadable end date is refused

Lines 51-65

Asked as: recurring PO end date error; PO end date won't parse; recurring purchase order end date; end date invalid on PO

When the purchase order is Recurring and Turbo cannot read its end date (end_date), it refuses the expense with the message "error parsing purchase order end date".

## Expense currency must match its purchase order currency

Lines 67-85

Asked as: expense currency differs from PO; wrong currency for purchase order; PO currency mismatch; currency doesn't match PO

When an expense has a purchase order, Turbo compares the effective currency of the expense with that of the PO. If they differ, Turbo refuses with 'currency must match purchase order currency'. This check runs before the amount checks.

## One-Time or Recurring expense limit over PO total

Lines 87-91

Asked as: expense over PO total; too much against purchase order; exceeds PO amount; over the purchase order limit

For One-Time and Recurring POs, the expense total may exceed the PO total only by the allowed excess, which Turbo calculates by CalculatePOExpenseTotalLimit from the configured excess. Above that, Turbo refuses with 'expense exceeds purchase order total of X by more than Y'. Turbo compares in whole cents.

## Self-approved small PO allows no excess over its total

Lines 92-97

Asked as: self approved PO excess; own approved purchase order over total; no excess on small PO; owner approved PO limit

When a Capital or Project PO was approved by its owner under the no-PO limit, the expense total limit is the PO total. A One-Time or Recurring expense above it is refused with 'expense exceeds purchase order total of X; a purchase order its owner approved allows no excess'.

## Cumulative PO overflow refuses the expense

Lines 107-136

Asked as: cumulative PO full; cumulative purchase order overflow; PO already used up; running total over PO

For a Cumulative PO, Turbo adds the existing expenses total and this expense's total, in whole cents. If the sum is above the PO total, Turbo refuses with 'cumulative expenses exceed purchase order total' (cumulative_po_overflow). The refusal reports the PO, its number, its total and the overflow amount. An expense that exactly fills the PO is accepted.

## Cumulative PO overflow check runs after the currency check and counts cents

Lines 107-113

Asked as: cumulative PO exact amount; filling cumulative PO to total; cents over cumulative PO; cumulative PO rounding

For a Cumulative PO, Turbo adds the existing expenses total and this expense's total in whole cents. It refuses the expense only when the sum is above the PO total. An expense that exactly fills the PO passes.

## Purchase order required at or above the no-PO limit

Lines 147-173

Asked as: PO needed for amount; need purchase order over limit; no PO limit reached; purchase order required above

If the check is enabled (LIMIT_NON_PO_AMOUNTS), an expense with no PO is refused when its comparable total is at or above the no-PO limit. The message is 'a purchase order is required for expenses of $X or more'. The comparable total is the settled total if above 0, else the total (converted to home currency by an indicative rate when foreign). Mileage, FuelCard, PersonalReimbursement and Allowance are exempt. An OnAccount expense is exempt when the bypass is on.

## Expense currency must exist

Lines 148-161

Asked as: currency not recognised; unknown expense currency; currency code not found; bad currency on expense

If the expense currency cannot be resolved, Turbo says 'referenced currency not found'.

## Attachment required except for some payment types

Lines 175-197

Asked as: missing receipt; no attachment on expense; upload receipt needed; receipt required

Every payment type except Allowance, Mileage and PersonalReimbursement needs an attachment. A document attachment, an uploaded file, a source expense, or (on an existing expense only) a missing-attachment reason satisfies it. Otherwise Turbo says 'attachment is required'.

## Expense with a PO needs the PO record to validate

Lines 199-211

Asked as: PO record missing; purchase order not found; can't validate PO expense; PO link broken

Turbo refuses an expense that names a purchase order when it has no matching purchase order record. The message is "an expense against a purchase_orders record cannot be validated without a corresponding purchase order record".

## Expense job must match its purchase order job

Lines 213-229

Asked as: job differs from PO; wrong job on purchase order; job doesn't match PO; PO job mismatch

An expense on a PO must have the same job as the PO. Two empty jobs match. Otherwise Turbo says 'job must match purchase order job'.

## Expenditure kind is required, with a legacy fallback

Lines 231-267

Asked as: expense type missing; no expenditure type; kind not set; unknown expense kind

An expense needs an expenditure kind (kind), and it must exist. New expenses without a kind are refused with 'kind is required'. An existing expense whose saved kind is also empty gets a default kind, which depends on whether it has a job. An unknown kind gives 'invalid expenditure kind'.

## Expense on a PO must be after the PO date, and before a Recurring PO's end date

Lines 269-282

Asked as: expense date before PO; date outside purchase order; expense after PO end; wrong expense date for PO

An expense date must be a valid date and is required. With a PO, it must be on or after the PO date. For a Recurring PO, it must also be on or before the PO end date.

## Description rules

Lines 283-289

Asked as: description too short; missing expense description; need a description; empty description

Except for Allowance expenses, the description is required and must have at least 4 characters. Otherwise Turbo says 'required for non-allowance expenses' or 'must be at least 4 characters'.

## Vendor required except for allowance, personal reimbursement and mileage

Lines 290-296

Asked as: no vendor entered; vendor missing on expense; supplier required; vendor field blank

The vendor is required for every payment type except Allowance, PersonalReimbursement and Mileage. Otherwise Turbo says 'required for this expense type'.

## Credit card last 4 digits

Lines 297-305

Asked as: card digits wrong; last four card numbers; credit card digits error; card last 4 invalid

A CorporateCreditCard expense requires cc_last_4_digits of exactly 4 characters ('required for corporate credit card expenses', 'must be 4 digits'). For any other payment type the field must be empty.

## Expense total must be greater than 0

Lines 306-309

Asked as: zero amount expense; total is zero; amount must be positive; expense total too small

The expense total is required and must be at least 0.01, otherwise Turbo says 'must be greater than 0'.

## Cumulative PO has no excess allowance in the total check

Lines 310-320

Asked as: cumulative PO excess allowed; extra over cumulative PO; cumulative PO tolerance

The per-expense total limit against the PO total (the excess allowance) applies only to One-Time and Recurring POs. A Cumulative PO is checked by the overflow rule instead, which allows no excess over the PO total.

## Mileage requires distance; allowance requires allowance types

Lines 327-344

Asked as: mileage distance missing; no miles entered; allowance type missing; allowance needs type

A Mileage expense requires a distance ('required for mileage expenses'). An Allowance expense requires allowance types ('required for allowance expenses').

## Expense with a job needs a purchase order

Lines 333-338

Asked as: job expense without PO; job needs purchase order; no PO on job expense; why PO for job

An expense with a job must have a purchase order ('required for all expenses with a job'). Mileage, FuelCard, PersonalReimbursement and Allowance expenses are exempt.

## Expense with no PO and no limit exemptions

Lines 347-359

Asked as: exactly at PO limit; amount equal to no-PO limit; limit boundary purchase order; hit the PO threshold

The no-PO limit check compares with 'or more': an amount equal to the limit needs a PO.

## Foreign-currency out-of-pocket expense needs settled total in tolerance

Lines 361-375

Asked as: settled total zero; foreign currency out of pocket; settled amount wrong; conversion tolerance error

For an Expense payment type in a non-home currency, the settled total must be greater than 0 ('settled total must be greater than 0'). It must also lie within the tolerance of the total, or Turbo gives a tolerance message.

## Vendor must exist and be Active

Lines 377-385

Asked as: vendor not found; inactive vendor; vendor not active; bad vendor selected

A vendor must exist, or Turbo says 'invalid vendor reference'. Its status must be Active, or Turbo says 'vendor must be active'.

## Category requires a job and must belong to it

Lines 387-399

Asked as: category needs job; wrong category for job; category not found; category mismatch job

A category needs a job ('category requires a job'). It must exist ('invalid category reference') and belong to the expense's job ('category must belong to the selected job').

## Expense job must exist and be Active

Lines 401-421

Asked as: job not active; invalid job selected; division not allocated to job; job closed on expense

The job must exist ('invalid job reference') and have status Active ('Job status must be Active'). On creation, or when job or division changes, Turbo also checks that the division is allocated to the job. Updates to legacy expenses that keep job and division skip this check.
