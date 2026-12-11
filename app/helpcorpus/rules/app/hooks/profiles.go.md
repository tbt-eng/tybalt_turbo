<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/profiles.go","sha256":"9afb8288673e70ef04531a320cbabca21072bb4397e11721c04b36de3c63b553","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/profiles.go

## Submission block fields can't be changed by editing a profile

Lines 11-42

Asked as: can't edit submission block; profile won't save submission block; change submission block field; block submissions from profile

Turbo refuses a profile create or update that sets or changes a submission block field. These fields are do_not_accept_submissions, cover, block_set_by, block_set, cover_set_by, cover_set and block_notice_sent. The message is "use the submission block controls to change this". A person must use the submission block controls (the submission block route) instead.

## Profile default division must be an active division

Lines 64-70

Asked as: default division error; division not active on profile; profile division invalid; can't set default division

When a profile is created or updated, Turbo checks the default division (default_division) with EnsureActiveDivision. A validation error on default_division blocks the save. The exact rule for what counts as active is in that function, which is in another file.

## Profile manager must be an active user

Lines 75-87

Asked as: manager not active; profile manager error; inactive manager on profile; manager won't save

When a profile has a manager, the manager must be an active user. Otherwise Turbo refuses the save with the message "manager must be an active user". A profile with no manager skips this check.

## Profile manager must have the tapr claim

Lines 88-97

Asked as: manager has no tapr; manager missing time sheet approver; profile manager approver claim; tapr error on profile

The manager on a profile must hold the time sheet approver claim (tapr). Otherwise Turbo refuses the save with the message "manager must have tapr claim". Turbo checks this on every create or update of a profile that has a manager.

## Alternate manager is checked only when set or changed

Lines 99-107

Asked as: alternate manager stopped working; old alternate manager blocks edit; profile edit fails alternate; inactive alternate still saved

Turbo checks the alternate manager (alternate_manager) only when the profile is new or the alternate manager value changed. A stored alternate manager who has since become inactive or lost the tapr claim does not stop other edits to the profile. The submission block checks the cover when the block is saved.

## Alternate manager must be an active user

Lines 108-117

Asked as: alternate manager inactive; backup manager not active; alternate manager error; alternate approver disabled

When an alternate manager is set or changed on a profile, that person must be an active user. Otherwise Turbo refuses the save with the message "alternate manager must be an active user".

## Alternate manager must have the tapr claim

Lines 119-127

Asked as: alternate manager no approver rights; backup manager lacks tapr; alternate manager missing claim; alternate can't approve timesheets

When an alternate manager is set or changed on a profile, that person must hold the tapr claim. Otherwise Turbo refuses the save with the message "alternate manager must have tapr claim".
