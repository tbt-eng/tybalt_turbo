<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/routes.go","sha256":"45a687ff2fc8b2cd5cda98a5c786028bbb3c6a67016673fb43b35bb77277fbc9","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/routes.go

## Purchase order, expense and vendor edits blocked when expenses editing is off

Lines 14-31

Asked as: can't edit expense; purchase order locked; vendor edit blocked; expenses editing off; editing disabled expenses

When the expenses editing feature flag is off, Turbo refuses edits to expenses, purchase orders and vendors. The refusal message is the one in ErrExpensesEditingDisabled. Other collections are not checked by this rule.

## Time editing refused when time feature flag is off

Lines 33-43

Asked as: can't edit time; time entries locked; time editing disabled; timesheet edit refused; time changes not allowed

When the time editing feature flag is off, Turbo refuses time editing actions. The refusal message is the one in ErrTimeEditingDisabled.

## Reports need the report claim

Lines 45-54

Asked as: report access denied; can't open report; not authorized report; missing report permission; payroll report forbidden

A person without the report claim cannot open the reports under /api/reports. Turbo answers 'you are not authorized to view this report'. Time sheet tracking, payroll, expense, receipts and payables reports are in this group.

## KPI reports need the kpi claim

Lines 56-65

Asked as: KPI report locked; can't see KPI; kpi permission; branch hours KPI denied; KPI access missing

A person without the kpi claim cannot open the KPI reports, such as the employee branch hours report. Turbo answers 'you are not authorized to view KPI reports'.

## Version endpoint is public

Lines 93-105

Asked as: app version number; which build is running; git commit of app; turbo version info; build time check

The version endpoint /api/version needs no sign-in. It returns the name, version, build, git commit, git branch and build time of the app.

## Most API routes need a signed-in user

Lines 107-457

Asked as: api needs login; unauthorized api call; can't reach timesheet api; sign in required api; user session api error

Time sheet, expense, expense uncommit request, absorb, time amendment, time entry, user, admin profile, purchase order, client, vendor, job, rate sheet, claim, WIP, work record and currency routes need a signed-in user (users collection). Who may do each action is decided inside each handler, which is not in this file.

## Recall and submit routes exist for expenses; time sheets use bundle and unbundle

Lines 109-110

Asked as: submit my expense; recall expense; send expense for approval; pull back expense; bundle timesheet week

An expense is submitted and recalled through its submit and recall routes. A time sheet is bundled by week ending and unbundled by id. Time sheets have no submit or recall route here.

## Time sheet commit and uncommit routes

Lines 115-117

Asked as: commit timesheet; uncommit timesheet; lock time sheet; undo commit expense; approve time amendment commit

Committers commit time sheets, expenses and time amendments through their commit routes. Time sheets and expenses also have an uncommit route. Time amendments have a commit route only, with no uncommit route here.

## Legacy export routes use machine secrets, not user sign-in

Lines 133-136

Asked as: legacy export failing; export api secret; machine secret export; export without login; old export endpoint

The legacy export routes for time sheets, jobs and expenses do not use user sign-in. They use custom authentication with machine secrets.

## Purchase order status changes need expenses editing on

Lines 254-270

Asked as: approve purchase order; reject PO; close purchase order; cancel PO; revise PO blocked; create PO group fails

Approving, rejecting, cancelling, closing, converting to cumulative and revising a purchase order, and creating or previewing a PO group, are refused when expenses editing is off. A signed-in user is also required. The other purchase order routes (lists, details, search, approvers, legacy create and update) do not have this flag check in these lines.

## Branch hours report checks branch access

Lines 382-390

Asked as: branch hours report access; can't run branch hours; branch report denied; branch query parameter error; hours report branch permission

The branch hours report needs a signed-in user. Turbo also checks access (requireBranchHoursAccess) against the branch given in the 'branch' query parameter before it runs the report.

## Machine secrets and admin-only areas

Lines 397-447

Asked as: machine secret admin; delete rate sheet denied; claim detail forbidden; stats dashboard access; attachment audit permission

Machine secret list and create routes, the stats dashboard, attachment audit, and currency, rate sheet and claim management are signed-in routes. The code comments say that machine secrets are admin only and that deleting a rate sheet is admin only. The claim detail route requires the admin claim. The checks themselves are in the handlers.
