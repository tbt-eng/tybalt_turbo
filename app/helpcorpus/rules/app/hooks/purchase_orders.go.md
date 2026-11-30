<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/purchase_orders.go","sha256":"5333f2393b56c4f1ff7e35fb83c02ae49751e3326a17bb5c8b4991f559e1ab8c","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/purchase_orders.go

## Approval total equals total except on recurring POs

Lines 30-34

Asked as: approval total wrong; approval total not matching total; occurrences showing 0; number of occurrences wrong

On save, Turbo sets a purchase order's approval total (approval_total) to its total. For a Recurring PO, Turbo calculates the approval total and the number of occurrences from the dates and frequency. For other types, occurrences is set to 0.

## Scope of Services is trimmed on save

Lines 35-38

Asked as: scope of services spaces; blank lines in scope; scope whitespace removed; scope formatting changed

Turbo drops blank lines at the start and whitespace at the end of the Scope of Services (scope_of_services) when a purchase order is saved. The rest prints as typed. A parent PO and its child are stored the same way, so they still match.

## One-Time and Cumulative POs have no end date or frequency

Lines 46-51

Asked as: end date disappeared; one-time PO end date cleared; frequency removed from one-time; cumulative PO no frequency

Turbo clears the end date (end_date) and frequency of a One-Time or Cumulative purchase order when it saves it.

## Recurring PO approval total and occurrences are calculated

Lines 52-74

Asked as: recurring PO total wrong; recurring approval total incorrect; recurring occurrences miscalculated; recurring total calculation error

On a Recurring purchase order, Turbo sets the approval total (approval_total) and the number of occurrences (occurrences) from a calculation (utilities.CalculateRecurringPurchaseOrderTotalValue) instead of from the entered total. If the calculation fails, the save is refused with the error "error calculating recurring PO total value" unless the calculation gave its own error.

## Currency defaults to parent's, then home currency

Lines 76-88

Asked as: currency blank on PO; PO currency not filled in; which currency is used; currency defaults to home

When a purchase order has no currency, Turbo uses its parent PO's currency if there is one. If it is still blank, Turbo uses the home currency.

## Currency must exist and have a rate

Lines 90-111

Asked as: currency not found error; no exchange rate error; foreign currency rate missing; currency doesn't exist

Turbo refuses to save a purchase order whose currency is not found: "referenced currency not found". It refuses a foreign currency that has no exchange rate: "selected foreign currency is missing an exchange rate".

## Approval total in home currency is calculated

Lines 112-112

Asked as: home currency total wrong; approval total home incorrect; converted total in home currency; exchange rate conversion wrong

Turbo sets approval_total_home to the approval total times the currency's exchange rate. It uses a rate of 1 when the currency has none (home currency).

## Saving a PO clears its rejection

Lines 114-122

Asked as: rejection cleared after edit; rejected PO resubmit; rejection reason gone; rejection lost on edit

Each time a user creates or edits a purchase order, Turbo clears the rejected date, the rejection reason and the rejector. The creator is assumed to be preparing a resubmission.

## PO with a job takes the job's branch

Lines 124-151

Asked as: branch changed to job branch; PO branch wrong; job has no branch; job branch error

When a purchase order has a job, Turbo sets its branch to the job's branch. It refuses with "referenced job not found" if the job is missing, and with "referenced job is missing a branch" if the job has no branch.

## PO without a job uses the owner's default branch only if blank

Lines 152-175

Asked as: default branch missing; admin profile default branch; branch blank on PO; no branch on PO

When a purchase order has no job and no branch, Turbo uses the default branch of the owner's admin profile. It refuses with "your admin_profiles record is missing a default_branch" if the profile has none. A branch the user chose is kept.

## Vendor is required and must be active

Lines 203-297

Asked as: vendor required; vendor not active; vendor missing error; inactive supplier

A purchase order needs a vendor: "vendor is required". The vendor must exist ("vendor not found") and have status Active ("provided vendor is not active").

## Kind is required and must suit the job

Lines 216-268

Asked as: kind required; invalid expenditure kind; kind not allowed for job; project kind needs job

A purchase order needs an expenditure kind: "kind is required", or "invalid expenditure kind" if unknown. A PO with a job must use a kind that allows jobs: "selected kind does not allow job". The project kind requires a job: "a job is required for the project expenditure kind".

## Total must be greater than 0

Lines 299-311

Asked as: total zero error; total must be positive; total too high; over maximum approval

Turbo refuses a purchase order whose total is 0 or less: "total must be greater than 0". The total also cannot exceed the maximum approval total (MAX_APPROVAL_TOTAL).

## Child PO parent must be an active Cumulative PO

Lines 313-367

