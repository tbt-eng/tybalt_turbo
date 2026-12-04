<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/navConfig.ts","sha256":"31946753a0d884e2cf866423db47d71406e2445419913ac9ffe7d16ec6f566cf","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/navConfig.ts

## Menu entries without a check are shown to everyone

Lines 17-83

Asked as: link visible to everyone; menu item shows for all users; why can everyone see this; hidden section still empty

Without Show All UI, Turbo shows a menu link or button that has no canView check to every signed-in user. Turbo hides a section that has no visible items. Turbo also hides a flyout whose links are all hidden.

## Show All UI shows every menu entry

Lines 60-68

Asked as: show every menu item; reveal all menu options; see the whole menu; menu options missing for me

With Show All UI on, Turbo shows every section, link and button in the menu, whatever the person's claims. The server still checks access when the person uses them.

## Entries link and New Entry button show to everyone

Lines 86-100

Asked as: anyone can add time entry; entries link for all users; log hours button for everyone; everyone sees time entries

The Entries link (/time/entries/list) in the Time Management section has no view check. The New Entry button (/time/entries/add) beside it has none either. Every signed-in user sees both.

## Time sheet approval lists need the approver claim

Lines 101-114

Asked as: who sees timesheet approvals; can't see sheets to approve; approver menu missing; timesheet approval links gone

Only a person with the time sheet approver claim (tapr) sees Pending My Approval and Approved By Me under Time Management. Everyone sees Entries, Sheets, Shared with Me and Time Off.

## Time tracking and work records menu access

Lines 115-126

Asked as: time tracking menu missing; work records not showing; can't find work records; tracking link not visible

Tracking under Time Management shows to holders of the report or admin claim. Work Records shows to holders of the report or work_record claim.

## Amendments menu needs tame or report claim

Lines 127-145

Asked as: amendments menu missing; can't see amendments; new amendment button gone; amendment links hidden

The Amendments link and its buttons (List All Amendments, New Amendment) show to holders of the tame or report claim. Nobody else sees them.

## Purchase order menu entries for everyone

Lines 152-187

Asked as: my purchase orders menu; where is the new PO button; PO pending approval missing; rejected POs not visible

Everyone sees My Purchase Orders (with the New PO button), Rejected (Mine) and Search. Pending My Approval for purchase orders shows only to holders of the approver claim (tapr).

## PO Groups menu and New PO Group button

Lines 164-177

Asked as: PO groups link missing; can't create PO group; new group button not showing; PO group menu hidden

The PO Groups link shows when canViewPOGroups accepts the person's claims. The New PO Group button shows only to holders of the super_po claim.

## Stale and Expiring PO lists are for payables staff

Lines 188-196

Asked as: stale purchase orders list; recurring POs expiring missing; expiring POs not visible; stale PO label

The Stale and Expiring (Recurring) purchase order lists show only to payables staff (the payables_admin claim). Other people see a label on the purchase order in their own list.

## Expense menu entries and claims

Lines 202-250

Asked as: expenses menu missing; settlement menu not showing; commit queue missing; uncommit requests not visible

Everyone sees My Expenses (with New Expense) and My Reimbursements. Pending My Approval and Approved By Me show to approvers (tapr). Tracking shows to report or admin holders. Settlement shows to payables staff (payables_admin). Commit Queue shows to committers (commit). Uncommit Requests shows to holders of the commit or admin claim.

## Jobs link and Jobs Map button show to everyone

Lines 253-265

Asked as: jobs map button missing; jobs link not showing; can't open jobs map; jobs menu gone

The Jobs link (/jobs/list) in the Business section has no view check. The Jobs Map button (/jobs/map) beside it has none either. Every signed-in user sees both, whatever their claims.

## New Project or Proposal button visibility

Lines 266-276

Asked as: new project button missing; can't add proposal on jobs; project requests button hidden; new proposal button gone

The New Project or Proposal button on Jobs shows to procurement (the job claim). It also shows to a person with the time claim while the project requests feature is on.

## Job Reports flyout is for procurement

Lines 279-291

Asked as: job reports menu gone; stale jobs report missing; no invoicing profile report; unused active jobs missing

Unused Active Jobs, Stale Jobs, No Invoicing Profile and Latest Jobs show only to procurement (the job claim). The Job Reports flyout is hidden when none of its links shows.

## WIP menu: My WIP for all, Branch and Division restricted

Lines 292-301

