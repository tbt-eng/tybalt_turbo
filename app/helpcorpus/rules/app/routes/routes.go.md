<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/routes.go","sha256":"3c196d32c752fe40745dc4d8ee26f6ef622dc4544cb2f1fc5935c374807d1a17","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/routes.go

## Expenses, POs and vendors blocked when expenses editing is off

Lines 14-31

Asked as: can't edit expenses; expenses locked; purchase orders read only; vendor changes not saving

When the expenses editing feature flag is off, Turbo refuses requests on expenses, purchase orders and vendors. The refusal uses the message in ErrExpensesEditingDisabled. Other collections are not affected by this flag.

## Time editing refused when the time feature flag is off

Lines 33-43

Asked as: can't change timesheet; time entries locked; timesheet edits blocked; time editing disabled

When the time editing feature flag is off, Turbo refuses with the message in ErrTimeEditingDisabled. The check helper is requireTimeEditing. This file does not show which routes call it.

## Report access needs the report claim

Lines 45-54

Asked as: payroll report denied; report access denied; no permission for reports; can't open report

A person without the report claim gets the message "you are not authorized to view this report". Every route under /api/reports (payroll, weekly, receipts, payables spreadsheets, branch mismatches, active jobs) passes this check.

## KPI reports need the kpi claim

Lines 56-65

Asked as: KPI report won't open; can't see KPI numbers; KPI access denied; KPI dashboard forbidden

A person without the kpi claim gets the message "you are not authorized to view KPI reports". This applies to the KPI reports route, for example employee branch hours.

## Computer, approver limit and help routes

Lines 84-148

Asked as: can't see computers list; approver limit not set; help chat not loading; assign computer forbidden

Computer routes (list, details, assign, retire, un-retire) need the computers or admin claim. HR sets PO approver and project approval limits through the approver limit routes. Those limits give or take the po_approver and project_authorization claims. The help chat is served at /api/help.

## Turbo checks expenditure kinds configuration at startup

Lines 89-91

Asked as: server won't start; expenditure kinds error; startup config failed; app fails to boot

When the server starts, Turbo validates the expenditure kinds configuration. If it is invalid, startup fails with that error.

## Version endpoint is public

Lines 93-105

Asked as: app version number; which build is running; git commit version; what version is this

The /api/version endpoint needs no sign-in. It returns the app name, version, build, git commit, git branch and build time.

## Most routes require a signed-in user

Lines 107-131

Asked as: logged out error; api says unauthorized; need to log in; session required error

Time sheet, expense, PO, client, vendor, job, report, rate sheet, claim and other API groups require a signed-in user. Rate sheets and claims details need further claims, which their handlers check in other files.

## Legacy export and radiator routes use machine secrets

Lines 133-139

Asked as: export script 401; radiator dashboard no login; machine secret export; legacy export failing

Legacy export routes for time sheets, jobs and expenses do not use normal sign-in. They authenticate with machine secrets. The radiator login reports also use machine secrets with the radiator role.

## Expense routes need a signed-in user

Lines 150-182

Asked as: can't submit expense; expense recall not working; expense login required; approve expense fails

All expense routes under /api/expenses require a signed-in user (users collection). The routes cover create, update, submit, recall, approve, reject, commit, uncommit, copy, settle and tracking. The routes shown here do not check the expenses editing flag. Each handler does its own permission checks.

## Expense uncommit request routes need sign-in

Lines 184-190

Asked as: uncommit request list; cancel uncommit request; decline uncommit; uncommit reasons

The routes under /api/expense_uncommit_requests require a signed-in user. They list requests and reasons, approve requests, and decline or cancel one request by id. Each handler decides who may do each action.

## Absorb proposal, suggestion and history routes need sign-in

Lines 192-214

Asked as: propose an absorb; duplicate clients suggestions; absorb history retention; review absorb proposal

The absorb proposal, absorb suggestion and absorb history routes require a signed-in user. The comments say anyone can propose an absorb and absorb holders review proposals. Suggestions of probable duplicate clients and vendors are for absorb holders. Absorb history keeps committed absorbs for ABSORB_HISTORY_RETENTION_DAYS.

## Time amendment commit route

Lines 216-218

Asked as: commit time amendment; approve timesheet change; time amendment won't commit; commit amended hours

A signed-in user can call the commit route for a time amendment, which uses the shared commit handler for time_amendments. The handler decides who may commit.

## Admin profile routes require sign-in

Lines 234-244

Asked as: change user claims; deactivate user account; clear authorized provider; edit admin profile

The admin profile routes, covering identity, active toggle, save with claims, limited save and clearing an authorized provider, require a signed-in user. Handlers decide who may do each.

## Purchase order read routes are not gated by expenses editing

Lines 246-259

Asked as: pending purchase orders list; PO search not working; view approval limits; PO groups list

The purchase order read routes (pending, visible, search, approvers, approval limits, groups, close blockers) need only a signed-in user. They do not check the expenses editing flag. The legacy purchase order routes (edit, create, update) also need only sign-in at the route level.

