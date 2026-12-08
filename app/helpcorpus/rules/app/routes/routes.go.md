<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/routes.go","sha256":"4202f12d57f3c5118cd4bcf2c28424f0e24d331ffc33956087c7154a5f3895cc","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/routes.go

## Expenses, purchase orders and vendors refuse changes when expenses editing is off

Lines 14-31

Asked as: expenses read only; cannot edit expenses; purchase orders locked; vendor changes blocked; expenses editing disabled

When the expenses editing feature flag is off, requireExpensesEditing refuses any action on the expenses, purchase_orders or vendors collections. Turbo shows the message from ErrExpensesEditingDisabled. Other collections pass this check.

## Time editing refuses changes when time editing is off

Lines 33-43

Asked as: cannot edit timesheet; time editing locked; time changes blocked; timesheets read only; time editing disabled

When the time editing feature flag is off, requireTimeEditing refuses the action. Turbo shows the message from ErrTimeEditingDisabled.

## Reports need the report claim

Lines 45-54

Asked as: cannot open report; report access denied; not allowed to view reports; report permission missing; no access to reports

A person without the report claim cannot open a report. Turbo shows "you are not authorized to view this report".

## KPI reports need the kpi claim

Lines 56-65

Asked as: kpi report denied; cannot see kpi reports; kpi access missing; kpi not authorized; kpi permission needed

A person without the kpi claim cannot open a KPI report. Turbo shows "you are not authorized to view KPI reports".

## Turbo checks the expenditure kinds configuration at startup

Lines 89-91

Asked as: server won't start; expenditure kinds error; startup config failed; server fails to boot; expenditure config invalid

When the server starts, Turbo validates the expenditure kinds configuration (ValidateExpenditureKindsConfig). If the check fails, the server does not start.

## Version endpoint is public

Lines 93-105

Asked as: app version without login; version number check; build number endpoint; which version is running; git commit id

Anyone can call /api/version without signing in. It returns the app name, version, build, full version, git commit, short git commit, git branch and build time.

## Signed-in users only for most Turbo routes

Lines 107-463

Asked as: need to sign in; login required for routes; anonymous access blocked; not logged in error; unauthenticated request denied

The time sheet, expense, expense uncommit request, absorb proposal, absorb suggestion, absorb history, time amendment, time entry, user, nav, admin profile, purchase order, client, vendor, job, WIP, report, stats, machine secret, attachment audit, currency, rate sheet, claim and work record routes require a signed-in user. The legacy export and radiator routes use machine secrets instead.

## Committers commit time sheets, time amendments and expenses

Lines 115-117

Asked as: who can commit; commit timesheet permission; undo commit; withdraw expense commit; request uncommit approval

Committing runs through one route for time sheets, time amendments and expenses. Uncommit is available for time sheets and expenses. Expenses also have uncommit requests that others can approve, decline or cancel.

## Time sheet tallies come in four views

Lines 120-123

Asked as: timesheet totals; timesheet counts by status; my sheets summary; pending approval count; shared timesheets count

The time sheet tallies cover the user's own sheets, pending approvals, approved sheets, and sheets shared for review.

## Time sheet tracking is for report holders

Lines 124-131

Asked as: missing timesheets list; timesheet tracking; exclude user from missing sheets; ignore missing timesheet; timesheet exception for week

The time sheet tracking routes are for report holders. They cover counts, a week list, and the missing, ignored and not expected lists. A person can add or remove a missing time sheet exception for a user in a given week.

## Legacy exports use machine secrets, not a user sign-in

Lines 133-136

Asked as: export without login; machine secret export; automated timesheet export; legacy export access; scheduled export key

The legacy export routes for time sheets, jobs and expenses do not use user sign-in. They use their own authorization with machine_secrets.

## Purchase order changes need expenses editing on

Lines 259-281

Asked as: cannot approve po; po approval blocked; cannot close purchase order; po changes locked; cannot revise po

These purchase order actions are refused when the expenses editing flag is off: approve, reject, cancel, close, make cumulative, revise, and previewing or creating a PO group. Viewing, searching and listing POs still work. The legacy PO create and edit routes are outside this check.

## WIP reports come in three modes

Lines 350-354

Asked as: wip report views; work in progress report; wip by branch; wip by division; my wip report

The WIP report has three routes: my, branch and division.

## Report routes check the report claim

Lines 356-375

Asked as: payroll report denied; weekly report access; receipts report blocked; payables report not showing; branch mismatch report access

Every route under /api/reports requires the report claim. This covers payroll, weekly, receipts and payables reports, the time entry branch mismatches report, and the active jobs report.

## KPI report routes check the kpi claim

Lines 377-385

Asked as: employee branch hours denied; kpi employee hours; kpi branch report access; employee hours report blocked

The employee branch hours report under /api/kpi/reports requires the kpi claim.

## Branch hours report checks access for the requested branch

Lines 387-395

Asked as: branch hours forbidden; cannot see branch hours; branch hours access denied; hours for other branch; branch report permission

The branch hours report runs requireBranchHoursAccess with the branch query parameter before it returns data. The rule for that check is in another file.
