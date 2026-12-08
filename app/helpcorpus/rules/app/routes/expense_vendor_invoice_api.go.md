<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/expense_vendor_invoice_api.go","sha256":"54ab09743690ee452c016593d6d8b04aedab9f0975dd555d3c6e1dac1d929062","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/expense_vendor_invoice_api.go

## Vendor invoice part shows its tax regime and taxes

Lines 16-31

Asked as: tax regime on invoice part; HST GST PST on expense; tax shows as zero; no taxes recorded

Each expense listed on a vendor invoice shows its tax regime (tax_regime), HST, GST and PST. An empty tax regime means no taxes are recorded for that expense. Missing tax amounts show as 0.

## Only some invoice parts can be opened

Lines 32-34

Asked as: can't open invoice part; link missing on expense; cannot click expense on invoice; why no link to expense

Each expense on the invoice has a can-open flag (can_open). It is true when the viewer can see that expense under the normal expense visibility rule. It is also true for an admin (the admin claim) when the expense is committed. Other parts appear in the list without a link.

## Allocated taxes count only expenses with a tax regime

Lines 46-54

Asked as: tax totals don't match invoice; untaxed parts; allocated tax wrong; expense with no tax

Turbo adds HST, GST and PST across the non-rejected expenses that have a tax regime. An expense with no tax regime adds nothing to the tax sums. Turbo counts it in untaxed parts (untaxed_parts) instead, so staff can compare the sums with the tax printed on the invoice. Its total still counts toward the allocated amount.

## Vendor invoice view lists all expenses sharing the invoice

Lines 56-93

Asked as: all expenses on same invoice; other parts of invoice; list of invoice lines; see every expense on invoice

The vendor invoice view shows the invoice number, date, total, currency code, who recorded it and when. It lists every expense on the same invoice document, ordered by date and then creation time. Each part shows its PO number, date, total, the person it is for, who entered it, status dates, and taxes (HST, GST, PST).

## Vendor invoice view shows the invoice's recorded details

Lines 56-68

Asked as: invoice number missing; who recorded the invoice; invoice total is zero; invoice details blank

The vendor invoice view gives the invoice's number, date, total, currency code, the name of the person who recorded it and when it was recorded. Missing values come back as empty text, or 0 for the total (vendor_invoice_total).

## Invoice parts are listed oldest date first

Lines 71-93

Asked as: order of expenses on invoice; sort invoice parts by date; PO number blank on part; which parts are rejected

The expenses on a vendor invoice are listed by expense date, then by the time they were created. Each shows its PO number (blank if no PO), who it is for, who entered it, and its submitted, approved, committed and rejected status.

## Admins can open committed expenses on an invoice

Lines 86-86

Asked as: admin cannot open expense; admin view committed expense; manager can't open invoice part; admin access to invoice part

An admin (the admin claim) can open a part when the expense is committed, even if the normal expense visibility rule would not let them. Other viewers can open a part only when the normal expense visibility rule passes (expenseVisibilityPredicate).

## Vendor invoice lookup by expense needs sign-in

Lines 99-102

Asked as: invoice not loading logged out; view invoice while signed out; session expired invoice error; invoice behind expense login

Turbo refuses the request to view the vendor invoice behind an expense when the person is not signed in. The message is "unauthorized".

## Who can view an expense's vendor invoice

Lines 103-122

Asked as: cannot see invoice for expense; view invoice from expense; expense not found invoice; who can open the invoice

Turbo shows the vendor invoice behind an expense only to a person who can see that expense, using the same visibility rule as the expense list and details. An admin (the admin claim) can also view it when the expense is committed. Otherwise Turbo says "expense not found or not authorized".

## Missing invoice or expense lookup fails with not-found message

Lines 117-122

Asked as: expense not found error; can't find expense; no permission to see expense; expense not authorized message

If the expense does not exist, or the viewer may not see it, Turbo refuses with "expense not found or not authorized".

## Expense with no invoice document returns empty invoice

Lines 123-125

Asked as: expense has no invoice file; no attachment on expense; empty invoice showing; missing invoice document

When the expense has no attached invoice document (attachment_document), Turbo returns an empty vendor invoice with no parts. It does not give an error.

## Allocated totals skip rejected expenses

Lines 147-161

Asked as: allocated total wrong; rejected expense in total; invoice total off; allocated amount mismatch

Turbo adds up the allocated amount (allocated) from the totals of the expenses on the invoice, in cents. It leaves out rejected expenses. The sums are not limited to the expenses the viewer can open.

## Allocated amounts are summed in cents

Lines 147-164

Asked as: rounding error invoice total; cents rounding allocated; penny difference allocated; total off by cents

Turbo adds each part's total, HST, GST and PST in whole cents, then divides by 100. This avoids rounding drift in the allocated total and allocated taxes.

## Allocated taxes calculation

Lines 148-164

Asked as: allocated HST wrong; allocated GST PST sums; tax sum excludes expense; tax totals incorrect

The allocated HST, GST and PST sums skip rejected expenses and expenses with no tax regime. Each sum is converted to cents and divided by 100.

## File hash invoice lookup needs sign-in

Lines 176-178

Asked as: upload invoice lookup failed; search invoice by file; check if file already uploaded; file hash search signed out

Turbo refuses the lookup of an uploaded invoice by file hash when the person is not signed in. The message is "unauthorized".

## Bookkeeper file hash lookup refusal message

Lines 176-185

Asked as: book keeper claim message; why can't I check file; bookkeeper access error; unauthorized file lookup

A viewer without the bookkeeper claim (book_keeper) gets the message "book_keeper claim required". A signed-out viewer gets "unauthorized".

## Only bookkeepers can look up an invoice by file hash

Lines 179-185

Asked as: who can search uploaded invoice; bookkeeper only invoice search; duplicate invoice check permission; need bookkeeper rights

Only a bookkeeper (the book_keeper claim) can look up an already uploaded invoice by its file hash. Anyone else gets "book_keeper claim required".

## File hash lookup finds invoice already used on an expense

Lines 196-205

Asked as: invoice already entered; duplicate uploaded invoice; prefill invoice from file; invoice already on expense

Turbo finds the invoice document with the given SHA-256 file hash, only if at least one expense uses it. The expense editor uses the result to show and prefill the invoice before a bookkeeper saves another expense on it. When the file is new or on no expense, Turbo returns an empty invoice, not an error.

## File hash lookup ignores documents with no expenses

Lines 199-205

Asked as: uploaded file not matched; file not linked to expense; no match for uploaded invoice; empty invoice on upload

The file hash lookup matches only an uploaded file (by attachment_hash) that at least one expense uses. If no match exists, Turbo returns an empty invoice with no parts and no error.

## File hash lookup returns full invoice with all parts

Lines 206-210

Asked as: same file other expenses; all invoice parts from upload; full invoice from file; see other parts after upload

When the file hash matches, Turbo returns the same invoice view as the expense lookup, with every expense on the invoice. The viewer's expense visibility decides which parts they can open.
