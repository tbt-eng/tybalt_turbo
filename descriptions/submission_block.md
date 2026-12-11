# Submission block and cover

Issue #143. A manager who is away turns on **Do Not Accept Submissions** and chooses a **cover**. While the block is on, the time sheets and expenses of the manager's staff go to the cover. Purchase orders are not affected.

Only a person with the `tapr` claim can be a manager, so only a `tapr` holder can turn the block on.

## Fields

All on the manager's own `profiles` record.

| Field                       | Meaning                                                                                                                                                       |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `do_not_accept_submissions` | The block is on.                                                                                                                                              |
| `alternate_manager`         | The manager's usual choice of cover. It does nothing on its own. Turbo offers it when the block is turned on. Only `tapr` holders see it on the profile page. |
| `cover`                     | Who receives submissions while the block is on. Blank while it is off.                                                                                        |
| `block_set_by`, `block_set` | Who last turned the block on or off, and when.                                                                                                                |
| `cover_set_by`, `cover_set` | Who last chose the cover, and when.                                                                                                                           |
| `block_notice_sent`         | When HR and the manager were last told that the cover can't approve.                                                                                          |

`time_sheets.reassigned_from` and `expenses.reassigned_from` name the blocked manager that an item was moved or redirected away from.

`cover` and the five fields below it are hidden fields: a profile record read through the collection API does not show them. `do_not_accept_submissions` is readable.

## Who can change it

`GET` and `POST /api/submission_block/{uid}` (`app/routes/submission_block.go`). The person, and holders of `hr` or `admin`, can read and save it. The profiles update rule and the profile hook refuse `do_not_accept_submissions` in an ordinary profile update; the hidden fields in such an update are dropped.

The cover must be active, hold `tapr`, not be the manager, and not block submissions themselves. Turning the block off clears the cover.

## Saving the block

In one transaction, Turbo moves the manager's pending items (submitted, not approved, rejected or committed) to the cover and sets `reassigned_from`. The save returns how many items moved and how many stayed.

- The cover's own items stay with the manager, because nobody approves their own work.
- When the cover changes, the items that the old cover held for the manager move to the new cover. The new cover's own items stay with the old cover.
- Items that the manager holds as the cover of another blocked manager stay, while that block is on. Turbo never follows a second block. Once that block has ended, they move like the rest.
- A bookkeeper-entered expense goes to its creator and never moves.
- Turning the block off moves nothing back.

## Submitting while the manager is blocked

`utilities.RouteSubmission` decides the approver when a week is bundled (`bundle_timesheet.go`) and when an expense is submitted (`submit_record.go`). An expense follows the submitter's current manager at submit, whatever approver the draft holds.

- The item goes to the cover, with `reassigned_from` set. Both routes return `approver`, `approver_name` and `redirected`, and the page tells the submitter who received it.
- The cover's own submission goes to the manager.
- If the cover can't approve (inactive, no `tapr`, or blocked), Turbo refuses the submission with code `manager_blocked_cover_unavailable`. The time entries stay unbundled and the expense stays a draft.

## Telling HR

On a refused submission, Turbo sends `submission_cover_unavailable` to every active `hr` holder and to the manager. It sends it once: `block_notice_sent` marks it. The mark clears when the cover changes, the block is turned off, a submission reaches the cover, or nothing could be sent.

When a person who covers for a blocked manager turns on their own block, Turbo sends the same notice at once for that manager.

A rejection email for a time sheet or expense goes to the approver on the item, which is the cover for a moved or redirected item.

## What people see

- **Submissions card** (`SubmissionBlockEditor.svelte`) on the profile page, and on the admin profile page for `hr` and `admin`: the checkbox, the **Cover** picker, who set each, what the last save moved, and a warning when the cover can't approve or when the person covers for a blocked manager.
- **Banner** (`MessageBar.svelte`): a `tapr` holder who blocks submissions and has a cover sees it on every page. It names the cover and can't be dismissed. It is red when the cover can't approve. `/api/users/defaults` gives it the state.

## Limits

- A notice that reached some recipients and failed for others is not sent again.
- The banner follows a change made by someone else at the next refresh of the user's defaults.
- The migration turned off every block that was on before, because a block now needs a cover.
