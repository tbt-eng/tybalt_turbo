<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/expenses_select_base.sql","sha256":"4ba5fe0fb1168e16cbebb976db8bc350a0ef4d28d0a7a5de38ab7fe0046b8767","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/expenses_select_base.sql

## Expense total and distance are returned as numbers

Lines 9-9

Asked as: expense total as number; distance shows as text; expense amount numeric value; mileage not a number

Turbo converts the expense total and distance to numeric values (REAL) in this list.

## Expense attachment comes from the linked expense document

Lines 11-16

Asked as: receipt missing on expense; attachment not showing; expense has no receipt file; receipt link empty; where is expense attachment

Turbo takes the attachment file and its hash from the expense document that the expense links to (attachment_document). Without a linked document, both are blank. Turbo then reports the attachment collection and record IDs as blank. With a document, it reports the document's ID and the collection ID 'pbc_2089657321'.

## Missing-attachment reason and card digits are blank when unset

Lines 14-14

Asked as: why no missing receipt reason; card digits empty; blank missing attachment reason; no card number on expense

When an expense has no reason for a missing attachment (attachment_missing_reason), Turbo reports a blank value. It does the same for the last 4 card digits (cc_last_4_digits).

## Expense query returns the approval, rejection and commit fields as stored

Lines 17-29

Asked as: expense not approved yet; who approved my expense; expense rejection reason blank; expense not submitted status

The expense query returns the approver, approved, rejector, rejected, rejection_reason, submitted, committer, committed and committed_week_ending fields exactly as saved, with no default. A blank value means that step has not happened.

## Expense currency is blank when not set

Lines 33-33

Asked as: expense currency empty; currency shows CAD; expense has no currency; wrong currency on expense

The expense query returns the expense's own currency (currency) as an empty text when it is not set. The currency code, symbol and rate then show CAD at rate 1, as a separate default.

## Unsettled expense shows a settled total of 0

Lines 34-36

Asked as: settled total showing zero; expense settled amount 0; unpaid expense total zero; expense not paid yet

When an expense has no settled total (settled_total), Turbo reports 0. When it has no settler (settler) or settled date (settled), Turbo reports a blank value.

## Expense settler and settled date are blank when not settled

Lines 35-36

Asked as: who settled expense missing; settled date empty; expense settler blank; when was expense paid

The expense query returns an empty text for the settler (settler) and the settled date (settled) when they are not set.

## Expense names are blank when the linked record is missing

Lines 39-60

Asked as: job name missing on expense; client blank on expense; expense shows no vendor; expense category empty; expense with no job

Turbo shows the job number and description, client, category, kind, division, vendor, PO number and branch from the linked records. When a link is empty or the record is missing, it shows a blank value. The client comes from the job's client, so an expense with no job has a blank client name.

## Expense with no currency shows as CAD at rate 1

Lines 40-44

Asked as: currency icon missing; exchange rate is 1; expense currency defaulted; rate date blank

When an expense has no currency record (currency), Turbo reports its currency code (currency_code) and symbol (currency_symbol) as 'CAD'. The currency rate (currency_rate) is 1. The currency icon and the rate date are blank.

## Person names on an expense are given name plus surname

Lines 54-59

Asked as: person name blank on expense; approver name missing; owner name not showing; committer name empty; full name wrong on expense

Turbo builds the names of the expense owner (uid), creator, approver, rejector, committer and settler as given name, a space, and surname. Each name comes from the person's profile. When the profile is missing, or the field is empty, the name is blank.

## Expense list shows the branch name from the expense's own branch

Lines 60-73

Asked as: expense branch wrong; branch name missing on expense; which branch is expense in; expense shows job branch

The expense query takes the branch name (branch_name) from the branch set on the expense itself (e.branch), not from the job or the PO. The name is blank when the expense has no branch.

## Expense query lists every expense, even without job, vendor or PO

Lines 61-77

Asked as: expense missing from list; expense vanished from report; expense not showing in query; expense disappeared without job; expense gone from list

The expense query starts from the expenses table and uses only left joins for job, client, vendor, division, category, kind, PO, currency, branch, people and document. An expense is never dropped from the result because a linked record is missing.
