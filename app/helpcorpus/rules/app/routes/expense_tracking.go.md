<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/expense_tracking.go","sha256":"5d285cd3ef15ceb88285e160c9dc0ba8d9f82abe3bc798e1363a10895538ceab","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/expense_tracking.go

## Week-ending counts include placeholder payroll ID expense count

Lines 13-17

Asked as: placeholder payroll id count; generated payroll id; week ending count wrong; placeholder staff expenses

Each committed week-ending row in the expense tracking counts shows how many committed expenses it has (committed_count). It also shows how many of those expenses belong to staff whose admin profile payroll ID is a generated placeholder (placeholder_payroll_id_expense_count). Turbo decides what counts as a placeholder with the GeneratedPayrollPlaceholderSQLCondition function in another file.

## Who can view expense tracking

Lines 19-54

Asked as: can't see expense tracking; not authorized expense tracking; no access to expense report; expense tracking permission

Staff with the report claim, the commit claim (a committer) or the admin claim can view expense tracking. Everyone else gets the message "you are not authorized to view expense tracking". This check applies to both the weekly counts and the weekly expense list.

## Only committers can view the expense commit queue

Lines 56-75

Asked as: commit queue access denied; can't see commit queue; not authorized commit queue; who can commit expenses

Only a committer (the commit claim) can view the expense commit queue. Report-claim and admin-claim holders without the commit claim get "you are not authorized to view the expense commit queue".

## Committed expense counts by committed week ending

Lines 84-101

Asked as: committed expenses by week; weekly expense totals; expenses per week ending; newest week expenses

Expense tracking counts committed expenses for each committed week ending, newest week first. It counts only expenses with a committed value and a committed week ending. Each week also shows how many of those expenses belong to staff whose admin profile payroll ID is a generated placeholder (judged by GeneratedPayrollPlaceholderSQLCondition).

## Committed week-ending list leaves settler name blank

Lines 105-148

Asked as: settler name blank; who settled expense missing; settled by empty; no settler on week list

The committed expense list for a week ending does not look up who settled an expense. Its settler name (settler_name) is always empty there. Only the commit queue fills in the settler name.

## Committed expense list for a week ending needs report, commit or admin access

Lines 150-155

Asked as: week ending expenses forbidden; can't fetch committed expenses; weekly expense list denied; week list not authorized

Only staff with the report, commit or admin claim can fetch the committed expenses for one committed week ending. Turbo runs this check before it checks the date. Anyone else gets 'you are not authorized to view expense tracking'.

## Committed expense list for one week ending needs a valid date

Lines 157-163

Asked as: committedWeekEnding required; bad week ending date; date format error expenses; week ending missing

The list of committed expenses for a week requires a committedWeekEnding value in the path. An empty value gives "committedWeekEnding is required". A value that is not a YYYY-MM-DD date gives "invalid date format (YYYY-MM-DD)".

## Committed expense list contents and order

Lines 165-229

Asked as: committed expense list order; expenses for a week sorted; week list approver committer; allowance shows breakfast lunch

The list for a committed week ending returns every committed expense with that committed week ending, across the whole organization. Rows are sorted by the employee's surname, given name, then expense date. Each row shows the names of the approver, committer and rejector, the job, client, division, vendor, category, PO number and attachment. Allowance types show as a text of Breakfast, Lunch, Dinner and Lodging.

## Currency defaults to CAD in expense lists

Lines 205-211

Asked as: expense shows CAD; missing currency expense; no currency on expense; settled total zero

When an expense has no currency record, the list shows currency code CAD, symbol CAD and rate 1. Settled total shows 0 when the expense has no settled total.

## Expense commit queue contents

Lines 250-308

Asked as: what goes in commit queue; expenses to commit list; approved expenses waiting to commit; why expense not in queue

The commit queue lists expenses that are submitted, approved, not rejected and not yet committed. Rejected expenses and unapproved expenses are left out.

## Foreign-currency card and on-account expenses wait for settlement

Lines 309-313

Asked as: foreign currency expense missing from queue; credit card expense not showing; on account expense not in queue; unsettled expense hidden

An expense is left out of the commit queue when its currency is not CAD, its payment type is OnAccount or CorporateCreditCard, and it has no settlement (settled is empty). It appears in the queue once it is settled. Expenses with no currency count as CAD and are not held back.

## Commit queue sort order

Lines 314-320

Asked as: commit queue order; queue sorted by name; commit list sorting; employee name order queue

The commit queue sorts by surname and then given name of the employee. The phase ordering in the sort puts approved expenses first, and every expense in the queue is in that phase.
