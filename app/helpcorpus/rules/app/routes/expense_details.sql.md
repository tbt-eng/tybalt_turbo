<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/expense_details.sql","sha256":"56a7bcb9d3eb0f256b9c1f4c2ddfa6a046cb9286f4cffccd6dcff8db581dc7d4","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/expense_details.sql

## Expense attachment details come from the expense's document

Lines 11-21

Asked as: expense attachment missing; receipt file not showing; invoice number blank on expense; attachment details empty; no receipt attached to expense

The attachment file, its hash and the vendor invoice number, date and total come from the expense's attachment document (expense_documents). When the expense has no document, the file, hash, invoice number and date are blank, the invoice total is 0, and the attachment collection and record IDs are blank. Expenses that share one invoice are listed by a different endpoint.

## Missing attachment reason shows blank when none is given

Lines 14-14

Asked as: why no attachment reason; missing attachment reason blank; reason for missing receipt; attachment missing explanation

The expense details show a blank attachment missing reason (attachment_missing_reason) when none is recorded.

## Expense details show blanks and zeros for missing tax fields

Lines 22-27

Asked as: expense tax fields zero; no tax regime on expense; HST GST PST showing zero; tax details blank; expense has no taxes

When an expense has no tax regime, the details show it as blank, meaning no taxes are recorded (tax_regime). A missing subtotal, HST, GST or PST shows as 0.

## Expense details show CAD when the expense has no currency

Lines 44-55

Asked as: expense currency defaults to CAD; expense shows CAD instead; no currency on expense; wrong currency on expense; currency symbol missing expense

When an expense has no currency or Turbo finds no matching currency, the expense details show the code and symbol as CAD (currency_code, currency_symbol). The currency rate is 1. The currency icon and rate date are blank.

## Expense details show blank settlement fields until settled

Lines 45-47

Asked as: expense not settled total; settled amount zero; who settled my expense; settlement date blank; expense payment not settled

An expense that is not settled shows a settled total of 0 and a blank settler and settled date (settled_total, settler, settled).

## Expense details show the linked PO's details, blank without a PO

Lines 48-97

Asked as: expense linked purchase order details; PO info missing on expense; expense has no PO; PO total zero on expense; purchase order not showing on expense

When the expense has a purchase order, the details include the PO's number, vendor, job, division, category, description, payment type, branch, kind, total, currency and owner. When the expense has no PO, these fields are blank and the PO total is 0.

## Expense details show names as blank when records are missing

Lines 56-71

Asked as: blank job name on expense; client name missing expense; approver name blank; owner name not showing; vendor name empty on expense

The details show the job, client, category, kind, division, vendor, branch and people names (owner, approver, rejector, settler, creator, committer) as blank when the linked record is not found. People names join given name and surname.

## Expense details show CAD when the PO has no currency

Lines 90-95

Asked as: PO currency shows CAD; purchase order currency missing; PO currency symbol wrong; no currency on purchase order; PO rate blank

When the expense's purchase order has no currency or Turbo finds no matching currency, the details show the PO's currency code and symbol as CAD (po_currency_code, po_currency_symbol). The PO's currency rate is 1. The PO's icon and rate date are blank.

## Expense details return one expense by its ID

Lines 98-124

Asked as: open single expense by id; expense not loading by id; show one expense record; expense missing from lookup; expense details when joins missing

The query returns the single expense whose id matches the requested ID. It still returns the expense when joined records are missing.
