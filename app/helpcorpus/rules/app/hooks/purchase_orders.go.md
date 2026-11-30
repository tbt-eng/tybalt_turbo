<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/purchase_orders.go","sha256":"b110cce1d867ed617dab47021344da902b0a293568a0a247ee46d95aec923533","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/purchase_orders.go

## Approval total on recurring and other purchase orders

Lines 33-34

Asked as: approval total wrong; recurring PO total; occurrences showing zero; total not matching recurring

On save, Turbo sets the approval total (approval_total) equal to the total. On a Recurring PO it instead uses the total that CalculateRecurringPurchaseOrderTotalValue returns, and it sets the number of occurrences from the same call. On other types occurrences are set to 0.

## Scope of Services is trimmed on save

Lines 35-38

Asked as: blank lines removed; scope of services spaces; extra whitespace in scope; scope text changed on save

When a PO is saved, Turbo drops blank lines at the start of the Scope of Services and whitespace at the end. The rest prints as typed. A parent PO and its child are stored the same way, so they still match.

## One-Time and Cumulative POs lose end date and frequency

Lines 46-51

Asked as: end date disappeared; frequency cleared on one-time; end date vanished; cumulative PO lost frequency

On save, Turbo clears the end date and the frequency of a One-Time or Cumulative PO.

## Recurring PO approval total and occurrences are calculated

Lines 52-74

Asked as: recurring PO save error; error calculating recurring total; occurrences not calculated; recurring total fails to save

On a Recurring purchase order, Turbo sets the approval total (approval_total) and the number of occurrences (occurrences) from its calculation (CalculateRecurringPurchaseOrderTotalValue). If that calculation fails, the save fails with the error from the calculation, or with 'error calculating recurring PO total value'.

## Currency falls back to parent, then home currency

Lines 76-88

Asked as: currency blank on child; no currency on PO; currency copied from parent; currency defaults wrongly

A PO saved with no currency takes its parent PO's currency, when it has a parent with a currency. If it is still blank, Turbo uses the home currency.

## Currency must exist and have a rate

Lines 90-111

Asked as: currency not found; no exchange rate; foreign currency rate missing; currency rejected on PO

Turbo refuses a PO whose currency cannot be found: "referenced currency not found". It refuses a foreign currency that has no exchange rate: "selected foreign currency is missing an exchange rate".

## Approval total in home currency is calculated

Lines 112-112

Asked as: home currency total; converted approval total; approval total in home currency; wrong converted amount

Turbo sets the home-currency approval total (approval_total_home) as the approval total times the currency's rate. CurrencyRateOrOne supplies the rate.

## Editing a PO clears its rejection

Lines 114-122

Asked as: rejection disappeared after edit; rejected PO cleared; rejection reason gone; rejector removed on save

Every save of a PO through the create/update path clears the rejected date, the rejection reason and the rejector. Turbo assumes the owner is preparing to resubmit.

## PO branch comes from the job

Lines 124-151

Asked as: branch changed to job's branch; job branch not found; wrong branch on PO; branch overwritten by job

When a PO has a job, Turbo sets the PO's branch to the job's branch, whatever the request sends. It refuses "referenced job not found" for an unknown job, and "referenced job is missing a branch" when the job has no branch.

## PO without a job uses the owner's default branch

Lines 152-175

Asked as: no default branch; admin profile missing branch; branch blank without job; default branch error

When a PO has no job and a blank branch, Turbo uses the default branch on the owner's admin profile. It refuses "your admin_profiles record is missing a default_branch" if the profile has none, and "error looking up admin profile" if it cannot find the profile. A branch the owner chose is kept.

## Vendor is required

Lines 203-214

Asked as: no vendor selected; vendor missing; cannot save without vendor; vendor field empty

Turbo refuses a PO with no vendor: "vendor is required".

## Expenditure kind is required and must exist

Lines 216-242

Asked as: no expenditure kind; kind missing; invalid kind; kind field empty

Turbo refuses a PO with no kind: "kind is required". It refuses an unknown kind: "invalid expenditure kind".

## Kind must allow a job, and project kind needs one

Lines 243-268

Asked as: kind does not allow job; project kind needs job; job not allowed for kind; project PO without job

A PO with a job needs a kind that allows jobs (allow_job): otherwise Turbo refuses "selected kind does not allow job". A PO of the project expenditure kind must have a job: "a job is required for the project expenditure kind".

## Vendor must exist and be Active

Lines 270-297

Asked as: inactive vendor; vendor not active; vendor not found; vendor status blocks save

Turbo refuses a PO whose vendor is not found ("vendor not found") or whose status is not Active ("provided vendor is not active").

## PO total must be above zero

Lines 299-311

