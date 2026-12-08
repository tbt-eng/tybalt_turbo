<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/expenses.go","sha256":"e2693d62bee2ee2f3632e958e258f71fc86288b7930d7f6f4d4454cde7edba3e","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/expenses.go

## Expense needs a uid when it is cleaned

Lines 27-38

Asked as: no uid on expense; expense has no user; uid missing error; expense without user

Turbo refuses to clean an expense that has no uid (the user). The error is "no uid provided in for expense record" on field uid (code not_provided).

## Expense without a PO defaults to capital or project kind

Lines 53-57

Asked as: which kind for expense without PO; project or capital expense; expense kind no PO; why capital expense kind

When an expense has no purchase order, Turbo sets its kind by whether it has a job. With a job the kind is project, and without a job it is capital. This comes from DefaultExpenditureKindIDForJob.

## Bookkeeper-created expense is approved by its creator

Lines 59-64

Asked as: bookkeeper expense approver; who approves expense I made for someone; creator approves colleague expense; expense for colleague approval

When a bookkeeper creates an expense for another person, Turbo sets the creator as the approver. The creator must have the book_keeper claim, or Turbo refuses with "the approver must have the book_keeper claim". Turbo refuses if no creator is given ("creator is required").

## Expense with a PO takes branch and currency from the PO

Lines 69-104

Asked as: expense takes PO currency; PO branch copied to expense; currency from purchase order; expense currency from PO

When an expense has a purchase order, Turbo copies the PO's branch and currency onto the expense. Turbo refuses if the PO is not found ("referenced purchase order not found"). Turbo refuses if the PO has no branch ("referenced purchase order is missing a branch").

## Expense kind and PO checks on missing PO or branch

Lines 69-102

Asked as: purchase order not found error; PO has no branch; PO missing branch; expense PO branch error

When an expense links a purchase order, Turbo refuses with 'referenced purchase order not found' if the PO cannot be loaded. It refuses with 'referenced purchase order is missing a branch' if the PO has no branch.

## Expense without a PO takes branch from job or default branch

Lines 105-154

Asked as: which branch for expense; expense branch from job; default branch missing expense; expense branch no job

Without a PO, an expense with a job takes the job's branch. Turbo refuses if the job is not found ("referenced job not found") or has no branch ("referenced job is missing a branch"). An expense with no job takes the default branch (default_branch) from the user's admin profile. Turbo refuses if the profile is missing or has no default branch ("your admin_profiles record is missing a default_branch").

## Job on expense must exist and have a branch

Lines 107-129

Asked as: job not found on expense; job has no branch; expense job error; job branch missing

When an expense has no PO but has a job, Turbo refuses with 'referenced job not found' if the job is missing. It refuses with 'referenced job is missing a branch' if the job has no branch.

## Default branch required for expense without PO or job

Lines 130-153

Asked as: no PO no job branch; admin profile missing default branch; error looking up admin profile; expense default branch missing

When an expense has neither a PO nor a job, Turbo uses the submitter's default branch from their admin profile. If the admin profile is missing, Turbo refuses with 'error looking up admin profile'. If the profile has no default branch, Turbo refuses with 'your admin_profiles record is missing a default_branch'.

## Mileage expense needs valid personal vehicle insurance

Lines 162-217

Asked as: mileage insurance expired; car insurance expired mileage; can't submit mileage claim; mileage insurance date missing

For a mileage expense, the user's admin profile must have a personal vehicle insurance expiry date. If it is blank, Turbo refuses with "cannot submit mileage expense: personal vehicle insurance expiry must be updated with a valid date". If the expense date is after the expiry date, Turbo refuses with "cannot submit mileage expense: personal vehicle insurance expired on <date>". An expense dated on the expiry day is allowed.

## Mileage insurance date compared inclusively

Lines 176-217

Asked as: insurance expires today mileage; mileage on insurance expiry date; mileage expiry day allowed; insurance expiry date blank

A mileage expense is refused with 'cannot submit mileage expense: personal vehicle insurance expired on <date>' only when the expense date is after the expiry date. An expense dated on the expiry day passes. Turbo refuses a missing expiry date with 'cannot submit mileage expense: personal vehicle insurance expiry must be updated with a valid date'.

## Mileage distance must be a whole number and sets the total

Lines 219-278

Asked as: mileage decimal distance; distance not whole number; mileage distance error; mileage total calculation

For a mileage expense, the distance must be an integer. Otherwise Turbo refuses with "distance must be an integer for mileage expenses". Turbo calculates the total (total) from the distance and the expense rate record, and clears the vendor. Turbo recalculates the total at commit using the year's committed mileage.

## Mileage expense clears the vendor

Lines 250-271

Asked as: mileage vendor removed; vendor blank on mileage; mileage total at commit; mileage vendor cleared

