<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/navConfig.ts","sha256":"f9b41a8fbbca695122ca95390511b4444e96eeb7c17a7cb8d220b83e24cc8324","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/navConfig.ts

## Menu visibility depends on claims, branch manager status, feature flag, attention counts

Lines 9-15

Asked as: menu link disappeared; why can't I see this link; link hidden from menu; menu item missing for me

A menu check looks at four things about the signed-in user and the app: the user's claims, whether the user is a branch manager (isBranchManager), whether the project requests feature is on (jobRequestsEnabled), and the attention counts (attentionCounts). A check cannot use anything else to show or hide a link or button.

## Menu entries without a check show to everyone; empty groups hide

Lines 17-19

Asked as: section missing from menu; empty menu group gone; menu link shows for everyone; menu group not showing

A menu link or button with no canView check shows to everyone. A section with no visible items is hidden. A link with a list of sub-links (a flyout) is hidden when none of its sub-links are visible.

## Menu hides entries unless the user has the claim

Lines 21-25

Asked as: need a permission to see menu; menu item hidden without access; which access shows this link; menu hidden from my account

A menu entry that names claims shows when the user holds at least one of them. This is how anyClaim works.

## Project request menu entries need the feature on

Lines 27-31

Asked as: project requests menu missing; project request links gone; menu hidden when feature off; can't see project request entries

Menu entries wrapped with the project requests check show only while project requests are enabled (jobRequestsEnabled). With the feature off they are hidden whatever the claims.

## WIP menu access

Lines 33-34

Asked as: can't see WIP report; branch WIP missing; division WIP not showing; WIP menu hidden for me

My WIP shows to everyone. Branch and Division WIP show only when canViewWIPReports (in another file) allows it for the user's claims and branch manager status.

## Show All UI skips every menu visibility check

Lines 60-68

Asked as: show all UI toggle; see every menu item; menu showing everything for testing; why do I see all menus

With Show All UI on, the menu shows every section, link and button whatever the user's claims. The server still checks access when the user acts.

## Menu buttons are checked separately from their link

Lines 69-77

Asked as: button missing beside link; link shows but button doesn't; one menu button hidden; button gone from menu

Turbo checks each button beside a menu link on its own. A button can be hidden while its link stays visible. A link that its user cannot see hides all of its buttons.

## Flyout menu with no visible children is hidden

Lines 78-80

Asked as: dropdown menu disappeared; flyout not showing; submenu missing entirely; menu with arrow gone

Turbo filters the child links of a flyout menu entry one by one. If none of them is visible to the user, Turbo hides the entry itself, even when the entry has no check of its own. Entries without children are not hidden by this rule.

## Time entries link and New Entry button show to everyone

Lines 89-100

Asked as: everyone sees new entry button; new entry button always visible; entries link open to all; time entries link no permission

The Time Management section's Entries link (/time/entries/list) has no claim check. Its green New Entry button (/time/entries/add) has none either. Every user sees both.

## Time sheet approval links need the approver claim

Lines 101-114

Asked as: timesheets to approve missing; approved by me timesheet link; pending timesheet approvals hidden; can't see sheets to approve

Under Time Management, Pending My Approval and Approved By Me show only to holders of the approver claim (tapr). Sheets and Shared with Me show to everyone.

## Time tracking and work records menu access

Lines 115-126

Asked as: time tracking menu missing; work records link not showing; can't find work records; time tracking hidden for me

Time Tracking shows to holders of the report or admin claim. Work Records shows to holders of the report or work_record claim.

## Time amendments menu access

Lines 127-146

Asked as: amendments link missing; new amendment button gone; can't see amendments menu; list all amendments not showing

The Amendments link, with its List All Amendments and New Amendment buttons, shows to holders of the tame or report claim. Time Off shows to everyone.

## Purchase order menu access

Lines 152-187

Asked as: POs waiting for my approval missing; purchase order approvals hidden; rejected POs link gone; new PO button missing

My Purchase Orders, its New PO button, Rejected (Mine) and Search show to everyone. Pending My Approval for POs shows only to holders of the approver claim (tapr).

## PO Groups link and New PO Group button

Lines 164-177

Asked as: PO groups link missing; can't add PO group; new PO group button gone; PO group menu hidden

The PO Groups link shows when canViewPOGroups (in another file) allows it for the user's claims. The New PO Group button shows only to holders of the super_po claim.

## Stale and expiring PO lists are for payables admins

Lines 188-196

Asked as: stale PO list missing; expiring recurring POs not visible; where are stale POs; company-wide PO list hidden

The company-wide Stale and Expiring (Recurring) PO lists show only to holders of the payables_admin claim. Other staff see a label on the PO in their own list.

## Expense approval menu links need the approver claim

Lines 202-226

Asked as: expenses to approve missing; approved expenses link gone; expense approval menu hidden; can't see expenses waiting for me

Expenses Pending My Approval and Approved By Me show only to holders of the approver claim (tapr). My Expenses, New Expense and My Reimbursements show to everyone.

