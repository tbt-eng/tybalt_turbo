<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/project_workflow_guards.go","sha256":"7867551c15c297b3e3a8738625a1c4a1ca00b7f48aa6ba16447ecc4f4a91b1f7","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/project_workflow_guards.go

## Claim-guarded workflow action needs a signed-in user

Lines 90-93

Asked as: not signed in project action; authentication required error; action refused logged out; no user session project; project button does nothing when logged out

When a project workflow action that checks claims runs with no signed-in user, Turbo refuses it. The message is "authentication is required".

## Missing required claim refuses the action with a claim message

Lines 94-104

Asked as: missing permission message project; can't perform project action; need claim to edit project; access denied project workflow; which permission do I need

A claim-checked project workflow action refuses a user who holds none of the required claims. The message is "a user with the <claim> or <claim> claim is required", and it lists every claim the action accepts, joined by "or".

## Any one of the listed claims is enough

Lines 95-101

Asked as: have one of the permissions; only need one role; still blocked with some access; partial permission project action; which of these roles works

When a project workflow action accepts several claims, a user who holds at least one of them passes the check. The user does not need all of them.

## Project job writes need the job claim

Lines 107-116

Asked as: can't edit project job; job permission needed; can't save job changes; locked out of job editing; no rights to change job

Writing a project job (not a proposal) requires a user with the job claim. The exception is the approve-value and restore-value actions, which skip this claim check. Proposals skip this whole check.

## Project value must be whole dollars

Lines 117-119

Asked as: cents in project value; decimal project amount; project amount rejected; fraction of dollar value; project value won't save

Turbo refuses a project with a fractional project value. The message is "project value must use whole dollars".

## New projects need an approved project request when approval is required

Lines 120-128

Asked as: can't create new project; project request required first; new project blocked; how to start a project; create project without request

When project request approval is required (IsJobRequestApprovalRequired), a new project can be created only by the create-job action. Otherwise Turbo refuses with "create projects through an approved project request".

## Project value changes need approval

Lines 129-136

Asked as: change project value rejected; edit project amount; can't update project budget; increase project value; project total won't change

Changing the project value of an existing project is refused with "project value changes require approval". Only the approve-value and restore-value actions may change it.

## Cannot delete user kept in project authorization records

Lines 142-156

Asked as: can't delete user account; remove user blocked; user tied to project request; deleting employee fails; user still linked to attachments

Deleting a user is refused with "user identity is retained in project authorization records" if they are the creator, approver or rejector of a project request. The same applies if they are the uploader, approver, rejector or FN agreement setter of an attachment, or the request creator or creator of a job.

## Cannot delete user kept in division proposals

Lines 157-167

Asked as: can't delete user with proposals; user linked to division proposal; remove user who declined proposal; proposal author deletion error; delete staff who proposed

Deleting a user who proposed or declined a division proposal is refused with "user identity is retained in division proposals".

## Cannot delete user who manages a job

Lines 168-205

Asked as: remove manager of job; user manages jobs can't delete; reassign job manager first; delete user who runs project; employee still job manager

Deleting a user who is the manager of any job, project or proposal, is refused with "user is the manager of one or more jobs".

## Request checklist versions must be sequential

Lines 209-225

Asked as: checklist version number wrong; next checklist version; request checklist numbering error; invalid checklist questions; new checklist version rejected

A new request checklist must have a version number one higher than the latest for its scope. Otherwise Turbo refuses with "the next <scope> request checklist version is N". Turbo also refuses checklists whose questions are invalid.

## Saved request checklists cannot change or be deleted

Lines 226-230

Asked as: can't edit saved checklist; delete request checklist fails; change old checklist; saved checklist locked; update finished checklist

Editing or deleting a saved request checklist is refused with "a saved request checklist cannot change; add the next version".

## Project requests, allocations and attachments need workflow actions

Lines 231-260

Asked as: can't edit project request directly; delete allocation not working; attachment edit refused outside workflow; change request from list; remove attachment button fails

Creating or updating a project request, request allocation or job attachment outside the project workflow actions is refused with "use the project workflow actions". Deleting one is refused with "use the project workflow delete action".

## Attachment must belong to one request or job

Lines 238-242

Asked as: attachment linked to two things; attachment with no job or request; attach file to both; orphan attachment error; attachment must link once

A job attachment must link to exactly one of a request or a job. Otherwise Turbo refuses with "an attachment must belong to one request or job".

## Approved project evidence cannot be edited

Lines 243-245

Asked as: edit approved attachment; approved evidence locked; change approved document; can't modify approved file; update signed off evidence

Editing a job attachment that is attached to a job and has status Approved is refused with "approved project evidence cannot be edited".

## Attachment values must be whole dollars

Lines 246-251

Asked as: attachment cents amount; fractional attachment value; approval max cents; previous value decimal; attachment dollars rejected

