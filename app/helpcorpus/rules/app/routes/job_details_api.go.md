<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/job_details_api.go","sha256":"a71e928918997f5931d12d2ef9d1fb63b49a3642df7a7766b271b8ad1a6956a2","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/job_details_api.go

## Job details request for an unknown job is refused

Lines 186-192

Asked as: job not found; unknown job id; job details wrong id; no such job

When a job details request names an id that matches no job, Turbo refuses it with the message "job not found".

## Job details include allocations, projects, children and categories

Lines 195-204

Asked as: job allocations missing; job details empty list; children not showing; job projects blank

Job details list the job's division allocations (allocations) with their hours, its related projects, its child jobs (children) and its categories. If one of these lists cannot be read, Turbo returns it as empty and gives no error.

## Job details show blank values for missing fields

Lines 206-265

Asked as: blank job field; job shows zero value; missing job status; time and materials false

When a job has no value for an optional field (status, location, contact, manager, branch, rate sheet, dates, invoicing details), the job details show an empty string. Missing numbers show as 0 (proposal value, project value, outstanding balance, rate sheet revision), and a missing time and materials flag shows as false.

## Only admins see unlinked subjobs on job details

Lines 267-279

Asked as: unlinked subjobs; admin subjobs list; can't see subjobs; adopt subjob

When the person asking has the admin claim, the job details also list unlinked subjobs. These are jobs numbered as this project's subjobs that are not linked to it, and admins can adopt them. Other people get no unlinked subjobs list.
