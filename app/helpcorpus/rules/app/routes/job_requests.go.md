<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/job_requests.go","sha256":"5ad606fe532c29bb0568f8770647f54d053cb9d439d82d3caac6b407d6041c99","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/job_requests.go

## Project request abandonment period constant

Lines 27-27

Asked as: how many days until abandoned; days before request abandoned; abandonment period length; how long until request expires

Turbo uses JOB_REQUEST_ABANDONMENT_DAYS from the utilities package as the number of days after which a request counts as abandoned. This file does not state the number.

## Fields that the project request save accepts

Lines 30-30

Asked as: field is not editable error; can't change this request field; save refused unknown field; why won't this field save

A project request save lists the business fields that a person can set, such as project_status, approver, client, project_value and notes. A save that contains any other field is refused with "Field is not editable: " and the field name (requestBusinessFields).

## Project request routes require sign-in

Lines 55-88

Asked as: request page asks me to sign in; project request login required; not signed in request actions; attachment needs login

All project request routes and job attachment routes require a signed-in user. Project request actions are submit, recall, reject, approve and create. Attachment actions are approve and reject.

## Workflow errors are shown with their message

Lines 90-101

Asked as: request error message not showing; check the request fields message; validation error on request; workflow refused my request

A refusal from a workflow hook shows its own message and data. A validation failure shows 'Check the request fields.' with the field details.

## Claim errors

Lines 107-119

Asked as: claim is required error; missing claim on request; not logged in request error; sign in to continue message

A missing claim gives "The <claim> claim is required." An unauthenticated user gets "Sign in to continue."

## Project requests can be switched off

Lines 120-129

Asked as: project requests turned off; request feature disabled; can't save requests at all; requests switched off in settings

When project requests are not required in Turbo's settings (utilities.IsJobRequestApprovalRequired), saving, editing and every action on a project request are refused with "Project requests are disabled."

## When a project request counts as abandoned

Lines 130-132

Asked as: request marked abandoned; last edited too many days ago; why request counts as abandoned; request is stale after days

A project request is abandoned when its last edit (last_edited) is JOB_REQUEST_ABANDONMENT_DAYS days old or older. A request edited exactly that many days ago counts as abandoned.

## Who can view a project request

Lines 133-161

Asked as: cannot view this request; can't open a request; why can't I see the request; request hidden from me

The creator can always view a project request. Anyone with the job claim (procurement) can view any request. A holder of the project_authorization claim can view only requests where they are the selected approver. An admin can view only abandoned requests. Anyone else gets "You cannot view this request."

## Only the creator can edit, in Draft, Recalled or Rejected

Lines 162-174

Asked as: can't edit this request; recall before editing; only creator can edit; request locked for editing

Only the creator can edit a project request, with the message "Only the creator can edit this request." Editing works only in status Draft, Recalled or Rejected. In any other status Turbo says "Recall this request before editing it."

## Stale request version is refused

Lines 186-193

Asked as: request changed reload message; version mismatch on request; someone else edited the request; page out of date request

If the version the page sends is not the saved request's version, Turbo refuses with "This request changed. Reload it before continuing." This applies to saving and to every action.

## Editing a request clears its submission and rejection

Lines 194-231

Asked as: editing resets my submission; why request went back to draft; edit clears approval; rejected request reset to draft

Each saved edit to a request raises its version, sets last_edited to now, and erases the submission token. A Rejected request goes back to Draft and its rejection details are cleared. The attachment's approval is reset to Pending and its project value is copied from the request.

## Project value must be a whole non-negative number

Lines 232-247

Asked as: project value must be whole dollars; value must be a number; decimal project value error; zero value draft save

The project value of a request must be a whole CAD dollar amount of zero or more. Otherwise Turbo says "Project value must be a whole CAD dollar amount." A value of zero can be saved as a draft, but submission needs it positive.

## Only listed request fields can be edited

Lines 236-244

Asked as: field not allowed to change; which request fields can I edit; can't edit that request field; locked request field

A save may change only the business fields (project status, approver, client, owner, contact, manager, branch, rate sheet, parent, proposal, dates, value and others). Any other field gives "Field is not editable: <field>".

## Request notes length limit

Lines 248-259

Asked as: notes too short; notes character limit; notes must be 10 characters; request notes error

Request notes must be text. Turbo trims them and accepts blank, or 10 to 1000 characters. Otherwise it says "Notes must be 10 to 1000 characters, or blank."

## Scope of Services limit

Lines 260-294

Asked as: scope of services too long; scope character limit; scope text over 5000; scope of services error

Scope of Services must be text and at most 5000 characters after Turbo normalizes it. Otherwise Turbo says "Scope of Services must be 5000 characters or fewer."

## Fee basis must be chosen

Lines 267-272

Asked as: select a fee basis; time and materials choice; fee basis required to submit; can't pick fee basis

