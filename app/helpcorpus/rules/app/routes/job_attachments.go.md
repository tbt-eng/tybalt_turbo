<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/job_attachments.go","sha256":"fc269b01094d78badb1b51636c654f8f0f8eb2dab3ef830711bf1f2f9a7d5b65","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/job_attachments.go

## Authorization PDF upload size and format limits

Lines 25-57

Asked as: pdf file too big; upload more than one pdf; file must start with %PDF; pdf size limit 20 MB

Turbo accepts one authorization PDF per upload. Uploading none or several gives 'Upload one authorization PDF.' A file over 20 MB gives 'The PDF must be at most 20 MB.' A file that does not start with %PDF- gives 'Upload a valid PDF file.'

## Authorization PDF upload failure messages

Lines 25-38

Asked as: cannot read authorization file; upload fails with no file; request body too large; upload pdf error message

Turbo refuses an authorization PDF upload with "Cannot read the authorization PDF." when it cannot read the form file. With a file required, it says "Upload one authorization PDF." unless exactly one file is sent. The request body is capped at 21 MB.

## Optional PDF on value change correction

Lines 28-35

Asked as: edit value change without new pdf; keep existing pdf when editing; optional pdf on correction; no file on edit

When the PDF is optional (editing an existing value change), a form without a file is accepted and the existing PDF stays. A missing file does not cause an error.

## Duplicate authorization PDF is refused

Lines 58-76

Asked as: pdf already uploaded elsewhere; same pdf used twice; duplicate pdf upload; pdf belongs to another request

Turbo refuses a PDF whose content (hash) already belongs to another attachment, with 'This PDF already belongs to a project request or job approval.' If the other attachment belongs to an abandoned project request, the message names that request ID and says to give it to an admin to resolve the duplicate.

## Removing a project request PDF needs no file

Lines 77-95

Asked as: remove pdf from project request; delete attached pdf from request; invalid action data error; pdf removal needs no file

When a person removes the authorization PDF from a project request, Turbo reads only the request version from the body. Uploading a PDF to a project request instead requires a file (readAuthorizationUpload with required=true). A bad body gives the message "Invalid action data."

## Project request PDF upload reads version from the form

Lines 89-95

Asked as: request version missing on upload; version field pdf upload; upload pdf wrong version number; version zero on upload

When a person uploads an authorization PDF to a project request, Turbo takes the request version from the form field "version". A missing or non-numeric version counts as 0. The version is then checked against the request.

## Upload or remove the PDF on a project request

Lines 96-118

Asked as: cannot upload pdf to request; cannot remove request pdf; request not editable pdf; pdf change not allowed

Uploading or removing the authorization PDF on a project request works only when the request is visible to the user, editable by them, and the version sent matches the request. Removing when no PDF exists does nothing.

## Replacing the PDF on a project request

Lines 119-145

Asked as: replace project request pdf; swap authorization document; new pdf clears approval; pdf version went up

Uploading a PDF identical to the current one only checks that the stored file exists. A different PDF creates or updates the request's attachment, clears any approval, records the uploader, upload time and the request's project value, and raises the attachment version by 1. Upload or removal marks the request as edited.

## Project request PDF change marks the request edited

Lines 145-150

Asked as: request marked edited after pdf; pdf change edited flag; request detail after upload

After a PDF is uploaded or removed, Turbo marks the project request as edited and returns the request detail.

## Who can view an authorization PDF attachment

Lines 153-184

Asked as: who can open the pdf; cannot see authorization document; approver view pdf access; manager can see attachment pdf

For an attachment on a project request, whoever can view the request can view it. For a job value-change attachment, holders of the job claim or admin claim can view it. So can the job's manager and alternate manager. A project authorization approver (the project_authorization claim) can view it if assigned to it or if they approved it.

## PDF download access and caching

Lines 185-206

Asked as: cannot open pdf; pdf download forbidden; attachment not found download; pdf not cached

Downloading an attachment's PDF returns 'Attachment not found.' if it does not exist and 'You cannot view this PDF.' if the user may not view it. The response is private and not cached (no-store).

## Value change list needs a job or the approval queue

Lines 207-227

Asked as: value change list empty; select a job message; approval queue list; my pending approvals list

The value change list asks for a job and says 'Select a job.' if none is given. With queue=approval it lists the user's own pending assigned value changes instead, and requires the project authorization claim.

## Value change list contents and order

Lines 228-291

Asked as: why list order is wrong; which value change is current; pending row review token; list shows uploader and approver

The list shows only attachments the user can view, newest approval sequence first, then newest created. Each row has the job number, description, current project value and related records. A row is marked current only if it is the approved change that set the job's present value. Pending rows carry a review token. Names of uploader, approver, assigned approver and rejector are added.

## Approved-by-me list covers 30 days

Lines 293-326

Asked as: approved by me list; my past approvals; approvals last 30 days; approver history list

The approver's 'approved by me' list needs the project authorization claim. It shows that approver's own approvals from the last 30 days (APPROVED_BY_ME_DAYS). Each row is a new job or a later value change.

## Review token ties approval to the job data seen

Lines 340-401

Asked as: review token changed; approval no longer valid after edit; token mismatch after job change; why approval expired

A review token is a hash of the job (without created, updated and import flag), its latest approval sequence, related records, and allocations (division and hours). If any of this changes, the token changes and earlier review is no longer valid.

## Approved value change sets authorizing document to PA

Lines 403-409

Asked as: authorizing document set to PA; old project no authorizing doc; approved value sets document

When a value change is approved, Turbo sets the job's project value and sets its authorizing document to 'PA', even on older projects with no authorizing document.

## Only job holders can save a value change

Lines 422-446

