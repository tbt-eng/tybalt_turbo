<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/job_requests.go","sha256":"48f5b05d24fe721423854da900b0bcbb826b077fe17d3b948468df990161c8e8","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/job_requests.go

## Fields a project request holds and a job copies

Lines 30-30

Asked as: fields on request; what can I edit; what carries to job; request fields list

A project request holds these business fields: project status, approver, client, job owner, contact, manager, alternate manager, branch, rate sheet, parent, proposal, invoicing information, description, notes, location, client PO, client reference number, project award date, project completion date, project value, time and materials, and fee-agreement answer (fn_agreement_answer). Only these fields can be edited on a request. Job creation copies the ones that the job has, except the approver.

## Project request routes need sign-in

Lines 55-101

Asked as: request page check fields; not logged in request; validation error request form; attachment route sign in

Every project request route and every job attachment route requires a signed-in user. Turbo also gives a field-validation failure on these routes the message "Check the request fields."

## Claim check refuses with a named claim

Lines 107-119

Asked as: missing claim error; claim is required message; not signed in message; why am I refused

When an action needs a claim and the person lacks it, Turbo refuses with "The <claim> claim is required." A person who is not signed in gets "Sign in to continue."

## Project requests can be switched off

Lines 120-129

Asked as: project requests disabled; can't save request; request feature turned off; requests switched off

When project requests are disabled, Turbo refuses to save, act on, or view-and-act on a project request. It says "Project requests are disabled." The check uses IsJobRequestApprovalRequired.

## Who can view a project request

Lines 130-161

Asked as: can't open colleague's request; cannot view this request; see someone else's request; view another request

The creator can view their request. Anyone with the job claim (procurement) can view any request. A project approver (the project_authorization claim) can view a request only when they are its selected approver. An admin can view a request only when it is abandoned (not edited for JOB_REQUEST_ABANDONMENT_DAYS days). Anyone else gets "You cannot view this request."

## Abandoned request: no edit in the abandonment period

Lines 130-132

Asked as: request not edited for weeks; old untouched request; request gone stale; left unedited too long

A request is abandoned when its last edit is on or before the cutoff of JOB_REQUEST_ABANDONMENT_DAYS days ago. A request edited exactly at the cutoff counts as abandoned.

## Only the creator edits, in Draft, Recalled or Rejected

Lines 162-174

Asked as: can't edit request; edit button missing; recall before editing; someone else's request locked

Only the creator can edit a project request, and only when its status is Draft, Recalled or Rejected. Others get "Only the creator can edit this request." In any other status the creator gets "Recall this request before editing it."

## Stale request version is refused

Lines 186-193

Asked as: request changed reload; my edit got overwritten; outdated request version; conflict when saving request

An action or save that carries an older version of the request is refused with "This request changed. Reload it before continuing."

## Editing a request resets its submission and approval

Lines 194-231

Asked as: edit undid approval; rejected went back to draft; PDF back to pending; changing request resets approval

A business edit of a saved request raises its version, sets last edited to now, and clears the submission token. A Rejected request goes back to Draft and its rejection details clear. An attached authorization PDF loses its approval, returns to Pending, and takes the new project value.

## Project value must be a whole non-negative number

Lines 232-247

Asked as: project value decimal; value must be whole dollars; cents in project value; project value error

Project value must be a whole CAD dollar amount of zero or more, at most 9007199254740991. Otherwise Turbo says "Project value must be a whole CAD dollar amount."

## Only listed fields can be edited on a request

Lines 236-244

Asked as: field is not editable; can't change that field; save refused for field

A save that names a field outside the editable list is refused with "Field is not editable: <field>".

## Request notes length limit

Lines 248-259

Asked as: notes too short; notes character limit; notes must be text; notes too long

Notes are trimmed. They must be 10 to 1000 characters, or blank. Otherwise Turbo says "Notes must be 10 to 1000 characters, or blank." Non-text notes get "Notes must be text."

## Fee basis must be chosen

Lines 260-265

Asked as: time and materials choose; select fee basis; fee basis required; pick T and M

Time and materials must be true or false. Otherwise Turbo says "Select a fee basis." Setting it marks the fee basis as chosen (time_and_materials_set).

## Draft checks on a project request

Lines 273-296

Asked as: project status must be active; parent must be top level; approver limit too low; subjob different client

Project status must be Active or Closed, or Turbo says "Select Active or Closed for the project status." A selected approver's project limit must cover the project value (ProjectAuthorizationLimit). A parent must be a top-level project (number like 25-123), or Turbo says "Only a top-level project can be a parent." A subjob must use the parent's client.

## Proposal checks on a project request

Lines 297-310

Asked as: proposal wrong client; select proposal error; proposal status wrong; proposal not in progress

A linked proposal must be a job whose number starts with P and that belongs to the request's client: "Select a proposal for this client." Its status must be In Progress, Submitted or Awarded. Otherwise Turbo says "Proposal <number> is <status>. Select an In Progress, Submitted, or Awarded proposal."

