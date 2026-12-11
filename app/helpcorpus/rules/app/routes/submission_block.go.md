<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/submission_block.go","sha256":"562bfdd907fd38ad1b23c3e9ac48696d36f8ec88c1895d14bf9c5a4df9e8dd1f","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/submission_block.go

## Submission block routes need a signed-in user

Lines 19-38

Asked as: change block through api; block fields can't be edited; profile update refuses block; only api sets submissions

The submission block routes (GET and POST /api/submission_block/{uid}) are only for signed-in users (the users collection). Turbo's own code or the profiles update rule cannot change do_not_accept_submissions and cover any other way: these routes are the only way, and the profiles update rule refuses both fields.

## Turbo records who set the block and cover, and when

Lines 19-29

Asked as: who blocked my submissions; who set my cover; when was block turned on; record who blocked

The server writes who set the block (block_set_by, block_set) and who set the cover (cover_set_by, cover_set). Turning the block on without a cover uses the person's alternate manager. Turning the block off moves nothing back to the manager.

## Viewing a block returns its state and who set it

Lines 58-72

Asked as: see my block status; check if submissions blocked; view someone's block; who is my cover

A person, HR or an admin can view a person's block. Turbo returns whether the person is an approver (tapr), whether the block is on, the alternate manager and the cover. It also returns who set the block and the cover, and when. A date that was never set is returned as an empty string.

## Save reports counts of moved and kept items

Lines 74-86

Asked as: how many items moved; count of moved timesheets; result after saving block; how many items kept

A save returns how many time sheets and expenses it moved to cover and how many of cover's own it kept with the manager.

## Who can view or change a submission block

Lines 93-108

Asked as: change someone else's submissions; hr change block for me; not allowed to change submissions; can't edit other person's block

A person can read and change their own submission block. HR (the hr claim) and admin (the admin claim) can do the same for another person. Anyone else gets the message "you can't change submissions for this person".

## Save needs do_not_accept_submissions in the request

Lines 130-136

Asked as: missing do_not_accept_submissions error; save block error true false; blocking request fails; field missing when blocking

Saving a submission block needs a true or false value for do_not_accept_submissions. When it is missing, Turbo refuses with "send do_not_accept_submissions and, when it is true, cover".

## Saving a block and moving items happen together

Lines 137-150

Asked as: block saved but items not moved; move failed while blocking; block change rolled back; partial save block error

Turbo saves the submission block and moves the waiting time sheets and expenses to cover in one transaction. If the move fails, Turbo reports the error and the block change is not kept. The response holds the new block state and the counts of moved and kept items.

## Person without a profile has no submission block

Lines 162-168

Asked as: block for user without profile; no profile submission block; can't block user without profile

Turbo cannot read or save a submission block for a person with no profile. It answers "This person has no profile."

## Missing profile message

Lines 162-166

Asked as: This person has no profile error; profile not found when blocking; no profile message block

When the person has no profile, Turbo answers "This person has no profile." (not_found) on both reading and saving the block.

## Turning the block off

Lines 185-203

Asked as: unblock my submissions; turn off submission block; stop blocking submissions; end my block

When a block is turned off, Turbo clears the cover, who set the cover and when, and the block notice mark. It records who turned the block off and when. It moves no time sheets or expenses back to the manager.

## Cover is refused when the block is off

Lines 186-189

Asked as: cover while block off; choose cover when unblocking; cover error turning off block

A request that turns the block off and also names a cover is refused. The message is "Choose who receives submissions only while submissions are blocked."

## Turning the block off when it is already off changes nothing

Lines 190-192

Asked as: already unblocked; unblock when not blocked; turn off block twice

Turning the block off for a person whose block is already off does nothing and succeeds.

## Block off clears cover and resets the notice

Lines 193-202

Asked as: clear cover on unblock; reset block notice; remove cover after unblocking; block notice cleared

Turning the block off clears the cover, who set the cover and when, and the block-notice mark. It records who turned the block off and when. It saves only these fields, without validating the rest of the profile.

