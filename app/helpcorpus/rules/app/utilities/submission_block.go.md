<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/utilities/submission_block.go","sha256":"02c60ee9ed077670c71287c54dde58b085f418cd00a9de2fd9bbd845bc48027b","model":"claude-sonnet-5-5"} -->

# Rules in app/utilities/submission_block.go

## Cover must be active, approve time sheets and not be blocked

Lines 22-83

Asked as: no cover chosen; cover not approving; cover can't approve time sheets; manager covering for themselves; cover is inactive

Cover can receive a blocked manager's submissions only if they are chosen, active, hold the time sheet approval claim (tapr) and are not blocked themselves. Otherwise Turbo records a reason: missing, inactive, no_tapr or blocked. A save of the block also refuses the manager as their own cover (self).

## Refusal message when blocked manager's cover can't approve

Lines 31-33

Asked as: submission refused manager blocked; manager not accepting submissions; error manager_blocked_cover_unavailable; can't submit, manager blocked; contact HR submission refused

When the manager is blocked and the cover can't approve, Turbo refuses the submission with error code manager_blocked_cover_unavailable. The message is "<Manager name> isn't accepting submissions and the person covering for them can't approve right now. Please contact HR." It says "Your manager" if the name is blank.

## Plain-words reasons why cover can't approve

Lines 35-51

Asked as: why cover can't approve; no one covering for manager; cover not accepting submissions; cover no longer active; reason cover unavailable

Turbo describes the problems in words: 'no one is chosen to cover', 'they are no longer active', 'they can no longer approve time sheets', 'they aren't accepting submissions themselves', and 'a manager can't cover for themselves'.

## User with no profile is not blocked

Lines 85-96

Asked as: user without profile blocked; no profile blocked check; new user blocked status; profile missing do not accept

When Turbo checks whether someone is blocked (do_not_accept_submissions) and they have no profile, it treats them as not blocked.

## Turbo never follows the cover of a blocked cover

Lines 110-112

Asked as: cover is also blocked; blocked cover passes on; submission bounced from cover; cover's cover approval

If the cover is themselves blocked, Turbo does not pass the item on to their cover. It refuses the submission.

## Refusal message names the manager or says 'Your manager'

Lines 113-126

Asked as: refusal message shows my name; says your manager; blank manager name error; who is not accepting submissions

When a submission is refused because the manager is blocked and their cover can't approve, Turbo shows: "<name> isn't accepting submissions and the person covering for them can't approve right now. Please contact HR." The name is the manager's given name and surname. When the name is blank, Turbo says "Your manager" instead (SubmissionRefusal).

## Manager's own submission is not covered by their block

Lines 136-140

Asked as: manager submitting own time sheet; manager's own submission blocked; no manager set on submission; block doesn't move my approval

When the submitter is the manager, or no manager is given, the item stays with that manager. The block does not redirect it.

## Manager without profile or with no block gets no redirect

Lines 141-150

Asked as: manager block off still goes; no profile manager approval; manager not blocked routing; approval goes to manager normally

If the manager has no profile, or the block is off, the item goes to the manager as usual.

## Blocked manager's submissions go to their cover

Lines 148-178

Asked as: manager blocked, sent to cover; submission moved to cover; blocked manager's approvals reassigned; cover receives manager's submissions

When the manager has the block on and the cover can approve, Turbo sets the item's approver to the cover. It records the manager as the person it was reassigned from.

## Cover's own submission stays with the manager

Lines 151-155

Asked as: cover submitting own time sheet; cover's own submission goes to manager; covering manager sends own work; who approves cover's timesheet

When the submitter is the manager's cover, the item stays with the blocked manager, because nobody approves their own work. Turbo does not check the cover in this case.

## Blocked manager with a cover problem: submission refused, not redirected

Lines 156-167

Asked as: submission refused not redirected; manager blocked and cover unavailable; refused submission reason cover; item not sent to manager

When the manager has the block on and the cover can't approve, Turbo refuses the submission (SubmissionRefusal). The refusal carries the manager, the cover and the reason (Problem). The item is not sent to the manager.

## Successful redirect clears the notice mark

Lines 168-174

Asked as: notice flag cleared after redirect; block notice reset; notified HR again after fix; notice mark removed cover ok

When a blocked manager's cover can approve and a notice mark (block_notice_sent) is set, Turbo clears it. A later problem then notifies HR and the manager again.

## Redirected submission records the manager it was reassigned from

Lines 175-178

Asked as: reassigned from which manager; redirected submission approver; who was submission moved from; route marked redirected

When a blocked manager's submission goes to the cover, Turbo sets the approver to the cover. It marks the route as redirected and records the manager as the person it was reassigned from (ReassignedFrom).

## Display name is given name and surname

Lines 181-199

Asked as: name shows wrong order; display name first last; name blank on profile; user name format

Turbo shows a person's name as the given name and the surname, with spaces trimmed. A user with no profile has a blank name.

## Only one notice is sent for a refused cover

Lines 201-226

Asked as: duplicate notice to HR; HR emailed many times; manager notified repeatedly; multiple refusal emails sent

Turbo sets the notice mark only if the block is on and the mark is blank. This happens in one statement, so only one of several simultaneous refused submissions sends the notice to HR and the manager.

## Notice mark is cleared so the next refusal notifies again

Lines 201-237

Asked as: notify HR again; notice not sent again; resend block notice; reset notification after saving cover

Clearing the notice mark makes the next refused submission tell HR and the manager again. Saving a new cover, turning the block off, a submission the cover receives, or a notice that could not be sent also clears it.
