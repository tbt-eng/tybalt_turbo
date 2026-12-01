<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/absorb_proposals.md","sha256":"3a6304fc8de311903d46fb20f0c74b5164bc85aaf840674e404bbcc8e0ebe070","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/absorb_proposals.md

## Nobody can list absorb proposals through the API

Lines 7-9

Asked as: list absorb proposals API; cannot see absorb proposals; API returns no absorb proposals; read all absorb proposals

The absorb proposals collection (absorb_proposals) has no list rule. Nobody can list its records through the API, except a PocketBase superuser. Turbo's own server code can still read them.

## Nobody can view one absorb proposal through the API

Lines 11-13

Asked as: view single absorb proposal; open one absorb proposal record; API cannot fetch absorb proposal; absorb proposal not showing

The absorb proposals collection (absorb_proposals) has no view rule. Nobody can view a single record through the API, except a PocketBase superuser. Turbo's own server code can still read them.

## Nobody can create absorb proposals through the API

Lines 15-17

Asked as: create absorb proposal API; API rejects new absorb proposal; cannot add absorb proposal; POST absorb proposal forbidden

The absorb proposals collection (absorb_proposals) has no create rule. Nobody can create a record through the API, except a PocketBase superuser. Turbo's own server code can still create them.

## Nobody can update absorb proposals through the API

Lines 19-21

Asked as: edit absorb proposal API; update absorb proposal forbidden; change absorb proposal record; API denies absorb proposal edit

The absorb proposals collection (absorb_proposals) has no update rule. Nobody can change a record through the API, except a PocketBase superuser. Turbo's own server code can still change them.

## Nobody can delete absorb proposals through the API

Lines 23-25

Asked as: delete absorb proposal API; remove absorb proposal record; absorb proposal delete forbidden; cannot erase absorb proposal

The absorb proposals collection (absorb_proposals) has no delete rule. Nobody can delete a record through the API, except a PocketBase superuser. Turbo's own server code can still delete them.

## Absorb proposal collection type and status values

Lines 32-39

Asked as: absorb proposal allowed types; absorb proposal status options; what statuses does absorb proposal have; collection_name clients vendors contacts

An absorb proposal (absorb_proposals) is for one of three kinds of record: clients, client_contacts or vendors (collection_name). Its status (status) is one of pending, accepted, declined, withdrawn or obsolete.

## Absorb proposal text length limits

Lines 38-42

Asked as: absorb proposal reason too long; decision comment character limit; absorb proposal text maximum length; reason field size limit

The reason (reason) and the decision comment (decision_comment) on an absorb proposal each hold at most 1000 characters.
