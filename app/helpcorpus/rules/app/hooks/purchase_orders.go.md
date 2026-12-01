<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/purchase_orders.go","sha256":"55275d5c415418f1c3d8edc1f6827fc6ef6b1cda2a943d9bdfc3aa0885b416e0","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/purchase_orders.go

## Approval total equals total except on recurring purchase orders

Lines 30-74

Asked as: approval total differs from total; approval amount wrong; why approval total not total; approval total recurring

On save, Turbo sets the approval total (approval_total) to the total. For a Recurring purchase order, it sets approval_total and the number of occurrences from the recurring calculation (CalculateRecurringPurchaseOrderTotalValue). For other types, occurrences is 0.

## Scope of Services is trimmed on save

Lines 35-38

Asked as: blank lines scope of services; extra spaces in scope; scope whitespace removed; scope text changed on save

Turbo drops blank lines at the start of the Scope of Services and whitespace at the end (NormalizeScopeOfServices). The rest prints as typed. A parent and its child PO are stored the same way, so they still match.

## One-Time and Cumulative POs lose end date and frequency

Lines 46-51

Asked as: end date disappeared; frequency gone one-time; end date cleared cumulative; why frequency removed

When a purchase order is One-Time or Cumulative, Turbo clears its end date (end_date) and frequency on save.

## Currency defaults to parent's, then home currency

Lines 76-88

Asked as: currency blank on purchase order; currency copied from parent; no currency set; currency missing defaulted

If a purchase order has no currency, Turbo copies its parent PO's currency when it has a parent with a currency. If it is still blank, Turbo uses the home currency.

## Currency must exist and foreign currency needs a rate

Lines 90-111

Asked as: referenced currency not found; no exchange rate foreign currency; currency rate missing error; foreign currency refused

Turbo refuses a purchase order whose currency is not found: "referenced currency not found". It refuses a foreign currency with no exchange rate: "selected foreign currency is missing an exchange rate".

## Approval total in home currency is calculated

Lines 112-112

Asked as: home currency total; approval total in home currency; converted approval amount; approval amount converted rate

Turbo sets the home-currency approval total (approval_total_home) to approval_total times the currency's exchange rate. It uses a rate of 1 when the currency gives none (CurrencyRateOrOne).

## Saving clears rejection

Lines 114-122

Asked as: rejection disappeared after save; rejected reason gone; rejection cleared on edit; resubmit clears rejection

Every create or update of a purchase order clears the rejected date, the rejection reason and the rejector. Turbo assumes the owner will resubmit.

## Branch comes from the job

Lines 124-151

Asked as: branch changed to job branch; job has no branch; referenced job not found; branch wrong after job

When a PO has a job, Turbo sets the PO's branch to the job's branch. It refuses a job that is not found ("referenced job not found") or has no branch ("referenced job is missing a branch").

## Branch defaults to owner's default branch without a job

Lines 152-175

Asked as: branch blank no job; default branch missing; admin profile default branch; branch set to my default

When a PO has no job and its branch is blank, Turbo uses the default branch (default_branch) on the owner's admin profile. It refuses if the profile is missing ("error looking up admin profile") or has no default branch ("your admin_profiles record is missing a default_branch"). A branch the owner chose is kept.

## Vendor is required and must be active

Lines 203-297

Asked as: no vendor selected; vendor inactive error; vendor not found; supplier not active

A purchase order needs a vendor ("vendor is required"). The vendor must exist ("vendor not found") and have status Active ("provided vendor is not active").

## Kind is required and controls whether a job is allowed

Lines 216-268

Asked as: expenditure kind missing; kind does not allow job; project kind needs job; kind not valid error

A PO needs an expenditure kind ("kind is required"), and the kind must exist ("invalid expenditure kind"). A PO with a job is refused if the kind does not allow jobs ("selected kind does not allow job"). The Project kind requires a job ("a job is required for the project expenditure kind").

## Total must be greater than zero and within the maximum

Lines 299-311

Asked as: total zero not allowed; amount above maximum; negative total refused; total too high

Turbo refuses a total of 0 or less: "total must be greater than 0". It also refuses a total above the maximum approval total (MAX_APPROVAL_TOTAL).

## Child PO needs an active Cumulative parent that is not a child

Lines 313-367

Asked as: parent PO not active; parent must be cumulative; parent is already child; child needs parent

A child PO's parent must exist ("parent PO not found"). The parent must not itself be a child ("parent PO cannot be itself a child"). It must have status Active ("parent PO must be active") and be Cumulative ("parent PO must be cumulative").

## Child PO must match parent's fields and currency