The time-and-materials field on a request must be true or false. Otherwise Turbo says "Select a fee basis." Setting it marks the fee basis as chosen, and submission refuses with the same message until it is.

## Draft request checks: status, parent and proposal

Lines 299-338

Asked as: parent project invalid; proposal not valid for request; project status must be active; proposal number must start with P

A request's project status must be Active or Closed. A parent must be a top-level project (number like 25-123) with the same client as the request. A proposal must start with P, belong to the same client, and be In Progress, Submitted or Awarded. Otherwise Turbo refuses with a message.

## Approver's project limit is checked on save

Lines 306-310

Asked as: approver limit exceeded; approver spending limit; project value over approver limit; approver can't cover value

When a request has an approver, saving and submitting check the approver's project authorization limit against the project value (utilities.ProjectAuthorizationLimit). Job creation skips this check.

## Job is created only from an Awarded proposal

Lines 340-365

Asked as: can't create job from proposal; proposal not awarded yet; award proposal before job; create job proposal status error

A request can be submitted and approved while its proposal is In Progress or Submitted. Creating the job needs the proposal to be Awarded. Otherwise Turbo says "Proposal <number> is <status>. Award it before you create the job." Turbo does not award the proposal itself.

## Required fields to submit a request

Lines 366-414

Asked as: can't submit request; required field missing on submit; upload authorization PDF; submit request error

Submit and approval need description, location, client, contact, manager, branch, rate sheet, project award date, approver and franchise agreement answer, else "Required field: <field>". They need a chosen fee basis and a project value above zero. They also need valid client references, contact emails, active divisions and an authorization PDF ("Upload an authorization PDF.").

## Request divisions must exist and be active

Lines 415-434

Asked as: select valid division error; inactive division on request; request needs a division; division not active

Each division on a request must exist ("Select a valid division.") and be active ("Select an active division."). A completed request needs at least one division. Hours are not checked, and a division kept on save keeps its hours. A new division gets 0 hours.

## Editing a request checks that the feature is on

Lines 435-447

Asked as: request feature check before edit; turn on project requests; can't act on request while off; requests not enabled

Turbo checks that project requests are enabled before it saves, edits or acts on a request. When they are off it refuses with 'Project requests are disabled.'

## Who can create a project request and its starting values

Lines 449-462

Asked as: how to create project request; new request starting status; need time claim to create; default values new request

Creating a project request needs the time claim. A new request starts as Draft, with project status Active and version 1, owned by the creator.

## Request save finds the saved request in the stored version

Lines 463-474

Asked as: saved version mismatch; request save version check; reload before saving request; stored version differs

A save of an existing project request checks the version that the page sends against the stored version before it changes anything. A mismatch is refused with "This request changed. Reload it before continuing."

## Request fields before the save are compared with the result

Lines 475-485

Asked as: what counts as request change; request change detection; fee basis change tracking; compare request before save

Before a save, Turbo records the business fields of the request and whether the fee basis was set. After the save it compares them with the new values, and a difference counts as a change.

## Rate sheet or proposed rates, not both

Lines 486-512

Asked as: rate sheet and proposed rates; both rate sheet and new rates; choose rate sheet or propose; draft rates deleted

A request chooses an active rate sheet or proposes new rates, not both: Turbo says "Choose a rate sheet or propose new rates, not both." Choosing a different sheet deletes the request's own draft rates.

## Saving a new or changed request also saves its divisions

Lines 513-522

Asked as: divisions saved with request; save division list; division list optional; divisions save with changes

When the divisions change, Turbo keeps each division that stays, with its stored hours. A new division gets 0 hours. The division list is optional on a save.

## Request divisions or proposed rates count as changes

Lines 523-528

Asked as: why request not saved; what counts as an edit; division change saved; proposed rates changed saved

A save counts as a change when the divisions change, when proposed rates change, or when any business field differs from before. Turbo only saves a changed request.

## Saving without changes does nothing

Lines 529-532

Asked as: saved with no changes; save without changing version; last edited not updated; nothing changed on save

Saving an existing request that changes nothing does not raise the version or the last-edited date.

## Saving a new request saves it before its proposed rates

Lines 533-540

Asked as: new request proposed rates order; saving new request twice; proposed rates draft on new request; new request save sequence

On a new request Turbo saves the request first. It then saves the proposed rates draft, because the draft refers to the request, and saves the request again.

## Editing an existing request saves proposed rates, then marks it edited

Lines 541-554

Asked as: edit request proposed rates saved; marked as edited after save; draft rate sheet removed; existing request save order

On an existing request Turbo saves the proposed rates draft and then marks the request as edited. A draft rate sheet is deleted when the request chooses another sheet.

## Editing a request keeps its stored divisions that stay

Lines 555-570

Asked as: division hours reset on edit; lost hours on division; divisions keep hours when edited; division row kept