Asked as: zero total; total is zero; amount too large; total over maximum

Turbo refuses a PO whose total is 0 or less: "total must be greater than 0". The total also may not exceed MAX_APPROVAL_TOTAL.

## Child PO parent must be an active Cumulative top-level PO

Lines 313-367

Asked as: parent PO not active; parent not cumulative; child of a child; parent PO missing

A child PO's parent must exist ("parent PO not found"), must not itself be a child ("parent PO cannot be itself a child"), must be Active ("parent PO must be active") and must be Cumulative ("parent PO must be cumulative").

## Child PO must match parent fields and currency

Lines 369-437

Asked as: child fields differ from parent; child must match parent; child currency different; child job differs from parent

A child PO must have the same job, payment type, category, description, Scope of Services, vendor and kind as its parent. Otherwise Turbo refuses "field X must match parent PO's X". A blank child currency takes the parent's currency. The child's currency must match the parent's: "child PO currency must match parent PO currency".

## Only one open child PO per parent

Lines 373-403

Asked as: already has open child; second child PO; child PO already exists; parent has another child

Turbo refuses a child PO if another child of the same parent is not Closed or Cancelled: "other child POs that are not 'Closed' or 'Cancelled' already exist". The PO being edited is excluded, so an existing child can be edited or revised.

## PO date must be valid

Lines 440-452

Asked as: invalid date; date format wrong; bad PO date; date will not save

Turbo refuses a PO whose date is not a valid YYYY-MM-DD date: "date must be a valid date".

## Owner, approver and second approver must be active

Lines 454-523

Asked as: inactive approver; owner not active; second approver inactive; staff member inactive

Turbo refuses a PO whose owner is not an active user ("the selected staff member is not an active user"), whose approver is not ("the selected approver is not an active user"), or whose priority second approver is not ("The selected priority second approver is not an active user").

## Recurring PO end date and frequency rules

Lines 505-520

Asked as: recurring end date rules; end date too far; frequency on one-off PO; end date before start

A Recurring PO requires an end date and a frequency. Its end date must be after the start date and within RECURRING_MAX_DAYS days of it. Other PO types refuse an end date or a frequency: "end_date is not permitted for non-recurring purchase orders" and "frequency is not permitted for non-recurring purchase orders".

## Description needs at least 4 characters

Lines 521-521

Asked as: description too short; short description error; description minimum length; description needs more letters

Turbo refuses a PO whose description has fewer than 4 characters: "must be at least 4 characters".

## Child POs must be One-Time

Lines 525-525

Asked as: child must be one-time; child PO type wrong; child cannot be recurring; child PO wrong type

A child PO must be of type One-Time: "child POs must be of type One-Time".

## Job must be Active and match branch and division

Lines 528-551

Asked as: job not active; division not allocated to job; branch doesn't match job; invalid job reference

A PO's job must exist ("invalid job reference") and have status Active ("Job status must be Active"). The PO's branch must match the job's ("branch must match the selected job"). Turbo checks that the division is allocated to the job only when the PO is created or the job or division changes, so older POs can be edited for other fields.

## Category must belong to the PO's job

Lines 553-557

Asked as: category wrong for job; category not on job; category from other job; category not found

A PO's category must exist ("category not found") and belong to the PO's job ("category must belong to the selected job"). Turbo checks only when the PO is created or its job or category changes. A PO with no job cannot have a category.

## Budget confirmation needs a project job

Lines 559-572

Asked as: covered within project budget; budget confirmation refused; budget confirm on proposal job; project budget tick error

Turbo refuses "covered within project budget" on a PO with no job or with a proposal job: "covered within project budget may only be confirmed for purchase orders linked to a project job".

## First-stage approver must be valid

Lines 580-621

Asked as: approver not allowed; not valid first stage approver; first approver rejected; approver invalid for stage

The approver must be valid for first-stage approval, either from the policy's first-stage approvers or through the owner self-approval bypass (small Capital PO). Otherwise Turbo refuses "selected approver is not valid for first-stage approval".

## Second approver required when second approval is needed

Lines 623-634

Asked as: need second approver; priority second approver required; no second stage approvers; second approver not valid

When the approval policy requires a second approval, the PO needs a priority second approver who is valid for second-stage approval. Turbo refuses "priority second approver is required when second approval is required" and "selected priority second approver is not valid for second-stage approval". It refuses "no configured second-stage approvers are available for this purchase order" if that pool is empty, and "no configured first-stage approvers are available for this purchase order" if the first pool is empty and the approver is not valid for the stage.

## Priority second approver cleared when not needed

Lines 635-637

Asked as: second approver removed; second approver disappeared; priority approver cleared; second approver got cleared

When the policy needs no second approval, Turbo clears any priority second approver set on the PO.

