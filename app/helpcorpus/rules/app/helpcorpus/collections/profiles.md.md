<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/profiles.md","sha256":"28a0dc173a3c2d1f9759312b1d4cd111bc9f38fc0dd6a10cd6604681813dc1dc","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/profiles.md

## Who can list profiles

Lines 7-20

Asked as: see other people's profiles; profile list empty; who can list profiles; list shows no profiles

A signed-in person can list profiles only if one of these is true. The profile is their own (uid), or they are its manager. They hold the tame claim or the job claim (procurement). Or they hold the legacy_po_create_update claim and the profile's user has an active admin profile (active = true). Everyone else gets no profiles in a list.

## Who can view one profile

Lines 22-26

Asked as: open someone else's profile; view a single profile; can I see a profile; profile record access

Any signed-in person can view any single profile record. The list filter (own profile, manager, claims) does not apply to viewing one record.

## Who can create a profile

Lines 28-33

Asked as: add a profile for someone; create profile for colleague; make a new profile; create profile for another user

A signed-in person can create a profile only for themselves, with uid set to their own user id. They cannot create a profile for someone else through the API.

## Who can update a profile and which fields are locked

Lines 35-49

Asked as: edit my profile; change profile details; profile fields locked; manager cannot edit profile

Only the person whose profile it is (uid) can update it through the API. The request must not change uid. It must not change the submission block fields: do_not_accept_submissions, cover, block_set_by, block_set, cover_set_by, cover_set or block_notice_sent. Those fields change only through the submission block route. Not even the person's manager can update the profile through the API.

## Nobody can delete a profile through the API

Lines 51-53

Asked as: remove a profile; delete profile through api; profile deletion not allowed; get rid of profile

No delete rule exists, so nobody can delete a profile through the API. Only a PocketBase superuser, or Turbo's own server code, can delete one.

## Name format limits on a profile

Lines 59-61

Asked as: surname rejected; apostrophe in name; name too long; invalid characters in name

Surname and given name are required and must be 2 to 48 characters. Letters only, with hyphens. A surname may also contain an apostrophe between letters (such as O'Brien). A given name may not contain an apostrophe.

## Manager is required on a profile

Lines 62-65

Asked as: profile save fails no manager; who must be the manager; profile missing manager; which profile fields are optional

Every profile must have one manager (manager). The alternate manager, default division, default role and cover are optional, and each takes one value.

## Notification type and default expense payment type choices

Lines 66-71

Asked as: payment type dropdown options; email format choice; notification format options; allowed default payment types

Notification type (notification_type) is either email_text or email_html. Default expense payment type allows only OnAccount, Expense, CorporateCreditCard, Allowance, FuelCard, Mileage or PersonalReimbursement.

## One profile per user

Lines 82-84

Asked as: duplicate profile for user; two profiles same person; user already has profile; profile already exists

A unique index on uid means two profiles cannot belong to the same user. Each user has at most one profile.
