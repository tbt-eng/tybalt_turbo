<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/submission_block.go","sha256":"3ca56566e686e0e0d512580a50f3d0e7241ca58e5a86c7ceb0610c8974f8fb9a","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/submission_block.go

## Block fields change only through the submission block routes

Lines 19-25

Asked as: who changed my block; record who blocked me; block set by whom; submission block audit trail

A manager turns the block on or off (do_not_accept_submissions) and chooses the cover through the submission block routes. The server records who set the block and when, and who set the cover and when.

## Turning the submission block on or off does not require a cover change notice to staff

Lines 26-29

Asked as: unblock items still with cover; my timesheets didn't come back; turn off block items; submissions back to me after unblock

Turning the block off does not move any time sheets or expenses back from the cover to the manager. Items moved earlier stay with the cover.

## Only signed-in users can use the submission block routes

Lines 33-38

Asked as: block page signed out; submission block without login; not logged in block request; block needs sign in

Turbo requires a signed-in user (the users collection) for both the view and the save of a submission block. A request without sign-in is refused.

## Turbo never follows a second block

Lines 54-75

Asked as: cover is also blocked; covering manager blocked too; submissions refused for cover; blocked cover can't receive

A manager's cover who is also blocked cannot receive that manager's staff's submissions, because Turbo never follows a second block. Turbo refuses those submissions. The block state shows the problem in cover_problem and cover_problem_text, and lists the blocked managers in covering_for.

## Save response lists moved and kept items

Lines 82-89

Asked as: how many items moved; items moved count after save; how many expenses transferred; save result item counts

After a save, Turbo returns the block state, the number of time sheets and expenses it moved to the cover, and the number of the cover's own items that it left with the manager.

## Who can view or change a submission block

Lines 96-111

Asked as: change someone else's submissions; hr block other staff; why can't I block my staff; admin change another's block

A person can view and change their own submission block. HR (the hr claim) and admin (the admin claim) can view and change another person's. Anyone else gets the message "you can't change submissions for this person".

## Viewing a submission block needs the same access as changing it

Lines 113-125

Asked as: view colleague's block status; can't see someone's block; block view permission denied; open another person's block

A GET on a person's submission block checks access first. Only that person, HR (the hr claim) or an admin (the admin claim) passes. Anyone else gets "you can't change submissions for this person". An allowed request returns the block state.

## Saving a block checks access before the request body

Lines 127-139

Asked as: block save permission error; forbidden before validation; save block access refused; not owner saving block

A POST that saves a submission block checks who is asking before it reads the body. A person who is not the owner, HR or an admin gets the access refusal. The "send do_not_accept_submissions and, when it is true, cover" message appears only for an allowed person.

## Save request must say whether the block is on

Lines 133-139

Asked as: missing do_not_accept_submissions error; block save refused no flag; send do_not_accept message; block request without on off

A save without do_not_accept_submissions is refused with the message "send do_not_accept_submissions and, when it is true, cover".

## Saving the submission block runs in one transaction

Lines 140-152

Asked as: block save half done; some items not moved; partial save rolled back; save failed nothing moved

Turbo saves the block and moves the pending time sheets and expenses in one transaction. If any step fails, nothing is saved or moved.

## Covering for a blocked manager while blocked sends one notice

Lines 153-163

Asked as: duplicate notice to HR; email about blocked manager; notified HR twice; cover notice sent again

When a person who covers for a blocked manager is blocked too, Turbo notifies HR and that manager. It sends one notice per manager and then marks it as sent. If no notice goes out, Turbo clears the mark so that a later refusal tries again.

## Person without a profile is refused

Lines 176-182

Asked as: no profile block error; this person has no profile; can't block without profile; profile missing block

If the person has no profile, viewing or saving the block fails with "This person has no profile."

## Cover is refused when the block is off

Lines 199-203

Asked as: choose cover while unblocked; cover set with block off; cover refused unblocked; why cover not allowed

Turning the block off or leaving it off while a cover is given is refused with "Choose who receives submissions only while submissions are blocked."

## Turning the block off clears the cover and moves nothing back

Lines 204-217

Asked as: unblock removes cover; stop blocking clears cover; turning off resets cover; unblocking clears notice

Turning the block off clears the cover, who set it and when, and the notice mark. It records who turned the block off and when. Items that already moved to the cover stay with the cover. Turning off a block that is already off changes nothing.

## Only approvers of time sheets can turn on the block

Lines 219-227

Asked as: can't block submissions; not allowed to block; only approvers can block; block button not allowed

Turning on a block that was off requires the person to hold the tapr claim. Otherwise Turbo says "Only a person who approves time sheets can block submissions."

## Cover defaults to the alternate manager

Lines 228-231

Asked as: alternate manager as cover; default cover when blocking; who gets submissions by default; blocked uses alternate manager

When a block is turned on with no cover chosen, Turbo uses the person's alternate manager (alternate_manager). This default applies only when the block was off.

## A blocked person must have a cover

Lines 232-235

Asked as: block without cover error; must choose who receives submissions; blank cover when blocked; no cover no alternate manager

If no cover is chosen and no alternate manager is set, Turbo refuses with "Choose who receives submissions while they are blocked." This also applies when a person with the block already on saves an empty cover.

## Saving the same cover while blocked does nothing

Lines 236-238

Asked as: saving same cover again; resave cover no change; cover unchanged already blocked; same cover nothing happens

If the block is already on and the chosen cover is the current cover, Turbo changes nothing and moves nothing.

## Saving the block records who and when

Lines 243-254

