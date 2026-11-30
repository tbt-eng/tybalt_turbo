<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/job_requests.md","sha256":"b9aad083b3281a15ca0647eeeb74d5b9ebbf4817286a90d9ecd6ef512c7a419d","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/job_requests.md

## Who can list or view project requests

Lines 9-17

Asked as: who can see project request; can't view job request; project request access denied; see requests from other creators

Only signed-in staff with an active admin profile (admin_profiles_via_uid.active = true) can list or view a project request (job_requests record). They must also pass one of three tests. They created the request (creator), or they hold the procurement claim (the job claim), or they are the request's selected approver (approver) and hold the project_authorization claim.

## Nobody can create project requests through the API

Lines 19-21

Asked as: can't create project request; add new job request; no create button for request; create request via API

The job_requests collection has no create rule, so nobody can create a project request through the API. Only a PocketBase superuser or Turbo's own server code can create one.

## Nobody can update project requests through the API

Lines 23-25

Asked as: can't edit project request; change request after submitting; update job request fails; edit request details

The job_requests collection has no update rule, so nobody can edit a project request through the API. Only a PocketBase superuser or Turbo's own server code can change one.

## Nobody can delete project requests through the API

Lines 27-29

Asked as: delete project request; remove a job request; can't delete request; get rid of request

The job_requests collection has no delete rule, so nobody can delete a project request through the API. Only a PocketBase superuser or Turbo's own server code can delete one.

## Project request status values

Lines 39-40

Asked as: request status options; what status can a request have; project request stage values; project active or closed

A project request's status (status) is required and is one of Draft, Awaiting approval, Awaiting creation, Rejected or Recalled. The optional project_status is Active or Closed.

## Submission token format

Lines 42-42

Asked as: submission token invalid; token too long; submission code format; request token error

The submission_token of a project request must be 32 characters of lowercase letters and digits (a-z, 0-9) at most.

## Project value is a whole number

Lines 65-68

Asked as: project value decimal error; project amount with cents; fn agreement yes or no; project value not accepted

A project request's project_value must be a whole number (onlyInt). The fn_agreement_answer field accepts only Yes or No.

## Project request notes and scope length limits

Lines 69-70

Asked as: notes too short; scope of services too long; request notes character limit; scope text limit exceeded

Notes (notes) must be 10 to 1000 characters when filled in. Scope of Services (scope_of_services) can have at most 5000 characters.
