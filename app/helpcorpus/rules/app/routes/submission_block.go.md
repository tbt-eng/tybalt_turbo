<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/submission_block.go","sha256":"da47b34fefb6645ef14cd53e69306dd89065370317fd5059a07456e0466d2b3f","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/submission_block.go

## Submission block is changed only through its own routes

Lines 19-29

Asked as: who can change my submission block; profile update refuses block fields; block set through profile; change block without its own route

A manager turns the submission block (do_not_accept_submissions) on or off and chooses a cover through the submission block routes only. The profiles update rule refuses both fields. The server records who set the block and when.

## Saving a block moves waiting items to the cover

Lines 26-29

Asked as: what happens to pending timesheets when blocked; move waiting items to cover; items sent to cover when I block; blocked items go to cover

Saving the block moves the time sheets and expenses that wait on the manager to the cover, in the same transaction. Submissions made while the block is on go to the cover at submit time. Turning the block off moves nothing back.

## Submission block routes need a signed-in user

Lines 30-38

Asked as: submission block not signed in; block route login required; trailing spaces in uid; block api unauthorized

The submission block routes (GET and POST /api/submission_block/{uid}) require a signed-in user (the users collection). Turbo also trims spaces from the uid in the path.

## Who can view or change a submission block

Lines 96-111

Asked as: view someone else's submission block; HR change another person's block; you can't change submissions for this person; admin edit submission block for someone

A person can view and change their own submission block. HR (the hr claim) and admin (the admin claim) can do the same for another person. Anyone else gets the message "you can't change submissions for this person".

## Save needs the block on/off setting

Lines 133-139

Asked as: save block without on off; do_not_accept_submissions missing; send cover and block flag; block save refused missing setting

Saving a submission block without do_not_accept_submissions is refused with the message "send do_not_accept_submissions and, when it is true, cover".

## Saving a block is one transaction

Lines 140-152

Asked as: block save partly failed; changes rolled back when block fails; block save transaction; some block changes not kept

Saving the block, moving the waiting items and reloading the state happen in one transaction. If any step fails, none of the changes are kept.

## Save notifies about blocked managers this person covers

Lines 153-163

Asked as: notice about blocked managers; cover blocked notification; managers I cover blocked alert; repeat notice to manager

After a save, if the person now covers for blocked managers while blocked themselves, Turbo sends a notice about each manager, with the problem 'cover blocked'. Each manager's notice goes only once, until the notice mark is cleared.

## Profile must exist for the block

Lines 176-182

Asked as: no profile block error; This person has no profile; can't view submission block no profile; missing profile for block

If the person has no profile, viewing or saving the block fails with "This person has no profile."

## Cannot turn block off with a cover chosen

Lines 199-203

Asked as: turn off block and pick cover; cover with block off refused; choose cover only while blocked; unblock with cover set

When a request turns the block off and names a cover, Turbo refuses it with 'Choose who receives submissions only while submissions are blocked.'

## Turning the block off moves nothing back

Lines 199-217

Asked as: unblocking does not return items; items stay with cover after unblock; get my items back after block off; items not returned when unblocked

Turning a block off does not return items to the manager. Items already moved to the cover stay with the cover.

## Turning off a block that is already off changes nothing

Lines 204-206

Asked as: unblock already unblocked person; turn off block already off; switching off an open block; block off no change

Turning the block off for a person whose block is already off does nothing and gives no error.

## Turning the block off clears cover and notice

Lines 207-216

Asked as: clear cover when unblocking; block off clears cover and notice; who turned off block recorded; unblock saves without validation

Turning the block off clears the cover, who set the cover and when, and the block notice mark. Turbo records the person who turned it off and the time as the block setter. It saves without full field validation.

## Moving items to cover does not touch validation of other fields

Lines 214-216

Asked as: profile save fails on name space; old field value blocks save; validation stops cover change; name with space save error

When Turbo saves the profile or moves an item to the cover, it saves without validation. Old values in other fields, such as a name with a space, do not stop the change. Only the block fields or the approver change.

## Only a time sheet approver can turn the block on

Lines 219-227

Asked as: only approvers can block; block without tapr claim; I cannot turn on block; who may block submissions

A person without the tapr claim cannot turn on the block. Turbo refuses with 'Only a person who approves time sheets can block submissions.' The check runs only when the block was off.

## Cover defaults to the alternate manager

Lines 228-230

Asked as: default cover when blocking; alternate manager used as cover; no cover chosen when blocking; blocked with automatic cover

When the block is turned on without a cover, Turbo uses the person's alternate manager (alternate_manager) as the cover. This default applies only when the block was off.

## A block needs a cover

Lines 232-235

Asked as: block without cover refused; need someone to receive submissions; no cover no alternate manager; choose who receives submissions while blocked

If no cover is given and no alternate manager supplies one, Turbo refuses with 'Choose who receives submissions while they are blocked.'

## Saving the same cover again changes nothing

Lines 236-238

Asked as: same cover saved again; resave cover no change; cover already set nothing happens; same cover twice

When the block is already on and the cover is the same as the current cover, Turbo does nothing and moves no items.

## Saving a block records who and when

Lines 243-254

Asked as: who set my block and when; record cover setter; block notice cleared on save; when was cover set

Turning the block on sets the block setter and time only when it was off. Every save that sets a cover records the cover setter and time. It also clears the block notice mark, so a new notice can go out.

## A manager cannot cover for themselves

Lines 267-270