An attachment's project_value, previous_project_value and approval_max_value must be whole dollars. Otherwise Turbo refuses with "<field> must use whole dollars".

## Initial project approval cannot be deleted

Lines 261-264

Asked as: delete first project approval; remove initial approval; can't delete original approval; job's first approval stuck; erase starting approval

Deleting the initial approved attachment of a job is refused with "initial project approval cannot be deleted".

## Approved changes are deleted newest first

Lines 265-274

Asked as: delete approved change order; remove older approved change; pending changes block deletion; undo approved change; delete approval out of order

Deleting an approved job attachment is refused if the job has any non-approved attachment or an approved one with a higher approval sequence. The message is "delete pending or later project changes first".

## Job number cannot switch between project and proposal

Lines 281-285

Asked as: switch project to proposal number; change job number type; renumber project as proposal; job number won't change; convert proposal number to project

Changing a job's number so that it switches between project and proposal numbering is refused with "a job number cannot switch between project and proposal".

## Project writes require the validated job action

Lines 286-294

Asked as: project save not validated; changed project data blocked; validate job before saving; project write refused outside workflow; edited project changed after check

A project write outside a workflow action must have passed the validated job action, and its data must be unchanged since validation. Otherwise Turbo refuses with "project writes require the validated job action". Proposals are not subject to this guard.

## Value restoration only to latest approved change's previous value

Lines 299-303

Asked as: restore old project value; undo value change; revert project amount; previous value restore fails; rollback project value

Restoring a project value works only for the latest approved change (highest approval sequence). It must not be the initial approval, and the stored previous value must match. Otherwise Turbo refuses with "restore only the latest approved change's stored previous value".

## Project client changes only through a client merge

Lines 314-319

Asked as: change client on project; switch project client; can't update project client; move project to other client; client field locked

Changing the client on an existing project is refused with "project client is immutable". Only the merge action and the change-client action are allowed to do it. A client merge is an absorb.

## Rate sheet change goes through rate sheet history

Lines 323-327

Asked as: edit rate sheet on project; change project rates; rate sheet won't update; update rates normal edit; new rate sheet blocked

Once a project has a rate sheet, changing it in a normal edit is refused with "change a project's rate sheet from its rate sheet history". Only the rate-sheet action may change it. Setting the first rate sheet is a normal job edit.

## Project creation history is protected

Lines 329-333

Asked as: change project creator; edit creation date project; project created by field locked; altered submission history; change who requested project

Changing request_creator, request_created, request_submitted, created_by or creation_completed on a project is refused with "project creation history is protected". Only the create-job action may change them.

## Job with attachments cannot be deleted

Lines 338-350

Asked as: delete job with attachments; job won't delete; remove job files first; job deletion blocked; delete project with documents

Deleting a job that still has attachments is refused with "delete permitted project attachments before deleting this job".

## Approval limit must be positive whole dollars

Lines 351-356

Asked as: approval limit too large; approval max invalid; negative approval limit; authorization limit cents; limit value rejected

A project authorization limit (max_value) must be a positive whole number of dollars of at most 9007199254740991. Otherwise Turbo refuses with "approval limit must be positive whole dollars no greater than 9007199254740991".

## Approval limit needs project_authorization claim

Lines 357-368

Asked as: approval limit wrong claim; set limit on user claim; authorization limit not allowed; project limit claim error; limit only for project authorization

A project authorization limit can attach only to a user claim whose claim is project_authorization. Otherwise Turbo refuses with "properties require a project_authorization assignment".

## Project request is validated as a future job

Lines 375-384

Asked as: validate project request; request check fails; preview job from request; request validation errors; test project request before submit

Turbo validates a project request by building the job it would create, with authorizing document "PA". The job's status comes from the request's project status. It runs the normal job validation.

## Open proposal is ignored when validating a request

Lines 386-397

Asked as: proposal blocks request check; linked proposal in progress; submitted proposal request error; request ignores open proposal; proposal status request validation

When validating a project request, a linked proposal whose status is In Progress or Submitted is left out of the check. Only job creation requires the proposal to be Awarded.

## Request checks proposed rates draft or active rate sheet

Lines 398-413

Asked as: rate sheet request check; proposed rates draft error; inactive rate sheet project; request rates not active; First Nations answer check

When validating a project request, Turbo checks the proposed rates draft if there is one. Otherwise the job's rate sheet must be active. The First Nations agreement answer is not checked here.

## Request branch must exist and be active

Lines 414-420

Asked as: request branch missing; inactive branch on request; branch required project request; choose branch for request; branch not active error

Validating a project request refuses a missing branch with "branch is required". An inactive branch is refused with "branch must be active".

## Pending value changes block restoration

Lines 436-442

Asked as: can't restore project value; pending value changes block; restoration refused project; clear pending amount changes; restore value stuck

Restoring a project's value is refused while any non-approved project value change exists. The message is "delete pending project value changes before restoration".
