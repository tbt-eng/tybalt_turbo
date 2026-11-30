<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/job_requests.go","sha256":"5c4bf53ddd50d1d034a19fd766ab839ff4a6adc07092395a6f7ab59a6b4f6b2c","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/job_requests.go

## Project request routes need sign-in

Lines 56-89

Asked as: not signed in; log in to request; sign in required; anonymous user blocked

All project request routes require a signed-in user. Anyone not signed in receives 'Sign in to continue.' when a claim is checked, and the router also requires authentication for each route.

## Request validation errors show a generic message

Lines 91-102

Asked as: request form errors; fields failing validation; generic error message; check the fields

When the request fields fail validation, Turbo shows 'Check the request fields.' with the details of each field.

## Missing claim refusal message

Lines 108-120

Asked as: missing permission; don't have the claim; access denied for action; lacking required claim

When an action needs a claim that the user lacks, Turbo refuses with 'The <claim> claim is required.' A user who is not signed in sees 'Sign in to continue.'

## Project requests can be switched off

Lines 121-130

Asked as: project requests turned off; cannot submit request; requests disabled; feature switched off

When project requests are disabled (IsJobRequestApprovalRequired is false), Turbo refuses to save a request or to submit, recall, reject, approve or create one. It shows "Project requests are disabled."

## Abandoned request test

Lines 131-133

Asked as: request is abandoned; old unedited request; stale request after days; not touched in days

A request is abandoned when its last edit (last_edited) is JOB_REQUEST_ABANDONMENT_DAYS days old or older. A request edited exactly that many days ago counts as abandoned.

## Who can view a project request

Lines 134-162

Asked as: cannot see request; can't open project request; why can't I view; hidden request access

The creator can always view a project request. Procurement (the job claim) can view any request. A project approver (the project_authorization claim) can view only requests that name them as approver. An admin can view only abandoned requests. Anyone else sees "You cannot view this request."

## Only the creator edits, and only in some states

Lines 163-175

Asked as: cannot edit request; can't change the request; edit button not working; not allowed to modify

Only the creator can edit a project request, and only when its status is Draft, Recalled or Rejected. Others see "Only the creator can edit this request." In any other state Turbo says "Recall this request before editing it."

## Stale request version is refused

Lines 187-194

Asked as: someone else edited; version mismatch; outdated copy saving; changed since I opened

Every save or action carries the request's version number. If the version differs from the saved one, Turbo says "This request changed. Reload it before continuing."

## Saving or editing a request clears approval on its authorization PDF

Lines 195-232

Asked as: approval reset after save; pdf approval cleared; authorization pdf pending again; approval lost after editing

An edit to a project request resets the approval on its authorization PDF to Pending. It copies the new project value to the attachment, adds 1 to the attachment version, and clears the approver, the approval dates and the review token. A Rejected request returns to Draft and loses its rejection details. The request version goes up by 1, its last-edited time is set, and its submission token is cleared.

## An edit resets the request and its approval

Lines 209-232

Asked as: edit undoes approval; rejected back to draft; changing request resets approval; version went up

A business edit raises the version by 1 and sets last_edited to now. It clears the submission token and any rejection, and a Rejected request returns to Draft. It also resets the authorization PDF's approval to Pending and copies the new project value to it.

## Project value must be a whole CAD amount

Lines 233-248

Asked as: project value decimal; cents in project value; dollar amount invalid; value too large

Project value must be a whole number, zero or more, up to 9007199254740991. Otherwise Turbo says "Project value must be a whole CAD dollar amount."

## Only listed fields are editable

Lines 238-245

Asked as: cannot change that field; field locked; read only field; uneditable field error

A request accepts only its business fields (for example client, contact, branch, rate sheet, project value, notes). Any other field gets "Field is not editable: <field>".

## Notes length limits

Lines 249-260

Asked as: notes too short; notes too long; note character limit; notes not accepted

Turbo trims the notes. Notes must be blank or 10 to 1000 characters, else "Notes must be 10 to 1000 characters, or blank." Non-text notes get "Notes must be text."

## Fee basis must be chosen

Lines 268-273

Asked as: fee basis missing; time and materials choice; pick fee basis; fee basis not saved

Time and materials must be true or false, or Turbo says "Select a fee basis." Setting it marks the fee basis as chosen. Submitting without a chosen fee basis gets the same message.

## Scope of Services cleanup and limit

Lines 279-307

Asked as: scope of services too long; scope text limit; scope spacing trimmed; scope characters over

Turbo drops blank lines at the start and trailing spaces of the Scope of Services, and keeps other spacing. Text of only spaces becomes blank. The limit is 5000 characters, else "Scope of Services must be 5000 characters or fewer." Non-text gets "Scope of Services must be text."

## Project status must be Active or Closed

Lines 313-315

Asked as: project status wrong; status not active or closed; cannot pick status; status option invalid

A request must have project status Active or Closed, else "Select Active or Closed for the project status."

## Approver's project limit is checked on save

Lines 319-323

Asked as: approver limit too low; approver cannot cover value; approver spending limit; approver max exceeded

