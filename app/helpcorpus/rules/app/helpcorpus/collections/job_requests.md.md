<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/job_requests.md","sha256":"10aa759cfd2b72c64c5949211b49580b2b0bb19ed5d2130a52432bdec791d9ef","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/job_requests.md

## Who can list project requests

Lines 7-11

Asked as: list project requests; can't see my project requests; who can see all requests; approver can't see request; requests missing from my list

A signed-in person can list a project request (job_requests record) if they created it. Procurement (the job claim) can list all project requests. The approver chosen on a request can list it only if that person also holds the project_authorization claim.

## Who can view one project request

Lines 13-17

Asked as: view one project request; can't open a request; request access denied; see details of a request; approver can't open request

A signed-in person can view a project request if they created it. Procurement (the job claim) can view any project request. The request's approver can view it only if that person also holds the project_authorization claim. These are the same conditions as for listing.

## Nobody can create project requests through the API

Lines 19-21

Asked as: create project request via API; API can't add request; POST new project request; cannot insert request through API; add a request programmatically

No access rule allows creating a project request (job_requests record) through the API. Only a PocketBase superuser can. Turbo's own server code can still create one.

## Nobody can update project requests through the API

Lines 23-25

Asked as: update project request API; edit request through API; API change to request fails; patch project request; modify request via API

No access rule allows updating a project request (job_requests record) through the API. Only a PocketBase superuser can. Turbo's own server code can still update one.

## Nobody can delete project requests through the API

Lines 27-29

Asked as: delete project request API; remove request through API; API request deletion blocked; erase project request; API won't delete request

No access rule allows deleting a project request (job_requests record) through the API. Only a PocketBase superuser can. Turbo's own server code can still delete one.

## Project request status values

Lines 39-40

Asked as: project request status options; allowed request status values; what statuses can a request have; project status Active or Closed; request status invalid value

A project request's status (status) is required and has one of five values: Draft, Awaiting approval, Awaiting creation, Rejected or Recalled. The project status (project_status), when set, is Active or Closed.

## Submission token format

Lines 42-42

Asked as: submission token wrong length; submission token format; token letters and digits only; invalid submission code; request token rejected

The submission token (submission_token) on a project request must be 32 characters made of lowercase letters and digits (a-z, 0-9).

## Project request notes and scope limits

Lines 68-70

Asked as: request notes too short; notes character limit; scope of services too long; scope text max length; fn agreement answer yes no

The notes (notes) on a project request must be 10 to 1000 characters long when filled in. The Scope of Services (scope_of_services) can have at most 5000 characters. The answer in fn_agreement_answer is either Yes or No.
