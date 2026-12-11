<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/submit_record.go","sha256":"e10090b5893060ea68941b9e3e29e6c854a28904f12eeee7fb086a27b5bf2ecd","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/submit_record.go

## Submitting depends on expense editing being enabled

Lines 27-29

Asked as: expense editing disabled; cannot submit expenses; expenses editing turned off; submit button not working

Before any submission, Turbo calls requireExpensesEditing for the collection. If that check returns an error, the submission stops with that error. The rule of that check is in another file.

## Submitting a record that does not exist is refused

Lines 41-48

Asked as: record not found; submit missing record; wrong record id; error fetching record

When no record has the given ID in the collection, Turbo refuses the submission. The message starts with 'error fetching record:' and ends with the lookup error.

## Only the record's owner can submit it

Lines 50-62

Asked as: submit someone else's record; not my timesheet; cannot submit colleague's expense; not authorized to submit

Turbo refuses a submit when the person is not the owner of the record. The message is "you are not authorized to submit this record". Turbo checks the creator (creator) on an expense and the owner (uid) on any other record, such as a time sheet.

## Already submitted record cannot be submitted again

Lines 64-71

Asked as: submitted twice; already sent; submit again; resubmit timesheet

When a time sheet or expense is already submitted, Turbo refuses to submit it again. The message is 'this record is already submitted'.

## Rejected record cannot be submitted

Lines 73-80

Asked as: rejected timesheet won't submit; rejected expense resubmit; send rejected record again; rejected cannot submit

When a time sheet or expense has a rejected date, Turbo refuses to submit it. The message is 'rejected records cannot be submitted'.

## Linked purchase order must be active to submit

Lines 82-88

Asked as: purchase order closed; PO not active; expired purchase order; submit fails PO

Before submitting, Turbo checks that the record's purchase order is active through validateExpensePurchaseOrderIsActive. If the check fails, the submission is refused with that error. The rule itself is in another file. A failed PO lookup is reported as a server error.

## Expense currency must exist and have a valid rate

Lines 90-102

Asked as: currency missing; exchange rate invalid; currency not found; bad conversion rate

When submitting an expense, Turbo looks up its currency. If it is not found, the message is 'referenced currency not found'. Turbo also runs validatePositiveForeignCurrencyRate on the currency and refuses with that error if it fails; that rule is in another file.

## Foreign-currency Expense needs a settled total before submitting

Lines 104-111

Asked as: settled amount missing; foreign expense zero total; enter settled amount; no settled total

For an expense whose currency is not the home currency and whose payment type is 'Expense', the settled total (settled_total) must be greater than 0. Otherwise the message is 'settled total is required before submitting a foreign-currency expense'. A settled total of 0 is refused.

## Settled total must be within tolerance of the total

Lines 112-122

Asked as: settled total mismatch; amount differs too much; settled amount off; total doesn't match settlement

For a foreign-currency expense with payment type 'Expense', Turbo compares the settled total with the total using IsSettledTotalWithinTolerance. If it is outside the tolerance, the submission is refused with the message from SettledTotalToleranceMessage. The tolerance values are in another file.

## Expense no-PO limit is checked on submit

Lines 125-133

Asked as: no PO limit exceeded; expense over limit without PO; limit for expenses without purchase order; too large without PO

When submitting an expense, Turbo runs validateExpenseNoPurchaseOrderLimit with the expense's currency and settled total. If it fails, the submission is refused with that error. The limit is defined in another file.

## Manager's block can refuse an expense submission

Lines 136-147

Asked as: manager blocked expense; expense refused by manager; submission rejected by approver; approver refused my expense

When submitting an expense, Turbo routes it to an approver with routeExpenseSubmission. If the manager's block refuses it, the submission fails with code SubmissionRefusedCode and the refusal's message. Turbo then sends a notification about the refusal (notifySubmissionRefused). Other routing errors are returned as they are.

## Expense approves itself when its owner is its approver

Lines 151-156

Asked as: expense auto approved; approve my own expense; my own manager; self approval

On submit, if an expense's uid and its approver are both the person submitting, Turbo sets its approved date to the current time. The approver is the one that routing chose. This applies only to expenses, not time sheets.

## Submitting marks the record submitted

Lines 153-188

Asked as: record marked submitted; submission confirmed; did my submit work; successfully sent

A successful submission sets submitted to true and saves the record. Turbo replies 'Record submitted successfully' together with the routing result for expenses.