## Expense tracking, settlement and commit menu access

Lines 227-250

Asked as: expense tracking menu missing; settlement link not showing; commit queue missing; uncommit requests gone

Expense Tracking shows to holders of the report or admin claim. Settlement shows to payables_admin. Commit Queue shows to commit. Uncommit Requests shows to commit or admin.

## Jobs link and Jobs Map button show to everyone

Lines 253-265

Asked as: jobs map button visible to all; everyone sees jobs link; jobs link open to everyone; jobs map shows for me

The Business section's Jobs link (/jobs/list) has no claim check, so every user sees it. Its blue Jobs Map button (/jobs/map) has none either. Only the New Project or Proposal button next to them has a check.

## New Project or Proposal button visibility

Lines 266-277

Asked as: new project button missing; can't create proposal button; new proposal button gone; project creation button hidden

The New Project or Proposal button shows to holders of the job claim. It also shows to holders of the time claim, but only while project requests are on.

## Job Reports flyout is for procurement

Lines 279-291

Asked as: job reports menu missing; stale jobs report link gone; unused active jobs not showing; job reports hidden for me

The Job Reports links (Unused Active Jobs, Stale Jobs, No Invoicing Profile, Latest Jobs) show only to holders of the job claim.

## Project request menu links

Lines 302-313

Asked as: project requests link missing; request approvals not showing; can't see project request menu; project requests hidden for me

Project Requests shows to holders of the time, job or project_authorization claim, only while project requests are on. Request Approvals shows to project_authorization holders, also only while the feature is on.

## Job Create Queue visibility

Lines 314-320

Asked as: job create queue missing; create queue link hidden; job queue not showing; can't find create queue

The Job Create Queue link shows when canViewJobCreateQueue (in another file) allows it. It uses the user's claims, the project requests setting and the attention counts.

## Value Approvals and Abandoned Requests menu access

Lines 321-332

Asked as: value approvals link missing; abandoned requests not showing; can't find value approvals; abandoned requests menu hidden

Value Approvals shows to holders of the project_authorization claim, whether or not project requests are on. Abandoned Requests shows only to admins.

## Rate Sheets menu access

Lines 333-343

Asked as: rate sheets menu missing; can't see rate sheets; rate sheet link gone; rate sheets hidden for me

Rate Sheets shows to holders of job, admin or rate_sheet_revise. It also shows to holders of time or project_authorization, but only while project requests are on.

## Client and vendor add buttons

Lines 344-369

Asked as: new client button missing; new vendor button gone; can't add vendor; add client button hidden

Clients and Vendors links show to everyone. The New Client button shows to holders of the job claim. The New Vendor button shows to holders of payables_admin.

## Absorb menu access

Lines 370-380

Asked as: absorb actions missing; absorb proposals link; absorb menu not showing; absorb links hidden for me

Absorb Actions shows only to holders of the absorb claim. Absorb Proposals shows to everyone.

## PO Approvers link visibility

Lines 381-386

Asked as: PO approvers link missing; can't find PO approvers; PO approvers menu hidden; PO approvers not showing

The PO Approvers link shows when canViewPOApprovers (in another file) allows it for the user's claims.

## Project Approvers link needs only the feature on

Lines 387-392

Asked as: project approvers link missing; project approvers gone when requests off; project approvers hidden for me; can't find project approvers

The Project Approvers link shows to everyone while project requests are on. It needs no claim, and is hidden when the feature is off.

## Admin Profiles menu access

Lines 393-398

Asked as: admin profiles menu missing; profiles link gone; can't see admin profiles; admin profiles hidden for me

Admin Profiles shows to holders of the admin, hr, time_off_manager or it claim.

## Computers menu and its buttons

Lines 399-423

Asked as: computers menu missing; retired computers button gone; logins button not showing; computers links hidden

The Computers link shows when canViewComputers (in another file) allows it. Its Retired Computers, Logins and Raw Logins buttons have no check of their own, so they follow the link.

## Claims link shows to all; App Config and UI Components are admin-only

Lines 424-426

Asked as: app config missing; UI components menu gone; claims link missing; admin menu items hidden

The Claims link shows to everyone. App Config and UI Components show only to admins.

## Reports menu requires the report claim

Lines 431-466

Asked as: reports menu empty; payroll report link missing; payables spreadsheet not showing; reports links hidden for me

Payroll, Weekly, Time Off, Payables Spreadsheet, Branch Mismatches CSV and Active Jobs CSV links show only to holders of the report claim.

## Branch Hours and KPI report access

Lines 467-473

Asked as: branch hours link missing; KPI report not showing; can't find branch hours; KPI menu hidden

Branch Hours shows when canViewBranchHours (in another file) allows it for the user's claims and branch manager status. KPI shows to holders of the kpi claim.

## Settings menu is admin-only

Lines 476-495

Asked as: settings menu missing; currencies link gone; time types not showing; machine secrets menu hidden

Currencies, Time Types, Divisions, Machine Secrets and Attachment Audit show only to admins.
