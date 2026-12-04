<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/nav_badges.go","sha256":"c14b981c60d024e8984ac63adfa958c834a7ed810c1720e6ca6063e2826e1cd0","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/nav_badges.go

## Nav badges require a signed-in user

Lines 44-46

Asked as: unauthorized error nav badge; badges not loading when logged out; nav counts need sign in; navigation numbers missing signed out

Turbo refuses the navigation badge counts to anyone who is not signed in. The error message is "unauthorized".

## Pending time sheets badge counts sheets waiting on you

Lines 54-68

Asked as: time sheets waiting for my approval; timesheet count in menu; how many timesheets to approve; timesheet badge number wrong; sheets awaiting my sign off

The pending time sheets badge counts time sheets where you are the approver (approver) and that are not yet approved (approved is empty). Each sheet counts once, and only sheets that have at least one time entry count.

## Pending expenses badge uses the pending-expenses filter

Lines 70-78

Asked as: expense count in nav; how many expenses to review; pending expenses number wrong; expenses waiting on me; expense badge showing

The pending expenses badge counts the expenses that the shared pending filter (wherePending) finds for you as the signed-in user. The filter itself is defined in another file.

## Pending purchase orders badge counts actionable unapproved POs

Lines 80-88

Asked as: PO badge number; purchase orders to approve count; why PO count is off; unapproved POs I can act on; PO menu number

The pending purchase orders badge counts the purchase orders that are unapproved and that you can act on now (is_unapproved_actionable_now = 1). It uses the "all" purchase order visibility for you. The visibility rules are defined in another file.

## Expense commit queue badge is for committers only

Lines 90-113

Asked as: commit queue badge missing; why can't I see commit count; expenses to commit number; committer badge not showing; commit count in menu

Only a committer (the commit claim) gets an expense commit queue badge. It counts expenses that are submitted, approved, not rejected and not committed.

## Commit queue skips unsettled foreign-currency account expenses

Lines 103-107

Asked as: foreign currency expense not counted; USD expense missing from commit count; on account expense not in badge; credit card expense not showing to commit; unsettled expense left out

The commit queue badge leaves out an expense that is not in CAD, has payment type OnAccount or CorporateCreditCard, and is not yet settled. An expense with no currency counts as CAD. Such an expense enters the count once it is settled.

## Expense settlement badge is for payables admins only

Lines 115-131

Asked as: settlement badge missing; payables expense count not showing; expenses to settle number; no settlement count for me; payables badge empty

Only payables admins (the payables_admin claim) get an expense settlement badge. It counts expenses that match the settlement queue condition (expenseSettlementQueueCondition, defined in another file) and are not yet settled.

## Uncommit requests badge is for admins only

Lines 133-147

Asked as: uncommit request count; uncommit badge not showing; how many uncommit requests; admin requests badge missing; uncommit notifications count

Only admins (the admin claim) get an expense uncommit requests badge. It counts the uncommit requests with status 'pending'.

## Absorb proposals badge is for absorb staff only

Lines 149-163

Asked as: absorb badge missing; absorb count not showing; absorb proposal number in menu; no absorb notification; absorb requests waiting

Only staff with absorb access (the absorb claim) get an absorb proposals badge. It counts the absorb proposals with status 'pending'.

## Division proposals badge depends on procurement or job manager role

Lines 165-182

Asked as: proposals badge number wrong; open proposals count; why I see proposal count; proposal badge for my jobs; procurement proposal count not showing

The division proposals badge counts the proposals with status 'Open'. Procurement (the job claim) sees every open proposal. Anyone else sees only the open proposals on jobs where they are the manager or the alternate manager. Every signed-in user gets this badge.
