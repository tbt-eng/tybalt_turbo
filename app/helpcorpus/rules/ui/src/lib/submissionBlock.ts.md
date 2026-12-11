<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/submissionBlock.ts","sha256":"caeb963f3d24298a99bb406ecca14088871121598329a31516e487c34a7efe8a","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/submissionBlock.ts

## Cover who can no longer approve

Lines 20-22

Asked as: cover can no longer approve; cover lost approval rights; cover not an approver anymore; cover problem warning

The block state reports a cover_problem when the cover can no longer approve. The field is empty when the cover can approve.

## Who can be chosen as cover

Lines 27-28

Asked as: who can be my cover; choose a cover approver; cover dropdown empty; pick someone to cover

The people who may cover are active approvers who are not blocked themselves.

## Cover who is also blocked leaves staff unable to submit

Lines 29-31

Asked as: staff cannot submit; can't submit timesheets; blocked cover stops submissions; cover is blocked too

If a cover is blocked too, the staff of the manager they cover cannot submit. Someone must choose another cover for that manager. The state lists these managers as covering_for.

## Cover is sent only when the manager is blocked

Lines 46-55

Asked as: cover not saved; blocking off keeps cover; turning off block cover; cover sent on save

When a manager turns on blocking (do_not_accept_submissions), the save request sends the chosen cover. When blocking is off, Turbo sends an empty cover, so no cover is kept.

## Save summary says what moved to the cover

Lines 57-74

Asked as: how many items moved; what moved to cover; save summary counts; moved items message

After a block is saved, Turbo says how many time sheets and expenses moved to the cover. It says "Moved X to <cover>." and counts only time sheets and expenses above zero.

## Cover's own items stay with the manager

Lines 75-80

Asked as: cover's own expenses stayed; my items not moved; cover submissions still with me; why didn't my items move

Items that the cover submitted stay with the blocked manager. The summary says they stayed "because nobody approves their own."

## Save summary when blocking ends or nothing moved

Lines 81-83

Asked as: submissions accepted again; block turned off message; where do submissions go now; nothing moved after save

When the manager turns blocking off, the summary adds "Submissions are accepted again." When blocking is on and nothing moved or stayed, it says "Submissions go to <cover>."

## Submitter notice when item goes to the cover

Lines 95-103

Asked as: why was my timesheet redirected; notice my expense went elsewhere; submission sent to another approver; manager not accepting submissions

When a time sheet or expense goes to the cover, Turbo shows the submitter a notice: "<manager> isn't accepting submissions. Your <item> was sent to <approver>." When it goes to the manager, Turbo shows no notice.
