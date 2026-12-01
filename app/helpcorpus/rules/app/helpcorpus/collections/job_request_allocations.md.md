<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/job_request_allocations.md","sha256":"4f98f8a0c32670c6d16f4f16ffbdc2314c9c89f3139fb0dc4bcf69b9546f7507","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/job_request_allocations.md

## Who can list or view project request division allocations

Lines 7-17

Asked as: who can see allocations; can't see division allocation; view allocation access denied; why can't I open allocation; allocation visible to whom

A signed-in person can list and view a division allocation (job_request_allocations record) in three cases. They are the creator of its project request (request.creator). They hold the procurement claim (the job claim). Or they are the request's selected approver (request.approver) and hold the project authorization claim (project_authorization). Everyone else is refused.

## Nobody can create, update or delete allocations through the API

Lines 19-29

Asked as: edit allocation through api; api allocation update forbidden; can't change allocation records; delete allocation via api; create allocation api refused

No one can create, update or delete a division allocation (job_request_allocations record) through the API, except a PocketBase superuser. Turbo's own server code can still change these records.

## Allocation needs a request and a division; hours are whole numbers

Lines 31-40

Asked as: allocation without division; hours must be whole number; decimal hours allocation; allocation deleted with request; optional hours on allocation

Each division allocation must name a project request (request) and a division. Hours (hours) are optional and must be whole numbers. Turbo deletes an allocation when its project request is deleted (cascadeDelete).

## A project request lists each division only once

Lines 42-46

Asked as: duplicate division on request; same division twice; two allocations same division; request already has division; division listed twice

A project request cannot have two allocations for the same division. The unique index idx_request_division covers the request and division together.