## Only approvers of time sheets can turn the block on

Lines 205-213

Asked as: why can't I block submissions; not approver can't block; block needs tapr claim; only approvers can block

Turning the block on needs the person to be an approver of time sheets (the tapr claim). Otherwise Turbo refuses with "Only a person who approves time sheets can block submissions." This check runs only when the block is off at the time of saving. It does not run when the cover of a block that is already on is changed.

## Cover defaults to the alternate manager

Lines 214-216

Asked as: alternate manager as cover; default cover when blocking; who gets submissions if no cover; no cover chosen blocking

When a block is turned on without a cover, Turbo uses the person's alternate manager (alternate_manager) as cover. This default applies only when the block was off before.

## Block needs a cover

Lines 218-221

Asked as: cover required error; choose who receives submissions; no cover no alternate manager; block without cover error

When no cover is given and there is no alternate manager, Turbo refuses with "Choose who receives submissions while they are blocked." Changing a block that is already on also needs a cover.

## Saving the same cover again changes nothing

Lines 222-224

Asked as: save same cover twice; resave block same cover; nothing changed saving block

Saving a block that is already on with the same cover as now does nothing. Turbo moves no items and records no new dates.

## What Turbo records when a block is saved

Lines 229-240

Asked as: block setter date kept; who blocked me after cover change; block date when saved; cover change keeps original date

A save with the block on sets the cover, who set the cover and when, and clears the block notice mark. It records who set the block and when only when the block was off before. Changing the cover of a block that is already on keeps the original block setter and date.

## Pending items move to cover when the block is saved

Lines 242-246

Asked as: pending timesheets moved to cover; expenses waiting for manager go to cover; submissions reassigned when blocked; items move when I block

Saving the block moves the manager's pending time sheets and expenses to the cover, in the same transaction. Pending means submitted and not yet approved, rejected or committed. Turbo sets the approver to the cover and notes the manager in reassigned_from.

## Who can be chosen as cover

Lines 249-274

Asked as: why can't this person cover; cover candidates list; person can't be chosen as cover; who can cover for me

Turbo refuses a cover who is the manager ("Choose another person. A manager can't cover for themselves.") or who does not exist ("This person doesn't exist."). It also refuses a cover who is inactive, lacks the tapr claim, or is blocked. For these the message is "Choose another person: " followed by the reason.

## A manager cannot cover for themselves

Lines 253-256

Asked as: cover myself; manager as own cover; can't cover for myself

When the chosen cover is the manager, Turbo refuses with "Choose another person. A manager can't cover for themselves." (cover_self).

## Unknown cover person is refused

Lines 257-259

Asked as: cover person doesn't exist; cover user not found; unknown cover name

When the chosen cover is not a Turbo user, Turbo refuses the save with the message "This person doesn't exist."

## Cover refusal messages name the problem

Lines 260-272

Asked as: cover not active error; cover has no tapr; cover is blocked error; choose another person reason

When the chosen cover is inactive, has no tapr claim or is blocked themselves, Turbo refuses with "Choose another person: " plus the reason. The error codes are cover_not_active, cover_not_approver and cover_blocked.

## Pending items are those submitted but not decided

Lines 276-278

Asked as: which items move to cover; submitted items move; approved items stay; what counts as pending

Only time sheets and expenses that are submitted and not yet approved, rejected or committed move to cover.

## Items already redirected from the manager are not moved by this rule

Lines 295-296

Asked as: items already covered by another; redirected items stay put; chain of covers items; items from other blocked manager

Turbo moves only items that wait directly on the manager with no reassigned_from. Items on the manager because the manager covers another blocked manager stay in place.

## Changing cover moves earlier redirected items

Lines 297-301

Asked as: change cover old items moved; previous cover's items move; reassign items when cover changes

When the cover changes from one person to another, Turbo also moves items that the earlier block gave to the previous cover (reassigned_from is this manager). Items that the previous cover holds for other reasons stay.

