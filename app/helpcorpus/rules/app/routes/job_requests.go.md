<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/job_requests.go","sha256":"b719e1165eed6d5b72a68f98e56c17613f832c78b6095cdc20319b4c3a163f75","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/job_requests.go

## Project request routes need a signed-in user

Lines 59-92

Asked as: not signed in; login needed for requests; attachments need login; logged out request access

All project request routes (/api/job_requests) and the project authorization approver and limit lists require a signed-in user. Attachment routes (/api/job_attachments) require sign-in too.

## Validation errors show a generic message

Lines 94-105

Asked as: request save failed; field errors on request; generic error saving request; which request fields are wrong

When a project request save fails field validation, Turbo shows 'Check the request fields.' with the details of each field.

## Claim required message for workflow actions

Lines 111-123

Asked as: missing claim error; why can't I do this; permission denied on action; sign in message

When a person lacks the claim an action needs, Turbo refuses with 'The <claim> claim is required.' An unauthenticated caller gets 'Sign in to continue.'

## Project requests can be switched off

Lines 124-133

Asked as: project requests turned off; can't save request disabled; request feature off; requests disabled setting

When project requests are disabled (IsJobRequestApprovalRequired is false), every save, submit, recall, reject, approve, create and print action is refused with "Project requests are disabled."

## Who can view a project request

Lines 134-165

Asked as: can't see request; who can view request; request hidden from me; view access to request

The creator can always view a project request. A job holder (the job claim) can view any request. A project authorizer (the project_authorization claim) can view a request only when they are its selected approver. An admin (the admin claim) can view only an abandoned request. Anyone else gets 'You cannot view this request.'

## Abandoned project request definition

Lines 134-136

Asked as: request abandoned; old unedited request; how old until abandoned; stale draft request

A request is abandoned when its last edit (last_edited) is 'JOB_REQUEST_ABANDONMENT_DAYS' days old or older. The comparison counts exactly that age as abandoned.

## Missing project request is refused

Lines 152-156

Asked as: request not found; missing project request; request id doesn't exist; 404 on request

When the request id does not exist, Turbo answers 'Project request not found.'

## Only the creator can edit, and only in some states

Lines 166-178

Asked as: can't edit request; edit button locked; recall before editing; edit someone else's request

Only the creator can edit a project request, otherwise Turbo says 'Only the creator can edit this request.' The request must be Draft, Recalled or Rejected. In any other status Turbo says 'Recall this request before editing it.'

## Stale request version is refused

Lines 190-197

Asked as: version mismatch; request changed reload; someone else edited request; stale request save

Every save or action carries the request's version. When it differs from the saved version, Turbo refuses with 'This request changed. Reload it before continuing.'

## Editing a request clears its approval and rejection

Lines 198-254

Asked as: edit cleared approval; approval disappeared; rejected went back to draft; editing resets approval

A saved change raises the request version, updates last_edited, clears the submission token, the First Nations agreement answer and any rejection. A Rejected request returns to Draft. The attached authorization PDF's approval is reset to Pending and its version rises.

## Approve and create need a Yes or No First Nations answer

Lines 216-224

Asked as: First Nations question required; FN answer empty; can't approve no answer; FN agreement blank

Approving and creating the job both need a First Nations agreement answer of Yes or No. An empty answer is refused, never read as No, with 'Answer the First Nations agreement question: Yes or No.'

## Project value must be a whole dollar amount

Lines 255-270

Asked as: project value decimal; value must be whole dollars; cents in project value; project amount invalid

The project value must be a whole number of CAD dollars, zero or more, within 9007199254740991. Otherwise Turbo says 'Project value must be a whole CAD dollar amount.'

## Only listed request fields can be saved

Lines 259-267

Asked as: field not editable; can't save this field; unknown field on request; field rejected on save

A save that sends any other field is refused with 'Field is not editable: <field>'.

## Request notes length limit

Lines 271-282

Asked as: notes too short; notes length error; request notes character limit; notes not text

Notes are trimmed. They must be blank or 10 to 1000 characters, otherwise Turbo says 'Notes must be 10 to 1000 characters, or blank.' Notes that are not text are refused with 'Notes must be text.'

## Scope of Services limit

Lines 283-317

Asked as: scope of services too long; scope character limit; services description too long

Scope of Services must be text and at most 5000 characters after normalizing. Otherwise Turbo says 'Scope of Services must be 5000 characters or fewer.'

## Fee basis must be chosen explicitly

Lines 290-295

Asked as: fee basis not selected; time and materials choice; select fee basis; fee basis missing

The time and materials setting must be true or false, otherwise Turbo says 'Select a fee basis.' Setting it marks the fee basis as chosen. Submit requires that choice.

## Draft checks on project status, parent and proposal

Lines 322-361

Asked as: project status error; parent project invalid; proposal not valid on request; approver limit too low

