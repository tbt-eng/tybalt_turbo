<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/job_division_proposals.sql","sha256":"118827fd8d8015693ee1f5f7e3f82ee1c43cffc15a0fc204c837534312909206","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/job_division_proposals.sql

## Undecided division proposals show blank decider, decision date and decline reason

Lines 11-13

Asked as: blank decider on proposal; empty decision date; proposal shows no decline reason; undecided division proposal blank

A division proposal with no decider, no decision date or no decline reason shows an empty value for that field instead of a missing value. Turbo applies this to the decider (decider), the decision date (decided) and the decline reason (decline_reason).

## Job description and managers show blank when not set

Lines 16-19

Asked as: job description missing in list; blank manager on division proposal; no alternate manager shown; empty job description field

In the division proposal list, a job with no description, no manager or no alternate manager shows a blank value for that field.

## Names shown on division proposals come from profile, then user record

Lines 22-41

Asked as: wrong name on division proposal; proposer name missing; profile name not showing; name shows blank on proposal

On a division proposal, Turbo shows the names of the proposer, the decider, the job's manager and the job's alternate manager. Each name is the given name and surname from the person's profile. If the profile has no name or does not exist, Turbo uses the name on the user record, and if that is empty it shows a blank name.

## Division proposals without a matching job or division are not listed

Lines 42-44

Asked as: division proposal missing from list; proposal disappeared; can't find my division proposal; job deleted proposal not listed

Turbo lists a division proposal only if its job and its division still exist. The query joins the job and the division, so a proposal whose job or division record is missing does not appear.
