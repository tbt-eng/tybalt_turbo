<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/expenses.go","sha256":"ddd9afd97b9a1c0ceff7c54f9da6a0f512f0c129ba62575e396e39a67d09e9b6","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/expenses.go

## Expense must have an owner

Lines 27-38

Asked as: expense has no owner; no uid provided; expense missing owner; save refused owner missing

When Turbo cleans an expense, it refuses the save if the expense has no uid (the owner). The error is "no uid provided in for expense record".

## Expense without a PO gets its kind from the job

Lines 53-57

Asked as: why is expense kind wrong; kind changed automatically; cannot pick expense kind; capital or project kind

An expense with no purchase order gets its kind (kind) set by Turbo. The kind depends on whether the expense has a job: Capital with no job, Project with a job. The code uses utilities.DefaultExpenditureKindIDForJob for this. The user cannot choose the kind.

## Bookkeeper-created expense is approved by its creator

Lines 59-64

Asked as: bookkeeper expense approver; approver must have book_keeper; creator is required; bookkeeper creates expense for someone

When a bookkeeper creates an expense for another person, Turbo sets the approver (approver) to the creator. The creator must hold the book_keeper claim, or Turbo refuses with 'the approver must have the book_keeper claim'. The creator must be present, or Turbo says 'creator is required'.

## Saving a draft clears reassigned_from

Lines 68-71

Asked as: draft lost reassigned; reassigned from cleared; saving draft removed cover; draft reassignment reset

Each time Turbo saves a draft expense, it clears reassigned_from. Only the submit route sets it, when a blocked manager's cover receives the expense.

## Expense with a PO takes branch and currency from the PO

Lines 73-108

Asked as: purchase order branch missing; expense takes PO currency; referenced purchase order not found; PO has no branch

An expense linked to a PO gets the PO's branch and currency. Turbo refuses with 'referenced purchase order not found' when the PO cannot be found. Turbo refuses with 'referenced purchase order is missing a branch' when the PO has no branch.

## Expense without a PO takes branch from job or default branch

Lines 109-158

Asked as: expense branch wrong; job missing branch; default branch not set; admin profile branch error

An expense with no PO but with a job takes the job's branch. Turbo refuses with 'referenced job not found' or 'referenced job is missing a branch' if the job is missing or has no branch. An expense with no job takes the owner's default branch from the admin profile. Turbo refuses with 'your admin_profiles record is missing a default_branch' when none is set, and with 'error looking up admin profile' when the profile is missing.

## Mileage expense needs valid personal vehicle insurance

Lines 166-221

Asked as: mileage insurance expired; vehicle insurance expiry; cannot claim mileage insurance; insurance date invalid mileage

Turbo refuses a mileage expense when the owner's personal_vehicle_insurance_expiry is empty: 'cannot submit mileage expense: personal vehicle insurance expiry must be updated with a valid date'. It refuses when the expense date is after the expiry date: 'cannot submit mileage expense: personal vehicle insurance expired on <date>'. An expense dated on the expiry day is accepted.

## Expense rate record failure blocks mileage expense

Lines 223-235

Asked as: mileage rate error; expense rate record failed; cannot load mileage rate; rate record loading error

For a Mileage expense, Turbo loads the expense rate record (GetExpenseRateRecord) after the insurance check. If it cannot load the record, the save fails with 'error loading expense rate record'.

## Mileage distance must be a whole number

Lines 237-252

Asked as: mileage decimal distance; distance not whole number; fractional miles refused; mileage kilometres decimal

Turbo refuses a mileage expense when the distance is not an integer: 'distance must be an integer for mileage expenses'.

## Mileage total is calculated and vendor cleared

Lines 254-282

Asked as: mileage amount wrong; mileage total calculated; vendor disappeared mileage; mileage recalculated at commit

Turbo calculates the total of a mileage expense from the distance and the expense rate record (CalculateMileageTotal), and clears the vendor. At commit, Turbo recalculates the mileage using the year's committed mileage.

## Personal reimbursement needs permission on the profile

Lines 284-308

Asked as: cannot claim personal reimbursement; personal reimbursement disabled; reimbursement not allowed profile; enable personal reimbursement

Turbo refuses a PersonalReimbursement expense unless the owner's admin profile has allow_personal_reimbursement turned on: 'cannot submit personal reimbursement expense: personal reimbursement is not enabled for your profile'.

## Allowance total and description are calculated

Lines 310-346

Asked as: allowance total wrong; breakfast lunch dinner allowance; allowance description changed; allowance vendor cleared

For an Allowance expense, Turbo sets the total to the sum of the rates of the chosen allowance types (Breakfast, Lunch, Dinner, Lodging) from the expense rate record. It sets the description to 'Allowance for ' followed by the types joined by commas. It clears the vendor.

## Home currency for non-PO allowance, fuel card, mileage and reimbursement

Lines 357-366

Asked as: wrong currency allowance; fuel card currency home; mileage currency forced; blank currency expense

An expense with no PO and payment type Allowance, FuelCard, Mileage or PersonalReimbursement gets the home currency. An expense with a blank currency also gets the home currency.

## Expense currency must exist and have a rate

Lines 368-389

Asked as: currency not found expense; no exchange rate foreign; foreign currency refused; currency missing rate

