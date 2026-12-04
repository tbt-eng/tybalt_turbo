<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/job_upsert_api.go","sha256":"05ba6b81750155316b49f9d3239c4584da2386049b8e492ad34445dd0324a5e9","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/job_upsert_api.go

## Division hours are ignored; kept divisions keep hours, new get 0

Lines 29-35

Asked as: division hours ignored; hours sent with division; new division zero hours; division hours not saved

Turbo ignores any division hours that a client sends. A division that stays on the job keeps its stored hours and its row. A new division gets a new row with 0 hours.

## A job save needs at least one division

Lines 54-66

Asked as: job needs a division; no division on job; at least one division; cannot save job without division

When someone saves or creates a job, the request must list at least one division. Otherwise Turbo refuses with 'at least one division is required' (field allocations, code required).

## A division row on a job needs a division chosen

Lines 69-72

Asked as: empty division row; division row blank; pick a division; division field missing

When a job is saved, Turbo refuses a division row with no division. The message is 'division is required', and it is attached to that row's field (allocation_division_N).

## The same division cannot be listed twice on a job

Lines 73-76

Asked as: division listed twice; same division twice; duplicate division on job; division already on row

When a job is saved, Turbo refuses a second row that repeats a division. The message is 'division is already selected on row N', where N is the row of the first use. The error code is duplicate_division.

## Saving divisions deletes removed and duplicate rows

Lines 116-152

Asked as: removed division still there; delete division row; duplicate division rows cleanup; division rows removed on save

When divisions are saved, Turbo deletes the row of each division that was removed. It also deletes any second row for the same division. Rows for divisions that stay are not touched.

## Job save and create need a signed-in user

Lines 157-160

Asked as: unauthorized when saving job; not signed in job; session expired job save; saving job unauthorized

Saving or creating a job, and checking a proposal, refuses a request from someone who is not signed in. Turbo answers "unauthorized".

## Job save needs a job id

Lines 162-165

Asked as: missing job id; job id not sent; save job no id; job save id error

Saving a job's fields or divisions fails with "missing job id" when the request has no job id.

## Job save is all-or-nothing

Lines 184-384

Asked as: partial job save; job half saved; rollback job changes; save failed nothing saved

Turbo saves the job and its divisions in one transaction. If any step fails, nothing is saved.

## Job save fails when the job does not exist

Lines 186-193

Asked as: job not found; cannot find job; job id does not exist; job_not_found error

When the job is not found, Turbo refuses the save with the code job_not_found and the message "job not found" plus the reason.

## Only procurement or the job's managers can save a job's divisions

Lines 201-207

Asked as: cannot edit job fields; manager cannot change project; only procurement can edit job; manager can only change divisions

To save a job, a person must hold the job claim (procurement), or be the job's manager or alternate manager. A manager without the job claim can save divisions only. For anyone else, and for a manager who sends project fields on a project, Turbo refuses with 'only job claim holders may change project fields; assigned managers may save divisions only'. A manager may also send job fields on a proposal.

## Division-only save checks the editing switch and cancelled proposals

Lines 209-219

Asked as: job editing turned off; cannot change divisions; cancelled proposal edit; proposal cancelled cannot change

When a manager saves only divisions (no job object), Turbo does not run full job validation or save the job. It refuses while job editing is turned off. It also refuses on a cancelled proposal (number starts with P, status Cancelled) with 'cancelled proposals cannot be modified'.

## A job's number cannot be changed by a normal save

Lines 221-226

Asked as: job number changed; cannot change job number; renumber job; change number button

If a job save sends a number that differs from the stored number, Turbo refuses with 'use Change Number to renumber a job'. Only the Change Number action can renumber a job.

## Unknown fields in a job save are ignored

Lines 228-240

Asked as: extra fields job save; job fields ignored; unknown field job update; divisions key in job

When a job is updated, Turbo ignores id, collectionId, collectionName, created, updated and divisions in the job object. It also ignores any key that is not a field of the jobs collection.