When a request names an approver, Turbo checks that the approver's project limit covers the project value (ProjectAuthorizationLimit). Saving, submitting and approving run this check. Job creation skips it.

## Parent project rules for subjobs

Lines 324-335

Asked as: parent project invalid; subjob client mismatch; wrong parent job; parent number format

A parent must be an existing job, else "Select a valid parent project." Its number must look like 25-123 or 25-1234, else "Only a top-level project can be a parent." The request's client must equal the parent's, else "The subjob must use the parent project's client."

## Linked proposal must fit the client and status

Lines 336-349

Asked as: proposal not matching; wrong proposal client; proposal status not allowed; linked proposal invalid

A linked proposal must exist, else "Select a valid proposal." Its number must start with P and its client must match the request's, else "Select a proposal for this client." Its status must be In Progress, Submitted or Awarded, else Turbo names the status and the allowed ones.

## Job is created only from an Awarded proposal

Lines 353-378

Asked as: cannot create job yet; proposal not awarded; job creation blocked by proposal

A request can be submitted and approved while its proposal is In Progress or Submitted. Creating the job needs it Awarded, else "Proposal <number> is <status>. Award it before you create the job." Turbo does not award the proposal itself.

## Required fields and positive value at submit

Lines 383-393

Asked as: cannot submit request; missing required fields at submit; value zero cannot submit; fields missing before approval

To submit or approve, these must be filled: description, location, client, contact, manager, branch, rate sheet, project award date, approver, fn_agreement_answer. Else "Required field: <name>". Project value must be above zero, else "Project value must be positive."

## Allocations must be whole hours on active divisions

Lines 399-452

Asked as: allocation hours wrong; inactive division; division invalid; allocation fractional hours

A complete request needs valid allocations. Hours must be whole numbers, else "Allocation hours must be whole numbers." A division must exist, else "Select a valid division." It must be active, else "Select an active division." A draft save with no allocations skips this.

## Authorization PDF required

Lines 416-426

Asked as: no pdf attached; upload authorization form; missing signed pdf; pdf hash missing

A request needs an uploaded authorization PDF with a stored hash to be submitted, approved or created. Otherwise Turbo says "Upload an authorization PDF."

## Creating a draft needs the time claim

Lines 466-480

Asked as: cannot start new request; new request not allowed; no time claim for request

Creating a project request needs the time claim. A new request starts as Draft with project status Active and version 1.

## Rate sheet choice versus proposed rates

Lines 504-530

Asked as: rate sheet and proposed rates; both rate options; rate sheet conflict; draft rates vanished

A request either chooses an active rate sheet or proposes new rates. Doing both gives "Choose a rate sheet or propose new rates, not both." Choosing another sheet drops the request's own draft rates.

## Allocations are replaced only when they differ

Lines 531-544

Asked as: allocations not saving; old allocations kept; allocations overwritten; allocation changes ignored

When the saved allocations differ from the ones sent, Turbo deletes the old request allocations and saves the new ones. Allocations are optional on save: if none are sent, the old ones stay.

## Saving rejects an unchanged request

Lines 545-554

Asked as: save did nothing; unchanged request not saved; no changes detected; version stayed same

When an edit changes no field, no allocation and no proposed rates, Turbo saves nothing and returns the request as it is. The version does not change.

## A save with no change does nothing

Lines 551-554

Asked as: nothing saved no change; save without changes; last edited unchanged; no-op save

When an existing request is saved with no changed field, allocation or proposed rates, Turbo changes nothing. The version and last-edited time stay the same.

## Checklist step for approval or creation

Lines 607-613

Asked as: wrong checklist shown; which checklist applies; creation questions not approval

A request in Awaiting creation answers the creation checklist. In any other status, the approval checklist applies.

## Who can reject and what they must give

Lines 615-633

Asked as: who can reject; cannot reject request; job holder reject rights; approver rejection rights

The selected approver with the project_authorization claim can reject while the request is Awaiting approval or Awaiting creation. A job holder (the job claim) can reject only once it is Awaiting creation. Others see "Only the selected approver, or a job holder once the request is approved, can reject this request."

## Approval checklist rules

Lines 635-662

Asked as: checklist missing; checklist answers wrong; unconfirmed checklist item; checklist version not supported

An action needs a saved checklist, else "No <scope> checklist is saved." The version must be 1 or higher and not above the current one, else "Checklist version <n> is not supported." An old version gets "The checklist changed. Reload the request and review it again." Answers must match the question count, else "Use only the <n> checklist answers for version <v>." Every answer must be true, else "Confirm: <key>".

## Every request action checks that requests are enabled and the version

Lines 663-687

Asked as: action refused; cannot act on request; version blocks action; requests off action fails

Every action on a request (submit, recall, reject, approve, create) is refused when project requests are disabled, and when the user cannot view the request. It is also refused when the version sent differs from the saved version.

## Submitting a request

Lines 689-716

Asked as: cannot submit rejected; send for approval; submit button fails; submit awaiting approval