Lines 369-437

Asked as: child fields must match parent; child currency mismatch; child must be one-time; child description differs parent

A child PO's job, payment type, category, description, Scope of Services, vendor and kind must equal its parent's. The error is "field X must match parent PO's X". Its currency must match too ("child PO currency must match parent PO currency"), and a blank currency takes the parent's. A child must be One-Time ("child POs must be of type One-Time").

## Only one open child PO per parent

Lines 373-403

Asked as: second child PO refused; another child still open; child already exists for parent; parent has open child

Turbo refuses a child PO if another child of the same parent is not Closed or Cancelled: "other child POs that are not 'Closed' or 'Cancelled' already exist". The PO being edited is not counted, so an existing child can be edited or revised.

## Date must be valid

Lines 440-452

Asked as: invalid PO date; date format wrong; date rejected on purchase order; bad date entered

The PO date must be a valid date in YYYY-MM-DD form: "date must be a valid date".

## Owner, approver and second approver must be active users

Lines 455-523

Asked as: inactive owner staff; approver not active user; second approver inactive; deactivated user on PO

The owner must be active ("the selected staff member is not an active user"). The approver must be active ("the selected approver is not an active user"). A priority second approver, if set, must be active ("The selected priority second approver is not an active user").

## Recurring PO end date and frequency rules

Lines 505-520

Asked as: recurring end date error; recurring frequency required; end date too far; end date before start

A Recurring PO needs an end date and a frequency. The end date must be after the start date and within RECURRING_MAX_DAYS days of it. A non-recurring PO must have no end date and no frequency.

## Description needs at least 4 characters

Lines 521-521

Asked as: description too short; short description error; description minimum length; at least 4 characters

A purchase order description shorter than 4 characters is refused: "must be at least 4 characters".

## Job must be active, match branch and have the division

Lines 528-551

Asked as: job not active; branch does not match job; division not allocated to job; job closed on PO

A PO's job must exist ("invalid job reference") and have status Active ("Job status must be Active"). The PO's branch must match the job's ("branch must match the selected job"). The division must be allocated to the job. Turbo checks the allocation only on create or when the job or division changes, so older POs can still be edited for other fields.

## Category must belong to the job

Lines 553-557

Asked as: category not on job; category wrong for job; category on PO without job; category belongs other job

Turbo checks the category only on create or when the job or category changes. The category must exist ("category not found") and belong to the PO's job ("category must belong to the selected job"). A PO without a job can't have a category.

## Covered within project budget needs a project job

Lines 559-572

Asked as: covered within budget refused; budget confirmation project job; covered budget not allowed; budget confirmed proposal job

A PO can be marked covered within project budget only when it has a job that is a project. With no job, or with a proposal job, Turbo refuses: "covered within project budget may only be confirmed for purchase orders linked to a project job".

## Approver must be valid for the approval policy

Lines 580-621

Asked as: approver not valid first stage; wrong approver for PO; not first-stage approver; approver not allowed amount

The approver must be a first-stage approver for the PO's division, kind, amount and job, or the owner approving a small PO. Otherwise Turbo refuses: "selected approver is not valid for first-stage approval". The policy uses the home-currency approval total and is built for the owner.

## Second approval requires a valid priority second approver

Lines 623-634

Asked as: second approver required; priority second approver invalid; no second stage approvers; second approval needed error

When the policy requires a second approval, the PO needs a priority second approver: "priority second approver is required when second approval is required". That person must be a second-stage approver ("selected priority second approver is not valid for second-stage approval"). Turbo also refuses when no first-stage or second-stage approvers are configured.

## Priority second approver is cleared when not required

Lines 635-637

Asked as: second approver removed automatically; priority second approver disappeared; second approver cleared; second approver not needed

When the policy needs no second approval, Turbo clears any priority second approver set on the PO.

## Meaningful-change check ignores approval and status fields

Lines 643-661

Asked as: edit not counted as change; status change resets approval; meaningful change check; approval fields ignored edit

When Turbo decides whether an edit is meaningful, it ignores these fields: approved, second_approval, second_approver, rejector, rejected, rejection_reason, cancelled, canceller, closed, closer, closed_by_system, po_number and status.

## Revision can change only some fields

Lines 663-718

Asked as: cannot edit revised field; revision locked fields; only some fields editable revision; revision change refused

On a revision that awaits approval, only the total, currency, approvers, description, Scope of Services, division, category, job and attachment can change. The budget confirmation, covered within project budget, can change only with a new job. Other changes are refused with "only the total, currency, approvers, description, scope of services, division, category, job and attachment can change on a revised purchase order, and the budget confirmation only with a new job".