Asked as: who set block and when; block date recorded; cover change keeps original setter; block audit date

Saving a block records who set it and when, and who set the cover and when. Changing only the cover on a block that is already on keeps the original block setter and date. Saving also clears the notice mark.

## Saving a block moves pending items to the cover

Lines 256-343

Asked as: pending timesheets moved to cover; approvals go to cover when blocked; pending expenses moved; reassigned from manager

Saving a block moves the manager's pending time sheets and expenses to the cover in the same transaction. Pending means submitted but not approved, rejected or committed. Each moved item records the manager in reassigned_from. When the cover changes, items that the earlier cover received from the manager also move to the new cover.

## A cover must be able to receive submissions

Lines 263-288

Asked as: can't pick this cover; manager can't cover themselves; cover is inactive; cover doesn't exist

Turbo refuses a manager as their own cover: "Choose another person. A manager can't cover for themselves." It refuses a cover that does not exist: "This person doesn't exist." It refuses a cover who is inactive, lacks the tapr claim, or is blocked. For those it says "Choose another person: " followed by the reason.

## Cover's own items stay with the manager

Lines 294-303

Asked as: cover's own timesheets not moved; cover's own expenses stay; covering person's items kept; previous cover items stay

Time sheets and expenses that the cover submitted themselves are not moved to the cover, because nobody approves their own work. Those that wait on the manager stay there, and the save response counts them as kept. Items that the previous cover holds stay with the previous cover and are not counted.

## Items redirected from another blocked manager stay

Lines 294-303

Asked as: items from other blocked manager; covering items not moved; redirected items stay put; items from second block

Only items that wait on the manager with no reassigned_from move. Items that wait on the manager because the manager covers for another blocked manager stay, because they belong to that block.

## Bookkeeper-entered expenses never move

Lines 304-306

Asked as: bookkeeper entered expense; expense entered for someone else; bookkeeper expense goes to bookkeeper; expense never moves to cover

An expense that a bookkeeper entered for someone else goes to the bookkeeper and never moves to a cover.

## Block state leaves unset people and dates blank

Lines 353-366

Asked as: empty cover field; no date shown on block; alternate manager blank; block state null person

The block state returns no person (null) for the alternate manager, cover, or the person who set the block or cover, when none is set. It returns an empty string for a block or cover date that was never set.

## Block state shows cover problems and who is covered

Lines 368-404

Asked as: cover can no longer approve; cover problem warning; block page warning cover; who may be chosen as cover

The block page shows a cover problem when the current cover can no longer approve. It lists the blocked managers this person covers for. It lists the people who may be chosen as cover.

## Block state lists people who cover for this person

Lines 386-399

Asked as: who I cover for; managers I cover for; list of blocked managers covered; people covered by me

When a person is blocked, the block state lists the other blocked managers who chose this person as their cover (covering_for), sorted by surname, given name and uid. It lists none when the person is not blocked.

## Expense submission goes to the manager's cover when blocked

Lines 423-442

Asked as: expense sent to cover; expense redirected to cover; expense went to someone else; blocked manager expense routing

When a person submits an expense, Turbo routes it to the manager's cover if the manager is blocked (utilities.RouteSubmission). It records the manager in reassigned_from. The response tells the submitter that it was redirected, to whom, and from whom.

## Bookkeeper-entered expense is not routed

Lines 424-432

Asked as: bookkeeper expense approver; entered expense for another person; expense for someone not routed; bookkeeper submit expense approver

An expense that someone entered for another person keeps its approver on submit, with no routing to the manager. A submitter with no profile gets "no profile found for uid".

## Expense submission refused when submitter has no profile

Lines 429-432

Asked as: no profile found for uid; expense submit no profile; submitter has no profile; can't submit expense no profile

Turbo refuses to submit an expense whose submitter has no profile, with the message "no profile found for uid".

## Expense submission always resets approver to the current manager

Lines 443-462

Asked as: expense approver changed to my manager; approver not an active user; manager lacks tapr expense; approver must have tapr

If the manager is not blocked, Turbo sets the expense's approver to the submitter's current manager, whatever approver the draft held. It clears reassigned_from. Turbo refuses with "the approver (your manager) is not an active user" if the manager is inactive. It refuses with "the approver must have the tapr claim" if the manager lacks tapr.

## Expense submission refused when manager is inactive

Lines 443-452

Asked as: approver not active user; expense rejected inactive manager; manager inactive expense; why expense refused manager gone

When Turbo does not redirect an expense to a cover and the expense does not already sit with the current manager, it refuses an inactive manager with the message "the approver (your manager) is not an active user".

## Expense submission refused when manager lacks tapr

Lines 453-459

Asked as: approver must have tapr; manager has no tapr claim; expense manager lacks approval claim; can't submit expense no approval rights

When Turbo does not redirect an expense to a cover and the expense does not already sit with the current manager, it refuses a manager without the time sheet approval claim (tapr) with "the approver must have the tapr claim".

## Submission response says where the item went

Lines 465-478

Asked as: who approves my expense; was my expense redirected; where did my submission go; submitted to whom

After a submission, Turbo reports the approver and the approver's name, and whether it was redirected. When redirected, it also reports the manager whose block caused it.

## Cover notices are sent after the save, once per manager

Lines 484-502

Asked as: cover notice sent twice; notice to HR and manager; block notice not sent; retry cover notice

Turbo sends the cover notice to HR and the blocked manager only once, and marks it (block_notice_sent). If no notice is queued or queueing fails, Turbo clears the mark so that a later refusal tries again.
