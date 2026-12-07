<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/svelte-types.ts","sha256":"90e8c32ddeb6e0ce1efdb6b33e368f862cc59e4789b98acc21e18d1690002828","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/svelte-types.ts

## Child purchase order page carries the parent's number and currency

Lines 32-36

Asked as: child PO parent number; parent purchase order currency; which parent PO; PO load error message

A purchase order page can carry the parent PO's number (parent_po_number) and currency (parent_currency), and a load error (loadError) message.

## Second approver check reports one of four statuses

Lines 37-38

Asked as: second approver status; does PO need second approver; why no second approver; second approval needed check

When Turbo evaluates whether a purchase order needs a second approver, the result status (SecondApproverStatus) is one of four values. They are not_required, requester_qualifies, candidates_available and required_no_candidates.

## Second approver result includes amount, threshold and timeout details

Lines 39-53

Asked as: second approver threshold amount; second approver timeout hours; why second approval required; second approver candidates reason

The second approver result lists the possible approvers. It also reports whether a second approval is required and whether the requester qualifies. It gives a reason code and message, the amount evaluated, the number of occurrences, the second approval threshold, the limit column used and the second stage timeout in hours (second_stage_timeout_hours).

## Purchase order details page shows whether the viewer can approve or reject

Lines 54-59

Asked as: can I approve this PO; approve or reject button missing; PO approve permission; viewer can reject purchase order

The purchase order details page gets a flag (canApproveOrReject) that says whether the viewer can approve or reject the PO. It also gets the PO's expenses and the second approver diagnostics, which can be empty (null).

## Linked purchase order summary tracks remaining occurrences and amount

Lines 60-73

Asked as: linked PO summary remaining; recurring PO occurrences left; PO remaining amount; expense linked to PO details

An expense that links to a purchase order shows a summary of that PO. The summary has the PO number, type, payment type, status and currency. For a recurring PO it can also show the expected and remaining occurrences, and the remaining amount (remaining_amount).

## Purchase order currency code is CAD when blank

Lines 65-66

Asked as: blank PO currency shows CAD; PO currency code missing; default currency for purchase order; why CAD on PO

A linked purchase order summary carries the code of the currency its amounts are in (currency_code). The code is CAD when the purchase order's currency is blank.

## New expense can come from a source expense or linked purchase order

Lines 74-77

Asked as: expense copied from another expense; create expense from PO; source expense link; new expense from purchase order

The expense page can carry a linked purchase order summary and the source expense (source_expense) that the expense came from.

## Creating a project from a proposal lists existing projects that use the proposal

Lines 78-82

Asked as: project from proposal existing projects; proposal already used by project; duplicate project from proposal; which projects use this proposal

When a person creates a project from a proposal, the job page lists any existing projects that already reference that proposal. It shows the id and number of each.

## Vendor page shows who last changed the default currency

Lines 98-101

Asked as: who changed vendor currency; vendor currency changed by; last edited vendor default currency; vendor currency audit name

The vendor page shows the name of the person who last changed the vendor's default currency (default_currency_set_by_name).

## Currency list shows whether purchase orders or expenses use each currency

Lines 113-116

Asked as: currency used by POs; is currency used anywhere; currency in use expenses; can I delete currency

Each currency in the list has two flags. They show whether any purchase orders use the currency (used_by_purchase_orders) and whether any expenses use it (used_by_expenses).

## Currency setup status counts records with a blank currency

Lines 118-124

Asked as: currency setup status; home currency not ready; records missing currency; blank currency count

The currency setup status reports whether the home currency exists and whether it is ready. It also counts the purchase orders and expenses with a blank currency (blank_purchase_orders, blank_expenses).

## Committer queue shows approval and commit details per expense

Lines 132-161

Asked as: who approved expense commit; commit queue details; expense rejected by whom; committer list settled total

Each row in the expense commit queue shows who approved, committed, rejected and settled the expense. It shows the total and the settled total. It also shows the currency code, rate and rate date, the PO number, the job and the client.

## Expense settlement row shows indicative CAD total and age

Lines 163-186

Asked as: settlement list CAD total; expense age in days; who settled expense; settlement row exchange rate

Each row in the expense settlement list shows the total and the settled total. It also shows an indicative CAD total (indicative_cad_total), the currency rate and its date, and the age of the expense in days (age_days). It shows the settler and the date settled.

## Claim details list holders and assignable users

Lines 189-227

Asked as: who holds this claim; claim assignable users; how many claim holders; claim owners list

A claim lists the people who hold it, with their names and admin profile. A separate view lists the users that can be assigned the claim. The claim list shows how many holders each claim has (holder_count).

## Work record search uses prefix K, Q or F

Lines 229-248

Asked as: work record search prefix; timesheet search K Q F; search results entry count; work records by week ending

A work record search result has a prefix of K, Q or F. It shows the entry count. Each entry row shows the week ending, the hours, the job and the person.

## Expense uncommit request statuses

Lines 250-272

Asked as: uncommit request status; pending uncommit request; uncommit request declined; uncommit outcome options

An expense uncommit request has one of four statuses (status): pending, approved, declined or cancelled. Its outcome is either uncommit_and_reject or uncommit_only (ExpenseUncommitOutcome).

## Expense uncommit has two outcomes

Lines 250-250

Asked as: uncommit and reject; uncommit only option; what happens when uncommitting; uncommit expense rejected too

An uncommit of an expense has one of two outcomes. They are uncommit_and_reject, which uncommits the expense and rejects it, and uncommit_only.

## Uncommit reasons set a default outcome and a note prompt

Lines 252-258

Asked as: uncommit reason note required; default uncommit outcome; why note needed uncommit; uncommit reason prompt

Each reason for an uncommit has a default outcome and a note prompt. A flag (note_required) says whether the person must write a note.

## Expense uncommit can be blocked for two reasons

Lines 260-266

Asked as: cannot uncommit expense; uncommit blocked payroll; expense too old to uncommit; uncommit limit days

Turbo can block an uncommit of a committed expense with code payroll_closed or too_old. The block carries a message. It can also carry the pay period ending, the pay date and a limit in days (limit_days).

## Uncommit request row is blank after the expense is deleted

Lines 268-289

Asked as: uncommit request row blank; expense deleted uncommit; empty expense on uncommit request; blank reason uncommit log

The expense on an uncommit request row is blank once the expense has been deleted. The reason name is blank on rows written by a direct uncommit.

## Uncommit request row shows reason, requester and decision

Lines 268-293

Asked as: who requested uncommit; uncommit decision comment; who approved uncommit; uncommit request history

Each uncommit request shows its outcome and note. It shows the requester, who decided and when, and the decision comment. The reason name is blank for rows written by a direct uncommit.

## Uncommit request state shows if a request is allowed, blocked or pending

Lines 295-299

Asked as: can I request uncommit; uncommit button disabled; why uncommit not allowed; pending uncommit on expense

For a committed expense, the uncommit request state says whether a person can request an uncommit (can_request). It can show the reason the request is blocked and any pending request.
