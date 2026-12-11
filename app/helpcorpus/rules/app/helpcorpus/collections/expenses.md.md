<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/expenses.md","sha256":"c23daf0c9be780ae38364777d6b3eb05407ebd681fd5f14c48bd40758661b4f5","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/expenses.md

## Who can list or view expense records

Lines 7-25

Asked as: see my expense; who can view expenses; expense not showing up; approver cannot see expense; list expense records

A person can list and view an expense if they are its owner (uid) or its creator. An approver (approver) can see it once it is submitted (submitted = true). A committer (the commit claim) can see it once it is approved (approved is not empty). A reporter (the report claim) can see it once it is committed (committed is not empty).

## Creating an expense: who may create and for whom

Lines 27-52

Asked as: add expense for someone else; book expense on behalf of; create expense for colleague; bookkeeper new expense; expense without purchase order

A signed-in person can create an expense for themselves (uid is their own id). A bookkeeper (the book_keeper claim) can also create one for another person, but only when the expense has a purchase order and its payment type is OnAccount or CorporateCreditCard. The creator field must be left unset or be the signed-in person.

## Creating an expense: blocked workflow and date fields

Lines 33-66

Asked as: set pay period date; backdate expense approval; fill in rejection fields; preset approved status; new expense already approved

A new expense cannot set the pay period ending (pay_period_ending). It also cannot set any rejection field (rejector, rejected, rejection_reason), approval field (approved, approver) or commit field (committed, committer, committed_week_ending).

## Vendor and category checks when creating an expense

Lines 68-76

Asked as: vendor not accepted on expense; inactive supplier error; category wrong for job; category does not match job; expense category rejected

A new expense with a vendor needs a vendor whose status is Active. A new expense with a category needs a job, and the category must belong to that job. The category can also be blank.

## Who can update an expense

Lines 82-90

Asked as: edit someone else's expense; change expense owner; modify expense through api; cannot update expense; change pay period on expense

Only the creator (creator) of an expense can update it through the API. An update cannot change the owner (uid), the creator or the pay period ending (pay_period_ending).

## Updates cannot change rejection, submission, approval or commit fields

Lines 92-107

Asked as: reject my own expense by editing; submit expense by editing; approve expense via update; commit expense by changing field; sneak approval into expense

An update can send the rejection, submitted, approval and commit fields only if it keeps their current values. So a person cannot reject, submit, approve or commit an expense by editing it directly.

## Vendor and category checks when updating an expense

Lines 109-119

Asked as: update expense vendor fails; changing job breaks category; category error after edit; edited expense supplier inactive; moving expense to new job

An updated expense with a vendor needs an Active vendor. A category must belong to the job in the update. If the update does not send a job, the category must belong to the expense's current job. The category can also be blank.

## Who can delete an expense

Lines 122-129

Asked as: remove expense; cancel submitted expense; cannot discard expense; undo expense entry; delete committed expense

Only the creator (creator) of an expense can delete it. The expense must not be submitted (submitted = false) and must not be committed (committed is empty).

## Expense field limits

Lines 133-158

Asked as: invalid date on expense; payment type not accepted; short rejection note error; card digits wrong; too many allowance meals

The date must look like YYYY-MM-DD. The payment type is one of OnAccount, Expense, CorporateCreditCard, Allowance, FuelCard, Mileage or PersonalReimbursement. The rejection reason needs at least 5 characters. The card's last 4 digits (cc_last_4_digits) must be exactly 4 digits. The allowance types are Lodging, Breakfast, Lunch and Dinner, in any combination of up to 4.
