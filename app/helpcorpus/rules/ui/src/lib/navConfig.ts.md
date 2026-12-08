<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/navConfig.ts","sha256":"e9c5f41d8d3f7ff9692f943beedb825e6da4c859941837df7134e9874b156e0c","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/navConfig.ts

## Menu checks use claims, branch manager status, project requests setting and attention counts

Lines 10-16

Asked as: why is this menu item hidden; menu link not showing; what decides which menu items I see; menu options missing for me

Turbo decides whether a menu link or button shows from four inputs: the user's claims, whether the user is a branch manager (isBranchManager), whether the project requests feature is on (jobRequestsEnabled), and the attention counts (attentionCounts). A check can look only at these inputs.

## Menu entries without a check are visible to everyone

Lines 18-20

Asked as: menu link for everyone; why do I see this link; button shows for all users; menu item with no restriction

A menu link or button that has no canView check is shown to every signed-in user. An entry with a check is shown only when the check passes.

## Project Requests menu needs the feature on

Lines 28-32

Asked as: project requests link missing; can't find project requests menu; project requests not in menu; requests option gone

The Project Requests link shows only while project requests are on, and only to holders of time, job or project_authorization.

## WIP Branch and Division reports depend on claims and branch manager status

Lines 34-35

Asked as: branch WIP report missing; division WIP not showing; can't open WIP report; WIP report link hidden

The WIP Branch and Division links use one shared check (wipReports). It passes the user's claims and whether the user is a branch manager (isBranchManager) to canViewWIPReports. The result of that function is defined in another file.

## Show All UI shows every menu link and button

Lines 61-69

Asked as: show all menu items; see every menu option; display everything toggle; unhide all menu links

When Show All UI is on, the menu shows every section, link and button whatever the user's claims. The server still checks access when the user acts.

## Empty menu sections and empty flyouts are hidden

Lines 70-83

Asked as: menu section disappeared; empty menu folder gone; submenu missing with no items; menu group hidden

Without Show All UI, Turbo hides a section that has no visible links. It also hides a flyout (an item with children) when none of its children is visible.

## Time entries, sheets, shared sheets and time off are open to all

Lines 90-147

Asked as: entries link not showing; time off menu missing; new entry button missing; sheets link gone

Entries, Sheets, Shared with Me and Time Off links show to every user. Entries has a New Entry button, and Amendments has List All Amendments and New Amendment buttons.

## Time sheet approval lists need the approver claim

Lines 103-114

Asked as: pending my approval missing; approved by me not showing; time sheet approvals menu; can't see timesheets to approve

Pending My Approval and Approved By Me for time sheets show only to approvers (the tapr claim).

## Time tracking, work records and amendments menu visibility

Lines 116-131

Asked as: time tracking menu missing; work records link gone; amendments not showing; can't find time tracking

Time Tracking shows to reporters (the report claim) and admins (admin). Work Records shows to reporters and holders of the work_record claim. Amendments shows to holders of tame and reporters (report).

## Purchase order menu visibility

Lines 153-188

Asked as: all active PO link gone; my purchase orders missing; PO pending approval not showing; PO search menu missing

My Purchase Orders, Rejected (Mine) and Search show to everyone. Pending My Approval for POs shows only to approvers (tapr). The All Active link is removed from the menu.

## PO Groups menu follows canViewPOGroups; New PO Group needs super_po

Lines 165-178

Asked as: PO groups link missing; new PO group button; can't create PO group; PO group menu hidden

The PO Groups link shows when canViewPOGroups accepts the user's claims. The New PO Group button shows only to holders of super_po.

## Stale and Expiring PO lists are for payables admins

Lines 189-197

Asked as: stale PO list missing; expiring recurring POs; where is expiring PO list; PO expiry list not showing

The Stale and Expiring (Recurring) PO lists show only to payables admins (the payables_admin claim). Other users see a label on the PO in their own list.

## Expense menu visibility by claim

Lines 203-251

Asked as: expense tracking missing; commit queue not showing; settlement menu missing; uncommit requests link gone

My Expenses and My Reimbursements show to everyone. Pending My Approval and Approved By Me show to approvers (tapr). Tracking shows to reporters (report) and admins (admin). Settlement shows to payables_admin. Commit Queue shows to committers (commit). Uncommit Requests shows to committers and admins.

## Jobs list and Jobs Map are visible to everyone

Lines 257-266

Asked as: jobs map button missing; jobs list not showing; business jobs link gone; can't open jobs map

The Business section's Jobs link (/jobs/list) and its Jobs Map button (/jobs/map) have no check (canView). Every signed-in user sees both, whatever their claims.

## New Project or Proposal button visibility

Lines 267-277

Asked as: new project button missing; can't add proposal; no new proposal button; new project option gone

