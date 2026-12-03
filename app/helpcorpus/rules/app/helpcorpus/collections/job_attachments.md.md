<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/job_attachments.md","sha256":"a4459f540dcb7e50a77d6dcf38da759232ed3bd99e13ef1c4286dffb92a3ca85","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/job_attachments.md

## Who can list or view job attachments

Lines 9-17

Asked as: who can see attachment; view job attachment permission; can't open the PDF on request; who can list attachments

A signed-in person can list or view a job attachment (authorization PDF record) only if it passes one of two checks. For an attachment on a project request, the request's creator passes, as does the request's approver who has the project authorization claim, and so does anyone with the job claim (procurement). For an attachment on a job, procurement (job claim) and admins (admin claim) pass, and so does the assigned approver (assigned_approver) who has the project authorization claim.

## Nobody creates job attachments through the API

Lines 19-21

Asked as: upload attachment via API; API create attachment fails; add attachment programmatically; can't POST attachment

Nobody can create a job attachment through the API, except a PocketBase superuser. Turbo's own server code can still create one.

## Nobody updates job attachments through the API

Lines 23-25

Asked as: edit attachment through API; change attachment via API; API update attachment error; modify attachment record

Nobody can update a job attachment through the API, except a PocketBase superuser. Turbo's own server code can still update one.

## Nobody deletes job attachments through the API

Lines 27-29

Asked as: remove attachment via API; delete attachment API forbidden; API can't delete attachment; erase attachment record

Nobody can delete a job attachment through the API, except a PocketBase superuser. Turbo's own server code can still delete one.

## Authorization PDF file limits

Lines 40-40

Asked as: PDF upload too big; attachment file size limit; upload rejected wrong file type; only PDF allowed 20 MB

The document of a job attachment is required. It must be one PDF file (application/pdf) of at most 20971520 bytes (20 MB).

## Document hash format

Lines 41-41

Asked as: document hash invalid; SHA-256 checksum error; attachment hash format wrong; hash not accepted

The document_hash of a job attachment is required. It must be exactly 64 lowercase hexadecimal characters (a SHA-256 hash).

## Attachment status values

Lines 45-45

Asked as: attachment status options; pending approved rejected states; wrong attachment status; status field blank

The status of a job attachment is required. It is one of Pending, Approved or Rejected.

## Same PDF cannot be attached twice

Lines 68-68

Asked as: same PDF uploaded again; duplicate attachment file; file already attached elsewhere; attach identical document twice

A unique index on document_hash means that two job attachments cannot have the same document hash. Turbo does not accept the same PDF content twice, on any job or request.

## One attachment per project request

Lines 69-69

Asked as: second attachment on request; request already has attachment; only one file per request; can't add another attachment to request

A unique index allows at most one job attachment for each project request. Attachments with no request are not limited by this index.

## Only one unapproved attachment per job

Lines 70-70

Asked as: job already has pending attachment; can't add second attachment to job; rejected attachment blocking upload; previous attachment still waiting

A unique index allows a job at most one attachment whose status is not Approved (Pending or Rejected). A job cannot have a second Pending or Rejected attachment until the first is approved or removed.

## Approval sequence is unique per job

Lines 71-71

Asked as: duplicate approval number; same approval sequence on job; approval sequence clash; two approved attachments same number

A unique index means that two Approved attachments on the same job cannot have the same approval_sequence. Pending and Rejected attachments are not limited by this index.
