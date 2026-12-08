<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/routes.go","sha256":"03cc2c17c6a42b35a76d8c5dc4ee30d24930c35a1e75dae9a82402edb7c6a2b4","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/routes.go

## Expenses, purchase orders and vendors need the expenses editing flag

Lines 14-31

Asked as: can't edit expense; purchase order locked; vendor edits not allowed; expense changes blocked; expenses editing off

When the expenses editing feature flag is off, Turbo refuses changes to expenses, purchase orders and vendors with the message from ErrExpensesEditingDisabled. Other collections are not checked by this helper. The PO approve, reject, cancel, close, make-cumulative and revise routes, and the PO group preview and create routes, all run this check.

## Time editing is refused when the time flag is off

Lines 33-43

Asked as: can't edit timesheet; time changes blocked; timesheet locked; time editing turned off; time edits refused

When the time editing feature flag is off, Turbo refuses the action with the message from ErrTimeEditingDisabled (requireTimeEditing).

## Reports need the report claim

Lines 45-54

Asked as: can't open payroll report; not authorized to view report; report access denied; missing report permission; receipts report blocked

Only a person with the report claim can use the /api/reports routes (payroll, weekly and receipts reports, payables spreadsheets, branch mismatches, active jobs). Anyone else gets the message "you are not authorized to view this report".

## KPI reports need the kpi claim

Lines 56-65

Asked as: KPI report access denied; can't see KPI reports; KPI permission missing; employee hours KPI blocked; KPI not authorized

Only a person with the kpi claim can use the /api/kpi/reports routes, such as employee branch hours. Anyone else gets the message "you are not authorized to view KPI reports".

## Turbo checks the expenditure kinds config at startup

Lines 88-91

Asked as: server won't start; server fails to start; expenditure kinds config error; startup config invalid; server crashes on boot

When the server starts, Turbo validates the expenditure kinds configuration. If it is invalid, the server does not start.

## Version endpoint is public

Lines 93-105

Asked as: app version number; what version is turbo; build number; git commit id; which build is running

The /api/version endpoint needs no sign-in. It returns the app name, version, build, full version, git commit, short commit, git branch and build time.

## Most API routes require a signed-in user

Lines 107-136

Asked as: API says unauthorized; need to log in to API; API access without login; not signed in error; API returns 401

The time sheet, expense, purchase order, job, client, vendor, report and other route groups require a signed-in user from the users collection. Legacy export routes and radiator routes use machine secrets instead.

## Time sheet routes require sign-in; tallies use different roles

Lines 107-123

Asked as: bundle timesheets; approve timesheets; timesheet tally counts; copy timesheets next week; commit timesheet

All time sheet routes need a signed-in user. The routes cover bundle, unbundle, copy to next week, approve, reject, commit and uncommit. The tallies are counted by role: own sheets (uid), pending for an approver, approved for an approver, and shared for a reviewer.

## Time tracking routes are for report holders

Lines 124-131

Asked as: missing timesheets list; ignored timesheets; not expected list; time tracking counts; weekly tracking list

The tracking counts, weekly tracking list, missing, ignored and not-expected lists, and the missing-timesheet exception routes sit in the time sheet group. Their comment says they are for report holders. This file only requires a signed-in user on them. The report check, if any, happens in the handlers in other files.

## Legacy export routes use machine secrets, not user sign-in

Lines 133-136

Asked as: legacy export api key; export routes secret; export auth failing; machine secret for export; export without login

The legacy export routes for time sheets, jobs and expenses are outside the signed-in user group. They use custom authentication through machine_secrets.

## Radiator and computer routes are bound elsewhere

Lines 138-143

Asked as: radiator login report; assign computer; retire computer; computer list access; un-retire computer

Radiator login report routes use machine secrets with the radiator role. Computer routes (list, details, assign, retire, un-retire) need the computers or admin claim. The checks are in other files.

## Expense routes require sign-in; no flag check here

Lines 145-176

Asked as: expense api not signed in; submit expense; expense reimbursement route; expense attachments access; settle expense

All expense routes need a signed-in user. They include create, update, submit, recall, copy, approve, reject, commit, uncommit, attachments, settle and reimbursements. This file does not apply the expenses editing flag to them.

## Expense uncommit requests have their own routes

Lines 156-184

Asked as: request uncommit expense; uncommit request approval; decline uncommit request; cancel uncommit request; bulk approve uncommit

An uncommit request on an expense is created at /api/expenses/{id}/uncommit_requests. Requests are listed, approved in bulk, declined or cancelled through /api/expense_uncommit_requests. A signed-in user is required.

## Absorb routes exist for several record types

Lines 186-208

Asked as: absorb client; absorb vendor; undo absorb; absorb rate sheet; merge client records

Absorb and undo-absorb routes exist for clients, client contacts, vendors and rate sheets. Anyone signed in can propose an absorb, and the review and approve actions are for absorb holders. Rate sheet absorb is for an admin, or for absorb with rate_sheet_revise.

## Absorb proposals: anyone proposes, absorb holders review

Lines 186-194

Asked as: propose absorb; withdraw absorb proposal; decline absorb proposal; list absorb proposals; delete absorb proposal

Any signed-in user can list, create, view, delete, withdraw or decline absorb proposals through these routes. Their comment says anyone proposes and absorb holders review. The handlers in other files decide who may do what.

## Absorb suggestions and history are for absorb holders

Lines 196-208

Asked as: absorb suggestions; dismiss absorb suggestion; absorb history; who absorbed client; committed absorbs log