## Job is created only from an Awarded proposal

Lines 314-339

Asked as: can't create job; award proposal first; proposal not awarded; job creation blocked by proposal

A request can be submitted and approved while its proposal is In Progress or Submitted. Creating the job requires the proposal to be Awarded. Otherwise Turbo says "Proposal <number> is <status>. Award it before you create the job." with code proposal_not_awarded, and does not award the proposal itself.

## Required fields to submit or approve a request

Lines 340-388

Asked as: can't submit request; missing required field; upload authorization PDF; submit button error

A complete request needs description, location, client, contact, manager, branch, rate sheet, project award date, approver and fn agreement answer: "Required field: <field>". It needs a fee basis and a project value above zero ("Project value must be positive."). It also needs an authorization PDF: "Upload an authorization PDF." Contact emails and allocations are validated too.

## Allocation rules on a project request

Lines 389-413

Asked as: allocation hours decimal; invalid division; inactive division; allocations required

Allocation hours must be whole numbers ("Allocation hours must be whole numbers."). Each division must exist ("Select a valid division.") and be active ("Select an active division."). A complete request must have allocations. A save without allocations skips this check.

## Creating a request needs the time claim

Lines 414-491

Asked as: can't create request; no time claim new request; rate sheet and proposed rates; new request not allowed

Only staff with the time claim can create a project request. A new one starts as Draft with project status Active and version 1. Rate sheet choice and proposed rates cannot both be given: "Choose a rate sheet or propose new rates, not both." Choosing an active sheet drops the request's draft rates.

## New request starts as Active Draft at version 1

Lines 432-441

Asked as: new request status; request created as draft; who created request

A new project request is saved as a Draft with project status (project_status) Active and version 1. Turbo records the person who creates it as the creator and sets its last-edited time to now.

## Choosing a rate sheet or proposing rates

Lines 465-491

Asked as: rate sheet and proposed rates; choose one rate sheet; draft rates deleted; propose new rates error

A request chooses an active rate sheet or proposes new rates, not both. If it names a different rate sheet while it sends proposed rates, Turbo refuses with "Choose a rate sheet or propose new rates, not both." Choosing another sheet deletes the request's own draft rates.

## Save with no changes does nothing

Lines 500-515

Asked as: saving does nothing; no version change; save without changes

Saving an existing request with no changes to fields, allocations or proposed rates writes nothing and does not raise the version.

## Saving the request in one step

Lines 516-537

Asked as: proposed rates not saved; draft rates deleted on save; new request save order

A new request is saved first, and its proposed-rates draft is saved after it because the draft refers to the request. Saving an existing request that changed also marks it edited. The draft rates the request replaced are deleted after the save.

## Saving replaces the allocations

Lines 538-557

Asked as: allocations replaced on save; old allocations deleted; allocation list overwritten

When allocations change, Turbo deletes the old ones and saves the new list.

## Edit saves in one transaction

Lines 558-566

Asked as: partial save; changes lost on error; save failed nothing kept

Turbo saves a request with its attachment, allocations and proposed rates in one transaction. If any step fails, none of the changes are kept. The reply then shows the request detail.

## Which checklist a request answers

Lines 568-574

Asked as: wrong checklist showing; creation checklist vs approval; checklist for awaiting creation

A request in Awaiting creation answers the creation checklist. In any other status it answers the approval checklist.

## Who can reject a project request

Lines 576-703

Asked as: can't reject request; rejection reason required; job holder reject; who can reject

The selected approver (with the project_authorization claim) can reject while the request is Awaiting approval or Awaiting creation. A job holder can reject only once it is Awaiting creation. Others get "Only the selected approver, or a job holder once the request is approved, can reject this request." A rejection reason is required: "Enter a rejection reason."

## Approval needs a full checklist and an unchanged review

Lines 596-623

Asked as: confirm key error; checklist version not supported; review data changed; approval questions unanswered

The approver must answer true to every question of the current approval checklist. Otherwise Turbo says "Confirm: <key>". A different checklist version is refused: "Checklist version %d is not supported." or "The checklist changed. Reload the request and review it again." Answers must match the question count: "Use only the %d checklist answers for version %d." If the review token or document hash differs, Turbo says "The reviewed data changed. Reload and review it again."

## Submit a project request

Lines 650-677

Asked as: send request for approval; submit rejected request; submit button edit first; submit request again

Submit needs the time claim, and the request must be editable by its creator. A Rejected request must be edited first: "Edit the rejected request before submission." Submit validates the request in full, clears old approvals, sets status Awaiting approval and records the submitted time. It issues a new submission token even if nothing changed.

## Recall a project request

Lines 678-718

Asked as: take back request; recall submitted request; only creator recall

Only the creator can recall: "Only the creator can recall this request." The request must be Awaiting approval or Awaiting creation, or Turbo says "This action requires a submitted or approved request." Recall sets status Recalled, ends the submission token and clears approvals.

## Rejecting records who and why

Lines 699-718

