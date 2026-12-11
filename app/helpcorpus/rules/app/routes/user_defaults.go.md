<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/user_defaults.go","sha256":"d9d738d55093f667b6f3da31064f50d6c922c8fc397059e76192c9eb20143f85","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/user_defaults.go

## Submission block banner shows cover and cover name

Lines 16-42

Asked as: submission block banner; cover name blank; who is my cover; do not accept submissions

Turbo returns whether the person blocks submissions (do_not_accept_submissions), the id of their cover, and the cover's name (given name and surname, trimmed). The cover and cover name are blank when the person has no cover set, for example while the block is off.

## User defaults come from profile and admin profile

Lines 25-53

Asked as: my default division; default expense payment type; my default branch; personal reimbursement permission

Turbo returns the signed-in person's own defaults: default division, default role and default expense payment type come from their profile. Default branch (default_branch) and the personal reimbursement permission (allow_personal_reimbursement) come from their admin profile. It returns only the requester's own record.

## Missing defaults come back blank or false

Lines 30-45

Asked as: defaults are empty; no profile defaults; blank default branch; missing default role

When a person has no profile or admin profile, or a field is empty, Turbo returns a blank value for the division, role, payment type and branch. The personal reimbursement permission and the do-not-accept-submissions flag then default to false (0).
