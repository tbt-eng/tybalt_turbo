<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/utilities/submission_block.go","sha256":"10bf469ce01f909dade980db9fa72460a275e3a7d46a414f5f17dcc00f840009","model":"claude-sonnet-5-5"} -->

# Rules in app/utilities/submission_block.go

## Block's cover rule: who approves is decided by the approver field

Lines 14-20

Asked as: who approves while manager blocked; manager away who signs off; change approver when manager out; items waiting on manager moved

A manager who blocks submissions (do_not_accept_submissions) chooses a cover. Turbo sets the approver of each time sheet or expense to the cover when it is submitted. Turbo also moves the items already waiting on the manager when the block is saved. Who may approve is still decided by the approver field alone.

## Refusal message when manager is blocked and cover cannot approve

Lines 31-33

Asked as: submission refused manager blocked; manager not accepting submissions error; error manager_blocked_cover_unavailable; can't submit, contact HR

Turbo refuses the submission with the message "<Manager name> isn't accepting submissions and the person covering for them can't approve right now. Please contact HR." When the manager has no name on their profile, Turbo uses "Your manager". The error code is manager_blocked_cover_unavailable.

## Cover problem wording

Lines 37-51

Asked as: why cover can't approve; cover not allowed to approve; covering manager can't sign off; reason cover rejected

Turbo describes why a cover can't approve in these words: "no one is chosen to cover", "they are no longer active", "they can no longer approve time sheets", "they aren't accepting submissions themselves", or "a manager can't cover for themselves". The last reason applies when a manager is saved as their own cover.

## Cover who cannot approve: reasons

Lines 57-83

Asked as: cover rejected my timesheet; no cover chosen error; cover lacks approver permission; cover blocked too why

A cover cannot receive submissions if no cover is chosen, the cover is no longer active, the cover lacks the time sheet approver claim (tapr), or the cover has blocked submissions themselves. Turbo checks these in that order when the item is submitted.

## Turbo does not follow the cover of a blocked cover

Lines 75-81

Asked as: cover also not accepting submissions; blocked cover passes to their cover; backup manager also blocking

If the cover has blocked submissions too, Turbo refuses the submission as a problem with the cover. It does not pass the item on to the cover's own cover.

## No redirect without a manager profile or block

Lines 88-96

Asked as: no manager profile submission; block off goes to manager; timesheet not redirected to cover

If the manager has no profile, or the block is off, the item goes to the manager. A user with no profile counts as not blocked.

## Submission refused when cover cannot approve

Lines 120-167

Asked as: submission refused cover unavailable; can't submit, manager blocked; HR contact cover can't approve

When the manager has blocked submissions and the cover cannot approve, Turbo refuses the submission. It shows: "<Manager name> isn't accepting submissions and the person covering for them can't approve right now. Please contact HR." It says "Your manager" if the manager has no name. The error code is manager_blocked_cover_unavailable.

## Items with no manager skip routing

Lines 136-140

Asked as: no manager approver blank; timesheet with no manager; approver empty on expense

When an item has no manager, Turbo leaves the approver empty and does not apply any block. The approver stays the manager given to Turbo.

## Manager's own submission is not covered by the block

Lines 138-140

Asked as: manager submitting own timesheet; my own expenses as manager; manager's own claim approver

When the submitter is the manager, or the item has no manager, Turbo does not redirect it. The approver stays as it was.

## Submission goes to cover when manager blocks submissions

Lines 148-171

Asked as: submission sent to cover; timesheet went to someone else; manager not accepting, who gets it

When a manager has blocked submissions (do_not_accept_submissions), Turbo sets the approver of a submitted time sheet or expense to the manager's cover. Turbo records the manager as the person it was reassigned from (Redirected, ReassignedFrom).

## Cover's own submission stays with the manager

Lines 151-155

Asked as: cover submits own timesheet; covering person's own expense; cover's own claim stays with manager

When the submitter is the manager's cover, the item stays with the manager even if the block is on, because nobody approves their own work. Turbo does not check the cover's eligibility in this case.

## Manager display name format

Lines 174-180

Asked as: manager name shown wrong; how manager name displays; name order in message

Turbo shows a manager's name in the refusal message as given name then surname, with extra spaces trimmed.

## Block notice is sent once per blocked manager

Lines 194-217

Asked as: why did HR get email; blocked manager notified twice; block notice sent

Turbo marks (block_notice_sent) that HR and the blocked manager were told that the cover can't approve. Only the first of several simultaneous refused submissions sends the notice, and only while the block is on and the mark is blank. Saving a new cover or turning the block off clears the mark.

## Saving a new cover or turning off the block clears the notice mark

Lines 194-198

Asked as: reset notice after new cover; notify HR again; turned off block notification

Turbo sends the notice to HR and the blocked manager only once. Saving a new cover or turning the block off clears the mark, so a later problem can send a new notice.