Asked as: child PO parent not found; parent must be cumulative; parent PO not active; child of a child

The parent of a child PO must exist ("parent PO not found"), must not itself be a child ("parent PO cannot be itself a child"), must be Active ("parent PO must be active") and must be Cumulative ("parent PO must be cumulative").

## Child PO must match parent's fields and currency

Lines 369-437

Asked as: child fields must match parent; child currency mismatch; field must match parent PO; child PO different vendor

A child PO must have the same job, payment type, category, description, Scope of Services, vendor and kind as its parent. Otherwise Turbo says "field X must match parent PO's X". Its currency must match too: "child PO currency must match parent PO currency". A child with no currency takes its parent's.

## Only one open child PO per parent

Lines 373-403

Asked as: second child PO blocked; another open child PO; only one child open; existing child still open

A child PO is refused if another child of the same parent is not Closed or Cancelled: "other child POs that are not 'Closed' or 'Cancelled' already exist". The record being edited does not count, so an existing child can be edited or revised.

## PO date must be valid

Lines 440-452

Asked as: invalid PO date; date format error; date must be YYYY-MM-DD; bad date on PO

The purchase order date must be a valid date in YYYY-MM-DD format: "date must be a valid date".

## Owner, approver and second approver must be active users

Lines 454-523

Asked as: owner not active user; approver inactive; second approver not active; staff member inactive

The staff member who owns the PO ("the selected staff member is not an active user"), the approver ("the selected approver is not an active user") and the priority second approver ("The selected priority second approver is not an active user") must be active users.

## Recurring POs need end date and frequency

Lines 505-520

Asked as: recurring PO missing end date; frequency required for recurring; end date too far away; end date before start

A Recurring PO needs an end date ("end_date is required for recurring purchase orders") and a frequency ("frequency is required for recurring purchase orders"). The end date must be after the start date and within RECURRING_MAX_DAYS days of it. Non-recurring POs cannot have either.

## Description needs at least 4 characters

Lines 521-521

Asked as: description too short; description minimum characters; description needs 4 characters; short description error

A purchase order description must be at least 4 characters: "must be at least 4 characters".

## Total limit is checked against the maximum approval total

Lines 524-524

Asked as: total above maximum; total exceeds limit; max approval total reached; total limit error

A purchase order's total (total) must not be more than the maximum approval total (constants.MAX_APPROVAL_TOTAL). A total equal to the maximum passes the check.

## Child POs must be One-Time

Lines 525-525

Asked as: child must be one-time; child PO type error; child PO not one-time; child type wrong

A child PO must have type One-Time: "child POs must be of type One-Time".

## PO job must be Active and match branch and division

Lines 528-551

Asked as: job not active; job status must be active; branch must match job; invalid job reference

A job on a purchase order must exist ("invalid job reference") and have status Active ("Job status must be Active"). The PO branch must match the job's branch ("branch must match the selected job"). The division must be allocated to the job, but Turbo checks this only when the PO is created or its job or division changes.

## Category must belong to the job, checked on create or change

Lines 553-557

Asked as: category not found; category wrong for job; category must belong to job; category on PO without job

A category must exist ("category not found") and belong to the PO's job ("category must belong to the selected job"). A PO with no job cannot have a category. Turbo checks this only when the PO is created or its job or category changes, so older POs can be edited for other fields.

## Budget confirmation needs a project job

Lines 559-572

Asked as: covered within project budget; budget confirmation refused; project budget checkbox; budget confirmation proposal job

"Covered within project budget" can be confirmed only on a PO linked to a project job. It is refused with no job, or when the job is a proposal.

## Validation stops early if division or kind failed

Lines 574-578

Asked as: approvers not checked after error; division error stops approvers; kind error skips approver check; validation stopped early

If the division or the kind already failed validation, Turbo returns those errors and does not check the approvers against the approval policy.

## Approver must suit the approval policy

Lines 580-618

Asked as: approver not first-stage; approver policy rejects approver; selected approver not valid; approver fails approval policy

Turbo checks the first approver against the approval policy for the division, approval total (home currency), kind and job presence. The approver must be a first-stage approver or valid by bypass: "selected approver is not valid for first-stage approval". Turbo skips this check in legacy mode.

## Approval checks skipped in legacy mode

Lines 580-580

Asked as: legacy mode approver check; legacy validation approvers skipped; approver checks off in legacy; legacy mode validation

When ValidatePurchaseOrder runs in legacy mode, Turbo skips the approver and second approver policy checks. All other validations still run.

## Second approval rules

Lines 620-634

Asked as: second approval required; priority second approver required; second approver not second-stage; remove second approver when not needed