Asked as: cannot save value change; project value must be whole dollars; approver limit too low; cannot create value change without job claim

Creating or editing a project value change needs the job claim (procurement). The project value must be a positive whole-dollar amount, or Turbo says 'Enter a positive whole-dollar project value.' The selected approver's project limit must cover the value, checked by ProjectAuthorizationLimit.

## Approved value changes cannot be edited

Lines 456-469

Asked as: cannot edit approved change; edit approved value change; reload value change message; changed by someone else

Editing an attachment that is already Approved, or one that has no job, gives 'Approved evidence cannot be edited.' An edit sent with an out-of-date version gives 'This value change changed. Reload it.'

## Proposals have no value approval

Lines 474-476

Asked as: proposal value change refused; p job project value; proposal approval not allowed

A value change on a job whose number starts with P (a proposal) is refused with 'Proposals do not use project-value approval.'

## Job must be valid before a value change

Lines 477-489

Asked as: job fields ignored on value change; allocations not saved with value change; where to edit job details; job invalid before value change

A value change checks the job's stored details and allocations (divisions). It checks the job against the approved value too. Job fields or allocations sent with the value change are ignored. Edits to the job go through the job editor.

## One open value change per job

Lines 490-496

Asked as: second value change blocked; already pending value change; resolve pending change first

A job can have only one value change that is not Approved (pending or rejected) at a time. A second one gives 'Resolve the current pending value change first.'

## Unchanged value change save keeps its state

Lines 501-514

Asked as: save with no changes; resave keeps rejected; nothing changed on save; version not raised on save

Saving a value change with the same job data, value, approver and PDF as last recorded changes nothing, including the version. A rejected change stays rejected. Any real correction, here or in the job editor, needs fresh approval.

## Saving a changed value change resubmits it

Lines 515-547

Asked as: resubmit value change; value change sent again; submitted notice after edit; revision notice to approver

A changed save clears earlier approval or rejection data, stores the value and assigned approver, raises the version by 1, and records the review token. A new PDF also records uploader and upload time. A notice 'submitted' is queued, noting a revision only if the same approver was assigned before.

## Only the selected approver can review

Lines 559-571

Asked as: cannot approve value change; wrong approver reviewing; who can approve value change; only assigned approver

Approving or rejecting a value change needs the project authorization claim. The change must be Pending and have a job, or Turbo says 'Only a pending value change can be reviewed.' Anyone but the assigned approver gets 'Only the selected approver can review this value change.'

## Review must match the version and PDF seen

Lines 572-575

Asked as: value change changed while reviewing; approve fails reload; pdf changed under reviewer

If the attachment version or PDF hash differs from what the reviewer saw, approve and reject fail with 'The reviewed value change changed. Reload it.'

## Rejecting a value change

Lines 577-598

Asked as: reject value change; reason required to reject; job changed before reject; rejection reason blank

Rejecting needs a non-blank reason, or Turbo says 'Enter a rejection reason.' If the job or related data changed since the reviewer's page, it says 'The job or its related data changed. Reload it before rejecting.' A rejection sets the status Rejected and records the rejector, time and trimmed reason.

## Approving a value change

Lines 599-629

Asked as: approve value change failed; authorization pdf unavailable approval; job changed before approval; approval limit exceeded

Approval requires the stored PDF to exist, or Turbo says 'The authorization PDF is unavailable. Restore or replace it before approval.' The approver's limit must cover the value. If the job changed after the save, it says 'The job changed. Ask a job editor to save and review this value change again.' The job's allocations and details must still be valid.

## Approval updates job value and history

Lines 630-649

Asked as: what approval records; previous job value saved; approval sequence number; project value updated on approval

On approval, Turbo records the job's previous value, gives the approval the next approval sequence (1 if none), records approver, time and the approver's limit (approval_max_value), and sets status Approved. The job's project value changes to the approved value.

## Decision raises version and notifies

Lines 651-663

Asked as: approve sends notice; old delete confirmation invalid; version up after decision; rejected notice sent

Every approval or rejection raises the attachment version by 1, which invalidates delete confirmations opened earlier. It queues an 'approved' or 'rejected' notice.

## Value change endpoints return after a decision or delete

Lines 664-680

Asked as: what approve returns; delete response empty; save returns attachment; no content after delete

Deleting a value change returns no content on success. Approving, rejecting or saving returns the saved attachment record.

## Only admins can delete a value change

Lines 681-698

Asked as: who can delete value change; cannot delete initial approval; delete needs admin; stale delete confirmation

Deleting a value change needs the admin claim. An attachment with no job gives 'Use abandoned-request deletion for this attachment.' The initial project approval gives 'The initial project approval cannot be deleted.' A stale version or PDF hash gives 'This value change changed. Reload it and confirm deletion again.'

## Deleting an approved value change restores the old value

Lines 700-746

Asked as: undo approved value change; restore previous project value; delete approved change; negative project value restore

An approved value change can be deleted only when no pending or rejected change exists on the job ('Delete the pending or rejected value change first.') and it is the latest approval ('Only the latest approved value change can be deleted.'). The job's current value must match the approval, or Turbo says 'The current project value does not match this approval.' Turbo then restores the job's previous project value, also if that value is negative.

## Pending or rejected value change deletes directly

Lines 746-746

Asked as: delete pending value change; remove rejected change; delete without changing value

A pending or rejected value change is deleted without changing the job's project value.

## Missing PDF file can be recovered from identical upload

Lines 755-775

Asked as: pdf file missing on server; restore missing pdf; reupload authorization file; pdf file lost from storage

If the stored PDF file is missing, Turbo re-uploads it only when an identical upload (same hash) is supplied. Otherwise it says 'The authorization PDF is unavailable. Restore or replace it before approval.'
