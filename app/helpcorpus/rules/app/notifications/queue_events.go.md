<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/notifications/queue_events.go","sha256":"9581db7c62be39a90c90686ade79fd1b6453de0f8dae4046477301fe9cd61b19","model":"claude-sonnet-5-5"} -->

# Rules in app/notifications/queue_events.go

## Expense amount currency code in notices

Lines 16-19

Asked as: expense rejection currency; wrong currency on rejected expense; currency code missing in notice; rejection email amount currency

The amount in an expense rejection notice uses the expense's currency code. The code comes from utilities.EffectiveCurrencyCode, which this file does not define.

## Who is notified when a time sheet is rejected

Lines 27-77

Asked as: who gets timesheet rejected email; timesheet rejection recipients; manager notified when timesheet rejected; rejected timesheet alert who receives

Turbo notifies the time sheet's owner (the employee) when a time sheet is rejected. It also notifies the rejector, unless the rejector is the owner. It also notifies the owner's manager, unless the manager is blank, the rejector or the owner. The notification (timesheet_rejected) includes the rejection reason and a link to the time sheet's details.

## Time sheet rejection notice needs both profiles

Lines 31-49

Asked as: timesheet rejection no email; rejected timesheet error no notification; missing profile timesheet rejection; timesheet reject notice failed

If Turbo cannot find the owner's profile or the rejector's profile, it sends no rejection notification for the time sheet and returns an error.

## Who is notified when an expense is rejected

Lines 95-147

Asked as: who is told when expense rejected; expense rejected email recipients; rejected expense notice amount format; manager gets expense rejection

Turbo notifies the expense's owner when an expense is rejected. It also notifies the rejector, unless the rejector is the owner. It also notifies the owner's manager, unless the manager is blank, the rejector or the owner. The notification (expense_rejected) shows the expense date, the rejection reason, and the amount as the currency code plus the total with 2 decimals, for example 'CAD 123.45'.

## Expense rejection notice needs both profiles

Lines 100-118

Asked as: expense rejection not sent; expense reject notification error; rejected expense no alert; missing profile expense rejected

If Turbo cannot find the owner's profile or the rejector's profile, it sends no rejection notification for the expense and returns an error.

## Expense uncommit decision notifies the requester

Lines 162-209

Asked as: uncommit request answer email; uncommit approved or declined message; who hears about uncommit decision; expense uncommit notification requester

Turbo notifies the person who requested an expense uncommit when the request is decided. It sends expense_uncommit_declined if the request status is 'declined'. Otherwise it sends expense_uncommit_approved. The notice names the decider, the reason, the decision comment and a link to the expense.

## No uncommit notice when requester decided it

Lines 162-167

Asked as: uncommit no notice myself; I uncommitted my own expense alert; own uncommit no email; requester approves own uncommit

If the person who decided an uncommit request is the requester, Turbo sends no notification. A direct uncommit made by the requester has no one else to tell.

## Uncommit notice wording and expense label

Lines 174-186

Asked as: uncommit notice text wording; expense uncommitted message back in queue; uncommit and reject message; uncommit email expense label

The expense label in an uncommit notice lists 'PO <number>' if the request has a PO number, then the vendor name if it has one, then the currency code and total with 2 decimals, separated by commas. The outcome text is 'The expense was uncommitted and is back in the commit queue.' It changes to 'The expense was uncommitted and rejected.' when the outcome is 'uncommit_and_reject'.

## Time sheet sharing notifies each new viewer

Lines 217-269

Asked as: timesheet shared email; someone shared my timesheet alert; new viewer timesheet notification; added as viewer timesheet message

When viewers are added to a time sheet, Turbo sends each new viewer a timesheet_shared notification. It names the person who shared and the time sheet's owner, and gives the week ending and a link. If no new viewers are added, Turbo sends nothing. If a profile for the sharer or the owner is missing, it sends nothing and returns an error.

## Absorb proposal outcome notifies the requester

Lines 283-300

Asked as: absorb request result email; absorb proposal accepted message; absorb proposal declined alert; my absorb request outcome

Turbo notifies the requester of an absorb proposal when its status is 'accepted', 'declined' or 'obsolete'. Each status has its own template. A proposal in any other status sends nothing. A decision by the requester also sends nothing.

## Absorb proposal notice contents

Lines 302-339

Asked as: absorb proposal email contents; absorb notice wording; absorb decided proposals link; which records absorb notice lists

The absorb proposal notice names the target with its type (Client, Contact or Vendor), and adds ' of <client>' when the proposal has a client name. It lists the names of the records to absorb, the decider's name if any, and the decision comment. It links to the decided proposals at /absorb/proposals?status=decided.

## Cover unavailable notice recipients

Lines 350-402

Asked as: manager cover can't approve alert; cover unavailable notice who gets; HR told manager cover problem; cover stopped approving notification

When a manager's cover can no longer approve, Turbo notifies the manager and every active HR (hr claim) holder with an active admin profile. The manager gets no second copy if they also hold the HR claim. HR links to the manager's admin profile, or the admin profiles list if none exists. The manager links to their own profile.

## Cover unavailable notice names the cover

Lines 355-387

Asked as: cover unavailable notice name; cover shows No one; who is my cover message; cover problem notice reason

The cover unavailable notice gives the cover's display name, or 'No one' if the name is blank. It also gives the reason text for the problem.
