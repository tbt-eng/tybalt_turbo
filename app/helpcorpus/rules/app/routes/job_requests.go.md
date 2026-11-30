<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/job_requests.go","sha256":"5641149527e8d97da1fc20e10e7f801b98de65989a97311841752d0d24f80ffd","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/job_requests.go

## Abandonment period for project requests

Lines 27-27

Asked as: old draft request; stale project request; request not touched in days; when does a request expire

A project request counts as abandoned when its last edit (last_edited) is not newer than JOB_REQUEST_ABANDONMENT_DAYS days ago. A request edited exactly at that cutoff counts as abandoned.

## Only listed fields are editable

Lines 30-30

Asked as: field is not editable; can't change this field on request; save refused for a field; which fields can I edit

A project request save accepts only the business fields (project status, approver, client, job owner, contact, manager, alternate manager, branch, rate sheet, parent, proposal, invoicing information, description, scope of services, notes, location, client PO, client reference number, award date, completion date, project value, time and materials, fn agreement answer). Any other field is refused with "Field is not editable: <field>".

## Project request routes need sign-in

Lines 57-88

Asked as: request page not loading; need to log in for requests; attachments need sign in; not signed in to requests

All project request and job attachment routes require a signed-in user.

## Validation errors show a generic message

Lines 96-99

Asked as: check the request fields; form validation error; request won't save validation; what fields are wrong

When field validation fails, Turbo answers "Check the request fields." with the field details.

## Claim error messages

Lines 107-119

Asked as: claim is required error; missing permission claim; sign in to continue; why am I not signed in

A missing required claim is refused with "The <claim> claim is required." Someone not signed in gets "Sign in to continue."

## Project requests can be switched off

Lines 120-129

Asked as: project requests disabled; can't save project request; can't submit request turned off; delete request when disabled

When project requests are not required in Turbo's settings, saving, submitting, recalling, approving, rejecting or creating from a project request is refused with "Project requests are disabled." Deleting a request is not blocked by this check. Deleting by its creator also depends on the request being editable, which fails when requests are disabled.

## Abandoned request definition

Lines 130-132

Asked as: when is a request abandoned; request older than cutoff days; how old before abandoned; abandoned request meaning

A project request is abandoned when its last edit is JOB_REQUEST_ABANDONMENT_DAYS days old or older. A request edited exactly that many days ago counts as abandoned.

## Who can view a project request

Lines 133-161

Asked as: can't see this request; cannot view request; who can open a request; admin can't see request

The creator can always view a project request. Anyone with the job claim (procurement) can view any request. A holder of the project_authorization claim can view only requests that name them as approver. An admin can view only abandoned requests. Everyone else gets "You cannot view this request."

## Only the creator edits, and only in some statuses

Lines 162-174

Asked as: can't edit request; only creator can edit; recall before editing; someone else's request edit

Only the creator can edit a project request, otherwise "Only the creator can edit this request." The request must be Draft, Recalled or Rejected. In any other status the message is "Recall this request before editing it."

## Stale version is refused

Lines 186-193

Asked as: request changed reload; version conflict on save; someone else edited request; stale copy of request

Saves and actions send the version of the request they were based on. If it differs from the saved version, Turbo refuses with "This request changed. Reload it before continuing."

## Editing clears rejection and submission token

Lines 194-231

Asked as: edit reset my rejection; rejected request back to draft; edit cleared approval on PDF; changing request removes approval

A business edit to a request raises its version, sets the last edited time, clears its submission token and clears the rejection details. A Rejected request returns to Draft. The linked authorization attachment is reset to Pending, loses its approval, and copies the new project value.

## Editing resets the request's approval state

Lines 208-231

Asked as: edit removes PDF approval; approval reset after editing; authorization PDF back to pending; request state after save

A saved edit raises the version, updates the last edited time and clears the submission token. A Rejected request goes back to Draft and its rejection details clear. The attached authorization PDF's approval is reset to Pending and its project value is updated.

## Project value must be a whole dollar amount

Lines 232-247

Asked as: project value not whole dollars; project value error; cents in project value; whole CAD dollar amount

Project value must be a whole number of CAD dollars, zero or more, up to 9007199254740991. Otherwise Turbo says "Project value must be a whole CAD dollar amount."