Turbo refuses an expense when its currency is not found ('referenced currency not found'). It also refuses a foreign currency with no positive exchange rate: 'selected foreign currency is missing an exchange rate'.

## Settlement fields reset on every save

Lines 391-402

Asked as: settled total reset; settler cleared on save; settled amount zero; expense settlement reset

On save, Turbo clears the settler and the settled date. For a home currency expense, it sets settled_total equal to the total. For a foreign currency expense with a payment type other than Expense, it sets settled_total to 0. For a foreign currency expense of type Expense, settled_total stays as it is.

## Expense approver is the owner's manager by default

Lines 406-474

Asked as: wrong approver expense; manager not active approver; approver missing tapr; no profile manager expense

When a person saves an expense, Turbo sets its approver to the manager on the owner's profile. Turbo refuses with 'your manager must be an active user to create expenses' when that manager is not an active user. Turbo refuses with 'the approver must have the tapr claim' when the manager lacks the tapr claim. Turbo also refuses when the owner has no profile.

## Bookkeeper creating an expense for another person

Lines 509-577

Asked as: bookkeeper charge other person; create expense for PO owner; OnAccount corporate card bookkeeper; bookkeeper own PO refused

A bookkeeper may create an expense for the owner of a PO, with these rules. A PO is required ('purchase order is required for bookkeeper-created expenses'). The creator must hold the book_keeper claim. The PO must be Active, have a po_number and have an owner. The PO must not be the creator's own ('same-user purchase orders must use the regular expense flow'). The expense uid must match the PO owner. The payment type must be OnAccount or CorporateCreditCard ('bookkeeper-created expenses must be OnAccount or CorporateCreditCard').

## Bookkeeper expense needs a purchase order

Lines 509-518

Asked as: expense for another user; bookkeeper needs PO; create expense on behalf; no PO for other person

When a person creates an expense for another user (the bookkeeper path), a purchase order is required. Without one, Turbo refuses with 'purchase order is required for bookkeeper-created expenses'.

## Expense saving requires sign-in

Lines 589-600

Asked as: cannot save expense signed out; expense save not logged in; authentication required expense; session missing save

Turbo refuses to save an expense when nobody is signed in: 'authentication is required'.

## Expense PO must exist

Lines 606-621

Asked as: expense PO not found; linked order missing; purchase order gone expense; PO reference broken

Turbo refuses an expense whose linked purchase order is not found: 'purchase order not found'.

## Only the creator can edit an expense, and uid and creator are fixed

Lines 626-695

Asked as: cannot edit someone else's expense; change expense owner; uid locked expense; creator changed refused

On creation, Turbo sets the creator to the signed-in person. A person may create an expense for another uid only as a bookkeeper. On update, only the creator may edit: 'only the creator can edit this expense'. Turbo refuses a change of uid ('uid cannot be changed') or of creator ('creator cannot be changed').

## Submitted expenses cannot be edited

Lines 697-723

Asked as: cannot change submitted expense; edit submitted expense; recall expense to edit; locked after submit

Turbo refuses to edit an expense that is already submitted, or one saved as submitted: 'cannot edit submitted expense'. The person must recall it first.

## Expense division must be active

Lines 730-737

Asked as: division inactive expense; branch access expense denied; cannot use branch expense; inactive division error

Turbo checks that the division of an expense is active (EnsureActiveDivision) and that the signed-in person may use the expense's branch (EnsureUserCanUseRecordBranch).

## Explicit attachment removal

Lines 778-784

Asked as: remove receipt attachment; delete expense attachment; clear receipt file; attachment removal empty

An empty attachment value removes the attachment document, but only when no file is uploaded and no source_expense is set.

## Expense kind comes from its PO

Lines 802-807

Asked as: expense kind from PO; kind follows purchase order; cannot change kind PO; PO kind applied

When an expense has a PO, Turbo sets its kind from the PO's kind, normalized by whether the PO has a job. The user cannot change it.

## Expense PO must be Active

Lines 809-814

Asked as: PO not active expense; purchase order closed; PO inactive can't attach; expense PO must be live

Turbo refuses an expense whose PO is not Active: 'purchase order must be active'.

## Cumulative PO total excludes this expense's stored total

Lines 822-846

Asked as: cumulative PO total wrong; PO total double counted; cumulative purchase order limit; PO sum old expense

For a Cumulative PO, Turbo adds up the totals of the other expenses on the PO, and passes the sum to validation. On an update, it leaves out this expense's stored total, so the old total is not counted twice.

## Attachment document is server-managed

Lines 863-871

Asked as: attachment ignored on save; client attachment dropped; missing reason attachment cleared; attachment server controlled

Turbo ignores a client-supplied attachment_document and attachment_missing_reason. On a new expense, or when the attachment is removed on purpose, it clears both. On other updates it keeps the stored values.

## Attachment handling by payment type and intent

Lines 892-913

Asked as: receipt not needed payment type; attachment kept on update; upload receipt expense; attachment cleared payment type

For payment types that skip attachments, Turbo clears the document and the missing reason. Removing the attachment on purpose clears both. A new file or a source_expense links a document. With no attachment input, an update keeps the original document and a new expense gets none.