For a mileage expense, Turbo sets the total from the distance and the expense rate record (calculated by CalculateMileageTotal). It also clears the vendor. Turbo recalculates the mileage total at commit using the year's committed mileage.

## Personal reimbursement needs profile permission

Lines 280-304

Asked as: cannot submit personal reimbursement; reimbursement not allowed; personal reimbursement disabled; can't claim reimbursement

A personal reimbursement expense is allowed only if the user's admin profile has allow_personal_reimbursement turned on. Otherwise Turbo refuses with "cannot submit personal reimbursement expense: personal reimbursement is not enabled for your profile".

## Personal reimbursement refusal message

Lines 293-304

Asked as: personal reimbursement error message; allow personal reimbursement off; reimbursement not enabled message; can't submit reimbursement

If the admin profile does not allow personal reimbursement (allow_personal_reimbursement), Turbo refuses with 'cannot submit personal reimbursement expense: personal reimbursement is not enabled for your profile'.

## Allowance total is the sum of selected meal and lodging rates

Lines 306-343

Asked as: allowance total wrong; meal allowance amount; breakfast lunch dinner total; lodging allowance total

For an allowance expense, Turbo sets the total to the sum of the expense rates for each selected allowance type (Breakfast, Lunch, Dinner, Lodging). Turbo sets the description to "Allowance for " followed by the types, and clears the vendor.

## Allowance sets description and clears vendor

Lines 334-343

Asked as: allowance description wrong; allowance label text; allowance vendor cleared; allowance types description

For an allowance expense, Turbo sets the description to 'Allowance for ' followed by the selected allowance types joined by commas. It also clears the vendor and sets the total from the rates.

## Some payment types always use home currency without a PO

Lines 353-362

Asked as: fuel card currency; mileage currency home; allowance currency wrong; payment type currency without PO

Without a PO, expenses paid by Allowance, FuelCard, Mileage or PersonalReimbursement get the home currency. If the currency is still blank and a home currency exists, Turbo uses the home currency.

## Missing home currency or expense currency fallback

Lines 360-362

Asked as: expense currency blank; no currency on expense; currency defaults to home; empty currency expense

If an expense has no currency and a home currency exists, Turbo sets the currency to the home currency.

## Foreign currency must exist and have an exchange rate

Lines 364-385

Asked as: currency not found expense; no exchange rate foreign; foreign currency missing rate; exchange rate error expense

Turbo refuses an expense whose currency is not found ("referenced currency not found"). Turbo refuses a foreign currency with no positive exchange rate ("selected foreign currency is missing an exchange rate").

## Settlement fields are reset on every save

Lines 387-398

Asked as: settled total reset; settler cleared on save; settled date cleared; settled total changed

For a home-currency expense, Turbo sets the settled total (settled_total) equal to the total and clears the settler and settled date. For a foreign-currency expense paid as a regular Expense, Turbo clears the settler and settled date and leaves the settled total unchanged. For any other foreign-currency payment type, Turbo sets the settled total to 0 and clears the settler and settled date.

## Expense approver is the submitter's manager

Lines 402-470

Asked as: who is my approver; manager not active expense; manager tapr claim error; no profile found for uid

For a normal expense, Turbo sets the approver (approver) to the manager on the submitter's profile. Turbo refuses if no profile exists for the user ("no profile found for uid"). Turbo refuses with "your manager must be an active user to create expenses" if the manager is not active. Turbo refuses with "the approver must have the tapr claim" if the manager lacks the tapr claim.

## Bookkeeper approver check when creator approves expense

Lines 472-503

Asked as: creator is required; bookkeeper approver claim; creator missing book keeper; approver book keeper error

When a bookkeeper creates an expense for someone else, Turbo checks the creator before it sets them as approver. If the creator is empty, Turbo refuses with 'creator is required'. If the creator lacks the bookkeeper claim (book_keeper), Turbo refuses with 'the approver must have the book_keeper claim'.

## Bookkeeper can create an expense on behalf of a PO owner

Lines 505-573

Asked as: bookkeeper expense for PO owner; create expense for another user; on account bookkeeper expense; bookkeeper PO expense

A bookkeeper (the book_keeper claim) can create an expense for another user only against a linked PO. The PO must be Active, have a PO number, and have an owner. The expense uid must be the PO owner's. The payment type must be OnAccount or CorporateCreditCard. A PO owned by the bookkeeper must use the regular expense flow. A user without the claim who sets another uid gets "uid must be equal to the authenticated user's id".

## Non-bookkeeper creating for another user is refused

Lines 526-534

Asked as: uid must equal user; expense for someone else refused; create expense for colleague; other user expense error

If the expense's uid differs from the signed-in user and the user lacks the bookkeeper claim, Turbo refuses with 'uid must be equal to the authenticated user's id'.

## Expense requires sign-in

Lines 579-596

Asked as: not signed in expense; authentication required expense; can't save expense logged out; expense sign in error