## Request notes length rule

Lines 248-259

Asked as: notes too short; notes length error; how long notes must be; notes character limit

Notes must be text. Turbo trims them. They must be blank or 10 to 1000 characters, otherwise "Notes must be 10 to 1000 characters, or blank."

## Fee basis must be chosen

Lines 267-273

Asked as: select fee basis error; time and materials not chosen; fee basis required; pick hourly or fixed

The time and materials value must be true or false, otherwise "Select a fee basis." Setting it marks the fee basis as chosen. Submitting without a chosen fee basis gives the same message.

## Scope of Services limits

Lines 278-294

Asked as: scope of services too long; scope of services error; scope character limit; scope text too many characters

Scope of Services must be text, otherwise "Scope of Services must be text." Turbo normalizes it, then allows at most 5000 characters: "Scope of Services must be 5000 characters or fewer."

## Draft checks on project status, parent and proposal

Lines 299-338

Asked as: project status must be active; invalid parent or proposal draft; draft status check failed; choose active or closed

Project status must be Active or Closed: "Select Active or Closed for the project status." A parent must be an existing top-level project (number like 25-123), and the subjob must use the parent's client. A proposal must exist, start with P and have the request's client. Its status must be In Progress, Submitted or Awarded.

## Contact emails and client references are checked

Lines 303-305

Asked as: client reference check failed; contact email invalid on save; bad email on request; client reference error

Saving or submitting a request checks its client references, and submitting also checks the request contact emails.

## Approver's project limit is checked on save

Lines 306-310

Asked as: approver limit exceeded; approver can't cover value; approver spending limit on save; limit too low for approver

When a request names an approver, saving checks that approver's project limit against the project value (ProjectAuthorizationLimit). The check is skipped for the job-creation step.

## Parent project must be top-level with same client

Lines 311-322

Asked as: invalid parent project; subjob different client; parent must be top level; pick a valid parent

A parent must be an existing job whose number looks like 25-123 or 25-1234 (top-level only), and the subjob must use the parent's client. The messages are "Select a valid parent project.", "Only a top-level project can be a parent." and "The subjob must use the parent project's client.".

## Proposal status allowed on a request

Lines 323-336

Asked as: proposal status wrong; proposal not in progress; linked proposal invalid; proposal wrong client

A linked proposal must have a number starting with P and belong to the request's client. Its status must be In Progress, Submitted or Awarded; otherwise Turbo says "Proposal <number> is <status>. Select an In Progress, Submitted, or Awarded proposal.".

## Proposal must be Awarded to create the job

Lines 340-365

Asked as: can't create job proposal not awarded; proposal must be awarded; create job blocked by proposal; who awards the proposal

A request can be submitted and approved while its proposal is In Progress or Submitted. The job is created only if the proposal is Awarded, otherwise "Proposal <number> is <status>. Award it before you create the job." Turbo does not award the proposal itself.

## Required fields before submit

Lines 366-380

Asked as: required field missing submit; can't submit request blank field; project value must be positive; fill in before submitting

Submitting, approving or creating needs these fields filled: description, location, client, contact, manager, branch, rate sheet, award date, approver and fn agreement answer. A blank one gives "Required field: <field>". Project value must be greater than zero ("Project value must be positive.").

## Submit and approve need valid client and contact emails

Lines 381-388

Asked as: submit fails email check; contact email invalid submit; client reference fails approve; approve blocked by email

When a project request is submitted or approved, Turbo checks the client references again (utilities.ValidateClientReferences). It also checks the request's contact emails (utilities.ValidateRequestContactEmails). A failure of either check stops the action. The messages come from those functions in another file.

## Authorization PDF required

Lines 403-413

Asked as: upload authorization PDF; no PDF attached; need PDF to submit; missing authorization document

A request needs an uploaded authorization PDF with a document hash before submit, approve or create. Otherwise Turbo says "Upload an authorization PDF."

## Division allocations on a request

Lines 415-439

Asked as: division allocation invalid; select active division; allocation hours wrong; division not valid

Allocation hours must be finite whole numbers. Each division must exist and be active: "Select a valid division." or "Select an active division." Allocations are required to submit but optional when saving a draft.

