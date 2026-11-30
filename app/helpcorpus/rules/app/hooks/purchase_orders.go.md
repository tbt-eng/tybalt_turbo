<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/purchase_orders.go","sha256":"367ad178c76c68cdbc2b5b9012133782cc4c6f1b13b9941aa89b20aa5fe49d1c","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/purchase_orders.go

## Purchase order approval total and occurrences are calculated

Lines 33-70

Asked as: approval total wrong; recurring PO total is wrong; occurrences showing 0; my entered total ignored

Turbo sets a purchase order's approval total (approval_total) equal to its total and its occurrences to 0. For a Recurring PO, it replaces them with the occurrences and total value that CalculateRecurringPurchaseOrderTotalValue returns. Turbo ignores the values the request sends for these fields.

## One-Time and Cumulative POs have no end date or frequency

Lines 44-47

Asked as: end date disappeared; frequency cleared after saving; one-time PO has end date; cumulative PO frequency removed

When a purchase order is One-Time or Cumulative, Turbo clears its end date (end_date) and frequency on save.

## Purchase order currency falls back to parent, then home currency

Lines 72-84

Asked as: PO currency blank; currency copied from parent; no currency on purchase order; which currency is used by default

When a purchase order has no currency, Turbo uses its parent PO's currency if there is one. If it still has none, Turbo uses the home currency.

## Purchase order currency must exist and have a rate

Lines 86-108

Asked as: currency not found on PO; foreign currency no rate; can't save currency; missing exchange rate error

Turbo refuses a purchase order whose currency is not found: "referenced currency not found". It also refuses a foreign currency that has no exchange rate: "selected foreign currency is missing an exchange rate". Turbo then sets the approval total in home currency (approval_total_home) as the approval total times the currency rate, using 1 when CurrencyRateOrOne gives no rate.

## Saving a purchase order clears rejection

Lines 110-118

Asked as: rejection still showing after resubmit; rejected PO still marked rejected; rejection reason didn't clear; resubmitting rejected purchase order

Each create or update of a purchase order through this process clears its rejected date, rejection reason and rejector. Turbo assumes the creator is about to resubmit.

## Purchase order branch comes from its job

Lines 120-147

Asked as: branch changed to job's branch; PO branch not what I picked; job has no branch; job not found when saving PO

When a purchase order has a job, Turbo sets its branch to the job's branch, whatever the request sends. Turbo refuses the save if the job is not found ("referenced job not found") or has no branch ("referenced job is missing a branch").

## Purchase order without a job uses owner's default branch when blank

Lines 148-171

Asked as: branch filled in automatically; no job so which branch; my default branch not set; admin profile missing branch

When a purchase order has no job and no branch, Turbo uses the default branch (default_branch) on the owner's admin profile. It refuses the save if the admin profile can't be found ("error looking up admin profile") or has no default branch ("your admin_profiles record is missing a default_branch"). A branch the user chose is kept.

## Purchase order requires a vendor

Lines 199-210

Asked as: can't save PO without supplier; supplier missing error; save fails no vendor; pick a supplier

Turbo refuses a purchase order with no vendor: "vendor is required".

## Purchase order requires a valid expenditure kind

Lines 212-238

Asked as: no expense type; kind missing on PO; wrong expenditure type; expenditure type not recognised

Turbo refuses a purchase order with no kind ("kind is required") or with a kind that does not exist ("invalid expenditure kind").

## Expenditure kind must allow a job; project kind needs one

Lines 239-264

Asked as: kind doesn't allow job; can't attach job to this kind; project kind needs job; job not allowed for this type

Turbo refuses a purchase order that has a job when its kind does not allow jobs (allow_job): "selected kind does not allow job". It also refuses the project expenditure kind without a job: "a job is required for the project expenditure kind".

## Purchase order vendor must exist and be Active

Lines 266-293

Asked as: supplier inactive; vendor not active; can't use this supplier; vendor cannot be found