## Fields that do not count as meaningful changes

Lines 643-661

Asked as: status change resets approvals; po number change reset; approval fields reset; non-meaningful changes reset

Changes to approval, rejection, cancel, close, status and PO number fields do not count as meaningful changes when Turbo decides whether to reset the approvals of a PO.

## Revision locks most fields

Lines 663-718

Asked as: can't edit revision field; revision fields locked; revision cannot change; revision field refused

On a revision that awaits approval, the creator can change only the total, currency, approvers, description, Scope of Services, division, category, job and attachment. A change to any other field is refused with "only the total, currency, approvers, description, scope of services, division, category, job and attachment can change on a revised purchase order, and the budget confirmation only with a new job". The budget confirmation and branch can change only with a new job.

## Revision attachment can only be added or replaced on a revision awaiting approval

Lines 663-684

Asked as: attachment hash refused; cannot set attachment hash; replace attachment on revision; revision attachment error

On a revision that awaits approval, the creator can change the attachment but not the attachment hash. A submitted hash is refused, because Turbo computes the hash from the uploaded file.

## Revision job change limits

Lines 720-739

Asked as: revision add job; revision remove job; child job change; revision job refused

A revision can move a PO from one job to another. A child PO must keep its parent's job: "a child purchase order must keep the job of its parent". A revision cannot add a job: "a revision cannot add a job to a purchase order that has none". It cannot remove the job: "a revision cannot remove the job".

## Category is checked only on create or when job or category changes

Lines 741-755

Asked as: old PO category mismatch; category mismatch on edit; category check on edit; category not rechecked

Turbo checks a purchase order's category against its job only when the PO is created or when its job or category changes. An older PO whose category does not match its job can still be edited for other fields. The check runs in purchaseOrderCategoryNeedsCheck.

## Category check: not found, wrong job, or blank

Lines 757-774

Asked as: category blank; category belongs other job; category record missing; category check fails

Turbo refuses a purchase order whose category record does not exist, with the message "category not found". It refuses a category that belongs to a different job than the PO's job, with "category must belong to the selected job". A PO with no job can't have a category, because the category's job must equal the PO's job. A blank category passes this check.

## Editing a first-approved PO resets its approvals

Lines 790-815

Asked as: edit resets approval; approval reset after edit; approvals cleared when edited; first approval lost

When a PO is Unapproved, has a first approval but no second approval, and the owner makes a meaningful change, Turbo clears the first and second approval and approver details. The submitted approver stays as the next first-stage approver. Resubmitting a rejected revision also resets approval, even with no change. Changes to a PO with no first approval do not reset anything.

## Approvals reset only for first-approved Unapproved POs

Lines 790-806

Asked as: draft edit email; no reset on draft; new PO reset approvals; edit sends no email

An edit resets approvals only when the PO is Unapproved, has a first approval and has no second approval. A PO that has no first approval is not reset, so draft edits send no new approval email. A new PO is never reset.

## Editing a rejected revision restarts its approval

Lines 808-812

Asked as: resubmit rejected revision; rejected revision approval again; asks approver again; rejected revision restart

A first-approved revision that was rejected and is saved again has its approvals reset, even when nothing changed. Turbo asks its first approver again.

## Approver email on new PO or reset

Lines 817-1015

Asked as: approver email not sent; no email to approver; notify approver after save; approver emailed on create

When a PO is created, Turbo notifies its approver once the save succeeds, if an approver is set. It does the same after an edit that resets approvals. It also does so when a revision with no first approval is resubmitted after rejection, or changes approver, total, currency, job, description, Scope of Services, division, category or attachment. A revision gets a revision email that shows the previous values that changed. A blank currency means the home currency, so filling it in sends no email.

## A blank currency counts as home currency in revision changes

Lines 817-831

Asked as: blank currency email; home currency email revision; currency filled in email; email on currency change

When Turbo decides whether to email the approver of a revision, a blank currency means the home currency. Filling in the home currency changes nothing.

## Revision approver is emailed after resubmit or relevant change

Lines 817-838

Asked as: revision email approver; resubmit email sent; approver emailed again; email after resubmit

A revision with no first approval sends its approver a new email after a resubmission, a new approver, a new total or currency, or a change to the job, description, scope of services, division, category or attachment.

## Revision email lists previous values that changed

Lines 940-989

Asked as: email shows old values; previous values email; email says none; changed values in email

The email for a revision shows the previous description, job, division, category, total, currency and Scope of Services change, and the attachment change (added, replaced or removed), only for what differs. A value that was blank shows as 'none'.

## A new PO notifies its approver, using a revision template for revisions

Lines 991-1015

Asked as: approval notification new PO; revision template email; notify approver on create; which email template revision