## Creating a project request needs the time claim

Lines 453-467

Asked as: can't create project request; new request needs time claim; no permission to start request; time claim missing

Creating a new project request requires the time claim. A new request starts as Draft with project status Active and version 1.

## New request starts as Draft and Active

Lines 458-467

Asked as: new request default status; what status does new request get; request starts as draft; creator of new request

A new project request starts as Draft with project status Active, version 1, and the signed-in user as creator.

## Choose a rate sheet or propose rates, not both

Lines 491-517

Asked as: rate sheet and proposed rates; both rate sheet and new rates; choose rates or rate sheet; proposed rates conflict

A request that picks a different rate sheet while also sending proposed rates is refused: "Choose a rate sheet or propose new rates, not both." Choosing an active sheet drops the request's draft of proposed rates.

## Choosing a rate sheet drops own proposed rates

Lines 497-517

Asked as: rate sheet deletes my rates; my proposed rates disappeared; switching rate sheet clears rates; proposed rates lost

Choosing a different active rate sheet deletes the request's draft of proposed rates. Sending proposed rates sets the request's rate sheet to that draft.

## Allocations replaced only when they differ

Lines 518-531

Asked as: allocations overwritten; allocations changed on save; allocation update when same; saving allocations replaces

A save that sends allocations replaces the request's existing allocations only if they differ from the current ones.

## Saving with no change does nothing

Lines 532-541

Asked as: save did nothing; no changes saved; version didn't change; save with no edits

When an existing request is saved with no change to business fields, allocations or proposed rates, Turbo saves nothing and the version stays the same.

## Who can reject and the reason needed

Lines 602-620

Asked as: who can reject request; reject needs reason; rejection reason required; can't reject this request

The selected approver (project_authorization claim) can reject while the request is Awaiting approval or Awaiting creation. A job holder (job claim) can reject only once it is Awaiting creation. Others get "Only the selected approver, or a job holder once the request is approved, can reject this request." A rejection reason is required: "Enter a rejection reason." The request and its PDF become Rejected.

## Checklist validation

Lines 622-649

Asked as: checklist not answered; confirm checklist questions; checklist changed reload; approval checklist incomplete

Approval and creation each need a saved checklist. The version sent must be current, otherwise "The checklist changed. Reload the request and review it again." The answers must match the question count and each be true ("Confirm: <question>").

## Checklist version conflicts and answers

Lines 624-649

Asked as: no checklist saved; checklist version mismatch; confirm answer missing; checklist question not true

If the checklist version sent differs from the current one, Turbo says "The checklist changed. Reload the request and review it again.". Versions below 1 or above current are not supported. Every question must be answered true: "Confirm: <key>". With no saved checklist: "No <scope> checklist is saved.".

## Submitting a request

Lines 676-703

Asked as: how to submit request; submit rejected request; submit fails edit first; send request for approval

Submitting needs the time claim, the creator, and an editable status. A Rejected request must be edited first: "Edit the rejected request before submission." Submit sets status Awaiting approval, records the submitted time and issues a new submission token. It clears earlier approvals of the PDF and proposed rates.

## Recall and reject

Lines 704-744

Asked as: recall or reject not allowed; withdraw submitted request; action needs submitted request; undo submission

Recall and reject work only on a request that is Awaiting approval or Awaiting creation. Both end the submission token and clear approvals of the PDF and proposed rates. The message otherwise is "This action requires a submitted or approved request."

## Only the creator can recall

Lines 708-713

Asked as: recall someone else's request; only creator recall; how to pull back request; take back request

Recall sets the request to Recalled. Only the creator can do it: "Only the creator can recall this request."

## Approving a request

Lines 745-793

Asked as: approve request fails; approver limit approval; reviewed data changed; how do I approve

Only the selected approver can approve, and only a submitted request that was not rejected and has a submission token. The approver's project limit must cover the project value. The request needs the current approval checklist with every answer true. A review token and document hash that differ from the current data are refused: "The reviewed data changed. Reload and review it again." Approval sets the status to Awaiting creation and records the approver's limit.

## Approval needs a submission token and the approver

Lines 746-761

Asked as: can't approve request; no submission token error; approve not awaiting approval; wrong approver approving

