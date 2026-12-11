<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/routes.go","sha256":"c92b18d36801ef725635c33996b494d9275c27ab9ec9490c328627e96c98a558","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/routes.go

## Expenses, purchase orders and vendors blocked when expenses editing is off

Lines 14-31

Asked as: editing turned off; can't edit expenses; expenses feature flag off; purchase order action blocked; expenses editing disabled error

When the expenses editing feature flag is off, Turbo refuses actions on expenses, purchase orders and vendors with the message from ErrExpensesEditingDisabled. Other collections skip this check. The check is applied here to the purchase order approve, reject, cancel, close, make cumulative, revise and group create/preview routes.

## Time editing refused when time feature flag is off

Lines 33-43

Asked as: can't edit timesheets; time editing locked; time changes blocked; time feature flag off; timesheet edits not allowed

When the time editing feature flag is off, Turbo refuses with the message from ErrTimeEditingDisabled. This helper is defined here but is not applied to any route in this file.

## Reports need the report claim

Lines 45-54

Asked as: can't open reports; report access denied; not authorized to view this report; no permission for payroll report; reports locked for me

A person without the report claim cannot use any /api/reports report (payroll, weekly time, expense, receipts, payables spreadsheet, branch mismatches, active jobs). Turbo refuses with "you are not authorized to view this report".

## KPI reports need the KPI claim

Lines 56-65

Asked as: KPI report not allowed; can't see KPI reports; KPI access denied; no KPI permission; KPI reports blocked

A person without the kpi claim cannot view KPI reports such as the employee branch hours report. Turbo refuses with "you are not authorized to view KPI reports".

## Turbo refuses to start with invalid expenditure kinds config

Lines 88-91

Asked as: server won't start; expenditure kinds config error; turbo fails to boot; startup validation failed; config check stops server

When Turbo starts serving, it validates the expenditure kinds configuration. If the check fails, the server does not start.

## Version endpoint is public

Lines 93-105

Asked as: api version without login; app version endpoint; what version is turbo; build number check; git commit of build

Anyone can read /api/version without signing in. It returns the app name, version, build, full version, git commit, git branch and build time.

## Most Turbo API routes require sign-in

Lines 107-139

Asked as: api needs login; unauthorized api call; not signed in api; api returns 401; api access without sign in

Time sheet, expense, purchase order, client, vendor, job, report, rate sheet, claim, currency and other routes require a signed-in user. The legacy export routes and radiator routes are exceptions: they use machine secrets instead of user sign-in.

## Time sheet actions available

Lines 109-117

Asked as: bundle my timesheet; unbundle timesheet; recall a timesheet; copy timesheet to next week; commit or uncommit timesheet

Signed-in users can bundle a time sheet for a week, unbundle (recall) it, copy its entries to next week, approve, reject, commit and uncommit it. Commit and uncommit are exposed on the time sheet and time amendment routes (time amendments can only be committed here).

## Legacy export uses machine secrets

Lines 133-136

Asked as: legacy export without login; export api secret; export with machine secret; legacy export no sign in; export authentication failing

The legacy export of time sheets, jobs and expenses does not need a user sign-in. It uses custom authentication with machine secrets.

## Expense workflow actions available

Lines 157-172

Asked as: submit my expense; recall expense; copy expense to tomorrow; request expense uncommit; settle or clear expense; missing attachment hash

An expense can be created, updated, submitted, recalled, copied to tomorrow, approved, rejected, committed and uncommitted. A person can also request an uncommit, settle or clear the settlement of an expense, and audit, replace or mark missing its attachment hash.

## Expense tracking and commit queue routes

Lines 173-182

Asked as: expense commit queue; unsettled expenses list; expense tracking counts; settled expenses list; who can settle expenses

Signed-in users reach the expense tracking counts, the org-wide expense commit queue, the unsettled and settled expense lists, and the tracking list by committed week ending. Settling an expense (settle) and clearing its settlement (clear_settlement) are separate actions. This file shows no claim check for them, so the handlers decide who may use them.

