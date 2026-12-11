<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/profiles.md","sha256":"01ea53d6fb962c70999f422c3ef9086a724c2f80880447a3228ae35ceac15a1c","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/profiles.md

## Who can list profiles

Lines 10-19

Asked as: see who I manage; list of profiles; which profiles can I see; colleagues' profiles not showing; staff list missing people

A signed-in person can list their own profile (uid is theirs) and the profiles of staff they manage (manager is theirs). Staff with the tame claim or the job claim (procurement) can list all profiles. A person with the legacy_po_create_update claim can list only profiles whose user has an active admin profile (active = true). Nobody else gets other people's profiles in a list.

## Who can view one profile

Lines 25-25

Asked as: open someone's profile; view a profile; look up a person's details; see another person's profile; profile page access

Any signed-in person can view any single profile record. Unlike the list rule, the view rule has no further filter.

## Who can create a profile

Lines 31-32

Asked as: make a profile for myself; create my profile; new profile for someone else; add a profile for a colleague; profile creation error

A signed-in person can create a profile only for themselves: the uid must be their own user id. Nobody can create a profile for someone else through the API.

## Who can update a profile and what stays locked

Lines 38-48

Asked as: change my profile details; edit my name on profile; can't save profile changes; profile update blocked; change profile owner

Only the person whose profile it is (uid is theirs) can update it through the API. The request must not change uid. It must also not change the submission block fields: do_not_accept_submissions, cover, block_set_by, block_set, cover_set_by, cover_set or block_notice_sent. Those fields change only through the submission block route.

## Nobody can delete a profile through the API

Lines 53-53

Asked as: remove a profile; delete my profile; get rid of old profile; profile deletion not working; erase a profile record

The profiles collection has no delete rule, so nobody can delete a profile through the API. Only a PocketBase superuser or Turbo's own server code can delete one.

## Profile name format limits

Lines 60-61

Asked as: name rejected on profile; apostrophe in surname; name too long for profile; invalid characters in name; O'Brien name error

Surname and given name are required and must be 2 to 48 characters. Both allow only letters and hyphens. A surname also allows an apostrophe between letters, such as O'Brien. A given name does not allow an apostrophe.

## Profile requires a manager; one profile per user

Lines 62-84

Asked as: profile without a manager; two profiles same person; duplicate profile; set who my manager is; profile needs manager

A profile must have a manager (required, one user). A unique index on uid means each user can have only one profile.

## Profile notification type and default payment type values

Lines 66-71

Asked as: notification type options; default payment type wrong; email format for notifications; payment type not accepted; choose default expense payment

Notification type accepts only email_text or email_html. Default expense payment type accepts only OnAccount, Expense, CorporateCreditCard, Allowance, FuelCard, Mileage or PersonalReimbursement.