When a save changes the divisions of a project request, a division that stays keeps its row and its stored hours. A new division gets 0 hours. A save without an allocations list leaves the divisions as they are.

## Checklist must be fully confirmed

Lines 581-636

Asked as: checklist not confirmed; answer all checklist questions; checklist version not supported; old checklist review error

Approval and creation need the current checklist, every question answered true, and exactly as many answers as questions. Otherwise: "No <scope> checklist is saved.", "Checklist version N is not supported.", "Use only the N checklist answers for version V." or "Confirm: <question>". An old checklist version gives "The checklist changed. Reload the request and review it again." Creation uses its own checklist, separate from approval.

## Who can reject a request and the reason

Lines 589-607

Asked as: who can reject request; rejection reason required; reject as approver; job holder reject request

The selected approver (with the project_authorization claim) can reject in Awaiting approval or Awaiting creation. A job holder can reject only in Awaiting creation. Others get "Only the selected approver, or a job holder once the request is approved, can reject this request." A rejection reason is required: "Enter a rejection reason." Rejection sets status to Rejected and clears approvals.

## Action handler order of checks

Lines 637-661

Asked as: why action refused first; order of request checks; request check sequence; action fails before rules

Every action on a request first checks that the feature is on, that the user can view the request, and that the version matches. Only then does the action's own rules run.

## Submit rules

Lines 663-690

Asked as: submit request rejected; rejected request cannot submit; send request for approval; submit button not working

Submitting needs the time claim, and the creator editing a Draft or Recalled request. A Rejected request gets "Edit the rejected request before submission." Submit sets status to Awaiting approval, records the submitted time, clears earlier approvals and issues a new submission token.

## Recall a request

Lines 691-731

Asked as: pull back request; withdraw submitted request; recall submitted request; recall not allowed

Only the creator can recall a request, with "Only the creator can recall this request." Recall works only in Awaiting approval or Awaiting creation, otherwise "This action requires a submitted or approved request." It sets status to Recalled and clears approvals and the submission token.

## Approve a request

Lines 732-780

Asked as: approve request button; only approver can approve; approval not working; approve request over limit

Only the selected approver can approve, with "Only the selected approver can approve this request." The request must be Awaiting approval, not rejected, and have a submission token. Approval needs the approver's project limit to cover the value, a complete request, and a matching review token and document hash. Approval sets status to Awaiting creation and records the approver's limit and the checklist version.

## Create the job from an approved request

Lines 781-829

Asked as: create job button; approval out of date; request not awaiting creation; stale approval job creation

Creating a job needs the job claim and a request in Awaiting creation, otherwise "This request is not awaiting creation." The request must have a submission token. The approval must be current, with the same version, value and document hash. A stale approval gives "The approval is stale. Recall the request for a new approval." A page with an old review token gives "The request changed after this page loaded. Reload the page, then create the job."

## Saved approval must be complete to create a job

Lines 830-839

Asked as: saved approval incomplete; saved checklist invalid; approver changed before job; approval missing approval time

Creation refuses with "The saved approval is incomplete. Recall the request for a new approval." if the approver differs, no approval time is saved, the approved limit is below the project value, or a rejection exists. A missing saved checklist gives "The saved checklist is invalid."

## Proposed rates must be approved before job creation

Lines 840-859

Asked as: proposed rates not approved; rename rate sheet for job; job created notice; rate sheet name empty

Before it creates the job, Turbo checks that proposed rates are approved. It then lets the job creator rename the rate sheet. An empty name keeps the requester's name. Turbo then creates the job, and queues a 'created' notice.

## Saved approval and attachment are saved with the action

Lines 861-887

Asked as: notice withdrawn after rejection; authorization PDF saved with action; approver notice email; notice queued on submit

After submit, recall, reject or approve, Turbo saves the authorization PDF record and the request together. Submit, approve and reject then queue a notice. The notice is marked as withdrawn when the approver rejects a request that is Awaiting creation.

## What job creation copies and sets

Lines 888-960

Asked as: what gets copied to job; franchise agreement flag job; PA authorizing document job; request deleted after job

Creating a job copies the request's business fields except the approver. The job takes the request's project status, sets the franchise agreement flag to true only when the answer is "Yes", and uses the Project Authorization (PA) as the authorizing document. Approved proposed rates become an active rate sheet. Allocations move to the job, and the request is deleted.

## Request notes become the job's first client note

Lines 962-983

Asked as: request notes client note; notes appear on job; first note on job; notes copied to job

If the request's notes are not blank, job creation saves them as a client note on the new job, authored by the request creator.

## Who can delete a project request

Lines 984-1029

Asked as: delete project request; can't delete request; only abandoned requests deleted; remove request and attachment

A creator can delete a request they can still edit (Draft, Recalled or Rejected). Anyone else needs the admin claim and the request must be abandoned, otherwise "Only abandoned requests can be deleted." Deleting also removes its attachment and allocations.
