<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/bundle_timesheet.go","sha256":"2d3573746213465f5895ac20c7f83c96badcef7a4bbaec83bcf49600832242b4","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/bundle_timesheet.go

## Bundling a time sheet needs time editing on and the time claim

Lines 17-22

Asked as: cannot bundle timesheet; time editing off; timesheet bundle blocked; no permission to submit timesheet

Before Turbo bundles (submits) a time sheet, it calls requireTimeEditing and requireTimeClaim on the signed-in user. If either check fails, Turbo returns that error and does not bundle. This file does not show what the checks test or their messages.

## Week ending date must be a valid Saturday

Lines 25-33

Asked as: invalid week ending date; wrong date format timesheet; week ending not saturday; date must be saturday

The week ending date must be in the form YYYY-MM-DD. Otherwise Turbo refuses with "Invalid date format. Use YYYY-MM-DD". A valid date that is not a Saturday is refused with "Week ending date must be a Saturday".

## Refused submission returns the refusal message and notifies

Lines 56-59

Asked as: submission refused by manager; timesheet refused message; manager blocked my timesheet; refused submission notification

When the manager's submission block refuses the time sheet, Turbo rolls back the bundle and returns the refusal's message with the code in SubmissionRefusedCode. Turbo also calls notifySubmissionRefused. The time sheet and its entries stay unchanged.

## Bundle runs as one transaction; any failure changes nothing

Lines 61-62

Asked as: bundle failed nothing saved; partial timesheet created; timesheet rolled back; half submitted timesheet

Turbo creates the time sheet, updates the admin profile and links the time entries in one transaction. If any step fails, Turbo undoes all of them. No time sheet is created and no entries are linked.

## Only one time sheet per person per week ending

Lines 67-73

Asked as: duplicate timesheet same week; already submitted this week; two timesheets same week; timesheet exists for week

Turbo refuses to bundle when the user already has a time sheet for that week ending date. The error says "a time sheet already exists for this user and week ending date".

## Time entries must pass group validation before bundling

Lines 76-107

Asked as: time entries failing check; entries rejected before submit; timesheet entries invalid; cannot submit my entries

Turbo validates all of the user's time entries for the week with validateTimeEntries, using the user's admin profile and the payroll year end date. If validation fails, the bundle is refused with the validation error. The rules for this check are in another file.

## Payroll year end date before the week is required

Lines 93-101

Asked as: no year end date before week; payroll year end missing; year end date error; contact support timesheet

Turbo looks up the latest payroll year end date strictly before the week ending date. A week that ends on the year-end Saturday still belongs to the year that is ending. It fails if no such date exists, or if the date is not a Saturday ("contact support"). The result is compared with the admin profile's opening_date, only when PPTO or Vacation is claimed.

## Group validation failure is reported with its own message

Lines 102-107

Asked as: entries validation message; group validation failed; timesheet entries check failed; no timesheet created validation

When the time entries fail group validation (validateTimeEntries), Turbo returns the validation message to the user and creates no time sheet.

## Time sheet goes to the manager's cover when submissions are blocked

Lines 127-141

Asked as: manager away timesheet; timesheet sent to cover; manager blocked submissions; cover approver timesheet

Turbo routes the time sheet with utilities.RouteSubmission, using the user's manager from their profile. If the manager has blocked submissions, the sheet goes to their cover. It records the cover as approver and the manager in reassigned_from. If the cover cannot approve, Turbo refuses with the refusal message, and the code is utilities.SubmissionRefusedCode. It then calls notifySubmissionRefused.

## Manager must be active and hold the tapr claim

Lines 143-173

Asked as: manager not active approver; approver missing tapr; manager cannot approve timesheet; approver check failed

When the sheet is not redirected to a cover, the manager must be an active user. Otherwise Turbo refuses with "the approver (your manager) is not an active user". The manager must also hold the tapr claim. Otherwise Turbo refuses with "the approver must have the tapr claim". A redirected sheet skips these checks, because RouteSubmission already checked the cover.

## Inactive manager blocks bundling

Lines 147-159

Asked as: manager left company; inactive manager timesheet; approver deactivated; cannot submit manager inactive

When the time sheet is not redirected to a cover and the manager is not an active user, Turbo refuses to bundle. The message is "the approver (your manager) is not an active user" (code approver_not_active).

## Manager without tapr claim blocks bundling

Lines 161-172

Asked as: manager lacks tapr; approver not qualified; manager no tapr claim; unqualified approver timesheet

When the time sheet is not redirected to a cover and the manager does not hold the tapr claim, Turbo refuses to bundle. The message is "the approver must have the tapr claim" (code unqualified_approver).

## New time sheet is submitted and copies admin profile values

Lines 175-199

Asked as: timesheet created as submitted; salary copied timesheet; timesheet approver set; work week hours copied

Turbo creates the time sheet as submitted. It sets the approver, and reassigned_from from the routing. It copies work_week_hours, salary and payroll_id from the user's admin profile at that moment.

## Self-approving manager's time sheet is approved at once

Lines 185-190

Asked as: approve my own timesheet; self approval timesheet; i am my own manager; timesheet approved automatically

If the approver is the user, Turbo sets the time sheet's approved time to now when it bundles. No separate approval step is needed.

## Skip minimum time check resets after one bundle

Lines 201-208

Asked as: skip minimum time once; min time check reset; skip time check next bundle; minimum hours skip

If the admin profile's skip_min_time_check is "on_next_bundle", Turbo changes it to "no" after it creates the time sheet. The skip applies to one bundle only.

## Time entries are linked to the new time sheet

Lines 210-218

Asked as: entries not linked timesheet; time entries missing from timesheet; entries not attached; tsid not set

After creating the time sheet, Turbo sets tsid to the new time sheet's id on every one of the user's time entries for that week ending. All the changes happen in one transaction, so a failure bundles nothing.

## Other bundle errors return a server error with the error text

Lines 221-234

Asked as: bundle server error; unexpected error submitting timesheet; timesheet error text; submit gave server error

When a bundle fails for any other reason, for example a time sheet that already exists, Turbo returns the error text as a server error and not as a coded validation message.

## Successful bundle returns a confirmation message

Lines 236-238

Asked as: timesheet submitted confirmation; success message timesheet; did timesheet go through; timesheet processed message

On success Turbo returns the routing details with the message "Time sheet processed successfully".

## Payroll year end comparison excludes the equal date

Lines 242-278

Asked as: year end saturday counts; opening balance out of date; ppto refused opening balance; vacation blocked old balances

payrollYearEndDateBefore picks the most recent payroll_year_end_dates date strictly before the week ending (date < weekEnding). A week ending on the year-end Saturday counts in the ending year. Time off on that week is not refused for out-of-date opening balances. The opening balances must not be older than the returned date, or a time sheet claiming PPTO or Vacation cannot be submitted until accounting updates them.

## No payroll year end date blocks bundling

Lines 264-266

Asked as: no year end dates found; missing payroll year end; cannot find year end date; no payroll dates before week

If no payroll year end date falls before the week ending, Turbo refuses to bundle. The message is "no payroll year end dates found for the week ending ...".

## Payroll year end date must be a Saturday

Lines 273-276

Asked as: year end not saturday; payroll date wrong day; year end date invalid day; payroll year end error support

Turbo refuses to bundle if the latest payroll year end date before the week ending is not a Saturday. The message is "payroll year end date ... is not a Saturday, contact support".
