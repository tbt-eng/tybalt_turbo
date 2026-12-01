<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/helper.go","sha256":"b14381743606f2b3012cb887c44515da84aa7ca70133a904b527c0df87dabb93","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/helper.go

## Uploaded file names replace # and ? with underscore

Lines 22-33

Asked as: file name with hash; question mark in filename; upload fails on filename; special characters in file name; filename symbols underscore

Turbo changes each # and ? in an uploaded file's name to _ (underscore). This keeps the storage key free of URL fragment and query characters.

## Only one file may be uploaded per file field

Lines 38-63

Asked as: too many files uploaded; can't attach two files; upload multiple files at once; only one attachment per field; too many attachments

When a request uploads more than one file to a single file field, Turbo refuses it with the message "too many files uploaded for field <field>" (code too_many_files). A request with no new file for the field is accepted and no hash is calculated.

## Turbo hashes an uploaded file with SHA-256

Lines 65-103

Asked as: file checksum; sha256 of upload; file fingerprint hash; error calculating hash; cannot open uploaded file

When one file is uploaded to a field, Turbo calculates its SHA-256 hash and returns it as a hex string. If Turbo cannot open the file, it fails with "error opening file for field <field>". If it cannot read the file to hash it, it fails with "error calculating hash".

## A division must exist and be active

Lines 105-140

Asked as: division not found; division is inactive; can't pick this division; division no longer available; invalid division selected

When a division is given, Turbo checks it. A missing division is refused with "specified division could not be found" (invalid_division). An inactive division is refused with "specified division is inactive" (not_active). An empty division passes this check.

## A division with 0 hours still counts as on the job

Lines 142-164

Asked as: division with zero hours; 0 hours on job division; job division no hours; allocate zero hours to division; division accepted with no time

Turbo only checks that the job has a division row (job_time_allocations). It does not read the hours, so a division with 0 hours is accepted. The check is skipped when the job or the division is empty.

## Division must be one of the job's divisions

Lines 161-198

Asked as: division not on job; wrong division for job; division doesn't match job; division not allowed on this job; pick a division from the job

On a record that has a job and a division, Turbo checks that the job lists the division. If it does not, Turbo shows "Division <code> is not on this job" on the division field. It shows the division's code when it has one, and otherwise the division id.

## A job with no divisions refuses time, PO and expense records

Lines 166-181

Asked as: job has no divisions; can't book time to job; job missing divisions; no divisions on job; error checking job divisions

If the job has no divisions at all, Turbo refuses the record with "This job has no divisions" on the job field. If the lookup of the job's divisions fails, Turbo shows "Error checking the divisions on this job".

## Division check runs on create and when job or division changes

Lines 200-231

Asked as: cannot edit old timesheet; division check on save; changed job but error; can't update record comment; mismatched job and division edit

Turbo always checks job and division on a new record. On an update it checks them only when the job or the division differs from the saved record. Other edits, such as comments or approvals, do not trigger the check, so old records with a mismatched pair can still be updated. If Turbo cannot load the saved record, it runs the check.

## Awarded proposal needs a referencing project to charge time

Lines 233-251

Asked as: proposal awarded no project; can't charge time proposal; awarded proposal no project yet; proposal has no referencing project; time on awarded proposal blocked

For an Awarded proposal, Turbo looks at the projects that reference it and have a project award date. If there is none, it refuses time with "Proposal is Awarded but has no referencing project yet; you cannot charge time to the proposal".

## Bad award dates on the referencing project are refused

Lines 233-263

Asked as: project award date invalid; future award date error; bad project award date; award date in future; error checking award dates

If the earliest project award date cannot be read as a date, Turbo refuses with "Referenced project has an invalid project award date". If the date is in the future, Turbo refuses with "Referenced project has a future project award date". If the lookup fails, Turbo shows "Error checking referencing project award dates".

## Awarded proposal accepts time for 30 days after award

Lines 253-272

Asked as: proposal awarded over 30 days; 30 day window proposal; awarded proposal too old; time after award expired; use the project instead

Turbo uses the earliest award date among the referencing projects. If the proposal was awarded less than 30 days ago, time is accepted. At 30 days or more, Turbo refuses with "Proposal was awarded more than 30 days in the past; use the referencing project instead".

## Which job statuses allow time tracking

Lines 283-304

Asked as: why can't I book time; job status blocks time; project not active time; proposal status wrong for time; can't log time to proposal

A project must be Active, or Turbo refuses with "Job status must be Active". A proposal (a number that starts with P) accepts time when its status is In Progress, Submitted or Active. An Awarded proposal accepts time only inside its 30-day window. Any other proposal status is refused with "Proposal status must be In Progress, Submitted, or recently Awarded".

## A missing job is refused

Lines 283-286

Asked as: job not found; invalid job reference; job deleted when booking; missing job on timesheet; job reference broken

If the job record is missing, Turbo refuses with "invalid job reference".
