<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/project_workflow_guards.go","sha256":"319cf7e29819f16ba1ebea9640410bb6d13fa5c4ef4f6ee7543f94f7509606d7","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/project_workflow_guards.go

## Workflow actions carry a mutation type that a request body cannot set

Lines 18-86

Asked as: cannot set job operation in request; request body changing job action; job type rejected in json; workflow field ignored from api

Turbo marks a job with the workflow operation (request, create_job, approve_value, restore_value, merge, value, delete, change_client or rate_sheet) only through its own code. A JSON request body cannot supply it. ProcessJobWorkflow applies normal job validation within that controlled transition.

## Project writes need authentication and the job claim

Lines 90-106

Asked as: not signed in error; need claim to save project; access denied on project; missing permission for project

When requireClaim runs, Turbo refuses an unauthenticated actor with "authentication is required". An actor without any of the required claims gets "a user with the <claims> claim is required", with the claim names joined by " or ". Holding any one of the listed claims is enough.

## Project writes need the job claim, except value approvals

Lines 107-116

Asked as: cannot save project without job permission; project save refused no access; who can save a project; job permission needed to edit project

Saving a project (not a proposal) requires a user with the job claim. Approving or restoring a project value (approve_value, restore_value) skips this claim check. Proposals skip all of these project checks. If nobody is signed in, Turbo says "authentication is required". Otherwise it says "a user with the job claim is required".

## Project value must be whole dollars

Lines 117-119

Asked as: cents in project value; decimal project value error; project amount with cents; why won't project value save

Turbo refuses to save a project whose project value (project_value) has cents. It says "project value must use whole dollars".

## New projects need an approved project request when approvals are on

Lines 120-128

Asked as: cannot create new project; new project blocked; project without request; approval required before creating project

When job request approval is required, Turbo refuses to create a project outside the create-job step of a project request. It says "create projects through an approved project request".

## Project client cannot change except by merge or change client

Lines 129-132

Asked as: cannot change project client; change client on project; project client locked; move project to another client

Turbo refuses to change an existing project's client unless the action is a client merge, or (in the save guard) a change-client action. The guard says "project client is immutable". The write validation says "project client can change only through a client merge".

## Project value changes require approval

Lines 133-135

Asked as: cannot edit project value; project amount won't change; change value needs sign off; update project value blocked

Turbo refuses to change an existing project's value except through approving or restoring a value change. It says "project value changes require approval".

## Deleting a user is refused when project records retain them

Lines 142-156

Asked as: cannot delete user; delete user blocked; remove user who created project; user linked to project records

Turbo refuses to delete a user who is the creator, approver or rejector of a project request, an uploader, approver, rejector or FN-agreement setter of an attachment, or the request creator or creator of a job. It says "user identity is retained in project authorization records".

## Deleting a user is refused when division proposals retain them

Lines 157-167

Asked as: delete user with division proposal; user proposed division blocked; division proposal user removal; cannot remove user from proposal

Turbo refuses to delete a user who proposed or decided a job division proposal. It says "user identity is retained in division proposals".

## Deleting a user who manages a job is refused

Lines 168-205

Asked as: user manages a job delete; cannot delete job manager; delete manager of job; manager removal error

Turbo refuses to delete a user who is the manager of any job, project or proposal. It says "user is the manager of one or more jobs". Deletes through the records API or the superuser dashboard get PocketBase's generic delete error instead.

## Request checklist versions must be numbered in sequence

Lines 209-225

Asked as: checklist version number wrong; request checklist numbering; next checklist version; checklist version out of order

A new request checklist must have a version number one higher than the latest version for its scope. Otherwise Turbo says "the next <scope> request checklist version is N". Turbo also refuses a checklist whose questions are invalid, giving the validation error.

## Saved request checklists cannot be edited or deleted

Lines 226-230

Asked as: cannot edit saved checklist; change saved request checklist; delete finished checklist; locked checklist update

Turbo refuses to update or delete a saved request checklist. It says "a saved request checklist cannot change; add the next version".

## Project requests, allocations and attachments need workflow actions

Lines 232-260

Asked as: cannot save project request directly; edit allocation without action; attachment update refused; use workflow button instead

Turbo refuses to create or update a project request, request allocation or job attachment except through a project workflow action. It says "use the project workflow actions". Deleting also needs a workflow action and says "use the project workflow delete action".

## Attachment must belong to exactly one request or job

Lines 238-242

Asked as: attachment linked to two jobs; attachment with no job; attachment belongs to request and job; attachment owner error

A project attachment must belong to either a request or a job, not both and not neither. Otherwise Turbo says "an attachment must belong to one request or job".

## Approved project evidence cannot be edited

Lines 243-245

Asked as: cannot edit approved evidence; change approved attachment; locked approved document; approved file edit blocked

Turbo refuses to edit an attachment that belongs to a job and has status Approved. It says "approved project evidence cannot be edited".

## Attachment values must be whole dollars

Lines 246-251

Asked as: cents in attachment amount; attachment value decimal; previous value has cents; whole dollars attachment field

On an attachment, project_value, previous_project_value and approval_max_value must be whole dollars. Otherwise Turbo says "<field> must use whole dollars".

## Initial project approval cannot be deleted

Lines 261-264

Asked as: cannot delete first approval; remove initial approval; delete original job approval; initial approval locked

Turbo refuses to delete the approved attachment that is the initial approval of a job. It says "initial project approval cannot be deleted".

## Delete approved value changes newest first

Lines 265-274

Asked as: delete approved change order; remove older approved change; pending changes block deletion; delete change out of order

