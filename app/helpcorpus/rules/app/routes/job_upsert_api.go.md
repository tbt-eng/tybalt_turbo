<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/job_upsert_api.go","sha256":"2d181c841e5052bb74612291b19fb3408161f5996ce5affdbbd90d6ccdd5d486","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/job_upsert_api.go

## Division errors name the row with a zero-based field

Lines 37-52

Asked as: wrong row number in division error; division error row off by one; which row has the duplicate division; division_N error field

A division error is tied to a field named allocation_division_N, and N counts rows from 0. The message 'division is already selected on row X' counts rows from 1, so the first row is row 1. The general error message is 'division validation failed'.

## Division list must have at least one division

Lines 54-66

Asked as: job won't save with no divisions; cannot save job without divisions; divisions list is empty error; job needs a division

When a job is created or saved, the request must list at least one division. If the list is empty, Turbo refuses with 'at least one division is required'.

## Each division row needs a division and no repeats

Lines 68-78

Asked as: blank division row error; same division added twice; division already chosen message; empty division line on job

Every division row on a job save must name a division, or Turbo refuses with 'division is required'. A division selected twice is refused with 'division is already selected on row N', where N is the row of the first selection.

## Division changes compare divisions only, not hours

Lines 84-105

Asked as: changing hours not counted as change; hours change doesn't register; divisions not seen as changed; why job not flagged after division edit

Turbo treats the divisions as changed when the count differs, when a sent division is not already stored, or when the stored rows hold the same division twice. Hours are not compared.

## Division hours are ignored; new divisions start at 0

Lines 116-152

Asked as: division hours not saving; entered hours for division but gone; new division hours zero; hours I typed are ignored

Turbo ignores any division hours a client sends. A division that stays on the job keeps its stored hours. A new division gets 0 hours.

## Saving divisions keeps existing rows and removes the rest

Lines 122-152

Asked as: removed division still showing; duplicate division row not removed; divisions deleted on save; old division stays after saving

On a save, Turbo leaves unchanged divisions as they are. It deletes divisions that were removed and any second row for the same division. It adds a row for each new division.

## Editing a job requires sign-in and a job id

Lines 157-165

Asked as: job edit unauthorized; missing job id error; can't edit job when logged out; edit job without signing in

Turbo refuses a job edit from someone who is not signed in ('unauthorized'). It also refuses a request with no job id ('missing job id').

## Job edit checks the division list before permissions

Lines 172-179

Asked as: division error instead of permission error; no permission but division error shown; permission message hidden by division error; blank divisions and no access

When a job is saved, Turbo checks the division list first. It does this before it looks up the job or checks who is saving. A person without permission who sends no divisions, a blank division or a repeated division sees the division error, not the permission refusal. The error message is 'division validation failed'.

## Job save is all or nothing

Lines 183-373

Asked as: partial job save; some job changes lost after error; job only half saved; changes rolled back after failure

Turbo saves the job and its divisions in one transaction. If any step fails, nothing is saved.

## Editing a job that does not exist

Lines 185-192

Asked as: job does not exist on edit; edit unknown job; job not found when editing; job_not_found error

If the job is not found, Turbo refuses the edit with code job_not_found.

## Who may edit a job or only its divisions

Lines 195-207

Asked as: manager can't change job fields; only procurement can edit project; assigned manager cannot edit job; manager edit rights on job

Procurement (the job claim) may change any job field. An assigned manager or alternate manager without the claim may save divisions only. A manager may also save full proposal fields when the job number starts with P. Anyone else is refused with 'only job claim holders may change project fields; assigned managers may save divisions only'.

## Division-only save skips job validation and respects editing switch

Lines 203-228

Asked as: save only divisions without job; divisions saved but job fields not; jobs editing disabled message; editing switch turned off

When a save sends no job object, Turbo does not validate or save the job record, so approved fields stay unchanged. It first checks that job editing is enabled, otherwise it refuses with the jobs-editing-disabled error (ErrJobsEditingDisabled). An empty job object still counts as a full job save with full validation.

## Cancelled proposal divisions cannot be changed

Lines 224-227

Asked as: cancelled proposal divisions locked; change divisions on cancelled proposal; cancelled proposal edit blocked; can't edit cancelled proposal divisions

On a division-only save, a proposal with status Cancelled is refused with 'cancelled proposals cannot be modified'.

## Job number cannot change in a save

Lines 230-235

Asked as: change job number in edit; renumber job not saving; job number reverts on save; Change Number button needed

If a save sends a number different from the job's current number, Turbo refuses with 'use Change Number to renumber a job'. Only the Change Number action renumbers a job.

## Save ignores system fields and unknown fields

Lines 237-249

Asked as: job fields ignored on update; created and updated not saved; unknown field in job data; why some job fields don't save

On a job update, Turbo ignores id, collectionId, collectionName, created, updated and divisions in the job data. It also ignores fields the jobs collection does not have.

## Full job save runs job validation

Lines 251-337

Asked as: job save validation failed; field errors on job save; job business rules error; job save rejected with field messages

A full job save runs the job business rules (ProcessJobCore) before saving. Field validation failures come back with field-level messages under 'validation failed'.

