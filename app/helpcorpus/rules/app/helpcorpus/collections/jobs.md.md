<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/jobs.md","sha256":"b61cfdb392bfa83ee5cc45e710cd480a264da7057bba42fc5ede1105d8cdf91a","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/jobs.md

## Who can list and view jobs

Lines 7-17

Asked as: who can see jobs; view job list; anyone signed in see jobs; job not showing for me

Any signed-in person can list jobs and view a single job. A request with no signed-in user cannot.

## Only procurement can create a job through the API

Lines 19-24

Asked as: cannot create job; add new job api; procurement only create; create job forbidden

A signed-in person with the job claim (procurement) can create a job record. Other people cannot create jobs through the API.

## Who can update a job

Lines 26-29

Asked as: edit proposal manager; change job as manager; alternate manager edit; can't update job

Procurement (the job claim) can update any job. The manager or the alternate manager of a proposal (a job whose number starts with P) can also update that proposal. Managers of a job that is not a proposal cannot update it unless they have the job claim.

## A job's number cannot change on update

Lines 29-29

Asked as: change job number; rename job number; job number locked; edit job code

An update is refused if it changes the job number (number), for everyone, including procurement.

## Client and project value are locked on non-proposal jobs

Lines 29-29

Asked as: change client on job; job value locked; edit project value; update client non proposal

On a job whose number does not start with P, an update must not change the client or the project value (project_value). On a proposal (number starts with P), these fields can be changed by anyone who may update it.

## Only admins can delete a job, and only if unused

Lines 32-45

Asked as: delete job; remove job record; job delete refused; job still in use

Only a person with the admin claim can delete a job through the API. The delete is refused if any time entry, purchase order, expense or job attachment still refers to the job.

## Job number format and uniqueness

Lines 53-53

Asked as: invalid job number; job number format; duplicate job number; job code already exists

A job number (number) must match the pattern: an optional P, 2 digits, a dash, 3 or 4 digits, an optional L, then an optional subjob suffix of 1 or 2 digits and an optional final single digit, each after a dash. Two jobs cannot have the same number (unique index).

## Required job fields and limits

Lines 54-75

Asked as: job missing description; client PO too long; job needs branch; job description too short

A job needs a description of at least 3 characters, a client and a branch. The client PO (client_po) can have at most 64 characters.

## Job status and authorizing document values

Lines 60-74

Asked as: job status options; allowed job status values; authorizing document options; invalid status on job

The job status (status) is one of Active, Closed, Cancelled, Awarded, Not Awarded, Submitted, In Progress or No Bid. The authorizing document (authorizing_document) is one of Unauthorized, PO or PA.

## Job date, location and value formats

Lines 61-81

Asked as: job date format; location plus code wrong; proposal value decimal; job value not whole number

Job dates (award, opening, submission due, completion, outstanding balance date) must be written YYYY-MM-DD. The location must be a plus code of 8 characters, a plus sign, then 2 or 3 characters. The proposal value and project value must be whole numbers.
