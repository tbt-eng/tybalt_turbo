<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/routes.go","sha256":"d684c0a20c942b95a592ff7130f7b60ce4bbdb958c9fcbf59282b6ddc872b726","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/routes.go

## Expenses, purchase orders and vendors need the expenses editing flag

Lines 14-31

Asked as: can't edit expenses; expenses locked; purchase order edits blocked; vendor changes refused; expenses editing disabled

When the expenses editing feature flag is off, Turbo refuses changes to expenses, purchase orders and vendors with the message from ErrExpensesEditingDisabled. Other collections are not affected by this check. The check is requireExpensesEditing.

## Time editing flag blocks time changes when off

Lines 33-43

Asked as: can't change my time; time entries locked; timesheet edit refused; time editing off; can't update hours

When the time editing feature flag is off, Turbo refuses the action with the message from ErrTimeEditingDisabled. This check is requireTimeEditing. This file does not show which routes call it.

## Reports need the report claim

Lines 45-54

Asked as: can't open reports; report access denied; reports not showing; no permission for reports; payroll report forbidden

A person without the report claim cannot open the report routes. Turbo refuses them with 'you are not authorized to view this report'. This applies to every route under /api/reports: payroll, weekly, receipts, payables spreadsheets, branch mismatch and active jobs reports.

## KPI reports need the kpi claim

Lines 56-65

Asked as: KPI report blocked; can't see KPIs; KPI access denied; branch hours report forbidden; kpi permission missing

A person without the kpi claim cannot open KPI reports. Turbo refuses them with 'you are not authorized to view KPI reports'. The employee branch hours report is under this check.

## Turbo checks expenditure kinds configuration at startup

Lines 89-91

Asked as: server won't start; startup config error; expenditure kinds invalid; app fails to boot; server crashes on launch

When the server starts, Turbo validates the expenditure kinds configuration (ValidateExpenditureKindsConfig). If it is invalid, the server does not start.

## Version endpoint is public

Lines 93-105

Asked as: what version is turbo; build number; git commit info; app version check; version without login

The /api/version route needs no sign-in. It returns the app name, version, build, full version, git commit, git branch and build time.

## Most Turbo API routes need a signed-in user

Lines 107-456

Asked as: api says not signed in; unauthorized api call; need to log in api; session required error; token rejected by turbo

Time sheet, expense, expense uncommit request, absorb, time amendment, time entry, user, nav, admin profile, purchase order, client, vendor, job, WIP, report, stats, machine secret, attachment audit, currency, rate sheet, claims and work record routes all require a signed-in user from the users collection.

## Time sheets can be committed through time sheet, expense and time amendment routes

Lines 115-117

Asked as: commit my timesheet; how to commit expense; undo commit; uncommit timesheet; approve amendment commit

Committers commit time sheets, expenses and time amendments through their commit routes. Time sheets and expenses also have an uncommit route. Time amendments have only commit.

## Time sheet tallies come in four views

Lines 120-123

Asked as: timesheet totals; pending sheets count; approver tallies; shared sheets totals; my own tally

Time sheet tallies exist for the person's own sheets (uid), for pending sheets as approver, for approved sheets as approver, and for shared sheets as reviewer.

## Legacy export and radiator routes use machine secrets, not user sign-in

Lines 133-139

Asked as: legacy export failing; radiator login report; machine secret export; export without login; radiator access

The legacy export routes for time sheets, jobs and expenses use machine-secret authentication, not user sign-in. The radiator login report routes do too, with the radiator role.

## Purchase order approve, reject, cancel, close, convert, revise and group changes need expenses editing

Lines 254-270

Asked as: can't approve purchase order; PO reject greyed out; cannot close PO; revise PO blocked; group purchase orders fail

These purchase order actions go through the expenses editing check, so Turbo refuses them when the flag is off: approve, reject, cancel, close, make cumulative, revise, group preview and group create. Viewing purchase orders (pending, visible, search, approvers, groups) does not go through this check.

## Branch hours report checks access by branch

Lines 381-389

Asked as: branch hours report denied; can't see branch hours; branch report access; hours by branch blocked; branch permission error

Before the branch hours report, Turbo checks access with requireBranchHoursAccess using the branch query parameter. This file does not show who passes that check.
