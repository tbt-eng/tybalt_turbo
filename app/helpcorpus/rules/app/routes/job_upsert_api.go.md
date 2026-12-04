<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/job_upsert_api.go","sha256":"55ce22e8052250bee49b9501694f11c58108fbcfa8cc9d716b22140491995c18","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/job_upsert_api.go

## Division errors name the row

Lines 45-87

Asked as: which row has the division error; division error row number; error on a division line; which division line is wrong

A division error names the row that failed (allocation_division_N). A blank division gives 'division is required'. A repeated division gives 'division is already selected on row N', where N is the first row that used it. An empty list gives 'at least one division is required'. A missing division gives 'selected division was not found'. An inactive one gives 'selected division is inactive'.

## A job needs at least one division, with no blanks or repeats

Lines 62-87

Asked as: job saved without a division; can't save job with no divisions; duplicate division on a job; empty division list error

When procurement creates a job or anyone saves its divisions, Turbo refuses an empty list with 'at least one division is required'. It refuses a row with no division with 'division is required'. It refuses a repeated division with 'division is already selected on row N', where N is the row of the first use.

## A division change means a different set of divisions, order ignored

Lines 92-113

Asked as: reordered divisions counted as change; same divisions different order; did reordering divisions change the job; division order changed save

Turbo treats the divisions sent as changed when the count differs or a division sent is not stored. Order does not matter, and hours are not compared. Duplicate stored rows for one division also count as a change, so the save cleans them up.

## Stale check compares sets of divisions, not order

Lines 117-135

Asked as: divisions changed after I opened; stale division check order; division order stale warning; division list out of date

The check for divisions that changed after the editor loaded compares the stored divisions with the loaded divisions as sets. Order and repeats do not matter. A different count or any missing division means the list changed.

## Division hours are ignored; new divisions get 0 hours

Lines 146-182

Asked as: division hours not saving; division hours reset to zero; why did my division hours change; new division starts at zero hours

Turbo ignores division hours that a client sends. A division that stays on the job keeps its row and stored hours. A new division gets a row with 0 hours. A division that is removed has its row deleted, and so does any second row for the same division.

## Saving or creating a job requires sign-in

Lines 187-195

Asked as: unauthorized when saving job; not logged in job save; missing job id error; missing proposal id error

Turbo refuses a job create, job update or proposal check from a person who is not signed in, with 'unauthorized'. An update with no job id is refused with 'missing job id'. A proposal check with no id is refused with 'missing proposal id'.

## Division list is checked before the job is looked up

Lines 202-209

Asked as: bad division list job not found; division error before job lookup; division error on missing job; division check before job load

On a job update, Turbo checks that the divisions are present, filled in and not repeated before it loads the job. A request with a bad division list gets the division error even if the job does not exist.

## Missing job on update is refused

Lines 214-223

Asked as: job not found on update; job_not_found error; updating a deleted job; job id does not exist

When a job's divisions or fields are updated and the job id does not exist, Turbo refuses with 'job not found' (code job_not_found).

## Who may edit a job or its divisions

Lines 226-237

Asked as: manager can't edit job divisions; who may change job divisions; alternate manager edit divisions; only claim holders edit project

Procurement (the job claim) and the job's manager or alternate manager may change its divisions. Others get 'only job claim holders may change project fields; assigned managers may save divisions only'. A manager without the job claim can send divisions only. The exception is a proposal, where a manager may also save the full job.

## Division-only save skips job validation, but keeps two checks

Lines 239-249

Asked as: saving divisions only skips validation; division save while editing disabled; cancelled proposal divisions locked; divisions only save refused

When a save sends only divisions, Turbo does not validate or save the job record. It still refuses the save while job editing is turned off. It also refuses it for a cancelled proposal with 'cancelled proposals cannot be modified'.

## A job's number cannot change in a job save

Lines 251-256

Asked as: change job number on save; renumber job error; job number won't save; use change number

If a job save sends a number that differs from the stored one, Turbo refuses it with 'use Change Number to renumber a job'. Only the Change Number action renumbers a job.

## Job save fields: unknown and system fields are ignored

Lines 257-284

Asked as: job save ignores some fields; unknown field ignored job update; created and updated fields ignored; system fields in job data

When a job is saved, Turbo ignores id, collectionId, collectionName, created, updated and divisions in the job data. On an update, Turbo also ignores any field the jobs collection does not have. Turbo then runs the job validation (ProcessJobCore) before it saves the job, unless the save is division-only.

## Full job save runs job validation and reports field errors

