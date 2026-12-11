<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/bundle_timesheet.go","sha256":"1fea29b81bcfe103eaba5bf404a41df49aaff07cd9467e7c16b5f62ccc15abaa","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/bundle_timesheet.go

## Submitting a time sheet needs time editing on and the time claim

Lines 17-22

Asked as: cannot submit time sheet; time editing off; missing time claim; submit button not working

Before Turbo bundles a time sheet, it calls requireTimeEditing and requireTimeClaim for the signed-in user. If either check fails, the submission stops with that error. This file does not show the checks' own messages.

## Week ending date must be a valid Saturday

Lines 25-33

Asked as: invalid week ending date; date not saturday; wrong date format; week ending error

The week ending date must be written YYYY-MM-DD. Otherwise Turbo refuses with "Invalid date format. Use YYYY-MM-DD". A date that is not a Saturday is refused with "Week ending date must be a Saturday".

## Only one time sheet per person per week

Lines 64-73

Asked as: duplicate time sheet; already submitted this week; time sheet exists; submitted twice

If the person already has a time sheet for that week ending date, Turbo refuses to submit another. The error is "a time sheet already exists for this user and week ending date".

## Submitting uses the person's time entries for the week

Lines 75-137

Asked as: time entries failing validation; entries rejected on submit; why won't my timesheet submit; entry validation error

Turbo gathers all of the person's time entries with that week ending date and validates them together (validateTimeEntries) before it creates the time sheet. A validation failure refuses the submission and no time sheet is created. The rules of validateTimeEntries are in another file.

## Admin profile is required to submit a time sheet

Lines 84-91

Asked as: error fetching admin profile; no admin profile; profile missing on submit; cannot read my profile

Turbo reads the person's admin profile when it submits a time sheet. If the person has none, the submission fails with "error fetching user's admin profile".

## Payroll year end date sets the time off check

Lines 93-137

Asked as: payroll year end error; not a saturday contact support; no payroll year end; ppto balance submit error

Turbo uses the latest payroll year end date on or before the week ending date (the date equal to the week ending counts). That date must be a Saturday, or the submission fails with "payroll year end date ... is not a Saturday, contact support". If no such date exists, it fails with "no payroll year end dates found for the week ending ...". Turbo passes the date to validateTimeEntries for the PPTO and vacation opening balance check.

## Time sheet goes to the manager, or to the cover if the block is on

Lines 145-171

Asked as: who approves my timesheet; sheet sent to cover; timesheet went to wrong person; manager blocked submissions

The approver is the manager on the person's profile. If the manager has submissions blocked, Turbo routes the sheet through utilities.RouteSubmission to the cover. The new sheet records who it was reassigned from (reassigned_from).

## Refused routing blocks the submission and notifies

Lines 160-170

Asked as: submission refused; routing refused notification; cover cannot approve; timesheet blocked reason

If RouteSubmission refuses the sheet, for example because the cover cannot approve, Turbo creates no time sheet. It returns the refusal message with the code from utilities.SubmissionRefusedCode and sends a refusal notification (notifySubmissionRefused).

## Manager must be active and hold the tapr claim

Lines 173-203

Asked as: manager not active; approver lacks tapr; manager inactive error; approver permission error

When the sheet is not redirected to a cover, the manager must be an active user. Otherwise Turbo refuses with "the approver (your manager) is not an active user". The manager must also hold the approver claim (tapr). Otherwise Turbo refuses with "the approver must have the tapr claim". These two checks are skipped for a cover, who was checked by RouteSubmission.

## New time sheet copies values from the admin profile

Lines 207-225

Asked as: hours changed after submit; salary copied to timesheet; profile change timesheet values; why timesheet shows old hours

The new time sheet is created as submitted. Turbo copies work week hours, salary and payroll ID from the person's admin profile, so later profile changes do not alter it.

## Time sheet is auto-approved when the person is their own approver

Lines 215-220

Asked as: approve my own timesheet; own approver auto approved; i am my own manager; self approval timesheet

If the approver is the submitting person, Turbo sets the approved time to the current time at submission. Any other approver must approve the sheet later.

## Skip minimum time check resets after the next bundle

Lines 231-238

Asked as: minimum time check skip; skip min time once; min time override reset; skip check not sticking

If the admin profile's skip_min_time_check is "on_next_bundle", Turbo sets it to "no" after it saves the time sheet. The skip applies to one submission only.

## Time entries are linked to the new time sheet

Lines 240-249

Asked as: entries not linked to timesheet; timesheet id on entries; submission failed partway; entries missing after submit

Turbo writes the new time sheet's ID (tsid) to every time entry of that person and week. The whole submission runs in one transaction, so a failure leaves no time sheet and no linked entries.

## Success response

Lines 251-268

Asked as: submit success message; what does submitted mean; routing details after submit; raw error text on submit

On success Turbo replies "Time sheet processed successfully" and adds the routing details from submissionRouteResponse. Errors without a code return the raw error text.
