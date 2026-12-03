<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/project_workflow_guards.go","sha256":"57cea4f6a991029909177e54ca672a0172a5cb2940286f43f6b5aa171379da7f","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/project_workflow_guards.go

## Validated project save is void if the job changes afterwards

Lines 54-71

Asked as: project save lost after edit; changed job after validating; save refused job changed; project write rejected after edit

Turbo accepts a project job save made outside a workflow action only when the job's fields are unchanged since validation. It compares every field except id, created and updated. If any field differs, Turbo refuses with "project writes require the validated job action".

## Workflow actions are recorded on the job

Lines 81-86

Asked as: what workflow marks on job; job marked during transition; validation step on transition; job operation flag stuck

When a controlled job transition runs, Turbo marks the job with the operation, runs the strict job validation, and then clears the mark.

## Missing sign-in is refused when a claim is required

Lines 90-93

Asked as: not signed in error; need to log in; action fails when logged out; sign in required

When an action needs a claim and nobody is signed in, Turbo refuses it with 'authentication is required'.

## Missing claim message lists the claims accepted

Lines 94-104

Asked as: which claim do I need; claim required error; any of these claims; missing permission either role

When a person lacks every required claim, Turbo refuses with 'a user with the X claim is required'. If several claims are accepted, the message joins their names with ' or '. Holding any one of them is enough.

## Project write needs the job claim, except value approval

Lines 107-116

Asked as: cannot save project; no permission edit project; job claim missing; approve value without claim

Saving a project (not a proposal) requires a user with the job claim. Approving or restoring a project value (approve_value, restore_value) skips that claim check. Proposals skip these project checks. Without the claim the message is "a user with the job claim is required".

## Proposals skip the project job-write checks

Lines 107-110

Asked as: proposal saves without checks; why proposal not validated; proposal job write rules; proposal skips checks

When a job write is checked by validateProjectJobWrite, Turbo skips the claim, whole-dollar, new-project and change checks if the job is a proposal. Those checks apply only to projects.

## Project value must be whole dollars

Lines 117-119

Asked as: project value has cents; cents in project value; decimal project amount; project value rounding error

Turbo refuses a project whose value (project_value) has cents. The message is "project value must use whole dollars".

## New projects need an approved project request when required

Lines 120-128

Asked as: cannot create project; project request approval required; new project blocked; create project without request

When project request approval is required, Turbo refuses to create a project except through job creation from an approved project request. The message is "create projects through an approved project request".

## User deletion blocked by retained authorization records

Lines 142-156

Asked as: cannot delete user; delete user error; user has project requests; remove employee account blocked

A user cannot be deleted if they appear as creator, approver, rejector, uploader or FN agreement setter on project requests or attachments, or as request creator or created-by on jobs. The message is "user identity is retained in project authorization records".

## User who manages a job cannot be deleted

Lines 157-194

Asked as: delete user who manages job; manager of job delete; reassign job manager first; user still job manager

A user cannot be deleted while they are the manager of any job, project or proposal. The message is "user is the manager of one or more jobs".

## Request checklist versions must be sequential

Lines 198-214

Asked as: checklist version number wrong; next checklist version; request checklist version error; checklist version mismatch

A new request checklist must have the next version number for its scope (latest plus one). Otherwise the message is "the next <scope> request checklist version is <n>". Its questions must also be valid.

## Saved request checklists cannot change or be deleted

Lines 215-219

Asked as: edit saved checklist; delete request checklist; change checklist after saving; checklist locked

Turbo refuses to edit or delete a saved request checklist. The message is "a saved request checklist cannot change; add the next version".

## Request, allocation and attachment writes need workflow actions

Lines 221-249

Asked as: cannot edit project request; allocation edit refused; delete attachment not allowed; use workflow button

Project requests, request allocations and attachments cannot be created, edited or deleted outside the project workflow actions. The messages are "use the project workflow actions" and "use the project workflow delete action".

## Attachment must belong to exactly one request or job

Lines 227-231

Asked as: attachment with no job; attachment linked to both; attachment request and job error; orphan attachment

A project attachment must have either a request or a job, not both and not neither. The message is "an attachment must belong to one request or job".

## Approved project evidence cannot be edited

Lines 232-234

Asked as: edit approved attachment; approved document locked; change approved evidence; approved file cannot change

An approved attachment on a job cannot be edited. The message is "approved project evidence cannot be edited".

## Attachment values must be whole dollars

Lines 235-240

Asked as: attachment amount cents; previous project value cents; approval max value decimal; attachment dollars error

Attachment project value, previous project value and approval max value must be whole dollars. Otherwise the message is "<field> must use whole dollars".

## Initial project approval cannot be deleted

Lines 250-253

Asked as: delete initial approval; remove first approval; initial approval attachment delete; cannot remove original approval

An approved initial project approval attachment cannot be deleted. The message is "initial project approval cannot be deleted".

## Delete later approvals first

Lines 254-262

Asked as: cannot delete approved attachment; pending changes block delete; later approvals must go first; delete attachment refused pending

Deleting an approved attachment is refused while the job has pending attachments or attachments approved later (higher approval sequence). The message is "delete pending or later project changes first".

## Job number cannot switch between project and proposal

Lines 270-274

Asked as: change job number to proposal; project number to proposal; job number type change; convert proposal to project number

Turbo refuses to edit a job number so that it changes between a project number and a proposal number. The message is "a job number cannot switch between project and proposal".

## Project writes must use the validated workflow

Lines 275-284

Asked as: project save outside workflow; project save refused; save project directly; bypass workflow save error

