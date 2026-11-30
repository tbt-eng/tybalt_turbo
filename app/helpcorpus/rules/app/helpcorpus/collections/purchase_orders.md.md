<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/purchase_orders.md","sha256":"3b57fe63092289512c7a2feb2502897c8995319a5d853e4ecb51ce7086c9fa95","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/purchase_orders.md

## Who can list or view purchase orders

Lines 10-73

Asked as: can't see a PO; see other people's purchase orders; view cancelled PO; who can list POs; PO missing from list

Any signed-in person can list and view an Unapproved purchase order that has a PO number, is not a legacy manual entry and is not rejected. Any signed-in person can list and view an Active purchase order. Cancelled and Closed POs are visible only to the creator (uid), the approver, the second approver, the job's manager or alternate manager, or a person with the report claim. The list rule and the view rule are the same.

## Who sees other Unapproved purchase orders

Lines 23-31

Asked as: see unapproved PO without number; PO without number visible; legacy PO visibility; rejected PO who can see; second approver can't see PO

An Unapproved PO that has no PO number, is a legacy manual entry, or is rejected is visible only to its creator, its approver and its rejector. The priority second approver (priority_second_approver) can also see it, but only after the first approval (approved is set) and before the second approval is done.

## Super PO and admin see purchase orders in a group

Lines 32-38

Asked as: super PO group visibility; see POs in a group; admin sees group POs; PO group access; see all POs in group

A person with the super_po claim or the admin claim can list and view any purchase order that belongs to a PO group (po_group is not empty), whatever its status.

## Creating a purchase order: required starting state

Lines 79-91

Asked as: can't create PO; new PO fails; create purchase order error; PO status must be unapproved; enter PO number when creating

A signed-in person can create a PO only with status Unapproved. The request must not send a PO number (or must send it empty). It must not set legacy_manual_entry to true. The request may omit uid, but if it sends uid it must be the person's own id.

## Creating a purchase order: approval, rejection, cancel and close fields blocked

Lines 93-116

Asked as: set approver on new PO; create PO already approved; PO create error approved field; approve PO while creating; vendor inactive when creating PO

A create request must not set rejector, rejected, rejection_reason, approved, second_approver, second_approval, cancelled, canceller, closed, closer or closed_by_system. The check that the approver has the right claim and divisions is done in a hook, not in this rule. The check that the vendor is active is also done in a hook, to give better error messages.

## Category must belong to the job on create

Lines 118-123

Asked as: category wrong on new PO; category not on job; PO category error; category without job; pick category for PO

When a PO is created with a category, the category must belong to the job in the same request. A request with a category but no job is refused. A blank category is always accepted.

## Who can update a purchase order

Lines 129-140

Asked as: can't edit PO; change my purchase order; update PO refused; edit approved PO; someone else's PO edit

Only the creator (uid) can update a PO through the API. The PO must be Unapproved, have no second approval yet, and not be a legacy manual entry. The request must not change uid or set legacy_manual_entry to true.

## Update cannot change number, rejection, approval, cancel or close fields

Lines 142-164

Asked as: change PO number; edit rejection on PO; change approver after saving; PO number locked; edit approval fields

An update request may send po_number, rejector, rejected, rejection_reason, approved, second_approver, second_approval, cancelled, canceller, closed, closer or closed_by_system only if each value equals the stored value. So the creator cannot change them through the API.

## Category must match the job on update

Lines 169-176

Asked as: change category on PO; category update error; move PO to another job; new job category mismatch; edit PO category

On update, a new category must belong to the PO's job. If the request changes the job, the category must belong to the new job. A blank category is always accepted.

## Who can delete a purchase order

Lines 182-182

Asked as: delete my PO; remove purchase order; can't delete PO; PO has a number delete; cancel instead of delete PO

Only the creator can delete a PO through the API, and only while it is Unapproved and has no PO number. Once a PO has a number or another status, nobody can delete it through the API.

## Purchase order field limits

Lines 190-232

Asked as: PO number format wrong; invalid PO number; date format PO; rejection reason too short; scope of services too long

The PO number must look like 2611-0379, or 2611-0379-01 for a child PO. The first part starts with 1-9 and has 4 digits, then 4 digits, then an optional suffix from 01 to 99. The date and end date must be written YYYY-MM-DD. The rejection reason needs at least 5 characters. Scope of services allows at most 5000 characters.

## Purchase order allowed values

Lines 191-200

Asked as: PO status options; PO type values; payment type choices; frequency options PO; invalid PO status

A PO status is Unapproved, Active, Cancelled or Closed. A type is One-Time, Cumulative or Recurring. A frequency is Weekly, Biweekly or Monthly. A payment type is OnAccount, Expense or CorporateCreditCard.

## Purchase order attachment limits

Lines 201-201

Asked as: PO attachment too big; upload PO file; attach PDF to PO; wrong file type PO; second attachment PO

A PO takes one attachment of at most 5 MB (5242880 bytes). It must be a PDF, JPEG, PNG or HEIC file.

## Unique PO numbers and attachments

Lines 238-240

Asked as: duplicate PO number; PO number already used; same attachment twice; file already attached elsewhere; PO number taken

Two purchase orders cannot have the same PO number, unless the number is empty. Two purchase orders cannot have the same attachment hash (attachment_hash), unless it is empty. So the same attachment file cannot be used on two POs.
