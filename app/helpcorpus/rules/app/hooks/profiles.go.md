<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/profiles.go","sha256":"be078412170f70c3c80a43fe5bea8b7c752b0123604bbe07f3c4ae5ae469f52a","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/profiles.go

## Block submission fields cannot be written through the profile API

Lines 11-42

Asked as: cannot change submission block; block submissions field locked; use submission block controls; profile api won't save cover; do not accept submissions error

Turbo refuses a profile create or update that sets or changes a block submissions field (do_not_accept_submissions, cover, block_set_by, block_set, cover_set_by, cover_set, block_notice_sent). The message is "use the submission block controls to change this". These fields change only through the submission block route.

## Profile must have an active default division

Lines 64-70

Asked as: default division inactive; profile default division error; can't save default division; division not active profile; default_division refused

When a profile is created or updated, Turbo checks the default division (default_division) with EnsureActiveDivision. A refusal is reported on the default_division field. The exact test and message are in EnsureActiveDivision, which is in another file.

## Profile manager must be an active user

Lines 75-87

Asked as: profile manager not active; manager must be active user; set manager fails; manager user inactive error; can't assign profile manager

When a profile is saved with a manager, Turbo refuses it if the manager is not an active user. The message is "manager must be an active user". A profile with no manager skips this check.

## Profile manager must hold the tapr claim

Lines 88-97

Asked as: manager missing tapr; manager no tapr claim; tapr permission manager error; manager can't be assigned profile; manager lacks tapr

When a profile is saved with a manager, the manager must have the tapr claim. Otherwise Turbo refuses with "manager must have tapr claim". The active check runs before the claim check.

## Alternate manager must be an active user

Lines 99-110

Asked as: alternate manager inactive; backup manager not active; alternate manager save error; alternate manager user disabled; can't set alternate manager

When a profile is saved with an alternate manager (alternate_manager), Turbo refuses it if that person is not an active user. The message is "alternate manager must be an active user". A profile with no alternate manager skips this check.

## Alternate manager must hold the tapr claim

Lines 112-121

Asked as: alternate manager no tapr; backup manager tapr claim; alternate manager permission error; alternate manager lacks tapr; second manager tapr missing

When a profile is saved with an alternate manager, that person must have the tapr claim. Otherwise Turbo refuses with "alternate manager must have tapr claim".
