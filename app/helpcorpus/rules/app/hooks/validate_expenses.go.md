<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/validate_expenses.go","sha256":"47e311649bcaf3e889e27f48ffb4c27939d6f2302d3445ae2728de881ec3bdf8","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/validate_expenses.go

## Default PO type when an expense has no PO

Lines 21-37

Asked as: expense with no PO; default PO type; PO type missing; no purchase order attached

When no purchase order record is provided, Turbo treats the PO type as One-Time. This default keeps the PO-only checks from running without a PO.

## PO date must parse before expense checks

Lines 38-65

Asked as: PO date invalid; purchase order date error; bad PO end date; cannot read PO dates

When the expense has a purchase order, Turbo reads the PO's date. If the date is not valid, it refuses the expense with 'error parsing purchase order date'. For a Recurring PO it also reads the end date. If that is not valid, it refuses with 'error parsing purchase order end date'.

## Expense currency must match its purchase order currency

Lines 67-85

Asked as: currency mismatch with PO; expense currency differs from PO; wrong currency on purchase order; PO currency different

When an expense is linked to a purchase order, Turbo compares their currencies and refuses the expense if they differ. The message is "currency must match purchase order currency". This check runs before the other amount checks.

## Expense total limit for a One-Time or Recurring PO

Lines 87-91

Asked as: expense over PO total; too much against PO; PO limit exceeded; expense more than purchase order

An expense on a One-Time or Recurring purchase order is refused when its total, in cents, is over the limit that CalculatePOExpenseTotalLimit gives from the PO total and the excess setting. The message is 'expense exceeds purchase order total of X by more than Y'. A total equal to the limit passes.

## Owner-approved Capital PO allows no excess

Lines 92-97

Asked as: owner approved capital PO; capital PO no excess; self approved PO over total; capital order overspend

When a Capital PO's owner approved it under the no-PO limit (IsOwnerSelfApprovedUnderNoPOLimit), the expense may be at most the PO total. The normal excess allowance does not apply. An expense above the total gets the message 'expense exceeds purchase order total of X; a purchase order its owner approved allows no excess'.

## Cumulative PO overflow refuses the expense

Lines 107-136

Asked as: cumulative PO full; running total over PO; PO already used up; cumulative overflow

For an expense on a Cumulative PO, Turbo adds the existing expenses total and this expense total, in whole cents. If the sum is above the PO total, it refuses the expense with "cumulative expenses exceed purchase order total". The error carries the PO, its number, the PO total and the overflow amount. An expense that exactly fills the PO is accepted.

## Currency must exist

Lines 149-161

Asked as: currency not found; unknown currency code; currency missing from system; bad currency selected

If Turbo cannot find the expense's currency, it refuses the expense with 'referenced currency not found'.

## No-PO expense limit

Lines 163-173

Asked as: need PO for big expense; expense too large without PO; no PO limit reached; over no-PO amount

An expense with no PO is refused when its comparable total is at or above the no-PO limit (GetNoPOExpenseLimit). The equal value is refused too. The message is 'a purchase order is required for expenses of $X or more'. The comparable total is the settled total if above 0. Otherwise it is the total, or an indicative home-currency amount for a foreign currency. Mileage, FuelCard, PersonalReimbursement and Allowance expenses are exempt. So is an OnAccount expense when byPassTotalLimit is set. The check applies only while LIMIT_NON_PO_AMOUNTS is on, and it replaces any other total error.

## Attachment required except for some payment types

Lines 175-197

Asked as: no receipt uploaded; missing receipt; upload receipt required; no attachment on expense

Every expense needs an attachment, except Allowance, Mileage and PersonalReimbursement expenses. A document attachment, a new uploaded file, or a source expense (source_expense) satisfies this. A missing-attachment reason satisfies it only on an existing expense, not a new one. Otherwise Turbo says 'attachment is required'.

## PO required to validate expense

Lines 199-211

Asked as: PO record not found; cannot validate expense without PO; purchase order missing from expense

An expense with a purchase order cannot be validated without the PO record. Turbo then refuses with 'an expense against a purchase_orders record cannot be validated without a corresponding purchase order record'.

## Expense job must match PO job

Lines 213-229

Asked as: job differs from PO; wrong job on expense; PO job mismatch; job not same as purchase order

An expense linked to a purchase order must have the same job as the PO. Two empty jobs match. Otherwise Turbo says 'job must match purchase order job'.

## Expense kind required, with legacy fallback

Lines 231-267

Asked as: no expense type chosen; missing expenditure kind; blank kind field; kind not set

An expense needs a kind, or Turbo says 'kind is required'. When an existing expense has no kind and never had one, Turbo sets the default kind for its job (DefaultExpenditureKindIDForJob) instead of refusing. A new expense gets no such default. A kind that does not exist gives 'invalid expenditure kind'.

## Expense date must be within PO dates

Lines 270-282

Asked as: expense date outside PO; date before PO start; date after PO end; wrong expense date