## Expense reimbursements by pay period

Lines 183-185

Asked as: expenses repaid on payroll; my reimbursements; expenses by pay period; pay period ending expenses; expenses paid per payroll

A signed-in user can list their own expenses repaid on payroll, grouped by pay period, and open one pay period by its ending date (payPeriodEnding). The routes need sign-in only.

## Expense uncommit request routes

Lines 187-193

Asked as: uncommit requests list; approve uncommit in bulk; decline uncommit request; cancel uncommit request; uncommit reasons

Signed-in users can list expense uncommit requests and the uncommit reasons. They can also approve requests in bulk, decline one request, or cancel one request. These routes need sign-in only. The handlers decide who may approve, decline or cancel.

## Absorb proposals open to everyone, review by absorb holders

Lines 195-203

Asked as: propose duplicate merge; withdraw absorb proposal; decline absorb proposal; suggest merging duplicates; who reviews absorb proposals

Any signed-in person can propose an absorb of duplicates. Staff with absorb access review proposals: they decline them, while the proposer can withdraw. Absorb of clients, contacts, vendors and rate sheets, and undoing an absorb, have their own routes.

## Absorb suggestions and absorb history routes

Lines 205-217

Asked as: probable duplicate clients; dismiss duplicate suggestion; absorb history; absorb retention days; duplicate vendor suggestions

Absorb suggestions (probable duplicate clients and vendors) are listed per collection and can be dismissed. They are meant for absorb holders. Absorb history lists committed absorbs and is kept for ABSORB_HISTORY_RETENTION_DAYS. The routes need sign-in, and the handlers check the absorb access.

## Time amendment commit route

Lines 219-221

Asked as: commit time amendment; amendment commit; approve time amendment; commit an amendment

A time amendment is committed through its own commit action for signed-in users. It uses the same commit handler as time sheets and expenses.

## Time entry, user defaults and navigation badge routes

Lines 223-235

Asked as: download my time csv; copy time entry tomorrow; my user defaults; navigation badges; export my time entries

Signed-in users can copy a time entry to tomorrow and download their own time entries as CSV. They can read their user defaults and their navigation badges.

## Admin profile routes

Lines 237-247

Asked as: admin profile save; toggle identity active; clear authorized provider; identity list admin; save profile with claims

Signed-in users reach the admin profile routes: the identity list, the active toggle targets, save with claims, limited save, set active, identity read and save, and clearing an authorized provider. The handlers decide who may use each one.

## Purchase order read routes

Lines 249-262

Asked as: list pending purchase orders; search purchase orders; PO close blockers; approval limits list; see PO expenses

Signed-in users can list pending and visible purchase orders, search them, and see a PO's expenses and close blockers. They can list approvers, second approvers, approval limits and PO groups. Reading does not need expenses editing to be on.

## Purchase order changes need expenses editing on

Lines 264-285

Asked as: approve purchase order; close a PO; revise purchase order; make PO cumulative; create PO group

The purchase order approve, reject, cancel, close, make-cumulative, revise, group preview and group create actions require a signed-in user and the expenses editing flag to be on. Reading purchase orders (pending, visible, search, groups) does not use this flag check. The legacy purchase order routes do not use this flag check either.

## Legacy purchase order routes skip the editing flag

Lines 282-286

Asked as: legacy purchase order edit; create legacy PO; update legacy PO; old PO form; legacy PO ignores editing flag

A signed-in user can open a legacy PO for edit, create one and update one. The expenses editing check from lines 264-272 does not guard these routes. This file shows no other check.

## Client routes

Lines 288-299

Asked as: list clients; client notes; replace invoicing profile; absorb clients; contact usage check

Signed-in users can list clients, read notes, time divisions and rate sheets, and check the usage of a contact or invoicing profile. They can replace an invoicing profile, absorb clients and undo an absorb. The handlers decide who may do each.