Turbo refuses a purchase order whose vendor is not found ("vendor not found") or whose status is not Active ("provided vendor is not active").

## Purchase order total must be above zero

Lines 295-307

Asked as: zero amount PO; PO amount is zero; negative total refused; total can't be zero

Turbo refuses a purchase order whose total is 0 or less: "total must be greater than 0".

## Child PO parent must be an active Cumulative top-level PO

Lines 309-363

Asked as: parent PO rejected; child PO parent not cumulative; parent PO inactive; can't link to parent PO

A child PO's parent must exist ("parent PO not found"). The parent must not itself be a child ("parent PO cannot be itself a child"), must be Active ("parent PO must be active"), and must be Cumulative ("parent PO must be cumulative").

## Child PO must match its parent's fields and currency

Lines 365-433

Asked as: child PO fields differ from parent; child currency doesn't match; child must be one-time; copy parent details to child

A child PO must have the same job, payment type, category, description, scope of services, vendor and kind as its parent. Otherwise Turbo says "field X must match parent PO's X". A blank child currency takes the parent's currency. Child currency must match the parent's: "child PO currency must match parent PO currency". A child must be type One-Time ("child POs must be of type One-Time").

## Only one open child PO per parent

Lines 369-399

Asked as: second child PO blocked; already have a child PO; parent has open child; child PO already open

Turbo refuses a child PO when another child of the same parent is not Closed or Cancelled: "other child POs that are not 'Closed' or 'Cancelled' already exist". The child being edited or revised does not count against itself.

## Purchase order date must be valid

Lines 436-448

Asked as: bad date on PO; date not accepted; invalid PO date format; date format error

Turbo refuses a purchase order whose date is not a valid YYYY-MM-DD date: "date must be a valid date".

## Owner, approver and second approver must be active users

Lines 451-519

Asked as: approver is inactive; creator not active user; second approver deactivated; staff member not active

Turbo refuses a purchase order if its creator is not an active user ("the selected staff member is not an active user"), if its approver is not active ("the selected approver is not an active user"), or if its priority second approver is not active ("The selected priority second approver is not an active user").

## Recurring PO end date and frequency rules

Lines 501-516

Asked as: recurring PO end date; recurring frequency required; end date too far away; end date before start

A Recurring PO requires an end date ("end_date is required for recurring purchase orders") and a frequency ("frequency is required for recurring purchase orders"). The end date must not be before the start date. It must be within RECURRING_MAX_DAYS days of the start date: "end date must be within N days of the start date". Non-recurring POs must have no end date or frequency.

## Purchase order description minimum length

Lines 517-517

Asked as: description too short; PO description error; not enough description text; minimum description length

A purchase order description must have at least 4 characters.

## Purchase order total has a maximum

Lines 520-520

Asked as: PO total too high; amount over maximum; total exceeds limit; approval limit exceeded

A purchase order total must not exceed MAX_APPROVAL_TOTAL.

## Division must be allocated to the job only on create or change

Lines 524-545

Asked as: division not on job; division mismatch error; old PO can't change division; division not allocated to job

Turbo checks that the PO's division is allocated to its job only when the PO is created or when its job or division changes. Older POs with a legacy allocation mismatch can still be edited for other fields.

## Purchase order job must be Active and match branch

Lines 533-547

Asked as: job is closed; job not active; branch doesn't match job; wrong branch for job

When a purchase order has a job, the job must exist ("invalid job reference") and have status Active ("Job status must be Active"). The PO branch must match the job's branch: "branch must match the selected job".

## Category must belong to the PO's job

Lines 549-553

Asked as: category not on job; category doesn't match job; no category without job; category not found error

Turbo checks the category only when the PO is created or its job or category changes. The category must exist ("category not found") and belong to the PO's job ("category must belong to the selected job"). A PO with no job can't have a category.

## Covered within project budget needs a project job

Lines 555-568

Asked as: covered within budget not allowed; budget confirmation rejected; covered in project budget error; budget tick needs project

