<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/routes.go","sha256":"bd2e8262368646446f19fe97dae2df0fec9be17521aeb500a1530a7d522a643f","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/routes.go

## Expenses, purchase orders and vendors refuse edits when expenses editing is off

Lines 14-31

Asked as: can't edit expense; purchase order edit blocked; vendor changes refused; expenses locked; edits not saving expenses

When the expenses editing feature flag is off, Turbo refuses actions on expenses, purchase orders and vendors with the message from ErrExpensesEditingDisabled. Other collections skip this check. The helper requireExpensesEditing runs this check.

## Time editing refuses actions when the time feature flag is off

Lines 33-43

Asked as: can't edit timesheet; time entries locked; time edit refused; timesheet changes blocked

When the time editing feature flag is off, Turbo refuses the action with the message from ErrTimeEditingDisabled (requireTimeEditing).

## Reports need the report claim

Lines 45-54

Asked as: can't open report; report access denied; not allowed to view report; report page forbidden

A person without the report claim cannot open the report endpoints. Turbo answers: "you are not authorized to view this report". The /api/reports routes all apply this check after sign-in.

## KPI reports need the kpi claim

Lines 56-65

Asked as: kpi report not allowed; can't see kpi report; kpi access denied; kpi reports blocked

A person without the kpi claim cannot open KPI reports. Turbo answers: "you are not authorized to view KPI reports". The employee branch hours KPI report is under this check.

## Help chat is served at /api/help

Lines 84-85

Asked as: help chat not loading; where is the chatbot; help assistant route; help chat missing

Turbo adds the Help chat route at /api/help when the routes are added. The chat loads its model and corpus the first time someone uses it.

## Turbo checks expenditure kinds config at startup

Lines 88-91

Asked as: server won't start; expenditure kinds invalid; startup config error; server fails on boot

When the server starts, Turbo validates the expenditure kinds configuration. If it is invalid, the server does not start.

## Most API routes require sign-in; version is public

Lines 93-139

Asked as: api says unauthorized; need to log in api; routes need login; api access without login

Turbo requires a signed-in user for time sheet, expense, purchase order, job, client, vendor and report routes. The /api/version route is public. Legacy export routes use machine secrets instead of a user sign-in, and radiator routes use machine secrets with the radiator role.

## Time sheet actions available

Lines 107-118

Asked as: bundle timesheet; recall timesheet; copy timesheet next week; approve timesheet api; unbundle time sheet

Time sheets can be bundled, unbundled (recalled), copied to next week, approved, rejected, committed and uncommitted through the API. Time amendments can be committed.

## Legacy export and radiator routes use machine secrets

Lines 133-143

Asked as: legacy export failing; radiator login report; machine secret export; export route access denied

The legacy export routes for time sheets, jobs and expenses use custom authentication with machine_secrets rather than a signed-in user. Radiator login reports use machine secrets with the radiator role. Computer routes need the computers or admin claim.

## Expense routes cover submit, recall, settle and attachment actions

Lines 145-175

Asked as: submit expense; recall expense; attach receipt hash; mark attachment missing; settle expense api

Signed-in staff can create, update, submit, recall, copy to tomorrow, approve, reject, commit and uncommit expenses. They can also settle and clear settlement, audit or replace the attachment hash, and mark an attachment missing. These routes are not gated by the expenses feature flag in this file.

## Expense uncommit requests are a separate flow

Lines 155-183

Asked as: request expense uncommit; decline uncommit request; cancel uncommit request; uncommit expense flow

An expense has an uncommit route, and a separate uncommit request route that staff can create, approve, decline or cancel. Expenses can also be settled and have their settlement cleared.

## Absorb proposal routes: anyone proposes, absorb holders review

Lines 185-193

Asked as: propose absorb; withdraw absorb proposal; decline absorb proposal; absorb proposals list

Signed-in staff can list, create, view, delete, withdraw and decline absorb proposals through /api/absorb_proposals. The comment says anyone proposes and absorb holders review. This file does not show which action needs the absorb claim.

## Absorb suggestions are for absorb holders

Lines 195-200

Asked as: duplicate client suggestions; possible duplicate vendors; dismiss duplicate suggestion; who sees duplicates

Absorb suggestions of probable duplicate clients and vendors can be listed and dismissed per collection. The comment says they are for absorb holders. This file does not show the check.

## Absorb history is kept for a retention period

Lines 202-207

Asked as: absorb history retention; past absorbs list; how long absorb history kept; committed absorbs record

Absorb history lists committed absorbs with who absorbed and who committed. Turbo keeps them for ABSORB_HISTORY_RETENTION_DAYS. Signed-in staff can list the history and view one item.

## Time amendments can be committed through the API

Lines 209-211

Asked as: commit time amendment; amendment commit api; approve time amendment

Time amendments have a commit route, /api/time_amendments/{id}/commit. It requires sign-in. The commit handler is shared with time sheets and expenses.

## Time entry copy and personal CSV routes need sign-in

