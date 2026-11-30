<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/clientWorkspaceLoad.ts","sha256":"99ceaed9252302341fc88f7430e6071a78e47117b33d0753c259a7969faccdc0","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/clientWorkspaceLoad.ts

## Client page shows divisions and rate sheets only on details tab

Lines 22-37

Asked as: divisions missing on client page; rate sheets empty; client divisions not showing; rate sheets only on details

Turbo loads the client's time divisions and rate sheets only when the Details tab is open. The Jobs and Notes tabs show empty lists for them.

## Missing client shows 'Client not found.'

Lines 46-53

Asked as: client not found message; client page says not found; can't find client; missing client error

When Turbo cannot find the client (the server answers not found), the client page shows the message "Client not found." Any other failure is passed on as it is.

## Client page loads only the data of the open tab

Lines 56-59

Asked as: client tab loads slowly; jobs empty on details tab; notes not showing on details; switching client tabs slow

The Jobs tab loads the client's jobs and counts, and the Notes tab loads notes and jobs. The Details tab loads neither jobs nor notes, which stay empty. This keeps switching tabs quick.

## Notes tab lists jobs where client is the client or the job owner

Lines 73-84

Asked as: jobs where client is owner on notes; notes tab job list; client's jobs missing on notes; jobs listed under notes

The Notes tab loads the client's notes. It also loads the jobs where the client is the job's client (client) or the job owner (job_owner), newest first (by created date, descending). Only the id, number and description of each job are fetched.

## Proposals are jobs whose number starts with P

Lines 90-92

Asked as: proposals vs projects split; what counts as proposal; jobs starting with P; project list missing proposals

On a client's Jobs tab, proposals are the jobs of that client whose number starts with 'P'. Projects are the jobs of that client whose number does not start with 'P'.

## Owner view lists jobs the client owns

Lines 93-93

Asked as: owner view empty; jobs client owns; jobs where client is owner; owned jobs not showing

The Owner view on a client's Jobs tab lists the jobs where this client is the job owner (job_owner), whichever client the job is for.

## Counts on the other Jobs tab views come from the server

Lines 95-115

Asked as: job count wrong on tab; tab counts don't match; how jobs total is counted; wrong number beside view

The count for each view that is not open comes from the server's total of matching jobs. The count of the open view is the number of jobs loaded.

## Jobs tab lists the open view's jobs by number, highest first

Lines 102-109

Asked as: jobs out of order; job list sorting; highest job number first; jobs not sorted by number

The Jobs tab loads every job of the open view (projects, proposals or owner), sorted by job number in descending order. The page then filters and pages the list.