The New Project or Proposal button shows to procurement (the job claim). It also shows to holders of the time claim, but only while project requests are on.

## Job Reports flyout is for procurement

Lines 280-292

Asked as: job reports menu missing; unused active jobs report; stale jobs menu gone; latest jobs report not showing

The Job Reports flyout lists Unused Active Jobs, Stale Jobs, No Invoicing Profile and Latest Jobs. Each shows only to procurement (job).

## WIP menu visibility

Lines 293-302

Asked as: my WIP link missing; WIP menu hidden; branch WIP missing; WIP options not showing

My WIP shows to everyone. The Branch and Division WIP reports show when canViewWIPReports accepts the user's claims and branch manager status.

## Project Requests link visibility

Lines 303-308

Asked as: project requests tab hidden; requests menu gone; why no project requests; project requests option missing

The Project Requests link shows only while the feature is on, and only to holders of time, job or project_authorization.

## Division Proposals link shows to everyone

Lines 309-311

Asked as: division proposals count; proposals link badge number; division proposals missing; why proposals number is wrong

Every signed-in user sees the Division Proposals link. The count on it is the open proposals that the user can decide.

## Request Approvals needs feature and project_authorization

Lines 312-317

Asked as: request approvals missing; approve requests menu; can't see approvals link; request approval option gone

Request Approvals shows only while project requests are on, and only to holders of project_authorization.

## Job Create Queue follows canViewJobCreateQueue

Lines 318-324

Asked as: job create queue missing; create queue link gone; job queue not showing; can't open create queue

Job Create Queue shows when canViewJobCreateQueue accepts the user's claims, the project requests setting and the attention counts.

## Value Approvals and Abandoned Requests menu claims

Lines 325-336

Asked as: value approvals link missing; abandoned requests menu; value approval not showing; abandoned requests gone

Value Approvals shows to holders of project_authorization. Abandoned Requests shows only to admins (admin).

## Rate Sheets menu visibility

Lines 337-347

Asked as: rate sheets menu missing; can't see rate sheets; rate sheet link hidden; rate sheets not showing

Rate Sheets shows to holders of job, admin or rate_sheet_revise. It also shows to holders of time or project_authorization, but only while project requests are on.

## Clients and Vendors menu and add buttons

Lines 348-373

Asked as: new client button missing; new vendor button gone; clients link not showing; can't add vendor

The Clients and Vendors links show to everyone. The New Client button shows only to procurement (job). The New Vendor button shows only to payables_admin.

## Invoices link follows canViewInvoices

Lines 374-379

Asked as: invoices menu missing; can't find invoices; invoices link gone; invoices not showing

The Invoices link shows when canViewInvoices accepts the user's claims.

## Absorb menu visibility

Lines 380-390

Asked as: absorb actions missing; absorb proposals link; absorb menu hidden; can't see absorb

Absorb Actions shows only to holders of absorb. Absorb Proposals shows to everyone.

## PO Approvers link follows canViewPOApprovers

Lines 391-396

Asked as: PO approvers link missing; approvers menu for POs; can't find PO approvers; PO approver option gone

The PO Approvers link shows when canViewPOApprovers accepts the user's claims.

## Project Approvers link needs only the feature on

Lines 397-402

Asked as: project approvers link; project approvers not showing; approvers menu missing; project approver option gone

The Project Approvers link shows to every user while project requests are on, and to nobody while they are off.

## Admin Profiles link claims

Lines 403-408

Asked as: admin profiles missing; profiles menu gone; HR profiles link; can't open admin profiles

Admin Profiles shows to holders of admin, hr, time_off_manager or it.

## Computers link and its buttons follow canViewComputers

Lines 409-433

Asked as: computers menu missing; retired computers button; logins button missing; computers link gone

The Computers link shows when canViewComputers accepts the user's claims. It carries buttons for Retired Computers, Logins and Raw Logins, which have no check of their own.

## Claims link shows to everyone; App Config and UI Components for admins

Lines 434-436

Asked as: claims menu missing; app config link gone; UI components not showing; where is claims link

The Claims link shows to every user. App Config and UI Components show only to admins (admin).

## Reports menu visibility

Lines 439-483

Asked as: payroll report missing; KPI report link; branch hours menu gone; payables spreadsheet not showing

Payroll, Weekly, Time Off, Payables Spreadsheet, Branch Mismatches CSV and Active Jobs CSV show only to reporters (report). Branch Hours shows when canViewBranchHours accepts the user's claims and branch manager status. KPI shows to holders of kpi.

## Settings menu is for admins

Lines 486-505

Asked as: settings menu missing; currencies link gone; time types not showing; divisions menu hidden

Currencies, Time Types, Divisions, Machine Secrets and Attachment Audit show only to admins (admin).
