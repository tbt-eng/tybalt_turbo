<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/expense_details.sql","sha256":"bf90287a243005188869dd09676cf603668e7ceb6d9172d7a075cac28e625605","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/expense_details.sql

## Expense details look up one expense by its ID

Lines 9-113

Asked as: open one expense; look up expense by id; show expense record; single expense details

The query returns the single expense whose ID matches the requested ID. The total and distance are returned as numbers.

## Expense attachment comes from its linked expense document

Lines 11-16

Asked as: receipt file missing; expense attachment name; attached receipt file; no attachment on expense

The attachment file name and hash come from the expense document that the expense links to (attachment_document). When there is no such document, they are blank, and so are the attachment collection ID and record ID. A linked document gives the collection ID 'pbc_2089657321'.

## Expense details show a missing-attachment reason or blank

Lines 14-32

Asked as: why no attachment; missing receipt reason; card last four digits; blank card digits

The reason an attachment is missing (attachment_missing_reason) is blank when the expense has none. The card's last 4 digits (cc_last_4_digits) are also blank when not set.

## Expense details show CAD when the expense has no currency

Lines 33-44

Asked as: expense shows CAD; no currency on expense; default currency CAD; currency blank on expense

When an expense has no currency record, the expense details show the currency code 'CAD', the symbol 'CAD' and a rate of 1. The icon and the rate date are blank. The expense's own currency (currency) is blank in that case.

## Expense settlement fields default when not settled

Lines 34-36

Asked as: expense not settled; settled total zero; who settled expense; settlement date empty

An expense that is not settled shows a settled total (settled_total) of 0. Its settler and settled date are blank.

## Expense details include the linked purchase order's data

Lines 39-86

Asked as: purchase order details on expense; PO info missing; linked PO vendor; PO total showing zero

When an expense has a purchase order, the details also show that PO's number, vendor, job, division, category, description, payment type, branch, kind, total, currency and owner. Without a PO, text fields are blank and the PO total is 0.

## Expense details show linked names, blank when a link is missing

Lines 45-60

Asked as: expense job name blank; client not showing on expense; missing link on expense; expense branch empty

The expense details show the job number and description, the client, division, category, kind, vendor, branch and branch names for the expense. Each shows blank when the expense has no such link. Turbo does not refuse the lookup for a missing link.

## Expense details name people from their profiles

Lines 54-59

Asked as: who approved expense name; owner name blank; expense rejector name; committer name not showing

The names of the expense's owner (uid), approver, rejector, settler, creator and committer come from their profiles as 'given name surname'. A name is blank when the profile is not found.

## Expense details show CAD when the linked PO has no currency

Lines 79-84

Asked as: PO shows CAD; purchase order no currency; PO currency default; PO rate of one

When the purchase order linked to an expense has no currency record, the details show the PO currency code 'CAD', the symbol 'CAD' and a rate of 1. The PO currency icon and rate date are blank.