## Revision job change rules

Lines 720-739

Asked as: move job on revision; add job to revision; remove job revision refused; child job change refused

A revision can move a PO from one job to another. It can't add a job to a PO that has none ("a revision cannot add a job to a purchase order that has none"). It can't remove the job ("a revision cannot remove the job"). A child PO must keep its parent's job ("a child purchase order must keep the job of its parent").

## Category check runs only on create or job/category change

Lines 741-774

Asked as: old category mismatch edit; category check when editing; category on PO without job; category blocked saving

Turbo checks that the category belongs to the job only when the PO is new or its job or category changed. Older POs with a mismatched category can still be edited for other fields. A category on a PO with no job is refused.

## Missing category gives not-found error

Lines 761-774

Asked as: category not found error; category belongs other job; blank category check; category error message

If the category does not exist, Turbo says "category not found". If it belongs to another job, it says "category must belong to the selected job". A blank category passes this check.

## Editing resets first approval

Lines 790-815

Asked as: edit cleared my approval; approval reset after edit; resubmit rejected revision; approval gone after change

When a PO has a first approval but no second approval, a meaningful edit clears the approval and the second approval. The approver is set to the one submitted, and the approver is notified. A rejected revision that is resubmitted resets even with no changes. Edits to a PO with no first approval do not reset and do not notify, except for revision changes that need an approver email.

## Revision changes that email the approver

Lines 817-838

Asked as: approver emailed revision change; email approver when job changes; no email revision; revision change email sent

On a revision with no first approval, Turbo emails the approver after a resubmission following rejection. It also emails after a new approver, total, currency (compared by effective code, so a blank equals home), job, description, Scope of Services, division, category or attachment. Other changes send no email.

## Attachment change is reported as added, replaced or removed

Lines 840-861

Asked as: attachment added replaced removed; attachment message on update; file replaced notice; attachment removed on save

Turbo describes an update's effect on the attachment as "added" (none before), "replaced" (a new file or name over an existing one) or "removed" (blank after, no upload). It reports nothing when the attachment is kept.

## Revision email shows approval total with currency

Lines 863-867

Asked as: revision email wrong total; recurring email amount; email currency shown; email approval amount wrong

The revision approval email shows the approval total (approval_total) of the purchase order, formatted with its currency. On a recurring purchase order the total is only one occurrence, so the email shows the approval total and not the total. A blank currency is resolved by EffectiveCurrencyCode.

## Revision email names the job by number and description

Lines 869-881

Asked as: job shown in email; job id instead of name; revision email job number; email job text blank

The revision approval email shows the job as its number followed by its description. When the purchase order has no job, the job text is blank. When the job record cannot be found, the email shows the raw job ID.

## Revision email names the division by code and name

Lines 883-895

Asked as: division code in email; raw division id email; division name in email; email division blank

The revision approval email shows the division as its code followed by its name. When the purchase order has no division, the division text is blank. When the division record cannot be found, the email shows the raw division ID.

## Revision email names the category by name

Lines 897-909

Asked as: category name in email; category id shown email; email category blank; revision email category

The revision approval email shows the category by its name. When the purchase order has no category, the category text is blank. When the category record cannot be found, the email shows the raw category ID.

## Revision email shows previous values

Lines 911-989

Asked as: previous value none; email shows old values; scope added changed removed; revision email changes listed

The revision approval email shows each previous value only where it changed. A blank previous value shows as "none". Scope of Services shows as added, changed or removed, and the attachment as added, replaced or removed.

## New POs notify the approver

Lines 991-1015

Asked as: approver not notified new PO; no notification no approver; email after save; new PO notification sent

After a new PO is created, Turbo notifies its approver to approve it. A revision gets the revision email. The email is sent only after the save succeeds. Nobody is notified if there is no approver.

## Revision approver email uses a distinct template

Lines 995-1002

Asked as: revision email template; which email approver gets; revision approver email wrong; po revision approval required

For a revision, the approver receives the email po_revision_approval_required, not the new-PO email. It goes to the revision's approver, and a PO with no approver sends nothing.

## Editing is blocked when expense editing is off

Lines 1024-1026

Asked as: expense editing closed; cannot edit expenses; editing is off; editing locked currently

Turbo refuses a PO create or update when expense editing is closed (checkExpensesEditing). The refusal comes from that check in another file.

## Only the creator can create or edit a PO as themself

Lines 1028-1096

Asked as: someone else cannot edit; uid must equal user; cannot change owner; only creator edits

