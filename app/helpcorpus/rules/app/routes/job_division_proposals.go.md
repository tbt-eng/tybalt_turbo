<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/job_division_proposals.go","sha256":"aa2ae1900c6c6c02a5a9712dda2ec4cb82bc30e0852d0ce8327683f44ad82552","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/job_division_proposals.go

## Who can propose or decide division additions

Lines 21-30

Asked as: who can approve division; can I add a division; who decides division request; cannot approve division

Any signed-in user can propose that a division be added to a job. The job's manager, alternate manager and procurement (the job claim) can accept or decline a proposal. Other users cannot decide.

## Division proposal statuses are Open and Declined

Lines 35-39

Asked as: what does open mean; proposal status meaning; where did my proposal go; proposal gone after accept

A division proposal is Open or Declined. An accepted proposal has no status: Turbo deletes it when it adds the division.

## Division proposal list and fields hold a job's status and decider

Lines 41-65

Asked as: what shows on proposal list; who declined division; who proposed division info

Each proposal in the list shows the job number, description and status, the division, who proposed it, and when. A declined proposal also shows who decided it, when, and the decline reason (decider, decided, decline_reason).

## Division proposal routes need a signed-in user

Lines 67-77

Asked as: logged out division request; not signed in error; session expired division

All division proposal actions (list, check, for a job, propose, accept, decline) require a signed-in user. Turbo refuses a request from anyone not signed in.

## Closed or cancelled jobs refuse new divisions

Lines 89-93

Asked as: cannot add division closed job; cancelled job division error; job is closed division

Turbo refuses to add a division to a job whose status is Closed or Cancelled. The message is "Job X is closed, so no division can be added to it." or the same with "cancelled". This applies to proposing, adding and accepting.

## Joining names in the waiting message uses 'or'

Lines 95-101

Asked as: manager listed twice; waiting message wording; names in waiting message

The open-proposal message lists the job manager and alternate manager, then 'someone in procurement', joined as 'A, B or C'. A manager and alternate manager with the same name are listed once.

## Open proposal message names who must decide

Lines 115-129

Asked as: waiting for who message; who must approve division; division request waiting message

For an open proposal Turbo shows "<proposer> has asked for division <code> to be added to job <number>. It is waiting for <manager>, <alternate manager> or someone in procurement." The deciders listed are the job's manager and alternate manager, without a repeat of the same name.

## Division proposal list shows manager and alternate manager as deciders

Lines 115-122

Asked as: who are the approvers; deciders list on proposal; alternate manager shown

Each proposal lists its deciders: the job's manager and alternate manager names, skipping blanks and a duplicate of the first name. Procurement is not in the deciders list but is added to the waiting message.

## Who sees the decide option on a proposal

Lines 123-123

Asked as: no approve button; cannot see decide button; where to accept division

A proposal is marked decidable for a user with the job claim (procurement), the job's manager, or the job's alternate manager.

## Only one open proposal per job and division

Lines 144-148

Asked as: already asked for division; duplicate division request; division already proposed

Turbo refuses a second open proposal for the same job and division. The refusal gives the message that names who asked and who must decide. It also applies when two proposals arrive at the same moment.

## Proposal from a missing job is refused

Lines 155-161

Asked as: job not found proposal; division request no job

When a job for a division proposal is not found, Turbo refuses with 'The job was not found.'

## Division notice emails name job, division, reason and link

Lines 163-179

Asked as: division email content; proposed email wrong; email shows division id

Turbo's three division proposal emails (proposed, accepted, declined) name the job number and description and the division code and name. The declined email also gives the decline reason. If the division record is not found, the email shows the division ID as the code and a blank name.

## Adding a division elsewhere settles its open proposal

Lines 181-208

Asked as: added division in job editor; proposal still open after editing job; editor adds division proposal

When a division is added by another route, such as the job editor, its open proposal is deleted as an acceptance. The proposer gets the accepted email.

## Accepting a proposal adds the division

Lines 185-208

Asked as: accept division proposal; approve division adds hours; accepted division zero hours

Accepting adds the division to the job with 0 hours and deletes the proposal in one transaction. The proposer gets the accepted email (job_division_accepted). The result is "accepted".

## New division is added with 0 hours

Lines 210-236

Asked as: division added with zero hours; why hours are zero; new division hours

Adding a division to a job creates it with 0 hours, unless it is already on the job. It also marks the job as not imported, as a job edit does.

## Adding a division counts as a job edit

Lines 213-236

Asked as: job marked not imported; imported flag after division; adding division changes job

Adding a division with 0 hours marks the job as not imported, as a job edit does. It adds nothing when the division is already on the job.

## Job closed message for new division

Lines 239-243

Asked as: job closed so no division; closed job division message; status message division job

When a job is Closed or Cancelled, adding a division is refused with 'Job <number> is <status in lower case>, so no division can be added to it.' The job check runs before the division checks.

## Inactive or unknown division cannot be added

Lines 244-254

Asked as: inactive division cannot add; division does not exist; unknown division code

Turbo refuses a division that does not exist with "The division was not found.". It refuses an inactive division with "Division X is inactive.".

## Division not found message

Lines 244-247

Asked as: division not found error; no such division; missing division code

Adding a division that does not exist is refused with 'The division was not found.'

## Inactive division message

Lines 251-254

Asked as: division is inactive; why division inactive; inactive division error

Adding an inactive division is refused with 'Division <code> is inactive.'

## Division proposal status tabs: open and declined

Lines 258-274

Asked as: declined tab proposals; switch proposals to declined; open proposals filter

The proposals list shows open proposals by default or with status=open. With status=declined it shows declined proposals, newest decision first. Any other status gives "status must be open or declined". Every signed-in user sees all proposals.

## Invalid status filter on proposal list

