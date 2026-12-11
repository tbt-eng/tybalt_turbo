<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/notifications/queue_events.go","sha256":"5e0f6719897f84cef260dd3dcc2c6e83433637bef964da57884a3712c39de1f6","model":"claude-sonnet-5-5"} -->

# Rules in app/notifications/queue_events.go

## Expense notification amount format

Lines 16-19

Asked as: expense rejection amount wrong; currency code missing from amount; rejected expense total format; CAD amount decimals

A rejection notification shows the expense total as the currency code followed by the amount with 2 decimals, such as 'CAD 12.50'. Turbo takes the currency code from utilities.EffectiveCurrencyCode.

## Who is told when a time sheet is rejected

Lines 27-83

Asked as: who gets rejected timesheet email; timesheet rejected notification recipients; I rejected a timesheet, did they get told; manager not notified timesheet rejection

Turbo notifies the time sheet's employee, the person who rejected it, and the approver. It sends the rejector's notification only when the rejector is not the employee. It sends the approver's notification only when the approver is neither the rejector nor the employee. The notification carries the rejection reason and a link to the time sheet details.

## Time sheet rejection fails if a profile is missing

Lines 31-49

Asked as: timesheet rejection no notification sent; rejection error missing profile; timesheet reject failed error; profile not found rejecting timesheet

If Turbo cannot find the employee's profile or the rejector's profile, it sends no rejection notifications for the time sheet and returns an error.

## Time sheet rejection tells the manager if no approver

Lines 51-57

Asked as: timesheet no approver who gets alert; timesheet without manager rejection; fallback manager timesheet rejected; approver blank timesheet notify

The manager to notify is the approver recorded on the time sheet, which is the manager or the manager's cover while the manager blocks submissions. When the time sheet has no approver, Turbo uses the employee's manager from their admin profile.

## Who is told when an expense is rejected

Lines 101-159

Asked as: expense rejected who is emailed; rejected expense notice recipients; expense rejection message contents; my expense was turned down notice

Turbo notifies the expense's employee, the person who rejected it, and the approver. It sends the rejector's notification only when the rejector is not the employee. It sends the approver's notification only when the approver is neither the rejector nor the employee. The notification shows the expense date, the amount, the rejection reason and a link to the expense details.

## Expense rejection fails if a profile is missing

Lines 106-124

Asked as: expense rejection no emails sent; expense reject error profile; rejecting expense failed error; expense rejection missing profile problem

If Turbo cannot find the employee's profile or the rejector's profile, it sends no rejection notifications for the expense and returns an error.

## Expense rejection tells the manager if no approver

Lines 126-132

Asked as: expense no approver rejection notice; expense without manager alert; backup manager expense rejected; expense approver empty who is told

The manager to notify is the approver recorded on the expense, which is the manager or the manager's cover while the manager blocks submissions. When the expense has no approver, Turbo uses the employee's manager from their admin profile.

## Uncommit request decision notifies the requester

Lines 174-221

Asked as: uncommit request answered notice; uncommit declined message; requester not told about uncommit; expense unlock request result email

When someone decides an expense uncommit request, Turbo notifies the requester. It sends 'expense_uncommit_declined' if the request status is 'declined'. Otherwise it sends 'expense_uncommit_approved'. The message names the decider and gives the reason, the decision comment and a link to the expense.

## No uncommit notification when requester decides

Lines 176-179

Asked as: no uncommit email when I uncommit; direct uncommit no notification; I uncommitted my own expense no alert; self uncommit silence

When the requester is also the decider, as in a direct uncommit, Turbo sends no notification.

## Uncommit notification outcome text and expense label

Lines 186-198

Asked as: uncommit message wording; back in commit queue text; uncommitted expense label PO; uncommit notice rejected text wrong

The outcome text reads 'The expense was uncommitted and rejected.' when the outcome is 'uncommit_and_reject'. For any other outcome it reads 'The expense was uncommitted and is back in the commit queue.' The expense label joins the PO number (if any) as 'PO <number>', the vendor name (if any), and the currency code with the total.

## Sharing a time sheet notifies new viewers

Lines 229-272

Asked as: timesheet shared email; new viewer alert timesheet; someone shared my timesheet with me; no message when I share timesheet

When viewers are added to a time sheet, Turbo sends each new viewer a 'timesheet_shared' notification. It names the sharer, the employee and the week ending, and links to the time sheet. When no new viewers are added, Turbo sends nothing.

## Absorb proposal target label

Lines 283-326

Asked as: absorb target name wrong; merge proposal label client; absorb proposal title format; collection label of client in merge

The target label is the collection label (Client, Contact or Vendor) followed by the target name. It adds ' of <client name>' when the proposal has a client name.

## Absorb proposal outcome notifies the requester

Lines 295-352

Asked as: merge proposal result email; absorb accepted declined notice; requester not told merge decision; absorb outcome message missing

Turbo notifies the requester when an absorb proposal is accepted, declined or obsolete, each with its own template. A proposal in any other status sends nothing. The message names the target, the records to absorb, the decider (blank if none) and the decision comment.

## No absorb outcome notification when requester decided

Lines 297-300

Asked as: I merged records no absorb email; own absorb proposal no notice; self decided merge no alert; absorb decider is requester silence

When the requester is also the decider of the absorb proposal, Turbo sends no notification.

## Cover unavailable notice recipients

Lines 364-409

Asked as: cover cannot approve alert; manager cover unavailable message; HR told cover problem; approval cover stopped email

When a manager's cover can no longer approve, Turbo notifies the manager and every active HR claim holder (the hr claim, with an active admin profile). It leaves the manager out of the HR group, so the manager gets only the manager copy. The message names the manager, the cover (or 'No one' if none) and the problem.

## Cover unavailable notice links differ by recipient

Lines 404-416

Asked as: cover unavailable link wrong; HR notice profile link; manager cover alert link goes wrong page; how many notices cover problem

HR recipients get a link to the manager's admin profile, or to the admin profiles list if the manager has none. The manager gets a link to their own profile. The function returns how many notifications it created.
