<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/expense_vendor_invoice.go","sha256":"87c041d31150bbbc1462e512638932b1154b8b9af21805693f541b9a651025af","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/expense_vendor_invoice.go

## Invoice number up to 100 characters; vendor invoice inputs are not expense fields

Lines 20-28

Asked as: vendor invoice number field; invoice number length; where invoice number is stored; invoice number on expense

The expense write endpoints accept three extra inputs, the vendor invoice number, date and total (vendor_invoice_number, vendor_invoice_date, vendor_invoice_total). Turbo stores them on the expense's attached document, not on the expense itself. Turbo trims spaces from the number and date it reads.

## Blank invoice number means the expense is not treated as an invoice

Lines 39-41

Asked as: no invoice number; expense not treated as invoice; skip invoice checks; leave invoice number empty

Turbo treats the document as a vendor invoice only when the vendor invoice number is not empty. Without a number, no invoice checks on vendor, currency, uniqueness or total run.

## Invoice number matching ignores case, spaces and punctuation

Lines 51-61

Asked as: same invoice different spelling; invoice number with dashes; invoice number case; invoice number matching

Turbo reduces a vendor invoice number to lowercase letters and digits (vendor_invoice_number_key) to compare it. So "INV-0042", "inv 0042" and "INV0042" count as the same invoice. Leading zeros stay.

## Omitted invoice inputs keep their current value

Lines 74-96

Asked as: invoice number disappeared on edit; invoice details reset when saving; keep old invoice number; edit expense lost invoice date

When an expense request leaves out the invoice number, date or total, Turbo keeps the document's current value. Turbo trims spaces from the number and the date.

## Invoice total must be a number

Lines 87-94

Asked as: invoice total letters; invoice amount not accepted; total wont save; invoice total not a number

If the invoice total is not a number, Turbo refuses the expense with "Enter the invoice total as a number." A blank total counts as 0.

## Invoice number and date inputs accept lists and other values

Lines 98-112

Asked as: invoice number list; invoice date null; multiple invoice numbers; invoice date as text

Turbo reads the vendor invoice number and date as text. A missing value (null) becomes blank, and a list of values uses only its first entry. Any other kind of value is converted to text.

## Invoice total accepts blank or numeric text, otherwise refused

Lines 114-131

Asked as: blank invoice total; invoice amount text; invoice total refused; invoice amount error

A blank invoice total counts as 0. A value that is not a number is refused with the message "Enter the invoice total as a number."

## Invoice details checked and saved with the expense in one transaction

Lines 133-136

Asked as: invoice saved with expense; invoice details not saved; invoice check when saving; invoice failed to save with expense

Turbo applies the vendor invoice inputs and checks every vendor invoice rule after the expense's document is resolved. It does this in the same transaction as the expense save.

## Invoice details need an attached invoice

Lines 138-148

Asked as: invoice details without attachment; no receipt but invoice number; attach invoice first; invoice number without file

If an expense has no attached document and the request has an invoice number, date or a total other than 0, Turbo refuses with "Attach the invoice before entering its details." With no attachment and no details, Turbo does nothing.

## Who can change invoice details

Lines 165-171

Asked as: cannot edit someone elses invoice; invoice owned by another user; change invoice details permission; who can edit invoice

If another expense uses the same invoice document, only the person who uploaded it or a bookkeeper can change its details. Anyone else gets "Only the person who uploaded this invoice or a bookkeeper can change its details." Anyone can change them when no other expense uses the document. Turbo checks this only when the number, date or total changes. Totals are compared in whole cents.

## Invoice number must contain letters or digits

Lines 181-184

Asked as: invoice number only symbols; invoice number dashes only; invoice number no letters; invoice number invalid characters

An invoice number with no letters or digits, such as "---", is refused with "The invoice number must contain letters or digits."

## No invoice number clears the invoice details

Lines 191-196

Asked as: remove invoice details; clear invoice number; delete invoice number; wipe invoice details

If the invoice number is blank, Turbo records no invoice details on the document and clears any that were there. This is allowed on every payment type except OnAccount.

## Turbo records who last set invoice details

Lines 198-218

Asked as: who changed invoice details; invoice last edited by; invoice change log; who updated invoice

When the invoice details change, Turbo saves them on the document with the person who made the change (vendor_invoice_recorded_by) and the time. This is the last change only, not a history. If nothing changed, Turbo writes nothing.