Turbo creates an approval notification for the approver only when one is set. A revision uses the revision email, and other POs use the approval-required email. Turbo sends it after the save succeeds.

## Only the creator can edit a PO

Lines 1030-1096

Asked as: not my PO; cannot edit someone else's PO; uid changed; only creator can edit

A new PO must have the signed-in user as owner (uid): "uid must be equal to the authenticated user's id". Only the creator can edit a PO: "only the creator can edit this purchase order". The owner (uid) cannot be changed: "uid cannot be changed". Without a signed-in user Turbo answers "authentication is required".

## Edit needs a signed-in user

Lines 1030-1041

Asked as: authentication required; not logged in save; signed out PO error; save needs login

Turbo refuses a create or edit of a purchase order without an authenticated user. The message is 'authentication is required'.

## New PO owner must be the signed-in user

Lines 1043-1056

Asked as: create PO for someone else; owner not me; uid must match user; create PO as other user

When a user creates a purchase order, Turbo refuses it unless the owner (uid) is the signed-in user. The message is 'uid must be equal to the authenticated user's id'.

## Owner cannot be changed on a PO

Lines 1085-1096

Asked as: change PO owner; transfer PO; reassign PO owner; owner cannot change

When a purchase order is edited, Turbo refuses a change of its owner (uid) with 'uid cannot be changed'.

## Only Unapproved POs can be edited

Lines 1098-1109

Asked as: cannot edit approved PO; status not unapproved; edit cancelled PO; edit closed PO

Turbo refuses to edit a PO whose status is not Unapproved: "only unapproved purchase orders can be edited". Create and update requests must keep the status Unapproved: "status must be Unapproved when creating or updating purchase orders". Other statuses change only through the dedicated actions.

## Locked field change on a revision is refused

Lines 1111-1125

Asked as: can't change field revision; revision field refused; revision locked field; revision blocks change

When a revision that awaits approval changes a field outside the editable list, Turbo refuses it with the message: only the total, currency, approvers, description, scope of services, division, category, job and attachment can change on a revised purchase order, and the budget confirmation only with a new job. This check runs before cleaning, so it compares the submitted values.

## Revision may keep the PO's job only if it is allowed

Lines 1126-1134

Asked as: change job on revision; revision job refused; move PO to other job; revision job error

A change of job on a revision is checked: it can move to another job, but it cannot add a job to a PO with none, remove the job, or change the job of a child PO. Turbo gives the refusal code and its message.

## New job on a revision clears category and budget confirmation

Lines 1135-1144

Asked as: category cleared job change; budget confirmation cleared; job change clears category; new job clears fields

When a revision changes the job, Turbo clears the category and the budget confirmation unless the request sets them again.

## PO group cannot be set or changed by edit

Lines 1148-1166

Asked as: po group error; set group on PO; group cannot be changed; po_group refused

A create or update cannot set or change a PO's group (po_group): "po_group can only be set when a purchase order group is created". Only the purchase order groups route assigns it.

## Status must stay Unapproved on create or edit

Lines 1168-1182

Asked as: status error on create; set PO active; status must be unapproved; create PO as active

A create or an edit of a purchase order through the collection is refused unless its status is Unapproved. Turbo says 'status must be Unapproved when creating or updating purchase orders'. A PO becomes Active, Cancelled or Closed only through the dedicated action routes.

## Reset clears approvals but keeps the chosen approver

Lines 1184-1205

Asked as: approver kept after reset; second approver cleared reset; reset keeps approver; approvals reset approver

When an edit resets the approvals, Turbo clears the first approval (approved) and the second approval and second approver. It keeps the approver that the request submitted as the next first-stage approver.

## Editing user must be able to use the PO's branch

Lines 1193-1195

Asked as: branch access denied; cannot use branch; no access to branch; branch not allowed for user

After cleaning the PO, Turbo checks that the signed-in user can use the branch of the record (EnsureUserCanUseRecordBranch). Its result decides whether the save goes on.

## Attachment duplicate check

Lines 1207-1239

Asked as: file already uploaded; duplicate attachment; same file another PO; attachment already used

Turbo hashes a newly uploaded attachment and refuses it if another PO has the same file: "This file has already been uploaded to another purchase order". Removing the attachment clears the stored hash. A revision cannot submit a hash itself.

## Division must be active

Lines 1242-1247

Asked as: inactive division; division not active; division disabled; division blocks save

Turbo checks that the PO's division is active before it validates the PO, and refuses a division that is not.

## Other edits send no approver email

Lines 1272-1280

Asked as: no email on edit; why no approver email; edit sends no notification; no email after edit

An edit to an Unapproved PO that does not reset approvals and is not a meaningful revision change sends no new notification.
