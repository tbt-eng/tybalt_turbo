<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/job_division_proposals.md","sha256":"a441c67cfd2efe2646f3cee21d21eee5f0d3297ee447bb17c29f6285a5a8ba13","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/job_division_proposals.md

## Who can list and view division proposals

Lines 9-17

Asked as: who can see division proposals; view proposals while logged out; list division proposals; not signed in can't see proposals

Any signed-in person can list division proposals (job_division_proposals) and view one. A request from someone who is not signed in fails.

## Nobody can create division proposals through the API

Lines 19-21

Asked as: cannot create proposal via api; add division proposal manually; api create proposal forbidden; insert proposal record

Nobody can create a division proposal (job_division_proposals record) through the API, except a PocketBase superuser. Turbo's own server code can still create one.

## Nobody can update or delete division proposals through the API

Lines 23-29

Asked as: cannot edit division proposal; can't change proposal through api; delete proposal api error; update proposal forbidden

Nobody can update or delete a division proposal through the API, except a PocketBase superuser. Turbo's own code can still change or remove one, such as when it declines a proposal.

## Deleting a job deletes its division proposals

Lines 36-36

Asked as: job deleted proposals gone; removing job removes proposals; delete job also deletes proposals; proposals vanish after job delete

When a job is deleted, Turbo also deletes every division proposal of that job (cascadeDelete on job).

## Division proposal status values and decline reason limit

Lines 39-42

Asked as: proposal status options; decline reason character limit; who decided proposal field; decision date optional

A division proposal has the status (status) Open or Declined. The decline reason (decline_reason) holds at most 1000 characters. The decider (decider) and decision date (decided) are optional.

## Only one open proposal per job and division

Lines 50-50

Asked as: duplicate open proposal same division; can't send second proposal; declined proposal blocks new one; two open proposals error

A job cannot have two Open division proposals for the same division. The unique index covers job and division only while the status is Open, so a Declined proposal does not block a new one.