Project saves outside the workflow actions or a validated job save are refused with "project writes require the validated job action". The validation is tied to the exact record content, so changing it afterwards invalidates it.

## Proposals bypass the project job guard

Lines 275-277

Asked as: proposal save checks skipped; proposal bypasses project guard; why proposal ignored checks; proposal skips job guard

When a proposal is saved, the job guard lets it through without the project checks (validated action, whole dollars, client, value, rate sheet and creation history). Only the number-switch check applies to it.

## Project job writes outside a workflow are refused

Lines 278-283

Asked as: project job save refused; save job outside workflow; validated state missing; job save not allowed

When a project job is saved with neither a workflow action nor a matching validated state, Turbo refuses with 'project writes require the validated job action'. The validation counts only if the record has not changed since it was validated.

## Project value must be whole dollars on save

Lines 285-287

Asked as: cents on save project; project value save error decimals; saving project value with cents; project amount save fails

When a project is saved through the job guard, Turbo refuses a project_value with cents. The message is 'project value must use whole dollars'.

## Value restoration is checked against approval history

Lines 288-292

Asked as: restore project value failed; restore doesn't match approval; undo value change refused; revert project value

When a project's value is restored (restore_value), Turbo first checks that the restoration matches the latest approved change. Otherwise it refuses the restore.

## New projects need an approved request when required

Lines 294-302

Asked as: create project setting on; new project needs request setting; project requires approved request; new project request setting

When the setting that requires job request approval is on, Turbo refuses a new project unless it comes from the create-job step of an approved request. The message is 'create projects through an approved project request'.

## Project client changes only through merge or change client

Lines 303-308

Asked as: change project client; client cannot be changed; switch client on project; client field locked

A project's client cannot change by a normal edit. Only a client merge or the change-client action may change it. The message is "project client is immutable".

## Project value changes require approval

Lines 309-311

Asked as: change project value edit; edit project amount refused; project value locked; update value needs approval

Changing the value of an existing project (project_value) works only through value approval or value restoration. Other edits are refused with "project value changes require approval".

## Set rate sheet changes only via rate sheet history

Lines 312-316

Asked as: change rate sheet; rate sheet locked; update rate sheet on project; switch project rates

Once a project has a rate sheet, it can change only through the rate sheet history action. The message is "change a project's rate sheet from its rate sheet history". Setting the first rate sheet is a normal job edit.

## Project creation history is protected

Lines 318-322

Asked as: edit created by; change created date project; request created date locked; creator field locked

The request creator, request created and submitted dates, creator (created_by) and creation completed fields of a project change only during job creation. Other changes are refused with "project creation history is protected".

## Job with attachments cannot be deleted

Lines 327-339

Asked as: delete job with attachments; cannot delete job files; job has attachments delete error; remove job with documents

A job that still has project attachments cannot be deleted. The message is "delete permitted project attachments before deleting this job".

## Approval limit must be positive whole dollars

Lines 340-345

Asked as: approval limit invalid; max value error; authorization limit cents; negative approval limit

A project authorization limit (max_value) must be a positive whole number no greater than 9007199254740991. Otherwise the message is "approval limit must be positive whole dollars no greater than 9007199254740991".

## Approval limit needs a project_authorization assignment

Lines 346-357

Asked as: approval properties error; limit not attached to claim; project authorization assignment missing; approval limit no assignment

Project authorization properties can attach only to a user's project_authorization claim assignment. Otherwise the message is "properties require a project_authorization assignment".

## Approval limit checks run on create and update

Lines 358-361

Asked as: approval props save error; approval limit on update; limit record invalid; approval limit create fails

Turbo applies the approval limit checks to a project approval property record (project_authorization_props) when it is created and when it is updated. The limit must be positive whole dollars, and the record must belong to a project_authorization assignment.

## Project request is checked as a future job

Lines 363-374

Asked as: validate project request as job; request job check fails; job checks on request; request validation error job

Turbo checks a project request by copying its fields onto a new, unsaved job, without assigning a job number. The job's status (status) comes from the request's project status (project_status). Its authorizing document (authorizing_document) is set to "PA". The normal job checks (validateJob) then run on this copy.

## Request validation ignores open proposals

Lines 375-386

Asked as: proposal in progress request validation; linked proposal request error; awarded proposal needed; request ignores submitted proposal

When checking a project request, Turbo ignores the linked proposal if it is In Progress or Submitted. The proposal must be Awarded only when the job is created.

## Request validation checks rate sheet draft or active sheet

Lines 387-402

Asked as: request rate sheet not active; proposed rates draft request; rate sheet inactive request error; request rates check fails

A project request is validated against its proposed rates draft if it has one. Otherwise its rate sheet must be active. The First Nations answer is not checked here.

## Request branch must exist and be active

Lines 403-409

Asked as: request has no branch; inactive branch request; pick branch project request; branch error on request

A project request needs a branch, and the branch must be active. The messages are "branch is required" and "branch must be active".

## Value restoration only for latest approved change

Lines 414-424

Asked as: restore older value; which value can I restore; restore previous value limits; restore value only latest

Restoring a project value is allowed only back to the stored previous value of the latest approved change (by approval sequence). The initial approval cannot be restored, and the job must currently hold that change's value. Otherwise the message is "restore only the latest approved change's stored previous value".

## Pending value changes block restoration

Lines 425-431

Asked as: cannot restore project value; pending attachment blocks restore; unapproved attachments restore; restore blocked pending changes

A project value cannot be restored while any of its project attachments are not Approved. The message is "delete pending project value changes before restoration".