An expense date is required and must be a valid date (YYYY-MM-DD). On an expense with a PO, the date must be on or after the PO date. For a Recurring PO it must also be on or before the PO end date. The messages are 'date is required' and 'must be a valid date'.

## Description rules

Lines 283-289

Asked as: missing description; description too short; blank description field; need expense description

A description is required for every payment type except Allowance, and it must be at least 4 characters. The messages are 'required for non-allowance expenses' and 'must be at least 4 characters'.

## Vendor required by payment type

Lines 290-296

Asked as: no supplier entered; missing vendor; vendor blank; pick a supplier

A vendor is required unless the payment type is Allowance, PersonalReimbursement or Mileage. The message is 'required for this expense type'.

## Credit card last 4 digits

Lines 297-305

Asked as: card digits wrong; last four card numbers; credit card digits error; card number last 4

A CorporateCreditCard expense needs cc_last_4_digits of exactly 4 digits. Other payment types must leave it empty. The messages are 'required for corporate credit card expenses', 'must be 4 digits' and 'cc_last_4_digits is not applicable for non-corporate credit card expenses'.

## Expense total must be positive

Lines 306-309

Asked as: zero amount expense; amount is zero; negative expense total; total too small

An expense total must be at least 0.01. Otherwise Turbo says 'must be greater than 0'.

## Expense total limit against One-Time or Recurring PO

Lines 310-320

Asked as: over PO amount; expense above purchase order limit; PO allowance exceeded; too high for PO

When an expense is linked to a One-Time or Recurring purchase order, Turbo compares the expense total in whole cents with the limit it calculates from the PO total. The limit is the PO total plus the allowed excess (from utilities.CalculatePOExpenseTotalLimit). An expense above the limit is refused with 'expense exceeds purchase order total of X by more than Y'.

## Total limit check skips Cumulative POs

Lines 310-310

Asked as: cumulative PO total check; why no per expense limit; cumulative PO limit skipped

The line-by-line total limit check applies only to One-Time and Recurring POs. For a Cumulative PO, Turbo checks the running total of all expenses against the PO total instead.

## Second expense on One-Time PO is not blocked here

Lines 321-325

Asked as: second expense one-time PO; multiple expenses same PO; reuse one-time PO twice

Turbo does not stop a second expense from being created against a One-Time PO. A TODO marks this check as not built.

## Mileage needs distance

Lines 327-332

Asked as: mileage miles missing; no distance entered; mileage distance blank

A Mileage expense needs a distance. Otherwise Turbo says 'required for mileage expenses'.

## PO required for expenses with a job

Lines 333-338

Asked as: job expense needs PO; expense with job no PO; job but no purchase order

An expense with a job needs a purchase order. Mileage, FuelCard, PersonalReimbursement and Allowance expenses are exempt. The message is 'required for all expenses with a job'.

## Allowance needs allowance types

Lines 339-344

Asked as: allowance type missing; no allowance selected; pick allowance type

An Allowance expense needs at least one allowance type. Otherwise Turbo says 'required for allowance expenses'.

## No-PO limit check conditions

Lines 347-359

Asked as: when no PO limit applies; exempt from no PO limit; why no PO limit on this

The no-PO limit check is skipped for an OnAccount expense when byPassTotalLimit is set. It is skipped for Mileage, FuelCard, PersonalReimbursement and Allowance expenses. It is skipped when the expense has a PO, or when LIMIT_NON_PO_AMOUNTS is off. Otherwise a comparable total at or above the limit is refused.

## Foreign out-of-pocket expense needs settled total

Lines 361-375

Asked as: foreign expense settled amount; settled total zero; settlement doesn't match total; out of pocket foreign currency

An out-of-pocket expense (payment type Expense) in a foreign currency needs a settled total above 0. Otherwise Turbo says 'settled total must be greater than 0'. The settled total must be within the tolerance of the total (IsSettledTotalWithinTolerance). Otherwise Turbo gives the tolerance message (SettledTotalToleranceMessage).

## Vendor must exist and be active

Lines 377-385

Asked as: vendor inactive; supplier not active; wrong vendor selected; vendor not found

A chosen vendor must exist and have status Active. Otherwise Turbo says 'invalid vendor reference' or 'vendor must be active'.

## Category rules

Lines 387-399

Asked as: category not for job; category needs job; wrong category selected; category missing

A category needs a job, or Turbo says 'category requires a job'. The category must exist ('invalid reference' error: 'invalid category reference'). It must belong to the expense's job, or Turbo says 'category must belong to the selected job'.

## Job must exist and be Active

Lines 409-415

Asked as: job closed; job not active; invalid job selected; job not found

The job of an expense must exist and have status Active. Otherwise Turbo says 'invalid job reference' or 'Job status must be Active'.

## Division must be allocated to job

Lines 416-420

Asked as: division not on job; division wrong for job; job division mismatch; cannot pick division

When a job is set, Turbo checks that the chosen division is allocated to the job (validateDivisionAllocatedToJob). This check runs only when shouldValidateJobDivisionAllocationOnRecord says so. The comments say it applies on create, or when the job or division changes on update, so old expenses stay editable.
