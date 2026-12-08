<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/expenses.md","sha256":"ce3fa3303ac3df1793e637b750fef17a4eda93eb1e6839de5df28bd49148dc94","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/expenses.md

## Who can list or view an expense

Lines 7-25

Asked as: who can see my expense; view expense permissions; can my manager see this expense; expense not showing in list

A person can list and view an expense when they are its owner (uid) or its creator. The expense's approver can also see it once it is submitted (submitted = true). A committer (the commit claim) can see it once it is approved (approved is not blank). A person with the report claim can see it once it is committed (committed is not blank).

## Who can create an expense

Lines 27-37

Asked as: add a new expense; submit a receipt; how do I make an expense; create expense for myself

A signed-in person can create an expense for themselves (uid = their own id). The creator field may be left unset or set to the person's own id. Creating an expense does not let the request set the pay period ending (pay_period_ending).

## Bookkeeper creates expense on behalf of another person

Lines 39-52

Asked as: bookkeeper add expense for someone; enter expense for another employee; purchase order payment type refused; book expense on behalf of staff

A bookkeeper (the book_keeper claim) can create an expense for another person (uid is not their own id) only if the expense has a purchase order (purchase_order). The payment type (payment_type) must then be OnAccount or CorporateCreditCard. Any other payment type is refused.

## New expense cannot carry rejection, approval or commit data

Lines 54-66

Asked as: set approver when creating expense; new expense already approved; preset rejection on expense; expense comes in pre-approved

A create request must not set any rejection fields (rejector, rejected, rejection_reason). It must not set approval fields (approved, approver). It must not set commit fields (committed, committer, committed_week_ending).

## Expense vendor must be active

Lines 68-69

Asked as: vendor not accepted on expense; inactive supplier on expense; can't pick this vendor; vendor blocked for expenses

When a create or update request sets a vendor, the vendor's status must be Active. A blank vendor is allowed.

## Expense category must belong to the job on create

Lines 71-76

Asked as: category not working on expense; wrong category for job; expense category missing; category doesn't match job

On create, a category is accepted only if it belongs to the job in the same request. Otherwise the category must be blank.

## Who can update an expense

Lines 79-90

Asked as: edit someone else's expense; change expense owner; cannot modify expense through API; change pay period on expense

Only the expense's creator can update it through the API. A request must not change the owner (uid), the creator or the pay period ending (pay_period_ending).

## Update cannot change rejection, submitted, approval or commit fields

Lines 92-107

Asked as: change expense status by hand; edit submitted expense; modify approval on expense; update rejected expense fields

An update request can send these fields only with the value already on the record: rejector, rejected, rejection_reason, submitted, approved, approver, committed, committer and committed_week_ending. So an update cannot change them. Turbo's own server code can still change them.

## Expense category must match job on update

Lines 112-119

Asked as: change job and category on expense; category stuck after job change; editing expense job category error; update expense category

On update, a category is accepted if it belongs to the job. That job is the new job when the request changes it, and the record's current job when it does not. Otherwise the category must be blank.

## Who can delete an expense

Lines 122-129

Asked as: remove an expense; cannot delete expense; delete submitted expense; expense delete button missing

Only the creator of an expense can delete it. The expense must not be submitted (submitted = false) and must not be committed (committed is blank).

## Expense field limits

Lines 133-175

Asked as: wrong date format on expense; card digits rejected; rejection note too short; invalid payment type expense

The expense date (date) must look like YYYY-MM-DD. The card's last four digits (cc_last_4_digits) must be exactly 4 digits. A rejection reason (rejection_reason) must have at least 5 characters. The payment type must be one of OnAccount, Expense, CorporateCreditCard, Allowance, FuelCard, Mileage or PersonalReimbursement. The tax regime (tax_regime) must be HST, GST_PST or NO_CAD_TAX. Allowance types can be any of Lodging, Breakfast, Lunch and Dinner.
