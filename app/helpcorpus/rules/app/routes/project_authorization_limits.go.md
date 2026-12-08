<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/project_authorization_limits.go","sha256":"e728fad26adea97d677355462d6b0493a3a56407cff5575ba782f372705564cb","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/project_authorization_limits.go

## Who can see the project approval limits list

Lines 22-28

Asked as: project approvers page; who can approve project; see project approval limits; view approval limits list; who approves project values

Every signed-in user can read the list of project approval limits (the Project Approvers page). Staff use it to see who can approve a project value. The comment in the code says HR saves and removes limits through a separate route (approver_limits.go), and the collection API cannot write the props.

## A holder with no limit record shows no limit and cannot approve

Lines 30-35

Asked as: approver shows zero limit; no limit showing; can't approve project; limit shows 0; missing approval limit

Each row shows has_limit as true only when a project_authorization_props record exists for that person's claim assignment. When no record exists, has_limit is false and max_value shows 0. A holder with no limit record cannot approve project values.

## Which people appear on the project approvers list

Lines 32-43

Asked as: approver missing from list; inactive user not listed; who is on approvers list; deactivated person hidden; project approvers sorting

The list shows each person who holds the project authorization claim (project_authorization), has a profile, and has an active admin profile (active = 1). A person whose admin profile is not active does not appear. The list is sorted by surname, then given name, ignoring case.
