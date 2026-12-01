<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/job_attachments.md","sha256":"2db309d747f262687fa3e6324b1a14087899599e4ba89c7b6b97dfbda095f520","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/job_attachments.md

## Who can list or view job attachments

Lines 9-17

Asked as: who can see attachment; can't open attached file; view job attachment permission; attachment not showing for me; access to project request pdf

A signed-in person can list or view an attachment only if it passes one of two tests, depending on whether the attachment belongs to a project request or to a job. For an attachment on a project request (request), the request's creator passes. The request's approver passes only with the project authorization claim. Anyone with the job claim (procurement) also passes. For an attachment on a job (job), procurement (the job claim) passes, and so does anyone with the admin claim. The attachment's assigned approver (assigned_approver) passes only with the project authorization claim. Anyone else cannot list or view it.

## Nobody creates, updates or deletes job attachments through the API

Lines 19-29

Asked as: upload attachment via api; api can't edit attachment; delete attachment through api; api write access attachments; change attachment with script

No rule allows creating, updating or deleting a job attachment through the API. Only a PocketBase superuser can do these actions through the API. Turbo's own server code can still do them.

## Attachment document must be a PDF up to 20 MB

Lines 40-40

Asked as: attach a word document; file too big to attach; upload size limit pdf; attach scanned image; only pdf accepted

Each attachment holds exactly one document (document), which is required. It must be a PDF (application/pdf) and at most 20971520 bytes (20 MB).

## Document hash is required and must be unique

Lines 41-41

Asked as: duplicate pdf upload; same file attached twice; file already uploaded; attachment hash conflict; re-upload same document

Each attachment needs a document hash (document_hash) of 64 lowercase hex characters. Two attachments cannot have the same hash, so the same PDF cannot be attached twice.

## Attachment uploader is required

Lines 42-42

Asked as: who uploaded attachment; missing uploader on attachment; attachment without uploader; record who attached file

Every attachment must record who uploaded it (uploader).

## Attachment status values

Lines 45-45

Asked as: attachment status options; invalid attachment state; status pending approved rejected; attachment stuck in status

An attachment's status (status) is required and is one of Pending, Approved or Rejected.

## One attachment per project request

Lines 67-67

Asked as: second attachment on request; add another file to request; request already has attachment; replace request attachment

A project request can have only one attachment. Two attachments cannot share the same request (idx_attachment_request).

## One unapproved attachment per job at a time

Lines 68-68

Asked as: job already has pending attachment; two unapproved files on job; can't add attachment to job; rejected attachment blocking upload; multiple approved attachments per job

A job can have only one attachment whose status is not Approved, so a Pending and a Rejected attachment cannot both exist on the same job. A job can have many Approved attachments (idx_attachment_pending_job).

## Approved attachments on a job have unique sequence numbers

Lines 69-69

Asked as: duplicate approval number; sequence number clash; same approval sequence on job; approval numbering conflict

Among Approved attachments on the same job, each approval sequence number (approval_sequence) must be different (idx_attachment_sequence).
