<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/svelte-types.ts","sha256":"80b2569b598a8ec5efee5d9173a5aad28d671175be0e5a175aaae5aabfd782a2","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/svelte-types.ts

## Second approver status has four possible values

Lines 37-53

Asked as: PO needs a second signer; who else must approve a PO; second sign-off status; why PO wants another approver

The check for a second approver on a purchase order returns one of four statuses: not_required, requester_qualifies, candidates_available or required_no_candidates. The result also gives the evaluated amount, the number of occurrences, the second approval threshold, the limit column and the second stage timeout in hours.

## Second approver check reports amount, threshold and timeout

Lines 39-53

Asked as: second approver threshold; PO approval timeout hours; why does PO need another approver; approval limit for PO amount

The second approver check returns the approvers with details on whether a second approval is required and whether the requester qualifies. It also returns the evaluated amount, the number of occurrences, the second approval threshold, the limit column used, and the second stage timeout in hours.

## Purchase order detail page tracks whether the user can approve or reject

Lines 54-59

Asked as: can I approve this PO; approve or reject button missing; PO page approve option; who can sign off a PO

The purchase order detail page data includes whether the user can approve or reject the PO (canApproveOrReject). It also includes the expenses on the PO and the second approver diagnostics, which can be empty.

## Currency code defaults to CAD when a linked PO has none

Lines 60-66

Asked as: PO has no currency; expense currency is blank; linked PO missing currency; currency empty defaults to dollars

A purchase order summary linked to an expense carries the code of the currency its amounts are in (currency_code). The code treats a blank currency code as CAD.

## Recurring PO summary shows expected and remaining occurrences

Lines 60-73

Asked as: recurring PO how many left; PO occurrences remaining; how many times PO repeats; recurring PO remaining balance

A linked purchase order summary can show the expected and remaining occurrences of a recurring PO. It can also show the remaining amount.

## Job page data lists existing projects that reference a proposal

Lines 78-82

Asked as: project already made from proposal; proposal already has a project; duplicate project from proposal; job page shows existing projects

When a person creates a project from a proposal, the job page data lists any existing projects that already reference the proposal.

## Client details page counts projects, proposals and owner jobs

Lines 86-97

Asked as: client project count; how many jobs for client; client page proposals total; client notes and tabs

The client details page shows counts of the client's projects, proposals and owner jobs, and has notes and tabs.

## Currency list shows whether POs or expenses use each currency

Lines 110-113

Asked as: which currencies are in use; currency used by POs; is this currency being used; currency used by expenses

Each currency in the currency list shows whether purchase orders (used_by_purchase_orders) or expenses (used_by_expenses) use it.

## Currency setup status counts POs and expenses with blank currency

Lines 115-121

Asked as: currency setup check; home currency not set up; expenses with no currency; POs missing currency count

The currency setup status shows whether the home currency exists and is ready. It also counts purchase orders (blank_purchase_orders) and expenses (blank_expenses) that have a blank currency.

## Expense commit queue rows carry settlement and currency details

Lines 129-157

Asked as: expense commit queue details; who committed the expense; commit queue approver name; expense settled amount in queue

Each row in the expense commit queue (ExpenseCommitQueueRow) shows the expense total and its settled total (settled_total). It also shows the currency code, symbol, rate and rate date, and the names of the approver, committer, rejector and settler.

## Expense settlement rows show indicative CAD total and age

Lines 159-182

Asked as: expense settlement CAD value; how old is this expense; expense days outstanding; settlement list estimated dollars

Each row in the expense settlement list (ExpenseSettlementRow) shows the total, the settled total, the currency rate and rate date, an indicative CAD total (indicative_cad_total) and the age of the expense in days (age_days).

## Claim list shows how many people hold each claim

Lines 185-190

Asked as: how many people have this claim; claim holder count; claims list number of holders; how many hold a claim

Each claim in the claims list shows its name, description and the number of people who hold it (holder_count).

## Claim details list holders and assignable users

Lines 192-223

Asked as: who has this claim; claim holders list; who can be given a claim; assign claim to user

A claim's details list the people who hold it. A separate view lists the users that can be assigned to the claim, with their username and email.

## Work record search uses prefixes K, Q and F

Lines 225-230

Asked as: work record search prefix; record starts with K or Q; how many time entries on record; search work records by letter

A work record search result has the prefix K, Q or F. It also gives the number of time entries for the record.

## Work record entry rows show hours per time sheet

Lines 232-244

Asked as: hours by timesheet; which timesheet has these hours; week ending for time entries; link to timesheet from entry

Each work record entry row shows the week ending, the person, the hours, the job number and the description, and links to the time sheet (timesheet_id).

## Expense uncommit requests have four statuses and two outcomes

Lines 246-254

Asked as: uncommit request status; why uncommit was declined; uncommit reason default outcome; uncommit note required

An expense uncommit request is pending, approved, declined or cancelled. Its outcome is uncommit_and_reject or uncommit_only. Each uncommit reason sets a default outcome and a note prompt, and it can require a note (note_required).

## Expense uncommit is blocked when payroll is closed or the expense is too old

Lines 256-262

Asked as: cannot uncommit expense; uncommit blocked message; payroll closed so no uncommit; expense too old to uncommit

Turbo can block uncommitting a committed expense for one of two reasons (code): payroll_closed or too_old. The block comes with a message. It can also give the pay period ending, the pay date and the limit in days (limit_days).

## Uncommit request rows can have blank expense and reason fields

Lines 264-289

Asked as: uncommit request expense missing; reason blank on uncommit row; deleted expense in uncommit list; direct uncommit no reason shown

The expense on an uncommit request row is blank once the expense is deleted. The reason name is blank on rows that a direct uncommit wrote.

## Expense uncommit request state shows whether a request is allowed

Lines 291-295

Asked as: can I request uncommit; why uncommit request is blocked; existing uncommit request on expense; expense uncommit eligibility

For an expense, Turbo reports whether an uncommit request can be made (can_request). It can also give the reason it is blocked and the pending request that already exists.
