<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/submissionBlock.ts","sha256":"09b479336f7bf7201c8d5117725ba989f4728f4028e1ce6ae0faec48df617946","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/submissionBlock.ts

## Candidates for cover are active approvers who are not blocked

Lines 20-29

Asked as: who can be cover; cover candidates; who can I pick as cover; blocked approver can't cover; cover not approving anymore

The people who can be chosen as cover are active approvers who are not blocked themselves. The server provides this list (candidates). The state also reports a cover_problem when the current cover can no longer approve.

## Saving a submission block clears the cover when the block is off

Lines 43-52

Asked as: cover still set after unblock; turned off block but cover stays; remove cover when block off; block off cover cleared; cover left over

When a manager saves the submission block (do_not_accept_submissions), Turbo sends the cover only if the block is on. If the block is off, Turbo sends an empty cover, so no cover stays set.

## Block save summary says what moved to the cover

Lines 54-71

Asked as: how many moved to cover; what got moved to cover; moved count summary; sheets and expenses moved; save message counts

After a save, Turbo says how many time sheets and expenses moved to the cover, as "Moved X to <cover>." It names a count only if it is above 0, and it uses the singular for 1. It joins time sheets and expenses with "and".

## Block save summary says what stayed with the manager

Lines 72-77

Asked as: my items went back to me; why did my submissions stay with me; cover's own items stayed; items not forwarded to cover; nobody approves their own

When some items stayed, Turbo says "<items> from <cover> stayed with <manager>, because nobody approves their own." An item that the cover submitted stays with the manager, because no one approves their own item.

## Block save summary when block is off or nothing moved

Lines 78-80

Asked as: submissions accepted again message; summary after turning block off; where do submissions go now; block on nothing moved message; submissions go to cover message

When the block is off, the summary ends with "Submissions are accepted again." When the block is on and nothing moved or stayed, the summary says "Submissions go to <cover>."

## Submitter notice when item goes to the manager's cover

Lines 92-99

Asked as: my timesheet was redirected; why did my expense go to someone else; submitter notice sent to approver; isn't accepting submissions message; my sheet went to another approver

When a time sheet or expense is redirected to the cover, Turbo shows the submitter: "<manager> isn't accepting submissions. Your <item> was sent to <approver>." When the item goes to the manager, Turbo shows no notice.
