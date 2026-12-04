<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/divisionProposals.ts","sha256":"a8a0daac0139c7fc7b86792685f0f1a17a9314e4b2a083a450ae8d5b5ed4045c","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/divisionProposals.ts

## Who can propose a division and who decides it

Lines 4-8

Asked as: request division on job; division not allowed on job; who approves added division; manager adds division directly; propose new division

Any signed-in user proposes that a division be added to a job, when an entry is refused because the division is not on the job. The job's manager, alternate manager or procurement accepts or declines the proposal. For those deciders, proposing adds the division at once (result "added"), and for others it creates a proposal (result "proposed").

## Division proposal statuses

Lines 21-25

Asked as: declined proposal details; who declined division; proposal status open or declined; division request rejected reason

A division proposal is either Open or Declined. A declined proposal records who decided it (decider), when (decided) and the reason (decline_reason).

## Check before proposing a division

Lines 35-39

Asked as: can I approve division; check before proposing division; division already on job; can I add this division myself

Before a person proposes, Turbo checks the job and division. The check says whether the person can decide, whether an open proposal exists, and whether the division is already on the job.

## Job division proposal list and add rules

Lines 41-48

Asked as: job proposals page; can't add division to closed job; cancelled job division list; which divisions can I add

A job's proposals page shows the proposals and whether the viewer can decide. Adding is not allowed (can_add false) when the job is closed or cancelled. The divisions offered are active ones not on the job and without an open proposal.

## Division errors that lead to a proposal

Lines 55-57

Asked as: entry refused division not on job; job has no divisions; timesheet rejected wrong division; expense blocked division missing from job

A proposal answers two editor errors: the division is not on the job (division_not_allowed), or the job has no divisions (job_no_allocations).

## Division proposal decider names in the list

Lines 59-65

Asked as: who can decide division request; names of approvers for division; procurement approves division; job manager or alternate approver

The list names who can decide a proposal: the job's manager and alternate manager, then "procurement" last. With several names, Turbo joins them with commas and "or", such as "Pat Lee, Sam Roy or procurement". With one name, it shows only that name.

## Second proposal refused while one is open

Lines 72-77

Asked as: duplicate division request; already requested this division; proposal already pending; same division requested twice

When a proposal for the same job and division is already open, Turbo refuses a second one (code proposal_open) and returns the open proposal. Turbo then shows the existing proposal.

## Declining a division proposal needs a reason

Lines 108-118

Asked as: reason needed to decline division; decline division without reason; accept division request message; why must I give reason

Declining a division proposal sends a reason with the request. Accepting sends no reason.
