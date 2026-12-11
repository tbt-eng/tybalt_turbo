<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/user_defaults.go","sha256":"907293fff46adbc909d391b6abba5e09ad2080cfecccf08939763245745ce97f","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/user_defaults.go

## Defaults Turbo fills in for a user come from their profiles

Lines 35-53

Asked as: default division; default expense payment type; personal reimbursement permission; user profile defaults; blank default branch

Turbo returns the signed-in user's default division, default role and default expense payment type from their profile. It returns their default branch and the personal reimbursement permission (allow_personal_reimbursement) from their admin profile. A value that is missing comes back blank, and the permission comes back false (0).

## Submission block banner shows who covers

Lines 35-53

Asked as: submissions blocked banner; who covers for me; my cover person; do not accept submissions; cover name missing

Turbo returns whether the user blocks submissions (do_not_accept_submissions), the id of their cover and the cover's name (given name and surname). The cover name is built from the cover's profile and is blank when the user has no cover.

## Cover problem warning appears only while submissions are blocked

Lines 57-63

Asked as: cover warning not showing; cover can't approve; staff can't submit warning; cover problem banner; block submissions cover issue

Turbo checks whether the cover can approve only when the user blocks submissions. If the cover has a problem, it returns the problem in plain words (cover_problem) so the banner can warn that the user's staff can't submit. While the block is off, the cover problem is blank. The rules for what counts as a problem are in utilities.CoverProblem.