A new PO's owner must be the signed-in user: "uid must be equal to the authenticated user's id". Only the creator can edit it ("only the creator can edit this purchase order"). The owner can't change ("uid cannot be changed"). A signed-in user is required ("authentication is required").

## Approval requires an authenticated user

Lines 1028-1041

Asked as: not signed in; authentication required error; logged out save; no user session

Turbo refuses to create or edit a purchase order when nobody is signed in, with "authentication is required".

## New PO must be owned by the signed-in user

Lines 1043-1096

Asked as: create PO for someone else; owner must be me; uid mismatch error; new PO wrong owner

When a PO is created, its owner (uid) must equal the signed-in user. Otherwise Turbo says "uid must be equal to the authenticated user's id". On update, only the creator can edit ("only the creator can edit this purchase order") and the owner cannot change ("uid cannot be changed").

## Only Unapproved POs can be edited

Lines 1098-1109

Asked as: cannot edit approved PO; edit closed PO; only unapproved editable; edit cancelled purchase order

A purchase order can be edited only while its status is Unapproved: "only unapproved purchase orders can be edited". A create or update must keep status Unapproved. Turbo changes to Active, Cancelled or Closed only through the dedicated actions.

## Revision edits are checked against locked fields before cleaning

Lines 1110-1134

Asked as: revision_field_locked error; locked field revision edit; changing locked field approved PO; revision edit refused fields

When the creator edits a revision of an approved PO, Turbo compares the submitted values with the original. It refuses a change to any field outside the editable list (total, currency, approvers, description, scope of services, division, category, attachment, job) with code revision_field_locked and the message "only the total, currency, approvers, description, scope of services, division, category, job and attachment can change on a revised purchase order, and the budget confirmation only with a new job".

## Editing a revision cannot add or remove a job, or move a child's job

Lines 1126-1134

Asked as: job change on revision refused; child job move; add job to revision; remove job from revision

On a revision, Turbo refuses a job change in three cases. A child PO must keep its parent's job ("a child purchase order must keep the job of its parent"). A PO with no job cannot get one ("a revision cannot add a job to a purchase order that has none"). A PO with a job cannot lose it ("a revision cannot remove the job"). Moving from one job to another is allowed.

## New job on a revision clears category and budget confirmation

Lines 1135-1144

Asked as: category cleared after job change; budget confirmation cleared; changed job category gone; job change clears category

When a revision changes the job, Turbo clears the category and covered within project budget unless the request sets them again.

## PO group can't be changed by create or update

Lines 1148-1166

Asked as: po group cannot change; po_group error; group set on create; change purchase order group

Turbo sets a PO's group only when it creates a purchase order group. Create or update requests can't set or change it: "po_group can only be set when a purchase order group is created".

## Revised PO status must stay Unapproved on edit

Lines 1167-1182

Asked as: status must be unapproved error; set status active on save; status cancelled create refused; status wrong on create

A create or update of a purchase order through the collection must keep status Unapproved. Turbo refuses any other status with "status must be Unapproved when creating or updating purchase orders". Active, Cancelled and Closed come only from the dedicated action endpoints.

## Owner must be allowed to use the PO's branch

Lines 1193-1193

Asked as: not allowed to use branch; branch permission error; cannot use this branch; branch access denied

After cleaning, Turbo checks the signed-in user may use the PO's branch (EnsureUserCanUseRecordBranch). The refusal comes from that function.

## Resetting approvals keeps the submitted approver

Lines 1197-1205

Asked as: approver kept after reset; second approver cleared reset; resubmitted approver kept; reset keeps approver

When a meaningful edit resets a first-approved PO, Turbo clears the first approval, the second approval and the second approver. It keeps the approver the creator submitted as the next first-stage approver.

## Duplicate attachment is refused

Lines 1207-1240

Asked as: file already uploaded; same attachment another PO; duplicate receipt file; attachment already used

Turbo hashes a new attachment. It refuses a file already on another purchase order: "This file has already been uploaded to another purchase order". Removing the attachment clears the stored hash. Keeping it leaves the hash unchanged.

## Division must be active

Lines 1242-1247

Asked as: inactive division error; division not active; closed division on PO; division validation error

The PO's division must be active (EnsureActiveDivision). Otherwise Turbo refuses with a validation error on division.

## Edit of a PO sends approver notification when it resets or revision changes

Lines 1254-1281

Asked as: approver notified after edit; no notification on update; reset notification email; update sends approver email

After a successful validation, a new PO creates an approval notification for the approver. An update creates one when approvals were reset or when a revision change needs an approver email. Otherwise no notification is made. Turbo sends the email after the save succeeds.