## Divisions must exist and be active

Lines 256-285

Asked as: division not found; inactive division on job; division no longer active; division missing from list

When a job is saved or created, each division must exist and be active. Otherwise Turbo refuses with 'selected division was not found' or 'selected division is inactive'. The message is attached to that row's field.

## A division save that changes nothing is skipped

Lines 296-302

Asked as: divisions unchanged save; save did nothing divisions; no change divisions; same divisions saved

If a manager sends only divisions and they match the job's stored divisions, Turbo changes nothing. Hours are not compared. Duplicate stored rows for one division count as a change, so they are cleaned up on save.

## Changing divisions marks the job as not imported

Lines 296-338

Asked as: job not imported; job marked modified; writeback flag job; job still shows modified

When a save changes a job's divisions, Turbo marks the job as modified (not imported) for writeback tracking. A save that leaves the divisions the same does not do this.

## Adding a division settles its open division proposal

Lines 363-402

Asked as: new division proposal accepted; adding division closes proposal; division proposal settled; workflow notice division added

When a save adds a new division to a job, Turbo settles the open proposal for that division, as an acceptance would. It then sends the workflow notices.

## Only procurement can create a job

Lines 452-459

Asked as: cannot create job; create job not allowed; new job permission denied; not allowed to make job

Creating a job needs the job claim (procurement). Anyone else gets 'you are not authorized to create jobs'.

## Creating a job needs valid divisions and runs job validation

Lines 461-586

Asked as: new job without division; job number not generated; create job validation fails; new job divisions zero hours

A new job needs at least one valid, active division. Turbo runs the job rules (ProcessJobCore) before saving, and that step generates the job number. The new divisions each get 0 hours.

## Proposal readiness check only works on proposals

Lines 619-650

Asked as: not a proposal; proposal check wrong job; proposal not found; check proposal ready

The proposal check refuses a job whose number does not start with P. It answers 'the specified job is not a proposal'. It answers 'proposal not found' for an unknown id. It saves nothing.

## Proposal needs a valid location, branch and client

Lines 675-698

Asked as: proposal location invalid; plus code missing proposal; proposal no branch; proposal no client

To be ready for project creation, a proposal needs a location that is a valid Plus Code ('location (Plus Code) is required'). It also needs a branch ('branch is required') and a client ('client is required').

## Proposal contact must exist and belong to the client

Lines 700-724

Asked as: proposal contact missing; contact wrong client; contact not found proposal; proposal contact invalid

A proposal needs a contact ('contact is required'). The contact must exist ('specified contact not found'). It must belong to the proposal's client ('contact must belong to the selected client').

## Proposal manager and alternate manager must be active

Lines 726-764

Asked as: proposal manager inactive; proposal no manager; alternate manager inactive; proposal manager not active

A proposal needs a manager ('manager is required'), and the manager must be an active user ('manager must be an active user'). An alternate manager is optional. If set, that person must be active ('alternate manager must be an active user').

## Proposal needs opening and due dates in order

Lines 766-792

Asked as: proposal dates wrong; due date before opening; proposal opening date missing; submission date error

A proposal needs an opening date and a submission due date. The messages are 'proposal_opening_date is required' and 'proposal_submission_due_date is required'. The due date may equal the opening date but not be earlier. Otherwise the message is 'proposal submission due date must be on or after opening date'.

## Proposal needs a value or time and materials

Lines 794-804

Asked as: proposal value zero; no proposal value; time and materials proposal; cannot create project from proposal

For project creation, a proposal needs a proposal value above 0 or time and materials turned on. A value of 0 does not pass. The check runs whatever the proposal's status. The message is 'proposal must have a proposal value or be marked as time and materials to create a referencing project'.

## Proposal description needs 3 characters

Lines 806-813

Asked as: proposal description too short; description too short; proposal description error; description minimum length

A proposal's description must have at least 3 characters. The message is 'description must be at least 3 characters'.