Turbo refuses to delete an approved job attachment while the job has pending (not Approved) attachments or approved ones with a higher approval sequence. It says "delete pending or later project changes first".

## Job number cannot switch between project and proposal

Lines 281-285

Asked as: switch job number to proposal; change job number type; project to proposal number; number type change refused

Turbo refuses to change a job number so that its type changes between project and proposal. It says "a job number cannot switch between project and proposal".

## Project writes must go through the validated job action

Lines 286-294

Asked as: project save bypassed workflow; save project directly refused; validated job action required; project changed since validation

Turbo refuses to save a project unless it comes from a project workflow action or a validated job save that has not changed since validation. It says "project writes require the validated job action". Proposals skip this.

## Value restoration only for the latest approved change

Lines 299-303

Asked as: undo project value change; revert project value; restore old project amount; pending value change blocks restore

Restoring a project value works only to the stored previous value of the latest approved change (highest approval sequence). It also fails if that change is the initial approval. Otherwise Turbo says "restore only the latest approved change's stored previous value". Pending value changes must be deleted first, or Turbo says "delete pending project value changes before restoration".

## New project must follow an approved request when approvals are on

Lines 305-313

Asked as: new project without approved request; create project before approval; project needs request first; approval blocks new project

When Turbo saves a new project (not a proposal) while project request approval is required (IsJobRequestApprovalRequired), it refuses unless the save is the create_job workflow action. The message is "create projects through an approved project request".

## Existing project: client change needs merge or change client

Lines 314-319

Asked as: change client on saved project; client edit refused on existing project; project client change blocked; merge or change client needed

When a saved project's client changes, the guard refuses it with "project client is immutable". Only the merge and change_client workflow actions may change it.

## Existing project: value change needs approval workflow

Lines 314-322

Asked as: edit project value on save; value change refused existing project; project amount update blocked; approve value before saving

When a saved project's project_value changes, the guard refuses it with "project value changes require approval". Only the approve_value and restore_value actions may change it.

## Project rate sheet change goes through rate sheet history

Lines 323-327

Asked as: change rate sheet on project; project rate sheet edit blocked; switch rate sheet already set; rate sheet history needed

Once a project has a rate sheet, Turbo refuses to change it except through the rate sheet history action. It says "change a project's rate sheet from its rate sheet history". Setting the first rate sheet is a normal job edit.

## Project creation history is protected

Lines 329-333

Asked as: change project creator; edit project creation date; creation history locked; alter who created project

Turbo refuses to change a project's request creator, request created, request submitted, created by or creation completed fields except in the create-job step. It says "project creation history is protected".

## Job with attachments cannot be deleted

Lines 338-350

Asked as: delete job with attachments; cannot remove job files; job still has files; job delete blocked by attachments

Turbo refuses to delete a job that still has project attachments. It says "delete permitted project attachments before deleting this job".

## Approval limit must be positive whole dollars up to the maximum

Lines 356-361

Asked as: approval limit too high; negative approval limit; approval max cents; limit value invalid

A project approval limit (max_value) must be a positive whole-dollar number no greater than 9007199254740991. Otherwise Turbo says "approval limit must be positive whole dollars no greater than 9007199254740991".

## Approval limit needs a project authorization claim assignment

Lines 362-373

Asked as: set approval limit for user; approval limit user permission; limit needs authorization claim; cannot save user approval limit

An approval limit can be saved only for a user's project_authorization claim assignment. Otherwise Turbo says "properties require a project_authorization assignment".

## Project request is checked as the future job

Lines 380-390

Asked as: how request is validated; project request job check; future job validation; request status as job

Turbo validates a project request by building the job it would create, without assigning a number. The job's authorizing document is set to PA and its status comes from the request's project status.

## Open proposal is ignored when validating a request

Lines 391-402

Asked as: linked proposal blocks request; proposal in progress request; submitted proposal ignored; proposal status request validation

When validating a project request, Turbo ignores the linked proposal if it is In Progress or Submitted. A proposal must be Awarded only at job creation, which other code checks.

## Request rate sheet is validated as draft or active sheet

Lines 403-418

Asked as: request rates not accepted; draft rate sheet validation; rate sheet not active; proposed rates request

If the request has proposed rates (a draft), Turbo validates the draft. Otherwise it requires the job's rate sheet to be active.

## Request branch must exist and be active

Lines 419-425

Asked as: branch not found request; inactive branch on request; branch missing from project; choose active branch

Validating a project request fails with "branch is required" when the branch is not found, and with "branch must be active" when the branch is inactive.

## Project request is fully validated as a job before saving

Lines 426-427

Asked as: project request fails job check; request validation error; why request refused; normal job check failing

Turbo runs the full job validation (validateJob with the create option) on the job that a project request describes. A request that fails any normal job check is refused with that check's message.

## Restore a project value only from the latest approved change

Lines 431-440

Asked as: restore wrong project value; revert to earlier amount; restore value does not match; previous amount restore fails

Turbo restores a project's previous value only through the latest approved value change, found by its highest approval sequence. It refuses with "restore only the latest approved change's stored previous value" when no approved change exists or the latest is the initial approval. It also refuses when that change's stored previous value does not equal the value being restored, or its approved value does not equal the project's current value.

## Restoring a value is refused while value changes are pending

Lines 441-447

Asked as: restore blocked by pending changes; unapproved attachments block restore; pending files before restore; cannot restore project value now

Turbo refuses to restore a project's previous value while the project has any attachment whose status is not Approved. The message is "delete pending project value changes before restoration".
