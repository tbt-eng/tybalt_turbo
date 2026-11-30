<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/project_authorization_limits.go","sha256":"52aeb67166824c47ef88fd574976beec7d110f3a61e963101ca731ea912357cd","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/project_authorization_limits.go

## Who can see the project approvers and their limits

Lines 21-27

Asked as: who can see approvers; view project approvers list; see who approves projects; everyone can read approvers

Every signed-in user can read the Project Approvers list. Staff use it to see who can approve a project value. Admins still save the limits through the props collection (project_authorization_props), which only admins can access.

## Approver with no limit record shows no limit and cannot approve

Lines 29-40

Asked as: no limit shown; approver has no limit; cannot approve project value; limit shows zero

A holder of the project authorization claim with no limit record (no props record) shows has_limit false and a max value of 0. Turbo treats that person as having no limit, so that person cannot approve a project value.

## Which people the project approvers list includes

Lines 31-42

Asked as: missing from approvers list; inactive admin not listed; who appears in approver list; approver list sorting

The list shows each holder of the project authorization claim (project_authorization) who has a profile and an active admin profile (active = 1). A holder whose admin profile is not active does not appear. Turbo sorts the list by surname, then given name, ignoring case.