Turbo refuses "covered within project budget" on a PO with no job, or whose job is a proposal. The message is "covered within project budget may only be confirmed for purchase orders linked to a project job".

## Approver must be valid for the first approval stage

Lines 576-614

Asked as: approver not allowed; wrong first approver; can't pick this approver; approver invalid for stage

Turbo refuses an approver who is not a first-stage approver for the PO's division, total in home currency, kind and job presence: "selected approver is not valid for first-stage approval". A permitted bypass for the owner also counts as valid.

## Second approval requires a valid priority second approver

Lines 616-627

Asked as: second approval needed; no second approver; second approver invalid; no approvers available

When the approval policy requires a second approval, the PO needs a priority second approver: "priority second approver is required when second approval is required". That person must be a valid second-stage approver: "selected priority second approver is not valid for second-stage approval". Turbo reports an empty first-stage pool ("no configured first-stage approvers are available for this purchase order") only when the chosen approver is not valid for the stage. It reports an empty second-stage pool ("no configured second-stage approvers are available for this purchase order"). Policy checks run only outside legacy mode.

## Priority second approver cleared when not needed

Lines 628-630

Asked as: second approver still set; remove second approver; unwanted second approver; second approver not needed

When no second approval is required, Turbo clears any priority second approver that was set.

## Editing a first-approved PO resets its approvals

Lines 636-808

Asked as: approval lost after editing; edit resets approval; approver gets email again; approved PO changed back

When a PO is Unapproved with a first approval and no second approval, a meaningful edit clears the approvals (approved, second approval and second approver) and sends the approver a new request. The submitted approver stays. Changes to approval, rejection, cancel, close, number and status fields don't count as meaningful. A PO without a first approval is not reset, so edits to drafts send no new email.

## Revised purchase order allows only certain field changes

Lines 656-711

Asked as: can't edit revision field; revision field locked; can't change revised PO; revision changes refused

On a revision awaiting approval, the creator may change only the total, currency, approvers, description, scope of services, division, category, job and attachment. A budget confirmation may change only with a new job. Any other change is refused with the message in revisionFieldLockedMessage.

## Revision job can be swapped but not added or removed

Lines 713-732

Asked as: can't add job to revision; can't remove job; change job on revision; child PO job changed

A revision can move a PO from one job to another. It cannot add a job ("a revision cannot add a job to a purchase order that has none") or remove one ("a revision cannot remove the job"). A child PO must keep its parent's job ("a child purchase order must keep the job of its parent").

## Resubmitting a rejected revision restarts approval

Lines 801-805

Asked as: resubmit rejected revision; revision approval restarts; rejected revision sent again

Resubmitting a rejected revision restarts its approval even when nothing changed, if it already had a first approval.

## Revision email goes to approver after approval-relevant changes

Lines 810-982

Asked as: approver emailed after revision; revision email not sent; what changed email; approver told about edit

When a revision with no first approval is updated, Turbo emails the approver if it was rejected before, or if the approver, total, currency, job, description, division, category or attachment changed. A blank currency counts as the home currency. The email shows the previous value of each changed field. Turbo names a scope of services change as added, changed or removed.

## New PO sends approval email to approver

Lines 984-1008

Asked as: new PO email to approver; approver not notified; notification when PO created; revision notification sent

When a PO is created with an approver, Turbo sends that approver a notification. The revision template is used for revisions. Turbo creates the notification before saving and sends it after the save succeeds.

## Expense editing lock blocks purchase order saves

Lines 1017-1019

Asked as: expenses lock blocks PO; can't save PO expenses locked; editing locked by expenses; expense edit block

Turbo refuses to create or update a purchase order when checkExpensesEditing refuses. This file does not show the rule that decides it.

## Only the creator can edit an unapproved purchase order

Lines 1023-1102

Asked as: someone else's PO; can't edit colleague's PO; not my purchase order; PO already approved can't edit