Lines 272-284

Asked as: validation failed on job save; field errors saving job; error saving job message; job save field messages

A full job save (not division-only) runs ProcessJobCore, then saves the job. If the save fails on a field, Turbo returns 'validation failed' with the message for each field. A save error that is not about a field is returned as 'error saving job'.

## Divisions must exist and be active

Lines 286-315

Asked as: inactive division on job; division not found when saving; deactivated division can't be added; division missing from job save

When saving a job's divisions, Turbo refuses a division that it cannot find with 'selected division was not found'. It refuses an inactive division with 'selected division is inactive'. This applies to job creation and to job edits.

## Stale division list is refused with a conflict message

Lines 326-341

Asked as: divisions changed after you opened; conflict on job divisions; someone else changed divisions; loaded divisions conflict message

If the editor sends the divisions that it loaded (loaded_divisions) and the stored set has changed since, a save that changes the divisions is refused. The message is 'The divisions on this job changed after you opened it.' A client that leaves loaded_divisions out gets no such check. A save that leaves the divisions as they are passes.

## Changing divisions marks the job as not imported

Lines 326-382

Asked as: job not imported after division change; division change marks job; writeback flag after divisions edit; job shows not imported

When a save changes a job's divisions, Turbo marks the job as not imported (MarkJobNotImported), as for any job edit. Turbo does this only when the divisions differ.

## Division save without loaded list skips the stale check

Lines 330-331

Asked as: divisions added by someone overwritten; division list overwritten silently; no loaded divisions check; save replaces divisions without warning

A job update that leaves out the list of divisions the editor loaded (loaded_divisions) gets no stale-list check. Turbo then replaces the stored divisions with the list sent, even if someone added a division after the form opened.

## Unchanged divisions in a division-only save do nothing

Lines 343-346

Asked as: saving same divisions no change; division save does nothing; divisions unchanged still success; division save leaves job untouched

A division-only save that matches the stored divisions returns success and changes nothing. It does not touch the division rows or mark the job as modified.

## Division change marks job not imported

Lines 373-382

Asked as: division change not imported flag; divisions edit writeback tracking; changed divisions job not imported; division update flags job

When a save changes a job's divisions, Turbo marks the job as not imported, for writeback tracking.

## Job and divisions save together, or not at all

Lines 384-405

Asked as: job changes lost after division error; error saving divisions rolled back; partial job save divisions failed; job and divisions save together

A job update runs in one transaction. If saving the divisions fails with 'error saving divisions', the job changes are not kept either.

## Adding a division settles its open division proposal

Lines 407-446

Asked as: adding division closes its proposal; division proposal settled on add; new division settles proposal notice; division proposal accepted automatically

When a save adds a division, Turbo settles the open division proposals for it, as an acceptance would (settleDivisionProposals). Turbo then sends the workflow notices. The result of the settlement depends on code outside this file.

## Adding a division settles its division proposal

Lines 407-425

Asked as: new division accepts open proposal; proposal notices after adding division; job proposal settled by new division; division added proposal notice

When a division is added on a job save, Turbo settles the job's open proposals for that division, as an acceptance would. Turbo sends the notices after the save succeeds.

## Only the job claim can change project fields; managers save divisions only

Lines 451-463

Asked as: manager can't change job fields; assigned manager save fields refused; manager edit project fields error; only procurement changes project fields

A job's manager or alternate manager can save divisions only. A save that includes job fields needs the job claim (procurement), except on a proposal, which a manager can save in full. Otherwise Turbo refuses with 'only job claim holders may change project fields; assigned managers may save divisions only'.

## Division-only save is refused when job editing is off or proposal is cancelled

Lines 465-481

Asked as: job editing turned off; cancelled proposal can't be modified; divisions save blocked editing disabled; editing disabled on job

In a division-only save, Turbo refuses when job editing is turned off (ErrJobsEditingDisabled). It also refuses when the job is a proposal with status Cancelled, with 'cancelled proposals cannot be modified'.

## Only procurement creates jobs

Lines 496-503

Asked as: not authorized to create jobs; who can create a job; only procurement creates jobs; create job permission denied

Creating a job needs the job claim (procurement). Others get 'you are not authorized to create jobs'. Turbo runs the full job validation, creates the job and its divisions in one transaction and generates the job number.

## New job ignores system fields and division list in the job data

Lines 526-536

Asked as: new job ignores divisions field; create job system fields ignored; divisions from allocations only; new job fields not saved