## Client contact absorb routes

Lines 301-304

Asked as: merge client contacts; absorb a contact; undo contact merge; contact absorb access

A signed-in user can absorb client contacts into a target and undo an absorb. The handlers check the absorb access.

## Vendor routes

Lines 306-313

Asked as: change vendor currency; vendor default currency; absorb vendors; merge vendors; undo vendor merge

Signed-in users can list vendors, set a vendor's default currency, absorb vendors and undo an absorb. These vendor routes do not use the expenses editing check from this file.

## Job routes

Lines 318-353

Asked as: create a job; job WIP details; close a job; adopt subjobs; change job client

Signed-in users reach the job routes: create, upsert, details, notes, time, staff, division, expense and PO summaries, WIP, rate sheets, set status, set number, change client, adopt subjobs, close and validate proposal. This file checks only sign-in, so the handlers decide who may do each.

## WIP reports by mode

Lines 355-359

Asked as: WIP report my jobs; WIP by branch; WIP by division; WIP report modes

Signed-in users can open the WIP report in three modes: my, branch and division.

## Report routes need report claim

Lines 361-380

Asked as: payables spreadsheet access; receipts report permission; active jobs report access; reports route forbidden; branch mismatch report access

Every route under /api/reports needs the report claim. This includes payroll, weekly time and expense reports, receipts, payables spreadsheets, branch mismatches and active jobs. Without the claim Turbo refuses with "you are not authorized to view this report".

## Employee branch hours KPI report

Lines 382-390

Asked as: employee branch hours report; branch hours KPI; employee hours by branch; KPI reports path

The employee branch hours report is under /api/kpi/reports. It needs the KPI claim. Without it Turbo refuses with "you are not authorized to view KPI reports".

## Branch hours report has its own access check

Lines 392-400

Asked as: branch hours access denied; can't see branch hours; branch query parameter; branch hours permission

The branch hours report requires sign-in and passes the requested branch (the "branch" query parameter) to requireBranchHoursAccess before it runs. The rule for who passes is in another file.

## Machine secrets and stats routes

Lines 407-411

Asked as: list machine secrets; create machine secret; machine secret admin only; stats routes access

Machine secrets can be listed and created through /api/machine_secrets, which the comment says is for admins only. The check itself is not in this file.

## Attachment audit routes

Lines 413-420

Asked as: attachment audit; delete orphan attachments; missing attachments csv; refresh attachment audit; orphaned attachments report

Signed-in users reach the attachment audit routes: list targets, view a run, refresh, delete orphans, and download the missing and orphaned CSV reports. The handlers decide who may use them.

## Currency routes

Lines 422-428

Asked as: reload exchange rates; currency backfill; delete a currency; currency init status; list currencies

Signed-in users can list currencies, see the init status, reload rates, start a backfill and delete a currency. The handlers decide who may do each.

## Rate sheet routes and who may use them

Lines 430-449

Asked as: rate sheet rollout; delete rate sheet; activate rate sheet; compare rate sheets; who can roll out rates

Rate sheet routes cover create, compare, activate, deactivate, rename, rollout, delete and absorb. The comments say a job claim is required, delete is for admins on an inactive sheet that nothing uses, and rollout is for admins. The checks themselves are in other files.

## Claims management routes

Lines 451-457

Asked as: bulk assign claim; list assignable users; claim detail admin; give someone a claim; list claims

Signed-in users can list claims, list assignable users, and bulk assign a claim. The comment says the claim detail route needs the admin claim.

## Work record routes

Lines 459-462

Asked as: list work records; open work record; work record by ID; find work record

Signed-in users can list work records and open one by its work record ID.

## Rate sheet entry update needs admin claim

Lines 464-467

Asked as: edit rate sheet entry; update rate entry; change a rate sheet rate; rate entry admin only

Updating a rate sheet entry is a PUT route for signed-in users. A comment says it needs the admin claim. The handler enforces this.