When the policy requires a second approval, a priority second approver is required ("priority second approver is required when second approval is required") and must be a second-stage approver. Turbo refuses if no first-stage or second-stage approvers are configured. When second approval is not required, Turbo clears any priority second approver.

## Invalid or missing second approver pool and approver

Lines 620-631

Asked as: no second-stage approvers; no first-stage approvers configured; second approver pool empty; approver pool missing

When second approval is required, the priority second approver is required. It must be valid for second-stage approval. If no second-stage approvers are configured, Turbo refuses with "no configured second-stage approvers are available for this purchase order". If no first-stage approvers are configured and the chosen approver is not valid either, Turbo refuses with "no configured first-stage approvers are available for this purchase order".

## Only first-approved Unapproved POs reset approval on edit

Lines 640-658

Asked as: PO reset after edit; editing resets approval; approvals cleared after edit; approver asked again

A meaningful edit resets approvals only when the PO is Unapproved, has a first approval (approved) and has no second approval. A PO with no first approval keeps its state and does not re-notify the approver. Changes only to the status, approval, rejection, cancel, close fields or po_number do not count as meaningful.

## Revisions can change only some fields

Lines 660-715

Asked as: revision field can't change; only some fields on revision; revised PO field refused; budget confirmation on revision

On a revision that awaits approval, the creator can change only the total, currency, approvers, description, scope of services, division, category, job and attachment. The budget confirmation can change only with a new job. Other changes are refused with "only the total, currency, approvers, description, scope of services, division, category, job and attachment can change on a revised purchase order, and the budget confirmation only with a new job".

## Revision locked fields cannot change

Lines 692-715

Asked as: revision_field_locked; locked field on revision; can't change revised PO field; revision lock message

On a revision, changing a field outside the allowed list is refused with code revision_field_locked. The message says only the total, currency, approvers, description, scope of services, division, category, job and attachment can change, and the budget confirmation only with a new job. Created and updated dates are ignored.

## Revision job changes are limited

Lines 717-736

Asked as: add job to revision; remove job from revision; child keeps parent job; move revision to other job

A revision can move a PO to another job but cannot add or remove a job. A child PO must keep its parent's job. Messages: "a revision cannot add a job to a purchase order that has none", "a revision cannot remove the job", "a child purchase order must keep the job of its parent".

## Revision with a new job: category and budget confirmation reset unless re-sent

Lines 737-786

Asked as: category cleared after job change; budget confirmation reset new job; revised job removes category; new job resets budget

When a revision changes the job of a purchase order, Turbo clears the category if the request does not send a category. Turbo also sets the budget confirmation (covered_within_project_budget) to false if the request does not send it. Both belonged to the old job.

## Category is checked against the job only on create or change

Lines 738-771

Asked as: category check on edit; old PO category mismatch; category wrong without job; category not found on edit

Turbo checks that a PO's category belongs to its job only when the PO is new or its job or category changes. An older PO with a mismatched category can still be edited for other fields. Turbo refuses a category on a PO without a job with the message "category must belong to the selected job", and an unknown category with "category not found".

## Meaningful edit resets first approval

Lines 787-812

Asked as: edit clears approvals; meaningful edit resets approval; first approval cleared on edit; resubmit rejected resets approval

When a PO has a first approval but no second approval and is still Unapproved, a meaningful edit clears the approvals and the approver is asked again. Edits to approval, rejection, cancel, close, number and status fields do not count. A PO with no first approval is not reset. Resubmitting a rejected revision resets approval even with no changes.

## Resubmitting a rejected revision restarts approval

Lines 805-809

Asked as: resubmit rejected revision; approval restarts after rejection; rejected revision saved again; first approver notified again

When a revision that has been rejected is saved again by the creator, Turbo restarts its approval even if nothing changed, so that the first approver is asked and told.

## Revision approver email on changes

Lines 814-835

Asked as: revision approver email; approver emailed on revision edit; email on revision change; blank currency email

An edit to a revision with no first approval emails the approver when it is a resubmission after rejection, or the approver, total, currency, job, description, scope of services, division, category or attachment changes. A blank currency counts as home currency.

## Revision changes that trigger a new approver email

Lines 819-835

Asked as: approver email again; revision changed notification; email after rejected revision; currency blank no email

For a revision with no first approval, Turbo emails the approver again when the revision was rejected, or when the total, the currency, the approver, the job, the description, the scope of services, the division, the category or the attachment changes. A blank currency counts as the home currency, so filling it in does not trigger an email.

## Attachment change is described as added, replaced or removed

Lines 841-858

Asked as: attachment added replaced removed; attachment change label; file replaced message; attachment name changed