Submitting needs the time claim and an editable request. A Rejected request must be edited first: "Edit the rejected request before submission." Submitting sets status Awaiting approval, records the submit time and issues a new submission token. It clears earlier approvals.

## Recall by the creator

Lines 717-726

Asked as: withdraw request; take back request; cancel submission; who can recall

Only the creator can recall a request, else "Only the creator can recall this request." It must be Awaiting approval or Awaiting creation, else "This action requires a submitted or approved request." Recall sets status Recalled and clears the token and approvals.

## Rejection needs a reason

Lines 727-757

Asked as: reject without reason; rejection note required; blank rejection reason; why rejected

Rejecting needs a non-blank reason, else "Enter a rejection reason." Turbo sets status Rejected, records rejector, time and reason, clears the token, and marks the PDF Rejected.

## Approving a request

Lines 758-770

Asked as: cannot approve request; approve button error; no submission token; not the approver

Only a request that is Awaiting approval and not rejected can be approved. The request needs a submission token, else "This request has no submission token. Recall and submit it again." Only the selected approver can approve, else "Only the selected approver can approve this request."

## Approval checks and effects

Lines 771-806

Asked as: reviewed data changed; approval check failed; approval limit check; approval not recorded

Approval needs the approver's limit to cover the value and every checklist answer true. The review token and PDF hash must match, else "The reviewed data changed. Reload and review it again." Approval marks the PDF Approved, stores the approver's limit (approval_max_value) and sets the request to Awaiting creation.

## Creating the job from an approved request

Lines 807-826

Asked as: cannot create job; create job button fails; job not awaiting creation; creation checklist fails

Creating needs the job claim and status Awaiting creation, else "This request is not awaiting creation." It needs a submission token and a true answer to every creation checklist question.

## Stale approval blocks creation

Lines 832-855

Asked as: approval out of date; stale approval creating; page outdated job creation; reload before creating job

Creation fails with "The approval is stale. Recall the request for a new approval." when the PDF is not Approved, the request version or value changed, the approved digest differs, or the document hash differs. A page whose review token is out of date gets "The request changed after this page loaded. Reload the page, then create the job."

## Incomplete saved approval blocks creation

Lines 856-865

Asked as: saved approval broken; approver mismatch; approval time missing; creation blocked approval

Creation fails with "The saved approval is incomplete. Recall the request for a new approval." when the approver differs, approval time is missing, approval_max_value is below the project value, or any rejection is set. An unknown approval checklist gives "The saved checklist is invalid."

## Approved checklist must still exist at creation

Lines 859-866

Asked as: checklist no longer exists; old checklist version; checklist removed creation

Creation is refused with 'The saved checklist is invalid.' when the approval checklist version saved on the approval no longer exists. Turbo records the creation checklist version on the attachment.

## Creation renames proposed rates and needs their approval

Lines 866-872

Asked as: proposed rates not approved; rename rate sheet; rate sheet name empty; proposed rates at creation

At creation Turbo requires approved proposed rates (requireProposedRatesApproval). The job creator can rename the proposed rate sheet at this step, and an empty name keeps the requester's name.

## Creating the job queues a notice

Lines 873-885

Asked as: no notice after creating; job created notification; new job id returned

After the job is created, Turbo queues a 'created' notice for the request, and the response gives the id of the new job.

## Submit, approve and reject queue notices

Lines 895-901

Asked as: no notification sent; notice after reject; withdrawn approval notice; submit email notice

After a submit, an approve or a reject, Turbo queues a notice. A reject by the selected approver of a request in Awaiting creation counts as a withdrawn approval. A reject by a job holder does not.

## What job creation copies and sets

Lines 914-944

Asked as: job fields wrong; what copies to job; job status not matching; fn agreement wrong

Creation copies the business fields except the approver into a new job. The job status is the request's project status, the first nations agreement (fn_agreement) is true only when the answer is Yes, and the authorizing document is PA. It records the request's creator, created and submitted dates and who created the job. Approved proposed rates become an active rate sheet.

## Job creation sets transfer details on the job

Lines 924-944

Asked as: job transfer details missing; job creator wrong; approver missing on job; job document type

Job creation sets the job's request creator, request created date, request submitted date, creator of the job (created_by) and creation completion time. The job also gets the authorization document type 'PA' and the fee basis and fields of the request. The approver field is not copied. The job's Foreign National agreement (fn_agreement) is true only when the answer is 'Yes'.

## Request data moves to the job, then the request is deleted

Lines 945-1009

Asked as: allocations missing on job; pdf not on job; notes missing on job; request gone after creation

On creation the allocations become job time allocations and the PDF moves to the job as its first approval (approval_sequence 1). Notes become the job's first client note, written by the request creator, unless blank. Then Turbo deletes the request.

## Who can delete a project request

Lines 1010-1048

Asked as: delete request; remove project request; cannot delete draft; delete abandoned request

The creator can delete a request they can still edit (Draft, Recalled or Rejected). Otherwise only an admin can delete it, and only if abandoned, else "Only abandoned requests can be deleted." Deleting also removes its PDF and allocations.