Asked as: rejection recorded; who rejected request; rejection reason saved

Reject sets status Rejected, with the time, the rejector and the trimmed reason. It ends the submission token, clears approvals and marks the attached PDF Rejected.

## Approving a project request

Lines 719-735

Asked as: approve request button; cannot approve request; only selected approver; approve without submission

Only a request that is Awaiting approval and not rejected can be approved: "Only a submitted request can be approved." Only the selected approver can approve: "Only the selected approver can approve this request." A request without a submission token gets "This request has no submission token. Recall and submit it again." The approver's project limit must cover the value.

## Approval needs a submission token

Lines 723-728

Asked as: no submission token; recall and submit again; approval token missing

Turbo refuses to approve a request that has no submission token. It says "This request has no submission token. Recall and submit it again." The creation step makes the same check.

## Approval result

Lines 736-767

Asked as: what approval changes; PDF approved; awaiting creation after approval

Approve marks the PDF Approved with the approver, time, project value, the approver's limit as approval_max_value, request version and checklist version. It approves proposed rates and sets the request status to Awaiting creation.

## Approval review must match

Lines 739-749

Asked as: review token mismatch; document changed before approve; reload and review again

Approval compares the review token and the document hash from the approver's page with the current request and PDF. If either differs, Turbo says "The reviewed data changed. Reload and review it again." Approval also needs a complete request.

## Creating the job needs the job claim and Awaiting creation

Lines 768-787

Asked as: create job procurement; job claim needed; creation checklist confirmed; not awaiting creation

Only staff with the job claim (procurement) can create the job, and only from an Awaiting creation request: "This request is not awaiting creation." A missing submission token is refused. The creation checklist must be fully confirmed. Authority is not rechecked against the approver's current limit.

## Creating a job needs the job claim

Lines 768-774

Asked as: no job claim to create; create job button missing; job creation refused

Creating the job from a request needs the job claim. The request must be in Awaiting creation. Otherwise Turbo says "This request is not awaiting creation."

## Stale approval blocks job creation

Lines 793-816

Asked as: approval is stale; page out of date create job; reload page then create job

Creation is refused with "The approval is stale. Recall the request for a new approval." when the PDF is not Approved, or the request version or project value changed since approval, or the approved digest or document hash does not match. If only the page is out of date, Turbo says "The request changed after this page loaded. Reload the page, then create the job."

## Incomplete saved approval blocks job creation

Lines 817-826

Asked as: saved approval incomplete; approval time missing; invalid saved checklist

Creation is refused with "The saved approval is incomplete. Recall the request for a new approval." when the approver differs, the approval time is missing, the approver's approval_max_value is below the project value, or a rejection is recorded. An unknown approval checklist version gives "The saved checklist is invalid."

## Saved approval checklist must exist

Lines 820-827

Asked as: checklist invalid; saved checklist missing; creation checklist version recorded

On job creation, Turbo checks that the approval checklist version saved with the approval still exists. If it does not, Turbo says "The saved checklist is invalid." Turbo records the creation checklist version on the approval.

## Creation checks proposed rates and renames them

Lines 827-846

Asked as: rates not approved for job; rename rate sheet on create; job created notice; job id returned

Before creating the job, Turbo requires approval of any proposed rates. It then applies the job creator's new rate sheet name, if one is given. Turbo creates the job and queues a "created" notice. The reply returns the job id.

## Submit, approve and reject send notices

Lines 848-874

Asked as: no email after approve; notification after submit; withdrawn approval notice; notice not sent

After saving a submit, approve or reject, Turbo queues a notice for the event. Notices are sent after the transaction commits. A reject by the selected approver of a request in Awaiting creation counts as a withdrawn approval.

## Request attachment saved with the request

Lines 848-855

Asked as: PDF not saved; attachment lost on submit; authorization file missing after save

When a request has an authorization PDF attachment, Turbo saves the attachment together with the request on submit, recall, reject and approve.

## Admin reject by approver withdraws an approval

Lines 856-862

Asked as: withdrawn approval notice; approver rejected notice; admin rejection notice

When the selected approver rejects a request that is Awaiting creation, the notice is sent as a withdrawn approval. A job holder's rejection is not.

## What job creation does

Lines 875-970

Asked as: job built from request; notes become client note; request gone after job; what happens creating job

Creation activates approved proposed rates and builds the job from the request fields except the approver. Job status is the project status. The fn agreement is true only when the answer is Yes. The authorizing document is set to PA. It records the request's creator and dates, and the creating user. Request allocations move to the job. The PDF moves to the job as its initial approval (sequence 1). Notes become the job's first client note, kept under the request creator, unless blank. The request is deleted.

## Who can delete a project request

Lines 971-1015

Asked as: delete request; can't delete request; only abandoned delete; remove my request

The creator can delete a request they can still edit (Draft, Recalled or Rejected). Anything else needs an admin, and only when abandoned: "Only abandoned requests can be deleted." Deleting also removes its PDF and allocations.