Turbo treats an update as an attachment change when a new file is uploaded or the attachment name differs. It calls the change "added" when there was no attachment before, "removed" when the file is cleared without a new upload, and "replaced" otherwise.

## Approver email text uses approval total with currency

Lines 860-864

Asked as: approval email amount; email shows approval total; email currency wrong; email shows per occurrence total

The approval email and the approval total text show the approval total (approval_total), not the per-occurrence total, in the PO's currency. A blank currency means the home currency.

## Revision approval email shows previous values

Lines 908-986

Asked as: revision email previous values; email shows none; old value in email; scope changed email

The approval email for a revision shows each previous value only when it changed. A blank previous value shows as "none". The email names scope changes as added, changed or removed, and attachment changes as added, replaced or removed.

## New POs notify the approver

Lines 988-1012

Asked as: new PO email approver; approver notified on create; no email after create; approver email on save

When a PO is created, Turbo notifies its approver by email after the save succeeds. It sends nothing if there is no approver.

## Only the creator can create or edit a PO

Lines 1019-1093

Asked as: only creator can edit; uid cannot be changed; can't change PO owner; not my PO to edit

A new PO's owner (uid) must be the signed-in user: "uid must be equal to the authenticated user's id". Only the creator can edit it: "only the creator can edit this purchase order". The owner cannot be changed: "uid cannot be changed". Sign-in is required.

## Division must be active and user must be allowed the branch

Lines 1020-1023

Asked as: division inactive; user not allowed branch; expense editing closed; division must be active

On save, Turbo requires the division to be active and checks that the user can use the PO's branch. It also refuses edits when expense editing is closed (checkExpensesEditing).

## Editing is blocked during expense editing lock

Lines 1021-1023

Asked as: expense editing locked; can't save PO locked; expense editing lock; checkExpensesEditing refused

Before saving a PO, Turbo runs a check on whether expense editing is allowed (checkExpensesEditing) and refuses the save if that check fails. The rule for the check lives in another file.

## New PO's owner must be the signed-in user

Lines 1026-1053

Asked as: created PO owner wrong; uid must match user; authentication required create PO; sign in required to create

When a PO is created, its owner (uid) must equal the signed-in user, or Turbo refuses with "uid must be equal to the authenticated user's id". A request with no signed-in user is refused with "authentication is required".

## Only Unapproved POs can be edited

Lines 1095-1179

Asked as: only unapproved can edit; can't edit approved PO; status must be unapproved; edit approved PO refused

Editing a purchase order is refused unless it is Unapproved: "only unapproved purchase orders can be edited". Create and update requests must keep status Unapproved: "status must be Unapproved when creating or updating purchase orders". Other status changes use the dedicated actions.

## Job change on a revision clears category and budget confirmation

Lines 1132-1141

Asked as: job change revision clears category; revision new job budget cleared; changed job reset category; revision job change resets

When a revision changes the job, Turbo clears the category and the budget confirmation unless the request sets them again.

## PO group cannot be changed by edit

Lines 1145-1163

Asked as: po_group can't change; po group error; set po group on update; po group only on group creation

A PO's group (po_group) cannot be set or changed on create or update: "po_group can only be set when a purchase order group is created".

## Status must stay Unapproved on create or edit

Lines 1165-1179

Asked as: status must be unapproved create; status change refused on save; create PO status error; unapproved status required

Create and edit requests must keep the status Unapproved. Otherwise Turbo refuses with "status must be Unapproved when creating or updating purchase orders".

## Resetting approval keeps the submitted approver

Lines 1181-1202

Asked as: approvals reset keeps approver; second approver cleared on reset; approver kept after reset; reset clears second approval

When a meaningful edit resets approval, Turbo clears the first approval, the second approval and the second approver. Turbo keeps the approver that the creator submitted as the next first-stage approver.

## Duplicate attachment refused

Lines 1204-1237

Asked as: duplicate attachment; file already uploaded another PO; same file twice; attachment already used

Turbo hashes a new attachment and refuses it if another purchase order has the same file: "This file has already been uploaded to another purchase order". Removing the attachment clears the hash.

## Attachment hash is set or cleared

Lines 1204-1236

Asked as: attachment hash; hash cleared on remove; file hash stored; hash kept when file kept

When a new attachment is uploaded, Turbo calculates its hash and stores it as attachment_hash. When the attachment is removed, Turbo clears the hash. When the file is kept, the hash stays.

## Which PO saves send an approver email

Lines 1255-1277

Asked as: which saves email approver; approver emailed on update; update sends email; revision email template

A new PO emails its approver, if it has one. An update emails the approver when approvals are reset or when a revision changes what the approver must do. A revision gets the revision email template. Other updates send no email.