Asked as: branch WIP missing; division WIP not showing; my WIP menu; WIP reports hidden

Everyone sees My WIP. Branch and Division WIP show only when canViewWIPReports accepts the person's claims and branch manager status.

## Project Requests menu needs the feature on and a claim

Lines 302-307

Asked as: project requests link missing; can't see project requests; requests menu hidden; project requests turned off

The Project Requests link shows only while the project requests feature is on. The person must also hold the time, job or project_authorization claim.

## Division Proposals link shows to everyone

Lines 308-310

Asked as: division proposals count; proposals badge number; division proposals always visible; open proposals link

Every signed-in user sees the Division Proposals link and every proposal. The count on the link is the open proposals the person can decide.

## Request Approvals queue needs feature and approval claim

Lines 311-316

Asked as: request approvals queue missing; approvals menu gone; can't see request approvals; approvals link hidden

Request Approvals shows only while the project requests feature is on. The person must hold the project_authorization claim.

## Job Create Queue visibility

Lines 317-323

Asked as: job create queue hidden; create queue not showing; queue missing from menu; job queue attention count

Job Create Queue shows when canViewJobCreateQueue accepts the person's claims, the project requests setting and the attention counts. Turbo does not state the rule here.

## Value Approvals and Abandoned Requests claims

Lines 324-335

Asked as: value approvals missing; abandoned requests menu; no abandoned requests link; value approval link gone

Value Approvals shows to holders of the project_authorization claim. Abandoned Requests shows only to admins (admin claim). Abandoned Requests also needs no feature switch.

## Rate Sheets menu access

Lines 336-346

Asked as: rate sheets menu missing; can't see rate sheets; rate sheet link hidden; rate sheets not showing

Rate Sheets shows to holders of the job, admin or rate_sheet_revise claim. While the project requests feature is on, it also shows to holders of the time or project_authorization claim.

## Clients and Vendors menu and add buttons

Lines 347-372

Asked as: new client button missing; new vendor button gone; clients list menu; vendors menu hidden

Everyone sees the Clients and Vendors lists. The New Client button shows to procurement (the job claim). The New Vendor button shows to payables staff (payables_admin).

## Absorb menu entries

Lines 373-383

Asked as: absorb actions missing; absorb proposals link; absorb menu hidden; absorb link not showing

Absorb Actions shows only to holders of the absorb claim. Absorb Proposals shows to everyone.

## PO Approvers link depends on canViewPOApprovers

Lines 384-389

Asked as: PO approvers link missing; can't find PO approvers; approvers menu hidden; PO approver link gone

PO Approvers shows when canViewPOApprovers accepts the person's claims. Turbo does not state the rule here.

## Project Approvers link needs the feature on

Lines 390-395

Asked as: project approvers link gone; project approvers hidden; project approvers menu missing; approvers not showing

Project Approvers shows to everyone while the project requests feature is on. It is hidden when the feature is off.

## Admin Profiles menu claims

Lines 396-401

Asked as: admin profiles menu missing; profiles link not showing; admin profiles hidden; can't see profiles

Admin Profiles shows to holders of the admin, hr, time_off_manager or it claim.

## Computers menu and its buttons

Lines 402-426

Asked as: computers menu missing; logins button not showing; retired computers link; raw logins hidden

Computers shows when canViewComputers accepts the person's claims. Its buttons (Retired Computers, Logins, Raw Logins) have no check of their own, so they show with the link.

## Claims link shows to everyone

Lines 427-427

Asked as: claims menu missing; claims link gone; can't find claims; claims not showing

Everyone sees the Claims link.

## Admin-only menu entries

Lines 428-497

Asked as: app config missing; currencies settings not shown; machine secrets menu missing; attachment audit hidden

App Config and UI Components show only to admins (admin claim). In Settings, Currencies, Time Types, Divisions, Machine Secrets and Attachment Audit also show only to admins.

## Reports section needs the report claim

Lines 435-469

Asked as: payroll report missing; reports menu empty; payables spreadsheet not showing; weekly report hidden

Payroll, Weekly, Time Off, Payables Spreadsheet, Branch Mismatches CSV and Active Jobs CSV show to holders of the report claim.

## Branch Hours and KPI report access

Lines 470-476

Asked as: branch hours menu missing; KPI report not showing; branch hours hidden; KPI link gone

Branch Hours shows when canViewBranchHours accepts the person's claims and branch manager status. KPI shows to holders of the kpi claim.