Turbo refuses to create or edit an expense when no user is signed in ("authentication is required"). It also refuses with an editing-check error when checkExpensesEditing fails.

## Expense editing can be switched off

Lines 579-581

Asked as: expenses editing disabled; can't edit expenses locked; expense editing turned off; expense editing blocked

Before processing an expense, Turbo runs checkExpensesEditing and refuses if expense editing is not allowed. The file does not show the condition.

## Linked purchase order must exist and be active

Lines 598-617

Asked as: purchase order not active; PO inactive expense; purchase order not found on expense; closed PO expense

Turbo refuses an expense if its purchase order is not found ("purchase order not found"). Turbo refuses if the PO status is not Active ("purchase order must be active"). Anybody can submit an expense against any active PO, provided the other rules are met.

## Only the creator can edit an expense; uid and creator are fixed

Lines 622-691

Asked as: can't edit someone else's expense; uid cannot be changed; creator cannot be changed; only owner edits expense

On update, only the creator can edit the expense, or Turbo refuses with "only the creator can edit this expense". Turbo refuses with "uid cannot be changed" or "creator cannot be changed" if either is altered. On create, Turbo sets the creator to the signed-in user.

## Expense creator set to signed-in user

Lines 622-623

Asked as: who created expense; creator field expense; expense owner set; expense creator name

On creation, Turbo sets the expense's creator to the signed-in user.

## Immutable uid and creator on expense update

Lines 648-685

Asked as: change expense owner; edit expense only creator; uid cannot be changed update; creator changed error

On update, only the creator can edit the expense ('only the creator can edit this expense'). Turbo refuses a changed uid with 'uid cannot be changed' and a changed creator with 'creator cannot be changed'.

## Submitted expenses cannot be edited

Lines 693-719

Asked as: edit submitted expense; submitted expense locked; cannot edit submitted; change submitted expense

Turbo refuses to edit an expense that is already submitted ("cannot edit submitted expense"). It also refuses a save that marks it submitted.

## Expense division must be active and branch usable

Lines 726-733

Asked as: expense division inactive; can't use expense branch; division not active; branch not usable expense

Turbo checks that the expense's division is active. It also checks that the user may use the expense's branch, via EnsureUserCanUseRecordBranch.

## Attachment requests and PO source expense

Lines 759-780

Asked as: attach receipt from request; source expense attachment; uploaded file attachment expense; attach file to expense

Turbo reads the attachment from the request body or the uploaded file. It sets the source expense (source_expense) when the request names one. It clears the attachment link when the attachment is sent empty and no file or source expense accompanies it.

## Attachment can be uploaded, reused or removed

Lines 774-788

Asked as: remove receipt from expense; reuse receipt another expense; attachment kept on update; delete expense attachment

An attachment sent with an expense is saved as a document on the expense. A source_expense in the request reuses that expense's document. A blank attachment with no upload and no source expense removes the attachment and clears the missing-reason. A new expense starts with no attachment document or missing-reason. On update without a new attachment, Turbo keeps the original document.

## Expense kind is inherited from its PO

Lines 798-803

Asked as: expense kind from PO; can't change expense kind; PO kind invalid; kind set by PO

When an expense has a PO, Turbo sets its kind from the PO's kind, so users cannot edit it. If the PO's kind is not valid, NormalizeExpenditureKindID chooses one by whether the PO has a job.

## Cumulative PO expense total counts other expenses

Lines 818-842

Asked as: cumulative PO limit; PO total exceeded expenses; cumulative purchase order total; PO running total expense

For a Cumulative PO, Turbo adds this expense to the total of the PO's other expenses before validating. On an update, Turbo leaves out the expense's own stored total so it is not counted twice.

## Expense validation uses payables admin claim

Lines 844-875

Asked as: payables admin validation; tax validation expense; payables_admin claim; expense tax check

Turbo checks whether the user holds the payables admin claim (payables_admin) and passes this to expense validation. Expense tax validation runs after it.

## Attachment link and missing reason are server-managed

Lines 859-867

Asked as: missing attachment reason; attachment reason reset; client set attachment; attachment reason saved

A new expense, or one whose attachment is explicitly removed, starts with no attachment document and no missing-attachment reason. On other updates, Turbo restores the stored values, so a client cannot set them.

## Vendor invoice details saved with expense

Lines 877-916

Asked as: vendor invoice details not saved; invoice details with expense; vendor details document; vendor invoice saved

Turbo saves vendor invoice details on the document in the same transaction as the expense. The bookkeeper claim affects how it does this.

## Attachmentless payment types keep no attachment

Lines 891-912

Asked as: no receipt needed payment type; payment type skips attachment; attachment not needed expense; attachment cleared payment type

For payment types that skip attachments (expensePaymentTypeSkipsAttachment), Turbo clears the attachment missing-reason and the document relation. Otherwise a new upload or source expense sets the document and clears the missing-reason.