Lines 213-217

Asked as: copy time entry tomorrow; download my time csv; export own hours; my time entries csv

A signed-in user can copy a time entry to tomorrow (copy_to_tomorrow). A signed-in user can also download their own time entries as a CSV (mine/csv). Both routes in the time entries group require sign-in as a user.

## User defaults and navigation badges need sign-in

Lines 219-225

Asked as: my user defaults; navigation badges not showing; nav badge counts; user defaults api

A signed-in user can get their own defaults (/api/users/defaults) and their navigation badges (/api/nav/badges). Both routes require sign-in as a user.

## Admin profile routes: identity, active toggle and claims

Lines 227-237

Asked as: save admin profile; set profile active; clear authorized provider; admin identity list

Signed-in users can reach the admin profile routes for identity lists, active-toggle targets and saving a profile with claims. They can also reach routes to save a limited profile, set a profile active, save identity, and clear an authorized provider. Each route requires sign-in as a user. This file does not show which claim each action needs, because the handlers decide that.

## Purchase order read routes stay open when expenses editing is off

Lines 239-252

Asked as: view purchase orders locked; pending purchase orders list; po search while locked; purchase order approvers list

Pending, visible, search, approvers, approval limits and group listing routes for purchase orders require only sign-in. The expenses-editing flag does not block them.

## Purchase order changes are blocked while expenses editing is off

Lines 254-275

Asked as: can't approve purchase order; close po blocked; revise po refused; cancel purchase order refused

Approve, reject, cancel, close, make cumulative and revise on a purchase order, plus creating purchase order groups and previewing them, need expenses editing on. Turbo refuses them when the flag is off. Viewing purchase orders is not gated this way, and neither are the legacy purchase order routes.

## Legacy purchase order routes are not gated by expenses editing

Lines 272-276

Asked as: legacy purchase order edit; old po form save; legacy po create

Legacy purchase order edit, create and update routes require sign-in. Unlike approve, reject, cancel, close, make cumulative, revise and group create, they have no expenses-editing check in this file.

## Absorb and undo-absorb exist for several record types

Lines 288-302

Asked as: undo absorb client; absorb vendor button; rate sheet absorb; undo absorbed record

Clients, client contacts, vendors and rate sheets each have an absorb route and an undo-absorb route. Rate sheet absorb is for admin, or absorb with rate_sheet_revise, according to the comment.

## Job routes cover create, status, number, client and rate sheet changes

Lines 306-341

Asked as: change job client; set job status; adopt subjobs; validate job proposal

Signed-in staff reach job routes to create, upsert, set status, set number, change client, adopt subjobs, close, validate a proposal and manage rate sheets. This file does not show the claims each one needs.

## WIP report has my, branch and division modes

Lines 343-347

Asked as: work in progress report; wip my hours; wip division report; wip branch view

Turbo offers three work-in-progress reports: /api/wip/my, /api/wip/branch and /api/wip/division.

## Report endpoints need the report claim

Lines 349-368

Asked as: payroll report access; receipts report denied; payables spreadsheet not allowed; active jobs report denied

All /api/reports routes, such as payroll time, weekly time, expense, receipts, payables spreadsheet, branch mismatch and active jobs reports, require sign-in and the report claim. Staff without that claim get "you are not authorized to view this report".

## Branch hours report checks branch access

Lines 380-388

Asked as: branch hours report denied; can't run branch hours; branch hours access; branch report permission

Before the branch hours report runs, Turbo calls requireBranchHoursAccess with the signed-in person and the requested branch. This file does not show the rule, so its result is not stated here.

## Admin stats, attachment audit and currency routes

Lines 390-416

Asked as: currency rates reload; attachment audit orphans; admin stats page; delete orphan attachments

Stats, attachment audit (list, refresh, delete orphans, CSV downloads) and currency routes (list, reload rates, backfill, delete) require sign-in. This file does not show further claim checks.

## Machine secrets management is admin only

Lines 395-399

Asked as: create machine secret; machine secret list; who can manage secrets

Machine secret list and create routes require sign-in. The comment says they are for admins only. This file does not show the admin check.

## Rate sheet management needs the job claim; some actions are admin

Lines 418-432

Asked as: manage rate sheets; delete inactive rate sheet; roll projects to latest revision; rate sheet permission

Rate sheet routes require sign-in. The comment says job claim is required to manage them. Deleting an inactive unused sheet and rolling projects out to the latest revision are admin actions.

## Claim details need the admin claim

Lines 439-445

Asked as: claim details denied; view claim detail; claims endpoint admin

Claims routes require sign-in. The claim detail endpoint requires the admin claim, according to the comment.

## Rate sheet entries are updated with the admin claim

Lines 452-455

Asked as: edit rate sheet entry; update rate entry; rate entry save fails; rate sheet entry permission

Updating a rate sheet entry through PUT /api/rate_sheet_entries/{id} requires sign-in. The comment says it needs the admin claim.
