<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/expenses_write_api.go","sha256":"90896c5c21fabdf9cdc5f7bb9c8336b2e9931bcab25cea1eb3f5feef10dbb939","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/expenses_write_api.go

## Only listed fields can be written on an expense

Lines 15-44

Asked as: field not allowed; unknown field on expense; which expense fields can I set; extra field in expense request

The expense endpoints accept only these fields: uid, date, division, description, total, payment_type, attachment, job, category, kind, allowance_types, distance, cc_last_4_digits, currency, settled_total, purchase_order, vendor and source_expense. They also accept the tax fields (tax_regime, subtotal, hst, gst, pst) and the vendor invoice fields (vendor_invoice_number, vendor_invoice_date, vendor_invoice_total).

## Creating an expense needs a signed-in user

Lines 47-59

Asked as: add expense logged out; new expense unauthorized; create expense not signed in; expense creation error unauthorized

The create-expense endpoint refuses a request with no signed-in user and answers "unauthorized". The same endpoint then starts a new record in the expenses collection and saves it from the request.

## Only signed-in users can create or update expenses through the API

Lines 48-50

Asked as: api expense unauthorized; expense api login required; can't save expense via api; unauthorized expense api call

The expense create and update endpoints refuse a request with no signed-in user. The error message is "unauthorized".

## Updating an expense needs a signed-in user

Lines 63-66

Asked as: edit expense unauthorized; update expense signed out; can't edit expense logged out; expense change unauthorized

The update-expense endpoint refuses a request with no signed-in user and answers "unauthorized". It checks this before it looks for the expense.

## Updating an expense needs an id of an existing expense

Lines 68-76

Asked as: missing expense id; expense not found; can't find expense to update; update expense no id

The update endpoint refuses a request with no expense id, with the message "missing expense id". It refuses an id that matches no expense, with the message "expense not found".

## Update loads the expense and saves the request on it

Lines 73-78

Asked as: edit saves over expense; changes go to existing expense; updating expense overwrites data; edited expense saved same record

After Turbo finds the existing expense, it saves the request data onto that expense with the same save path as create.

## Field check runs before the expense is processed

Lines 83-99

Asked as: failed to read request; failed to read expense data; expense data unreadable; request can't be read

Turbo checks the fields of the request before it runs the expense checks or saves. A field that is not allowed stops the save with no change to the expense. If Turbo cannot read the request or its expense data, it answers "failed to read request" or "failed to read expense data".

## Expense checks run before the save, inside one transaction

Lines 101-119

Asked as: expense checks before saving; expense processing order; checks run before expense save; expense transaction checks first

Turbo runs the expense processing (hooks.ProcessExpense) first, and then submits the record form. This happens inside one transaction, so the processing and the save succeed or fail together.

## Expense save runs checks and saves in one transaction

Lines 106-126

Asked as: expense not saved after error; failed save removes uploads; expense save rolled back; leftover documents after failed expense

Turbo runs the expense checks (hooks.ProcessExpense) and then saves the expense, all in one transaction. If either step fails, Turbo saves nothing. It also cleans up the document files uploaded in that request (CleanupExpenseDocumentUploads).

## Expense save errors come back as a message

Lines 123-187

Asked as: failed to save expense; why expense save failed; expense validation error details; expense rule error message

When a check fails with a rule error, Turbo returns that error's message and details. Other validation failures return "failed to save expense" with the details of the invalid fields. When the save succeeds, Turbo returns the saved expense.

## Expense attachments upload as multipart files

Lines 139-151

Asked as: attach file to expense; expense attachment upload; file not attached to expense; multipart expense attachment

When a request is multipart/form-data, Turbo takes the uploaded files in the "attachment" field as the expense's attachments. If the request has no files, Turbo leaves the attachment data from the request body unchanged.

## Expense write refuses fields that are not editable

Lines 156-173

Asked as: expense field is not editable; field not editable this endpoint; not_editable expense error; can't edit this expense field

If a request has any field outside the allowed list, Turbo refuses the whole save. The message is "expense field is not editable through this endpoint". The error on that field says "field is not editable through this endpoint" (code not_editable). Turbo checks this before it runs the expense checks or saves anything.