When procurement creates a job, Turbo ignores id, collectionId, collectionName, created, updated and divisions in the job data. It sets every other field sent on the new job. The divisions come from the allocations list only.

## Job creation validates, then saves the job before checking divisions

Lines 538-605

Asked as: job created but division failed; job rolled back after division error; job number generated on create; division problem fails job creation

When procurement creates a job, Turbo runs ProcessJobCore, which generates the job number, and saves the job. Turbo then checks the divisions. A division problem fails the whole request and rolls back the job. A job save problem on a field returns 'validation failed' with the field messages.

## New job gets one division row per division, with 0 hours

Lines 617-629

Asked as: new job division rows zero hours; divisions created with new job; one division row per division; job creation division rows

When a job is created, Turbo makes one division row for each division sent. Each row has 0 hours.

## Proposal readiness check requires a proposal number

Lines 663-694

Asked as: not a proposal error; proposal number starts with P; proposal ready to create project; job is not a proposal

The check for a proposal's readiness to create a project works only on a job whose number starts with P. Otherwise it answers 'the specified job is not a proposal'. A missing job gets 'proposal not found'. The check changes nothing.

## Proposal check refuses a request without a proposal id

Lines 663-666

Asked as: missing proposal id; proposal check without id; proposal readiness no id

The proposal readiness check refuses a request with no proposal id and replies 'missing proposal id'.

## Proposal check: not found and not a proposal

Lines 668-694

Asked as: proposal not found check; proposal id does not exist; job is not a proposal; proposal check not valid

The proposal readiness check returns not valid with 'proposal not found' when the id does not exist. It returns 'the specified job is not a proposal' when the number does not start with P. The check does not change the record.

## Proposal readiness check only reports and changes nothing

Lines 696-711

Asked as: proposal check valid false; proposal readiness errors by field; can proposal create project; proposal check changes nothing

The proposal readiness check replies valid: true when no field has an error. Otherwise it replies valid: false with the errors by field. It saves nothing on the proposal.

## Proposal needs location, branch, client, contact

Lines 719-768

Asked as: proposal missing contact; location required for proposal; contact must belong to client; proposal needs branch client contact

For project creation, a proposal needs a valid location (Plus Code), shown as 'location (Plus Code) is required'. It needs a branch, a client and a contact. The contact must exist, or Turbo says 'specified contact not found'. The contact must belong to the proposal's client, or Turbo says 'contact must belong to the selected client'.

## Proposal needs a valid location Plus Code

Lines 719-726

Asked as: plus code invalid location; location format proposal; open location code error; location pattern proposal

The proposal readiness check requires a location that matches the Plus Code pattern. A blank or invalid location gives 'location (Plus Code) is required'.

## Proposal needs a branch and a client

Lines 728-742

Asked as: proposal branch is blank; client required proposal; proposal missing client; branch required error

The proposal readiness check gives 'branch is required' for a blank branch and 'client is required' for a blank client.

## Proposal contact must belong to the client

Lines 744-768

Asked as: contact not found on proposal; wrong contact for client; proposal contact ownership; contact required proposal

The proposal readiness check requires a contact ('contact is required'). The contact must exist ('specified contact not found') and belong to the proposal's client ('contact must belong to the selected client'). The ownership check runs only when a client is set.

## Proposal managers must be active users

Lines 770-808

Asked as: inactive manager on proposal; alternate manager inactive; proposal manager not active user; manager must be active

For project creation, a proposal needs a manager, who must be an active user: 'manager must be an active user'. An alternate manager is optional. If one is set, the alternate manager must be active too: 'alternate manager must be an active user'.

## Proposal dates required, due date not before opening

Lines 810-836

Asked as: due date before opening date; proposal submission date error; proposal opening date check; due date earlier than opening

For project creation, a proposal needs an opening date and a submission due date. The due date may equal the opening date but not precede it. Otherwise Turbo says 'proposal submission due date must be on or after opening date'.

## Proposal needs a value or time and materials

Lines 838-848

Asked as: proposal value zero error; time and materials proposal; referencing project needs value; proposal value required

For project creation, a proposal needs a proposal value above 0 or time and materials marked. Otherwise Turbo says 'proposal must have a proposal value or be marked as time and materials to create a referencing project'. Turbo checks this whatever the proposal's status.

## Proposal description needs 3 characters

Lines 850-857

Asked as: proposal description too short; description minimum length; description at least 3 characters; proposal description error

For project creation, a proposal's description must have at least 3 characters. Otherwise Turbo says 'description must be at least 3 characters'.