Only an Awaiting approval, non-rejected request can be approved ("Only a submitted request can be approved."). A request with no submission token is refused: "This request has no submission token. Recall and submit it again.". Only the selected approver can approve, and their project limit must cover the value.

## Approval requires the reviewed data to be unchanged

Lines 762-775

Asked as: reviewed data changed reload; review token mismatch; page out of date approval; approval page stale

Approving needs the current checklist and the review token and document hash from the page. If they differ from the current request, Turbo says "The reviewed data changed. Reload and review it again.".

## What approval records

Lines 776-793

Asked as: what approval records; what happens when approved; approval saves what; approved request next steps

Approval sets the attachment to Approved with approver, time, project value, the approver's limit (approval_max_value), request version and checklist version. It approves proposed rates, saves a new review token and moves the request to Awaiting creation.

## Creating a job from an approved request

Lines 794-852

Asked as: create job failed; approval is stale; saved approval incomplete; page out of date create job

Creating needs the job claim and status Awaiting creation. It needs a submission token and the creation checklist. Turbo refuses a stale approval: "The approval is stale. Recall the request for a new approval." A page out of date gets "The request changed after this page loaded. Reload the page, then create the job." An incomplete saved approval gets "The saved approval is incomplete. Recall the request for a new approval."

## Creating a job needs the job claim and awaiting creation

Lines 795-810

Asked as: can't create job; not awaiting creation; who can create job; job creation refused

Only a job holder (the job claim) can create the job, and only from a request in Awaiting creation: "This request is not awaiting creation.". The request must still have a submission token. Creation does not re-check the approver's limit on the request.

## Stale approval blocks job creation

Lines 828-842

Asked as: stale approval blocks job; approval out of date create; pdf doesn't match approval; create job page outdated

Creation is refused with "The approval is stale. Recall the request for a new approval." if the attachment is not Approved, or its version or project value differs from the request, or its saved digest or document hash does not match. If only the page is out of date, Turbo says "The request changed after this page loaded. Reload the page, then create the job.".

## Incomplete approval blocks job creation

Lines 843-852

Asked as: incomplete approval job; saved checklist invalid; approver differs from saved; no approval time

Creation is refused with "The saved approval is incomplete. Recall the request for a new approval." if the approver differs, no approval time exists, the approver's limit is below the project value, or any rejection is present. An invalid saved approval checklist gives "The saved checklist is invalid.".

## Job creation steps and results

Lines 860-973

Asked as: what happens creating job; job creation steps; fields copied to job; job created result

Creating the job activates approved proposed rates, copies the request fields (except approver), sets job status from the project status, and sets fn agreement true only when the answer is Yes. The authorizing document is PA. It records the request creator and dates and the creating user. Allocations move to the job, the attachment moves to the job as its initial approval, the request is deleted, and the response returns the job id.

## Request deleted after job creation notice

Lines 868-871

Asked as: request gone after job; created notice sent; job id returned; request deleted after creation

After the job is created Turbo queues a "created" notice and returns the new job id.

## Notices sent after actions

Lines 882-888

Asked as: notice after submit; who gets notified; withdrawn approval notice; email sent on reject

Submit, approve and reject queue notices. A reject by the approver after approval counts as a withdrawn approval; a job holder's reject does not.

## What job creation does

Lines 901-973

Asked as: what creating job copies; request becomes job; allocations move to job; PDF moves to job

Creating the job copies the request's business fields (except approver) to a new job. The job's status is the request's project status, and the fn agreement is true when the answer is Yes. Turbo moves the allocations and the authorization PDF to the job and marks the PDF as the initial approval. It makes the request notes the job's first client note, then deletes the request.

## Request notes become a client note

Lines 975-996

Asked as: notes become client note; request notes on job; first client note; blank notes no note

On job creation, non-blank request notes become the job's first client note, authored by the request creator. Blank notes make no note.

## Deleting a project request

Lines 997-1041

Asked as: delete project request; can't delete request; delete abandoned request; remove old request

The creator can delete a request they can still edit. Otherwise only an admin can delete it, and only when it is abandoned: "Only abandoned requests can be deleted." Deleting also removes the request's PDF and allocations.