Lines 262-269

Asked as: status must be open or declined; wrong status filter error; proposal list sort order

The proposal list accepts status open (the default) or declined. Any other value is refused with 'status must be open or declined'. Open proposals sort oldest first; declined ones sort by decision date, newest first.

## Division check tells editor what to offer

Lines 278-302

Asked as: can I add division myself; division open proposal check; division check for editor

When a division is not on the job, the check tells the editor whether the user can add the division themselves, which open proposal exists for it, and whether the division is already on the job.

## Job page lists divisions that can be proposed

Lines 304-339

Asked as: divisions to propose on job; which divisions can I offer; job page divisions list

The job page gets the job's open proposals and whether the user can decide them. The divisions it offers are active, not yet on the job and without an open proposal, ordered by code. A Closed or Cancelled job offers none and cannot add.

## Job page cannot offer divisions on closed jobs

Lines 326-337

Asked as: no divisions on closed job; cannot add division closed page; closed job page divisions

For a Closed or Cancelled job, the job page's list of divisions to propose is empty and adding is not offered (can_add false). Otherwise it lists active divisions that are not on the job and have no open proposal, sorted by code.

## Proposing a division needs a job and division in the request

Lines 341-363

Asked as: propose division request fails; partial division request saved; division request needs job

A person proposes a division by sending a job and a division. The whole action runs in one transaction, so a refusal at any step saves nothing.

## Proposing a division already on the job is refused

Lines 364-371

Asked as: division already on job; save your entry again; division already added

If the division is already on the job, Turbo refuses with "Division X is already on job N. Save your entry again.".

## Deciders add a division at once

Lines 372-388

Asked as: manager adds division directly; procurement add division no proposal; approver adds division at once

When a manager, alternate manager or procurement proposes a division, Turbo adds it to the job with 0 hours at once. It creates no proposal and sends no email. The result is "added". Turbo first checks that the job allows a division-only edit (checkDivisionOnlyEdit).

## Other users create an open proposal and notify managers

Lines 389-420

Asked as: request division for job; email manager division request; submit division request

Anyone else who proposes a division creates an Open proposal with themselves as proposer. Turbo emails the job's manager and alternate manager (job_division_proposed). It never emails procurement, who use the proposal list and its count. The result is "proposed".

## Procurement is not emailed about new proposals

Lines 408-414

Asked as: procurement no email proposal; why procurement not notified; procurement not told proposal

When a proposal is created, Turbo emails only the job's manager and alternate manager. Procurement gets no email: its list of open proposals and the count are its queue.

## Simultaneous proposals for the same division are refused

Lines 421-432

Asked as: two proposals same time; duplicate division race; simultaneous division request

If two people propose the same division for the same job at the same moment, the unique index refuses the second. Turbo then shows the open proposal's message that says who asked and who can decide.

## Proposal accept and decline return results after commit

Lines 433-440

Asked as: email sent after save; result accepted or declined; when emails are sent

Turbo sends the emails only after the transaction commits. Create returns "added" or "proposed", accept returns "accepted", and decline returns "declined".

## Accepting or declining requires an open proposal and a decider

Lines 441-466

Asked as: not allowed to decide proposal; already accepted message; cannot decide this proposal

Accepting or declining a proposal that is gone gives "This proposal was already accepted, or it no longer exists.". A declined proposal gives "This proposal was already declined.". A user who is not the manager, alternate manager or procurement gets "Only the job's manager, its alternate manager or procurement can decide this proposal.".

## Missing proposal on accept or decline

Lines 441-446

Asked as: proposal no longer exists; proposal already gone; accept missing proposal

Accepting or declining a proposal that no longer exists is refused with 'This proposal was already accepted, or it no longer exists.'

## Declined proposal cannot be decided again

Lines 450-452

Asked as: decline proposal twice; already declined proposal; decide declined proposal again

Accepting or declining a proposal that is not Open is refused with 'This proposal was already declined.'

## Only deciders can accept or decline

Lines 457-464

Asked as: cannot accept proposal; only manager can approve; not my division proposal

A person who is not the job's manager, alternate manager or procurement (the job claim) is refused with 'Only the job's manager, its alternate manager or procurement can decide this proposal.'

## Accept refused if job or division changed

Lines 480-492

Asked as: accept fails job closed; division changed cannot accept; decline the proposal instead

Accept checks that the job allows a division-only edit. It refuses if the job is now Closed or Cancelled, or the division is inactive or missing. The message adds "Decline the proposal instead.".

## Accepting adds division and notifies proposer

Lines 493-500

Asked as: proposer email when accepted; accepted division email sent; accept sends email

Accepting adds the division to the job with 0 hours, deletes the proposal and emails the proposer (job_division_accepted). All of this happens in one transaction.

## Declining needs a reason of at most 1000 characters

Lines 514-526

Asked as: decline reason too long; decline without reason; reason required to decline

A decider declines an open proposal with a reason. An empty reason (spaces trimmed) gives "Enter why you decline the proposal.". A reason over 1000 characters gives "The reason is too long.".

## Decline reason is required

Lines 514-523

Asked as: empty decline reason; why decline needs reason; decline reason blank

Declining without a reason, or with only spaces, is refused with 'Enter why you decline the proposal.' Turbo trims the reason first.

## Decline reason limit is 1000 characters

Lines 524-526

Asked as: 1000 character limit reason; reason too long error; decline text limit

A decline reason longer than 1000 characters is refused with 'The reason is too long.'

## A declined proposal is kept and the proposer is told

Lines 527-537

Asked as: declined proposal still visible; proposer told declined reason; declined division kept

Declining sets the status to Declined and records the decider, the time and the reason. The proposal is kept. The proposer gets the declined email (job_division_declined) with the reason.