## Purchase order approve, reject, cancel, close, convert, revise and group changes need expenses editing

Lines 261-283

Asked as: can't approve PO; reject purchase order fails; close PO blocked; revise PO not saving

The PO mutation routes (approve, reject, cancel, close, make cumulative, revise, preview group, create group) require sign-in. They also require expenses editing to be enabled. Read-only PO routes, such as pending, visible, search and groups, and the legacy PO routes do not go through this flag check here.

## Legacy purchase order routes skip the editing flag

Lines 279-283

Asked as: legacy PO edit; old purchase order form; create legacy PO; legacy PO update

The legacy purchase order routes under /api/purchase_orders/legacy (edit view, create, update) require sign-in but do not use the expenses editing middleware. Turbo does not check the expenses editing flag at the route level for them.

## Client, vendor and job routes require sign-in

Lines 285-350

Asked as: rate sheet management access; can't edit client; job list error; vendor record not loading

Routes for clients, vendors, jobs, rate sheets, claims, work records and rate sheet entries require a signed-in user. The comments say rate sheet management needs the job claim, and the claim detail and rate sheet entry update need the admin claim. Handlers enforce those claims.

## Absorb routes exist for clients, contacts, vendors and rate sheets

Lines 295-310

Asked as: merge duplicate client; undo merge vendor; absorb client contact; undo absorb rate sheet

An absorb route and an undo-absorb route exist for clients, client contacts, vendors and rate sheets. Each absorb route takes a record id, and each undo route takes none. The comment says rate sheet absorb is for an admin, or for absorb together with rate_sheet_revise.

## WIP reports require sign-in with three modes

Lines 352-356

Asked as: work in progress report; WIP my hours; WIP branch view; WIP division report

The WIP report is available at /api/wip/my, /api/wip/branch and /api/wip/division to a signed-in user.

## Report routes need sign-in and the report claim

Lines 358-377

Asked as: payroll report access; receipts report denied; weekly time report; active jobs report forbidden

Every route under /api/reports requires sign-in and the report claim. This covers payroll, weekly time and expense, receipts, payables spreadsheets, branch mismatches and active jobs. Without the claim Turbo says "you are not authorized to view this report".

## KPI report route requires the kpi claim

Lines 379-387

Asked as: employee branch hours KPI; KPI report denied; branch hours KPI access

The employee branch hours KPI report under /api/kpi/reports needs sign-in and the kpi claim. Without the claim Turbo says "you are not authorized to view KPI reports".

## Branch hours report checks access for the requested branch

Lines 389-397

Asked as: branch hours report forbidden; branch access denied; wrong branch hours; can't see this branch

The branch hours route checks the person's access for the branch in the branch query parameter before it runs. The rule itself is in requireBranchHoursAccess, in another file.

## Attachment audit, currency and stats routes

Lines 399-425

Asked as: orphaned attachments; currency rates reload; missing attachments CSV; attachment audit refresh

The attachment audit routes (targets, refresh, delete orphans, missing and orphaned CSV) and the currency routes (list, init status, reload rates, backfill, delete) require sign-in. The stats route does too. Handlers decide who may do each.

## Machine secrets and stats routes require sign-in

Lines 404-408

Asked as: create machine secret; API key list; new machine secret; stats page access

The machine secrets list and create routes are marked admin only. They require sign-in here. The admin check is in the handlers, which are not in this file.

## Rate sheet routes need a signed-in user

Lines 427-446

Asked as: create rate sheet; absorb duplicate rate sheets; rate sheet rollout; delete rate sheet

Turbo's rate sheet routes (/api/rate_sheets) need a signed-in user: create, compare, activate, deactivate, delete, rename, former names, jobs, rollout, duplicates, absorb candidates, absorb and undo absorb. The comments say that creating needs the job claim, deleting an inactive unused sheet needs admin, and moving projects to the latest revision (rollout) needs admin. The comments also say that absorbing duplicate rate sheets needs admin, or absorb with rate_sheet_revise. This file does not check those claims itself; the handlers do.

## Claims routes need a signed-in user

Lines 448-454

Asked as: claims list; bulk assign claims; assign claim to users; claim details forbidden

Turbo's claims routes (/api/claims) need a signed-in user: the claims list, assignable users, bulk assign and claim details. The comment says that the claim detail endpoint requires the admin claim. This file does not check that claim itself; the handler does.

## Work record routes need a signed-in user

Lines 456-459

Asked as: work record details; list work records; work records not loading

Turbo's work record routes (/api/work_records) need a signed-in user. They list work records and show the details of one work record.

## Rate sheet entry update needs a signed-in user

Lines 461-464

Asked as: edit rate sheet entry; update rate entry; change rate sheet rate; rate entry save fails

Turbo's route to update a rate sheet entry (PUT /api/rate_sheet_entries/{id}) needs a signed-in user. The comment says that it requires the admin claim. This file does not check that claim itself; the handler does.
