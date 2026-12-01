<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/clients.md","sha256":"f0f325afa88e154730d48ae0567e1ce5b6907d9412582b10015c6649405e97ef","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/clients.md

## Who can list and view clients

Lines 7-17

Asked as: view client list; who can see clients; find a client record; browse clients without login

Any signed-in person can list clients and view a single client record. No claim is required.

## Who can create or update a client

Lines 19-31

Asked as: edit client details; change client info via api; who may add a client; can't save client changes

Only procurement (the job claim) can create or update a client through the API. Other signed-in people cannot.

## Who can delete a client, and when deletion is blocked

Lines 33-40

Asked as: delete a client; can't remove client; client delete blocked; remove client with open jobs

Only procurement (the job claim) can delete a client through the API. Turbo blocks the deletion while any job, project request or client invoicing profile (client_invoicing_information) still refers to the client.

## Client name is required and must be unique

Lines 47-47

Asked as: client name too short; duplicate client name error; name already taken; minimum length client name

A client needs a name of at least 2 characters (name). Two clients cannot have the same name, because of a unique index on name.

## Client business development lead is a single optional user

Lines 51-51

Asked as: assign client sales owner; bizdev contact for client; second lead on client; optional client account manager

A client can have at most one business development lead (business_development_lead), who must be a user. The field is optional.

## Client alias has a length limit

Lines 52-58

Asked as: client alias too long; how many characters alias; alias character limit; client nickname max length

The optional alias of a client holds at most 120 characters (alias). Address, city, province or state, postal code, country and phone are optional free text.

## Client unique name index

Lines 62-64

Asked as: two clients same name; clashing client names; client name conflict; unique client name rule

A unique index on the name field stops two clients from sharing a name.
