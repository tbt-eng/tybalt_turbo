<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/client_invoicing_information.md","sha256":"4497be8d776bd761a8816f180f104c722da421f6223f38a2354ea8ba6fb7a452","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/client_invoicing_information.md

## Who can list and view invoicing profiles

Lines 7-17

Asked as: see invoicing profiles; who can view billing details; list client billing info; open a billing profile

Any signed-in person can list invoicing profiles (client_invoicing_information) and view one. No claim is needed.

## Who can create an invoicing profile

Lines 19-23

Asked as: add a new billing profile; cannot create invoicing profile; need time claim to make profile; make a new client invoice details

A signed-in person who holds the procurement claim (the job claim) or the time claim can create an invoicing profile (client_invoicing_information). Other people cannot create one through the API.

## Who can update an invoicing profile

Lines 25-29

Asked as: edit billing profile; change invoicing details; cannot update billing info; time claim can't edit profile

Only a signed-in person with the procurement claim (the job claim) can update an invoicing profile. The time claim does not allow updates, though it allows creating a profile.

## Who can delete an invoicing profile and when it is blocked

Lines 31-35

Asked as: remove billing profile; delete invoicing profile fails; profile still used by job; why can't I delete billing details

Only procurement (the job claim) can delete an invoicing profile. Turbo refuses the delete when any job (jobs.invoicing_information) or project request (job_requests.invoicing_information) still uses the profile.

## Invoicing profile required fields and billing name choices

Lines 44-50

Asked as: invoice profile missing client; billing name options; billing profile required fields; invoice name too long

An invoicing profile must have a client and a contact. The name can be at most 120 characters. The billing name (billing_name) is either 'name' or 'alias'.