## Expenses entered by a bookkeeper never move

Lines 302-304

Asked as: bookkeeper entered expense; expense someone else entered; bookkeeper expenses not moved

An expense entered for someone else by a bookkeeper stays with the bookkeeper and does not move when a block is saved. Only expenses with no creator, or whose creator is the submitter, move.

## Cover's own items stay with the manager

Lines 309-318

Asked as: my items while covering; covering my own timesheet; own expense as cover; items I submitted as cover

Time sheets and expenses that belong to the cover stay with the manager, because nobody approves their own work. Turbo counts them as kept. When such an item was already redirected, Turbo sets its approver back to the manager and clears reassigned_from.

## Moved items go to cover and record the manager

Lines 319-322

Asked as: reassigned from manager field; approver changed to cover; where did moved item come from; item moved from manager

When a blocked manager's pending time sheet or expense moves, Turbo sets its approver to cover. It also sets reassigned_from to the manager. This applies to items whose owner is not cover.

## Moving items changes only the approver

Lines 323-328

Asked as: what changes when item moved; old data blocks move; item save validation fails

Turbo saves each moved item without validation, so old values elsewhere in the record do not stop the move. Only the approver and reassigned_from fields change.

## Block date shows empty when never set

Lines 349-355

Asked as: blank block date; date shows empty block; no date for block

Turbo shows the time a block or cover was set as text. If the profile has no such date, it shows an empty string.

## Block state shows cover problem and candidates

Lines 357-386

Asked as: why cover can't approve; cover problem reason; list of possible covers; block state details

The block state tells whether the person is an approver and who the cover and alternate manager are. It says who set the block and cover and when. While the block is on, it gives the reason the cover cannot approve (cover_problem), if any. It also lists the people who can be chosen as cover.

## Expenses entered by a bookkeeper are not routed on submit

Lines 407-409

Asked as: bookkeeper expense approver stays; expense entered for me approver; expense submitted for someone else

An expense whose creator is someone other than its owner keeps its approver on submit. Turbo does not route it to a cover.

## Expense submit needs the owner to have a profile

Lines 410-413

Asked as: no profile found for uid; can't submit expense no profile; expense submit profile error

Submitting an expense for a person with no profile fails with "no profile found for uid".

## Expense submission goes to cover when manager is blocked

Lines 415-423

Asked as: expense goes to cover; manager blocked expense routed; my expense went to cover

When a person submits an expense to a manager who is blocked, Turbo sets the approver to the manager's cover and notes the manager in reassigned_from. This is decided by utilities.RouteSubmission.

## Recalled expense returns to manager after block ends

Lines 424-443

Asked as: recalled expense back to manager; resubmit expense after block ended; approver back to manager

When an expense was redirected earlier, then recalled and submitted again with the block off, Turbo sets the approver back to the manager and clears reassigned_from. Turbo first checks the manager is active ("the approver (your manager) is not an active user") and has the tapr claim ("the approver must have the tapr claim").

## Expense routing checks the manager when block ends

Lines 427-443

Asked as: manager not active expense; manager has no tapr claim; approver not active user

When an expense is submitted and not redirected, but the manager's block applies or the expense was redirected before, Turbo checks the manager. It refuses with "the approver (your manager) is not an active user" if the manager is inactive, and with "the approver must have the tapr claim" if the manager has no tapr claim.

## Submit response tells where the item went

Lines 448-459

Asked as: where did my submission go; approver name after submit; was item redirected

After a submission, Turbo returns the approver and the approver's name, and whether the item was redirected. When it was redirected, it also returns the manager and the manager's name.

## Refused submission notifies HR and the manager once

Lines 464-476

Asked as: notice sent to HR; manager notified blocked submission; why HR got email; blocked submission alert

When a submission is refused because the cover cannot approve, Turbo queues a notice to HR and the blocked manager. It sends it only once, until the block notice mark is cleared. A failure here is only logged.
