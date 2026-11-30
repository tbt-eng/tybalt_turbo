<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/purchaseOrderTemplate.ts","sha256":"7eeba77bef0395109363426524dbe6e173ed091c854a2517c17dc6ce57808357","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/purchaseOrderTemplate.ts

## New blank purchase order starts with these defaults

Lines 12-34

Asked as: new blank purchase order; default values for new PO; what fields does a new PO start with; PO starts as unapproved; new PO default status and type

A new purchase order starts with status Unapproved and type One-Time. Its date is today's local date and its frequency is Weekly. Its payment type is On Account (OnAccount). Its total and approval total (approval_total_home) are 0, and "covered within project budget" is false. The PO number, end date, division, description, Scope of Services, currency, vendor, job, category and kind are empty.

## Creating a purchase order from a template copies these fields

Lines 36-59

Asked as: create PO from template; copy template into purchase order; fields copied from template; template not copying over; using a template for a new PO

When a purchase order is made from a template, Turbo copies the type, date, end date, frequency, division, description, Scope of Services, total, currency, "covered within project budget", payment type, vendor, job, category, kind and branch from the template. A field that the template lacks gets the blank default. The default for branch is empty.

## Template copy does not carry over PO number, status, approvers, parent or attachment

Lines 39-64

Asked as: template PO missing approver; approver not copied from template; PO number not copied from template; why is the PO number blank; template attachment didn't copy

A purchase order made from a template does not copy the template's PO number, status, uid, approval total (approval_total_home), parent PO (parent_po), approver, second approver (priority_second_approver) or attachment. The new PO has the blank defaults for the first four: no PO number, status Unapproved, no uid and an approval total of 0. Parent PO, approver, second approver and attachment are set to empty.

## Template copy keeps the template's date instead of today's date

Lines 44-44

Asked as: template PO wrong date; PO date from template; date changed when using template; PO shows old date from template; template date instead of today

When the template has a date, the new purchase order uses that date and not today's date. Only a template without a date gets today's local date.