Asked as: cover myself; manager as own cover; choose another person can't cover; pick myself as cover

Choosing the manager as their own cover is refused with 'Choose another person. A manager can't cover for themselves.'

## Cover must be an existing user

Lines 271-273

Asked as: cover not a user; cover doesn't exist; unknown cover person; invalid cover name

A cover who is not a user is refused with 'This person doesn't exist.'

## Cover must be active, an approver and not blocked

Lines 274-287

Asked as: cover inactive or blocked; cover not approver; choose another person reason; cover is leaving or lacks tapr

Turbo refuses a cover who is inactive, lacks the tapr claim, or is blocked themselves. The message is 'Choose another person: ' followed by the reason. The codes are cover_not_active, cover_not_approver and cover_blocked.

## Which items move to the cover

Lines 290-323

Asked as: which items move to cover; pending timesheets and expenses moved; old cover items redirected; approved items stay put

Only pending items move: submitted, and not approved, rejected or committed. These are time sheets and expenses that wait on the manager. When the cover changes, items previously redirected from the manager to the old cover also move. Items assigned to the old cover for other reasons stay.

## Cover's own items stay and are counted as kept

Lines 294-304

Asked as: cover's own items; new cover submissions stay; items kept by cover; cover submitted timesheet not moved

Items submitted by the new cover are not moved, because nobody approves their own work. Those that wait on the manager stay there and are counted as kept. Those held by the previous cover stay with that person and are not counted.

## Expenses entered by a bookkeeper never move

Lines 306-322

Asked as: bookkeeper entered expense block; expense by bookkeeper not moved; someone else entered my expense; creator expense stays with bookkeeper

An expense that a bookkeeper entered for someone else goes to the bookkeeper, so a block never moves it. Only expenses with no creator or created by the owner move.

## Items held for another blocked manager stay

Lines 328-341

Asked as: manager covers another blocked manager; chained block items; second block items stay; items held for other blocked manager

Items that wait on the manager because the manager covers another blocked manager stay in place while that block is on with this manager as cover. Turbo never follows a second block. Once that block ends or changes cover, they move like the rest.

## Moved items record the original manager

Lines 348-355

Asked as: who was original approver; reassigned from manager; record original manager on item; moved item shows old manager

A moved item gets the cover as its approver and the blocked manager as its reassigned_from. Only the approver changes, and the save skips full validation.

## Moving items counts moved items per type

Lines 356-385

Asked as: how many items moved; moved and kept counts; save response counts; how many timesheets moved to cover

The save response reports how many time sheets and expenses moved to the cover (moved) and how many of the cover's own items stayed with the manager (kept).

## Date shows blank when never set

Lines 394-400

Asked as: block date blank; cover set date empty; no date for block; date never set shows blank

The block set and cover set dates show as empty when the profile has no value.

## Block state shows cover problems and covered managers

Lines 402-438

Asked as: cover problem on block state; who I cover for list; blocked managers I cover; candidates for cover

For a blocked person, the block state shows why the cover can no longer approve (cover_problem), if any. It also lists the blocked managers this person covers. It lists the people who may be chosen as cover.

## Block state shows approver status, alternate manager and who set it

Lines 402-419

Asked as: block status details; am I an approver; alternate manager in block state; who set my block

A person's submission block state includes whether they approve time sheets (is_approver, the tapr claim), their alternate manager, their cover, and who set the block and the cover and when. The state also lists the people who may be chosen as cover (candidates).

## Covered managers listed only while this person is blocked

Lines 420-433

Asked as: people covering for me; covering_for list empty; list of managers I cover; why my cover cannot approve

A blocked person's state lists the blocked managers who have chosen them as cover (covering_for), sorted by surname, then given name. A person who is not blocked gets an empty list. The state also shows any problem with their own cover (cover_problem).

## Expense submission from a bookkeeper is not routed

Lines 457-462

Asked as: bookkeeper expense routing; expense keeps approver on submit; expense entered for me not routed; submitting expense someone else created

An expense created by someone other than its owner keeps its approver and is not routed when it is submitted.

## Expense submission needs a profile

Lines 463-466

Asked as: expense submit no profile; no profile found for uid; expense fails no profile; can't submit expense profile missing

Submitting an expense for a person without a profile fails with 'no profile found for uid'.

## Expense goes to the manager's cover when the manager is blocked

Lines 467-476

Asked as: expense sent to cover; manager blocked expense redirect; expense approver changed to cover; expense goes to cover on submit

When an expense is submitted and the manager's block redirects it, Turbo sets the approver to the cover and records the manager as reassigned_from.

## Expense submission always goes to the current manager

Lines 477-496

Asked as: expense wrong approver on submit; manager changed approver reset; inactive approver expense; approver must have tapr

If the draft's approver is not the current manager, or the draft was redirected, Turbo resets the approver to the current manager and clears reassigned_from. This also applies to a draft saved under an earlier manager. It refuses if the manager is inactive ('the approver (your manager) is not an active user') or lacks tapr ('the approver must have the tapr claim').

## Submitter is told where the item went

Lines 499-512

Asked as: where did my submission go; who received my item; submit response approver name; item was redirected notice

The submit response gives the approver and the approver's name. It says whether the item was redirected. When it was, it gives the original manager and name.

## Notice is retried when nobody was told

Lines 518-537

Asked as: HR notice not sent; retry blocked manager notice; notice mark stuck; no notification queued

When a notice to HR and the blocked manager queues no notifications or fails, Turbo clears the mark. The next refused submission then tries again.