Absorb suggestions for clients and vendors can be listed and dismissed. Absorb history lists committed absorbs, with who absorbed and who committed, kept for ABSORB_HISTORY_RETENTION_DAYS. Both need a signed-in user. The comments say they are for absorb holders.

## Time amendments can be committed through the API

Lines 210-212

Asked as: commit time amendment; amendment commit API; post amendment commit; time amendment not committing; commit amendment

A signed-in user can post a commit for a time amendment. The commit check is in the handler.

## Time entry copy and CSV routes

Lines 214-218

Asked as: copy time entry tomorrow; download my time CSV; export my timesheet CSV; duplicate time entry; my entries as CSV

A signed-in user can copy a time entry to tomorrow and download their own time entries as CSV (/mine/csv).

## User defaults, nav badges and admin profile routes

Lines 220-238

Asked as: my defaults; nav badge counts; save user claims; clear authorized provider; admin profile save

Signed-in users can get their defaults and nav badges. Admin profile routes include save with claims, limited save, active toggle, identity and clearing an authorized provider. Their checks are in handlers.

## Purchase order changes need the expenses editing flag

Lines 240-272

Asked as: can't approve purchase order; PO changes blocked; cancel purchase order locked; revise PO refused; close PO not allowed

Approve, reject, cancel, close, make cumulative, revise and the purchase order group routes check the expenses editing flag first. When the flag is off, Turbo refuses with the message of ErrExpensesEditingDisabled. A signed-in user is required as well. The read-only purchase order routes (pending, visible, search, approvers, groups list) do not make this check.

## Legacy purchase order and invoice routes

Lines 274-285

Asked as: legacy purchase order edit; issue invoice API; invoice lines billable items; legacy PO create; invoice billable items

Legacy purchase order routes (edit view, create, update) need only sign-in and are not covered by the expenses editing flag middleware in this file. Invoices can be issued, with lines and billable items read, via /api/invoices.

## Client and vendor routes

Lines 287-312

Asked as: client rate sheets; client invoicing profile; vendor default currency; pin vendor currency; client time divisions

Clients routes cover list, notes, time divisions, rate sheets, usage of contacts and invoicing profiles, and replacing an invoicing profile. Vendor routes cover list and pinning the default currency. All need sign-in; the vendor routes are not behind the expenses editing flag here.

## Absorb and undo-absorb exist for clients, contacts, vendors and rate sheets

Lines 297-312

Asked as: absorb contact; undo client absorb; rate sheet absorb admin; absorb with rate_sheet_revise; absorb client contact

Absorb and undo absorb routes exist for clients, client contacts, vendors and rate sheets. Rate sheet absorb is for admin, or absorb with rate_sheet_revise, per the comment.

## Job routes

Lines 314-352

Asked as: job WIP summary; adopt subjobs; close job; job proposal validate; job staff summary

Job routes need sign-in and cover create, upsert, details, time, staff, division, expense and PO summaries, WIP, rate sheet periods, set status, set number, change client, adopt subjobs, close and validate proposal. The checks are in the handlers.

## WIP report modes

Lines 354-358

Asked as: WIP report by branch; WIP by division; my WIP report; work in progress report; WIP report modes

The WIP report has three modes: my, branch and division, each at /api/wip/{mode}. Sign-in is required.

## Report routes need the report claim

Lines 360-379

Asked as: payroll report denied; receipts report access; payables spreadsheet permission; branch mismatches report; active jobs report blocked

Every /api/reports route requires the report claim. Without it Turbo refuses with 'you are not authorized to view this report'. The routes include payroll and weekly time, expense and receipts reports, payables spreadsheets, branch mismatches and active jobs.

## KPI report route needs the kpi claim

Lines 381-389

Asked as: employee branch hours KPI; branch hours KPI denied; KPI report permission; KPI hours report access

The employee branch hours KPI report needs the kpi claim. Without it Turbo refuses with 'you are not authorized to view KPI reports'.

## Branch hours report has its own access check

Lines 391-399

Asked as: branch hours access; branch hours report denied; can't see branch hours; branch hours check failed

The /api/branch_hours route checks access with requireBranchHoursAccess, using the branch query parameter. The rule for who passes is in another file.

## Stats, attachment audit and currency routes

Lines 401-427

Asked as: attachment audit orphans; reload exchange rates; currency backfill; stats route access; orphaned attachments CSV

Stats, attachment audit (targets, refresh, delete orphans, missing and orphaned CSV) and currency routes (list, init status, reload rates, backfill, delete) need sign-in here. Claim checks are in handlers.

## Machine secrets and several admin routes are restricted by claim

Lines 406-466

Asked as: machine secrets admin; rate sheet delete admin; claim details admin; rate sheet rollout admin; admin only routes

The machine secrets routes are described as admin only. Rate sheet delete and rollout are for an admin. Claim details need the admin claim. Rate sheet entry updates need the admin claim. This file only registers the routes, and the handlers do the checks.

## Rate sheet routes by claim

Lines 429-448

Asked as: manage rate sheets; delete inactive rate sheet; rollout rate sheet latest; job claim rate sheet; rate sheet permission

Rate sheet routes need sign-in. The comments say the job claim is required to manage them. Delete (inactive and unused sheets only) and rollout to the latest revision are for admin.

## Claims and work record routes

Lines 450-466

Asked as: list claims; claim details admin; bulk assign claim; work record lookup; update rate sheet entry

Claims can be listed. The claim detail endpoint requires the admin claim, per the comment. Bulk assignment of a claim and work record lookups need sign-in. Rate sheet entry updates need the admin claim, per the comment.