## Divisions must exist and be active

Lines 265-294

Asked as: inactive division on job; division not found when saving; can't pick this division; division no longer available

Each division on a job save or create must exist, or Turbo refuses with 'selected division was not found'. An inactive division is refused with 'selected division is inactive'.

## Unchanged division-only save does nothing

Lines 305-311

Asked as: save same divisions review pending; no change divisions save; resaving divisions clears review; unchanged divisions save effect

If a division-only save sends the same divisions already stored, Turbo changes nothing and does not invalidate a pending review.

## Division change marks job as not imported

Lines 305-347

Asked as: job marked not imported; writeback after division change; job reverted to not imported; division edit affects import status

When the divisions change, Turbo marks the job as not imported (MarkJobNotImported), so the change counts as a job edit for writeback tracking.

## Only procurement can create jobs

Lines 398-415

Asked as: can't create job; not authorized to create jobs; who is allowed to make a job; create job permission denied

Only holders of the job claim (procurement) can create a job. Others get 'you are not authorized to create jobs'. Turbo also refuses a user who is not signed in.

## Creating a job checks permission before the division list

Lines 408-424

Asked as: create job empty divisions error; no permission to create job message; create job error before divisions; new job refused without claim

When someone creates a job, Turbo checks the job claim first. A person without it gets "you are not authorized to create jobs", even if the division list is empty or has errors. Turbo checks the division list only after that.

## Creating a job runs validation and generates the number

Lines 429-542

Asked as: job number generated on create; new job has no number; create job validation errors; job number missing after create

Creating a job runs the job business rules (ProcessJobCore), which generate the job number, then saves the job. Turbo ignores id, collectionId, collectionName, created, updated and divisions in the job data. A new job needs at least one active, existing division; each new division gets 0 hours.

## A failed job creation leaves no job behind

Lines 429-561

Asked as: job creation failed nothing saved; job not created after error; partial job created; no job id returned on create

Turbo creates a job and its divisions in one transaction. If the job fails validation, a division is missing or inactive, or a division row cannot be saved, Turbo rolls everything back and creates no job. On success Turbo returns the id of the new job.

## Proposal check requires sign-in, id and a proposal number

Lines 570-606

Asked as: proposal not found; job is not a proposal; proposal check needs login; proposal readiness missing id

The proposal readiness check refuses a user who is not signed in. It refuses a missing id. It reports 'proposal not found' for an unknown job. It reports 'the specified job is not a proposal' when the number does not start with P.

## Proposal readiness check changes nothing

Lines 608-622

Asked as: does proposal check change data; is proposal check safe; validate proposal without edits; proposal check modifies anything

The check returns valid true or false with a list of field errors, and does not modify the proposal.

## Proposal needs a valid location Plus Code

Lines 631-638

Asked as: location plus code invalid; proposal location required; plus code error on proposal; bad location code proposal

A proposal is not ready for project creation without a location. A location that is not a valid Plus Code fails with 'location (Plus Code) is required'.

## Proposal needs a branch and a client

Lines 640-654

Asked as: proposal branch missing; no client on proposal; proposal needs branch and client; branch or client blank

The readiness check fails with 'branch is required' and 'client is required' when these are empty.

## Proposal contact must exist and belong to the client

Lines 656-680

Asked as: contact not found proposal; contact from another client; proposal contact required; contact does not match client

The readiness check requires a contact ('contact is required'). The contact must exist ('specified contact not found'). It must belong to the proposal's client ('contact must belong to the selected client'). The ownership check runs only when a client is set.

## Proposal manager must be set and active

Lines 682-703

Asked as: proposal manager not set; manager inactive on proposal; failed to verify manager; manager status check error

The readiness check requires a manager ('manager is required'). The manager must be an active user ('manager must be an active user'), judged from admin profiles. If the check cannot run, it reports 'failed to verify manager active status'.

## Alternate manager must be active if set

Lines 705-720

Asked as: alternate manager inactive; second manager error proposal; alt manager check failed; alternate manager not active

An alternate manager is optional. When set, they must be an active user ('alternate manager must be an active user'). If the check cannot run, it reports 'failed to verify alternate manager active status'.

## Proposal dates are required and ordered

Lines 722-748

Asked as: opening date missing proposal; due date before opening date; submission date error; proposal dates wrong order

The readiness check requires an opening date and a submission due date ('proposal_opening_date is required', 'proposal_submission_due_date is required'). When both are set, a due date before the opening date fails with 'proposal submission due date must be on or after opening date'. The same date is allowed.

## Proposal needs a value or time and materials

Lines 750-760

Asked as: proposal value zero not ready; time and materials proposal check; referencing project value error; proposal not ready to award

The readiness check fails unless the proposal value is above 0 or the proposal is marked time and materials. A value of 0 fails. This check runs whatever the proposal's status, so the proposal is ready to be awarded. The message is 'proposal must have a proposal value or be marked as time and materials to create a referencing project'.

## Proposal description needs 3 characters

Lines 762-769

Asked as: proposal description too short; description minimum characters; proposal description error; description needs more characters

The readiness check fails with 'description must be at least 3 characters' when the description is shorter than 3 characters.