A saved request needs project status Active or Closed ('Select Active or Closed for the project status.'). A chosen approver's project limit must cover the project value. A parent must be an existing top-level project (number like 25-123) with the request's client. A proposal must start with P, share the client and be In Progress, Submitted or Awarded.

## Job creation needs an Awarded proposal

Lines 363-388

Asked as: proposal not awarded; can't create job; award proposal first; job creation blocked by proposal

A request can be submitted and approved while its proposal is In Progress or Submitted. Creating the job needs the proposal Awarded, otherwise Turbo says 'Proposal <number> is <status>. Award it before you create the job.' Turbo does not award it itself.

## Request must be complete to submit, approve or create

Lines 389-437

Asked as: required fields missing submit; can't submit request; upload authorization pdf; why submit disabled

These required fields must be filled: description, location, client, contact, manager, branch, rate sheet, project award date and approver ('Required field: <field>'). A fee basis must be chosen, the project value must be positive, and at least one active division is needed. An authorization PDF must be uploaded ('Upload an authorization PDF.').

## Request divisions must exist and be active

Lines 438-457

Asked as: division invalid; inactive division on request; division not found; division hours lost

Each division on a request must exist ('Select a valid division.') and be active ('Select an active division.'). Hours are not checked, and a division that stays keeps its hours.

## Saving a project request needs the project requests setting on

Lines 458-468

Asked as: save refused project requests off; request save blocked by setting; approval setting disabled

Saving a project request refuses with 'Project requests are disabled.' when the setting that requires project request approval is off (IsJobRequestApprovalRequired). This check runs before anything else in a save.

## Creating a request needs the time claim

Lines 471-485

Asked as: can't start new request; no time claim new request; new request permission

Starting a new project request needs the time claim. It starts as a Draft with project status Active and version 1. The creator is the signed-in person.

## New project request starts as Active draft

Lines 481-485

Asked as: new request default status; draft created version; who is creator of request

A new project request starts as a Draft with project status Active (project_status) and version 1. Turbo sets its creator to the person who saves it and sets the last edited time (last_edited) to now.

## Editing a request loads it by view access, then checks edit rights

Lines 486-497

Asked as: save check order; edit permission check failed; why existing request save rejected

Saving an existing request first checks that the person can view it, then that the person can edit it, then that the version sent matches the saved version. Any failed check refuses the save.

## Rate sheet or proposed rates, not both

Lines 509-535

Asked as: rate sheet and proposed rates; both rate sheet and new rates; proposed rates conflict

A request that sends proposed rates and also chooses a different rate sheet is refused with 'Choose a rate sheet or propose new rates, not both.' Choosing an active sheet drops a draft of proposed rates.

## Saving only rewrites divisions that changed

Lines 536-545

Asked as: divisions reset on save; lost division hours; division hours changed on save

Turbo changes the division list only when the saved divisions differ from the ones sent. A division that stays keeps its row and its hours. A new division gets 0 hours. A save that sends no division list leaves them alone.

## Unchanged save does nothing

Lines 546-555

Asked as: save with no changes; unchanged request save; last edited not updated

Saving an existing request with no changes to fields, divisions or proposed rates does not raise the version or update last_edited.

## Saving a new request with proposed rates saves the request first

Lines 556-577

Asked as: new request proposed rates; rate draft not saved; old rate draft deleted

On a new request, Turbo saves the request first, then saves the proposed rates draft, then saves the request again to link them. When a save replaces the draft with a chosen rate sheet, Turbo deletes the old draft after the request saves.

## Editing a saved request marks it edited

Lines 564-571

Asked as: edit marks request edited; approval reset after edit; edit clears submission token

An edit that changes something saves through markRequestEdited, which raises the version and the last edited time. Turbo clears the submission token, the First Nations answer and any rejection. The attachment's approval resets too.

## Request checklist depends on the request's state

Lines 604-610

Asked as: wrong checklist for request; awaiting creation checklist; which checklist applies

A request in Awaiting creation answers the creation checklist. A request in any other state answers the approval checklist.

## Reject rules

Lines 612-756

Asked as: who can reject; reject request rules; rejection reason required; job holder reject

The selected approver (with the project_authorization claim) can reject while the request is Awaiting approval or Awaiting creation. A job holder can reject only once it is Awaiting creation. Others get 'Only the selected approver, or a job holder once the request is approved, can reject this request.' A rejection reason is required ('Enter a rejection reason.'). Rejection records the rejector and time, and clears the approval.

## Who can reject a project request

Lines 612-630

Asked as: reject while awaiting approval; can't reject request; reject permission by state

Only a request in Awaiting approval or Awaiting creation can be rejected. The selected approver, who must hold the project_authorization claim, can reject it in either state. A job holder (the job claim) can reject it only in Awaiting creation. Anyone else is refused.

## Approval checklist rules

Lines 632-659

Asked as: checklist question unanswered; approval checklist not answered; checklist changed reload; confirm question mismatch

