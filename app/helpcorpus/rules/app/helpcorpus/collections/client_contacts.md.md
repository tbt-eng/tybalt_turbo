<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/client_contacts.md","sha256":"530b532cb7b3f86bbba479b8d693c6ba23a29b863ad1c2777ef8a720fd7894e5","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/client_contacts.md

## Who can list and view client contacts

Lines 7-17

Asked as: view client contacts; who can see contacts; list contacts without login; contact list access

Any signed-in person can list client contacts and view a single client contact. A request with no signed-in user is refused.

## Only procurement can create client contacts

Lines 19-24

Asked as: add a new contact; create client contact; cannot add contact; why can't I add a contact

Only a signed-in person who holds the job claim (procurement) can create a client contact through the API. Other signed-in staff cannot.

## Only procurement can update client contacts

Lines 26-31

Asked as: edit client contact; change contact details; cannot edit contact; update contact not allowed

Only a signed-in person who holds the job claim (procurement) can update a client contact through the API. Other signed-in staff cannot.

## Deleting a client contact: procurement only, and only if unused

Lines 33-40

Asked as: delete a contact; remove client contact; cannot delete contact; contact still in use

Only procurement (the job claim) can delete a client contact through the API. Turbo refuses the delete when a job (jobs.contact), a project request (job_requests.contact) or a client invoicing profile (client_invoicing_information.contact) still uses the contact.

## Required fields on a client contact

Lines 46-50

Asked as: mandatory contact fields; contact needs surname; client contact required details; deleting client removes contacts

A client contact must have a surname (surname), a given name (given_name) and a client (client). Email is optional. Deleting the client also deletes its contacts (cascadeDelete).

## Client contact email must be unique when filled in

Lines 67-67

Asked as: duplicate contact email; email already used; same email two contacts; email taken contact

Two client contacts cannot have the same email address. A blank email is not checked, so many contacts can have no email (unique index on email where email is not empty).