## Bookkeeper can fill in blank invoice details

Lines 245-253

Asked as: old invoice missing details; bookkeeper fill invoice; add invoice details to old invoice; invoice details blank older upload

A bookkeeper can fill in an invoice that has no number, date or total, even when another expense on it is submitted. This covers older invoices uploaded before invoice details existed. Existing details stay locked for everyone.

## Only the uploader or a bookkeeper can change invoice details on a shared invoice

Lines 245-249

Asked as: shared invoice edit blocked; someone else's invoice; cannot change shared invoice; invoice used by other expenses

When other expenses use the same document, only the person who uploaded the invoice or a bookkeeper can change its details. Anyone else is refused with "Only the person who uploaded this invoice or a bookkeeper can change its details." When no other expense uses the document, anyone can change them.

## Invoice details lock after another expense is submitted

Lines 254-259

Asked as: invoice locked; cannot change invoice submitted; invoice frozen pending approval; invoice details locked by submitted expense

Invoice details cannot change while another expense on the same invoice is submitted and not rejected. Turbo refuses with "These invoice details cannot change: another expense on this invoice has been submitted for approval." A rejected expense does not lock them.

## Invoice number length limit

Lines 266-268

Asked as: invoice number too long; invoice number too many characters; long invoice reference

An invoice number over 100 characters is refused with "Keep the invoice number to 100 characters or fewer."

## Invoice date format

Lines 269-273

Asked as: invoice date wrong format; invalid invoice date; date not accepted invoice; invoice date rejected

The invoice date must be a valid date in YYYY-MM-DD form. Otherwise Turbo refuses with "Enter a valid invoice date."

## Invoice total cannot be negative

Lines 274-276

Asked as: negative invoice amount; credit invoice total; minus invoice total; invoice total below zero

A negative invoice total is refused with "The invoice total cannot be negative."

## Invoice details are all or nothing; required on-account

Lines 278-300

Asked as: on account needs invoice; invoice details required; missing invoice number on account; partial invoice details error

An on-account expense (payment type OnAccount) must have an invoice number, date and total. On other payment types the details are optional, but if you enter any one (number, date or a nonzero total), you must enter all three. A missing number gives "Enter the vendor's invoice number.", a missing date "Enter the invoice date." and a total of 0 or less "Enter the invoice total." The overall message is "An on-account expense needs its vendor invoice details." for on-account and "Enter the vendor invoice details." otherwise.

## Invoice vendor and currency come from the expense

Lines 307-311

Asked as: invoice vendor wrong; invoice currency not updating; fix vendor on invoice; invoice follows expense vendor

While the expense is the only one on the invoice document, or the document has no vendor, Turbo copies the expense's vendor and currency onto the invoice. Correcting the expense therefore corrects the invoice.

## Invoice needs a vendor

Lines 312-314

Asked as: no vendor on invoice; invoice missing supplier; pick vendor for invoice; vendor required invoice

If no vendor is set, Turbo refuses with "Select the vendor that issued this invoice."

## Expenses on a shared invoice must match its vendor and currency

Lines 315-328

Asked as: expense different vendor from invoice; currency differs from shared invoice; expense does not match invoice vendor; invoice vendor mismatch

Once an invoice is shared, every expense on it must use the invoice's vendor and currency. A different vendor gives "This invoice is from [vendor name]. Every expense on it must use that vendor." A different currency gives "Every expense on this invoice must use the invoice's currency."

## Duplicate vendor invoice refused

Lines 332-353

Asked as: invoice already entered; duplicate invoice; same invoice twice; invoice number already used

Turbo refuses a second invoice document with the same vendor and invoice number (compared ignoring case and punctuation). The message is "Invoice [number] from this vendor has already been entered". It adds "against PO [number]" and "by [name]" when known.

## Expenses cannot total more than the invoice

Lines 366-385

Asked as: expenses exceed invoice; over invoice amount; expenses more than invoice total; invoice total used up

The expenses on one invoice cannot together exceed the invoice total. Turbo compares in whole cents, so 16.26 + 0.01 matches a 16.27 invoice. Rejected expenses do not count. Otherwise Turbo refuses with "The expenses on this invoice would total X, more than the invoice total of Y." A total equal to the invoice is allowed.
