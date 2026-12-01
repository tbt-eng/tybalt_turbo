<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/jobValue.svelte.ts","sha256":"388109a561217cf9e5b082a926ca773527089084e36355d23ae9791533cae553","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/jobValue.svelte.ts

## Project values display as whole Canadian dollars

Lines 9-14

Asked as: project value in dollars; show value without cents; CAD currency display; value shows $0

Turbo shows a project value in Canadian dollars (CAD) with no cents. A value that is not a number shows as $0.

## Value dates show only the date part

Lines 16-17

Asked as: value date shows wrong; date with time on value; blank date on project value; timestamp shown on value

Turbo shows the date of a project value as the first 10 characters of the stored timestamp, such as 2026-10-14. An empty timestamp shows as blank.

## Approved-by-me list covers last 30 days, newest first

Lines 19-36

Asked as: my approvals last 30 days; approvals I signed off; list of my approved items; approved by me history

An approver's list of their own approvals holds approvals from the last 30 days, newest first (queue=approved_by_me). Each item is a request that became a job (new_job) or a later value change (value_change). The date is the job's creation date for a new job, and the approval date for a value change.

## Approved project values are listed newest first

Lines 54-59

Asked as: order of approved values; approved values sorted; which value came first; approved values list order

Turbo lists the approved values of a job (status Approved) from highest to lowest approval sequence. The approval sequence orders a job's values.

## Current project value is the one the server marks

Lines 60-62

Asked as: current value wrong; which project value is current; latest value missing; value not updating on job

Turbo takes the current project value from the approved change that the server marks as current. It does not infer this from the history, because a viewer who may see only some approvals can have the latest one missing.

## A job has at most one change in progress

Lines 63-64

Asked as: two pending changes on job; job has multiple changes; change already in progress; rejected change still open

Turbo treats any change that is not Approved (pending or rejected) as the change in progress. A job has at most one such change.

## Value change list depends on job or approval queue

Lines 66-79

Asked as: value changes not loading; approval queue empty; changes waiting for my approval; no changes on job page

On a job page, Turbo loads the value changes of that job. In the approver's queue, it loads the changes that wait for approval (queue=approval).

## Refresh after a change updates counts and page

Lines 81-85

Asked as: counts not updating after approve; page stale after approving; numbers not refreshing after delete; history not refreshed after reject

After an approve, reject or delete, Turbo reloads the history, refreshes the attention counts and reloads the other data on the page that shows the value.

## Approve, reject and delete use the displayed revision

Lines 93-122

Asked as: changed after I approved; action refused stale version; rejection reason not saved; delete failed outdated change

When a person approves, rejects or deletes a value change, Turbo sends the version and PDF hash that the person sees. The server can refuse the action if the change has moved on since. A rejection also sends the job data shown (review token) and the rejection reason.

## Value change PDF opens in a new tab

Lines 124-145

Asked as: PDF not opening; popup blocked on PDF; new tab for value PDF; cannot load this PDF

Turbo opens the PDF of a value change in a new browser tab. It opens the tab before it loads the PDF so that popup blockers allow it. If the PDF cannot load, the tab closes and the error shows on the page ("Cannot load this PDF.").

## Job details required before a value change can be approved

Lines 148-167

Asked as: cannot approve value change; missing job details; why won't the value form open; job missing divisions or location

Before a value change form is filled in, Turbo lists the job details that are missing: divisions, a location and a branch. An Active job also needs a project completion date. A missing authorizing document is not listed, because approval records the project as PA. A missing invoicing profile is not listed, because it is optional. The server checks the job in full when the change is saved.