Every checklist question must be answered true. A missing checklist gives 'No <scope> checklist is saved.' An unsupported version is refused. A checklist changed since the page loaded gives 'The checklist changed. Reload the request and review it again.' The answers must match the questions exactly, else 'Confirm: <question>'.

## Submit rules

Lines 686-714

Asked as: submit request refused; rejected request submit; submit clears approval; send for approval

Submitting needs the time claim, an editable request and complete data. A Rejected request must be edited first ('Edit the rejected request before submission.'). Submit clears earlier approval, sets status Awaiting approval, records the submitted time and issues a new submission token.

## Recall rules

Lines 715-724

Asked as: recall request; cancel submitted request; only creator can recall; withdraw request

Only a request that is Awaiting approval or Awaiting creation can be recalled ('This action requires a submitted or approved request.'). Only the creator can recall it ('Only the creator can recall this request.'). It becomes Recalled, and its approval, token and answer are cleared.

## Approve rules

Lines 757-791

Asked as: approve request refused; selected approver approves; no submission token; approve over limit

Only a submitted request (Awaiting approval, not rejected) can be approved. The selected approver alone can approve ('Only the selected approver can approve this request.'), and their project limit must cover the value. A request with no submission token is refused ('Recall and submit it again.'). Approval needs the checklist and a Yes or No First Nations answer.

## Review data changed since approver's page loaded

Lines 785-791

Asked as: review data changed; document changed before approval; reload before approving

At approval, a review token or document hash that no longer matches gives 'The reviewed data changed. Reload and review it again.'

## Approval records and moves request to Awaiting creation

Lines 792-814

Asked as: what approval records; request moves to awaiting creation; approval saved details

Approval sets the PDF status Approved, with the approver, time, value, the approver's limit (approval_max_value) and the checklist version. It records the First Nations answer and who set it, and sets the request to Awaiting creation. Proposed rates need the approver's confirmation.

## Create job rules

Lines 815-843

Asked as: create job rules; create job permission; job claim to create

Creating the job needs the job claim and a request that is Awaiting creation. It needs a submission token, the creation checklist and a Yes or No First Nations answer. The proposal must be Awarded.

## Stale approval blocks job creation

Lines 844-867

Asked as: approval stale creating job; request changed create job; PDF hash mismatch

Creation is refused when the approval is missing, the version or project value changed, or the PDF hash differs. Turbo says 'The approval is stale. Recall the request for a new approval.' A page out of date but with a valid approval gives 'The request changed after this page loaded. Reload the page, then create the job.'

## Incomplete saved approval blocks job creation

Lines 868-877

Asked as: saved approval incomplete; approval invalid on create; approver changed before creation

Creation is refused with 'The saved approval is incomplete. Recall the request for a new approval.' when the approver changed, there is no approval time, the approver's limit is below the project value, or a rejection is set. An unknown approval checklist gives 'The saved checklist is invalid.'

## Job creator can change First Nations answer

Lines 878-888

Asked as: change FN answer as creator; creator changes agreement; job FN agreement value

At creation the job creator may change the approver's First Nations answer without losing the approval. Only a change records the creator as the one who set it. The job's FN agreement is true only when the answer is Yes.

## Create action sets the answer, notes and notices

Lines 878-907

Asked as: creation checklist version; notice after creating job; job id returned

On create, Turbo records the checklist version that the creator confirmed (creation_checklist_version) and activates any approved proposed rates. It queues a 'created' notice with the new job, and returns the job's id.

## Create refuses when proposed rates are not approved

Lines 889-894

Asked as: proposed rates not approved; rate sheet name on create; rename proposed rates

Creating the job runs requireProposedRatesApproval and then renames proposed rates to the name that the creator sends (rate_sheet_name). An empty name keeps the requester's name. A failure in either step stops job creation.

## Other actions save the attachment and request, then notify

Lines 909-935

Asked as: notice after submit; notify approver; withdrawn approval on reject

After submit, recall, reject or approve, Turbo saves the attachment and the request. For submit, approve and reject it queues a notice. A reject of an approved request by the selected approver is a withdrawn approval. A job holder's reject is not.

## What job creation does with the request

Lines 936-1009

Asked as: what creating job does; job copied from request; request deleted after job

The job copies the request's business fields except the approver. The job's status is the request's project status, and its authorizing document is PA. The request creator, creation and submission times are recorded. Divisions move to the job's time allocations, and the PDF becomes the job's first approval (sequence 1). Notes become the first client note, and the request is deleted.

## Blank request notes make no client note

Lines 1011-1032

Asked as: client note from request; empty notes no note; request notes become note

If the trimmed notes are blank, Turbo creates no client note. Otherwise the note is authored by the request creator, on the client and the new job.

## Who can delete a project request

Lines 1033-1076

Asked as: delete project request; who can delete request; delete abandoned request

The creator can delete a request that they can still edit (Draft, Recalled or Rejected). Otherwise only an admin can delete it, and only when abandoned ('Only abandoned requests can be deleted.'). Deleting also removes its authorization PDF and divisions.