On create, the PO's uid must equal the signed-in user's id, or Turbo says "uid must be equal to the authenticated user's id". On update, only the creator can edit: "only the creator can edit this purchase order". The creator (uid) cannot be changed: "uid cannot be changed". Only POs with status Unapproved can be edited: "only unapproved purchase orders can be edited". Sign-in is required.

## Revised purchase order refuses changes to locked fields

Lines 1103-1118

Asked as: revision field locked error; can't change field on revision; revision locked fields; revised PO change refused

When the creator saves an Unapproved revision, Turbo compares the submitted values with the original. If a field outside the editable list changed, Turbo refuses with code revision_field_locked and the message "only the total, currency, approvers, description, scope of services, division, category, job and attachment can change on a revised purchase order, and the budget confirmation only with a new job". This check runs before the record is cleaned.

## Revision job change must pass the job-change check

Lines 1119-1127

Asked as: revision job change refused; job change error on revision; can't switch job on revision; job field error on revision

When the creator saves an Unapproved revision, Turbo calls RevisionJobChangeRefusal with the original PO and the submitted job. If it returns a code, Turbo refuses the save and shows that code and message on the job field. The function's own rules are not repeated here.

## Revision job change resets category and budget confirmation

Lines 1128-1137

Asked as: category cleared after job change; budget confirmation reset; job change clears category; category removed when changing job

When a revision changes the job, Turbo clears the category and the covered-within-budget confirmation unless the request sets them again.

## PO group cannot be set or changed here

Lines 1141-1159

Asked as: add PO to group; move PO group; group not saving; can't set group

A create or update cannot join a PO to a group or move it between groups: "po_group can only be set when a purchase order group is created". Only the purchase order groups route assigns a group.

## Create and update keep status Unapproved

Lines 1161-1175

Asked as: status wrong on save; can't set status to active; save PO as active; status must be unapproved

Create and update requests must send status Unapproved: "status must be Unapproved when creating or updating purchase orders". A PO becomes Active, Cancelled or Closed only through the dedicated action endpoints.

## Purchase order creator must be allowed to use the branch

Lines 1186-1240

Asked as: can't use PO branch; branch not allowed for me; division inactive validation error; validation error on save

After cleaning, Turbo checks via EnsureUserCanUseRecordBranch that the signed-in user may use the PO's branch. It also requires the division to be active through EnsureActiveDivision, and fails with "Validation error" if it is not.

## Duplicate attachment file refused

Lines 1200-1233

Asked as: file already uploaded; duplicate attachment; same document attached twice; attachment already used

Turbo hashes a new attachment and refuses it if another purchase order has the same file: "This file has already been uploaded to another purchase order". Removing the attachment clears the stored hash. Otherwise the hash stays.

## Division must be active when saving a purchase order

Lines 1235-1240

Asked as: division inactive on PO; can't use division; division field error; inactive division save

Turbo checks that the purchase order's division is active (EnsureActiveDivision) before validation. If the check fails, Turbo refuses the save with a "Validation error" for the division field.

## Purchase order approval-required email is sent after save

Lines 1241-1274

Asked as: approval email not received; email after failed save; no email on save error; approval email timing

When an approval email is needed, the notification record is created while the purchase order is processed. Turbo sends it only after the save succeeds, so a failed save sends no email.

## Purchase order saves pass through validation before email

Lines 1241-1245

Asked as: no notification sent; validation failed no email; notification after checks; PO email after validation

After the attachment, division and validation checks (ValidatePurchaseOrder with legacyMode false), Turbo creates the approval notification. A record that fails any check gets no notification.

## Unchanged edits send no approval email

Lines 1265-1273

Asked as: editing PO sends email; no email on unchanged edit; unexpected approver email; why email sent on update

An update to an existing purchase order sends an approval email only when its approvals were reset or a revision change needs the approver told (revisionChangeNeedsApproverEmail). Otherwise Turbo sends no email.
