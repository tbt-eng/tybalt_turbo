<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/project_authorization_props.md","sha256":"14b1c84cc82c4bcd27857b993f837b28bb9e1f7b6ffbc55a05d648e050d166d1","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/project_authorization_props.md

## Who can list project authorization limit records

Lines 7-11

Asked as: list project approval limits; who can see all limits; view every project limit record; non-admin cannot list limits

Only a signed-in person with the admin claim can list records in project_authorization_props (the project approval limit records) through the API. Everyone else is refused.

## Who can view one project authorization limit record

Lines 13-17

Asked as: view one project limit; see a single approval limit; open project authorization record; limit record API access denied

Only a signed-in person with the admin claim can view a single project_authorization_props record through the API.

## Who can create a project authorization limit record

Lines 19-23

Asked as: add a project approval limit; create new project limit; cannot create limit record; set up approval limit for user

Only a signed-in person with the admin claim can create a project_authorization_props record through the API.

## Who can update a project authorization limit record

Lines 25-29

Asked as: edit project approval limit; change someone's project limit; update limit record API; modify project authorization fields

Only a signed-in person with the admin claim can update a project_authorization_props record through the API. The rule has no condition on the fields that the request changes.

## Nobody can delete project authorization limit records through the API

Lines 31-42

Asked as: delete project limit record; remove approval limit via API; cannot delete limit; limit disappeared when claim deleted

No rule allows deleting a project_authorization_props record through the API, so only a PocketBase superuser can. Turbo's own server code can still delete one. A record is also deleted automatically when its user claim (user_claim) is deleted (cascadeDelete).

## Each user claim can have only one project authorization limit

Lines 42-49

Asked as: two limits for same claim; duplicate project limit error; claim already has a limit; why can't I add second limit

A unique index (idx_pa_props_claim) on user_claim means that one user claim can have at most one project_authorization_props record. A second record for the same claim is refused. The user_claim field is required and takes one claim.

## Maximum project value must be a whole number of at least 1

Lines 43-43

Asked as: project limit zero rejected; decimal approval limit error; max value invalid; approval limit must be whole number

The max_value field (a person's project approval limit) is required. It must be a whole number from 1 to 9007199254740991, so 0 and decimals are refused.
