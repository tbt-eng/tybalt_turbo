<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/project_authorization_props.md","sha256":"78d8d6bfbe748ce21d3c96b308d1d5176830e2e405827885a626c496cbfee057","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/project_authorization_props.md

## Who can list or view project authorization limit records

Lines 7-17

Asked as: who can see project authorization limits; list project authorization records; view authorization limit records; non admin cannot see limits; admin claim access to limits

Only a signed-in person who holds the admin claim can list the project_authorization_props records. The same filter decides who can view one record. Everyone else gets nothing through the API.

## Nobody can create, update or delete project authorization limits through the API

Lines 19-29

Asked as: cannot edit authorization limit; create project authorization limit via API; delete authorization limit; update limits API forbidden; superuser change authorization limits

The project_authorization_props collection has no create, update or delete rule. Nobody can do these actions through the API, except a PocketBase superuser. Turbo's own server code can still do them.

## Project authorization limit must be a whole number from 1

Lines 38-39

Asked as: authorization limit value rejected; max value zero not allowed; negative limit refused; limit must be whole number; max value required authorization

Each record's maximum value (max_value) is required. It must be a whole number of at least 1 and at most 9007199254740991. Zero and negative values are refused.

## Each user claim has at most one project authorization limit

Lines 38-45

Asked as: two limits for same user; duplicate authorization limit user; user already has a limit; unique user claim limit; limit deleted when user claim removed

Each record is linked to one user claim (user_claim), which is required. A unique index (idx_pa_props_claim) means that two records can't point to the same user claim. Turbo deletes the record when its user claim is deleted (cascadeDelete).
