<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/admin_profiles_save.go","sha256":"6a88886d9f8324009ba563353801875d193f4b938c1cac47de685f3ef84ffe5a","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/admin_profiles_save.go

## Project approval limit errors show on the project approval limit field

Lines 29-31

Asked as: project approval limit error; limit error on wrong field; admin profile validation error; max value field error

When Turbo refuses a save because of the project approval limit, it reports the error on the field project_authorization_max_value. The message that Turbo gives is "admin profile validation error". The limit is part of the request for a save with claims.

## Project approval limit left out keeps stored limit; null clears it

Lines 33-54

Asked as: leave limit blank; clear approval limit; null approval limit; limit not changing on save

When an admin saves an admin profile with claims, a project approval limit (project_authorization_max_value) that the request leaves out means keep the stored limit. A limit sent as null means no limit. For a holder of the project approval claim (project_authorization), null is refused as 'A project approver needs a project approval limit.'

## HR can edit a set list of profile fields

Lines 56-72

Asked as: what can HR edit; HR profile fields; HR edit salary and phone; edit payroll fields

A holder of the hr claim can edit: active, allow_personal_reimbursement, default_branch, default_charge_out_rate, job_title, mobile_phone, off_rotation_permitted, opening_date, opening_op, opening_ov, payroll_id, personal_vehicle_insurance_expiry, salary, skip_min_time_check and time_sheet_expected.

## Time off manager can edit only four profile fields

Lines 74-79

Asked as: time off manager edit rights; time off manager fields; what can time off manager change; time off only fields

A holder of the time off manager claim can edit only opening_date, opening_op, opening_ov and payroll_id. A person with both claims gets both lists.

## Only admins can save an admin profile with claims

Lines 83-89

Asked as: cannot save admin profile; no permission admin save; save claims not allowed; only admins save claims

Saving an admin profile together with its claims requires the admin claim. Anyone else gets the message "you do not have permission to save admin profiles with claims".

## Save with claims creates or updates in one transaction

Lines 99-124

Asked as: save claims transaction; new admin profile creation; update profile and claims together; record id blank create

The save with claims runs in one transaction: the claims, the project approval limit and the profile are saved together. A request with no record id creates a new admin profile. A request with an id updates that profile.

## Save with claims: errors from the save are shown as validation errors

Lines 109-118

Asked as: validation error on save; save with claims failed; changes rolled back after error; claims not saved after failure

When saving with claims fails a validation, Turbo shows a 'Validation error' with the failing fields. Errors that carry their own message and fields, such as 'admin profile validation error', are returned as they are. The transaction does not commit the claim and limit changes when the save fails.

## Limited save needs HR or time off manager claim

Lines 130-140

Asked as: cannot save limited fields; limited save permission denied; no permission limited save; who can use limited save

The limited admin profile save requires the hr claim or the time off manager claim (time_off_manager). Anyone else gets "you do not have permission to save limited admin profile fields".

## Limited save requires a record id and changes

Lines 142-165

Asked as: record id missing; no fields changed error; limited save needs id; nothing to save profile

The limited save needs a record id ("record id is required"). It also needs at least one field change ("at least one admin profile field change is required").

## Limited save checks the fields before it saves

Lines 167-169

Asked as: one field refused whole save; disallowed field in request; fields checked before save; partial save blocked

In the limited save, Turbo checks every field in the request against the fields allowed for the person's claims (HR, time off manager, or both) before it starts the save. One disallowed field refuses the whole request, and Turbo saves nothing.

## Limited save returns 'Validation error' for invalid values

Lines 180-189

Asked as: invalid value in limited save; limited save validation; bad value profile field; field value rejected

When a limited save fails a validation, Turbo shows a 'Validation error' with the failing fields. The save is in a transaction, so no change is kept.

## Limited save returns only the fields the person may edit

Lines 191-194

Asked as: limited save response fields; what does save return; editable fields returned; response after profile edit

After a limited save, the response lists only the person's editable fields and their saved values.

## Save with claims: no record id creates a new admin profile

Lines 209-213

Asked as: add new admin profile; create profile without id; new profile uid change; make new admin profile

When a save with claims has no record id, Turbo starts a new admin profile (admin_profiles) from the fields sent. When a record id is given, Turbo loads that profile and updates it. A new profile has no earlier uid, so the rule that a uid cannot change applies only to updates.

## Updating a missing admin profile is refused

Lines 214-226

Asked as: profile not found; wrong record id; admin profile missing; update nonexistent profile

When the record id matches no admin profile, the save with claims or the limited save fails with "admin profile not found".

## Missing admin_profile in a save with claims is treated as empty

Lines 230-233

Asked as: no admin profile fields; empty profile in save; save claims without profile details; blank profile data

If a save with claims has no admin_profile fields, Turbo treats them as empty. It still needs the uid of an existing profile or a uid in the fields.

## Admin profile needs a uid

Lines 235-247

Asked as: uid required; missing user on profile; profile has no user; user field required

A save with claims is refused when the admin profile has no uid (the user). The error is "uid is required" on the field uid.

## Admin profile uid cannot change

Lines 248-259

Asked as: change user on profile; uid changed error; cannot switch user; different uid on update

When an admin updates an existing admin profile, Turbo refuses a different uid. The error is "uid cannot be changed".

## Save with claims replaces the person's claims with the list sent

Lines 261-264

Asked as: remove claims on save; claims list replaces old; clear all claims; claims not updated after save

Turbo ignores blank and duplicate claim ids. It deletes the person's claims that are not in the list and adds the ones they lack. An empty list removes all their claims.

## Removing a claim is applied even if the profile save later fails

Lines 261-281

Asked as: claim removed despite error; claim removal after failed save; limit saved though save failed; partial claim change

Claims and the project approval limit are synced before the profile is saved. A failure in a later step rolls back the whole transaction, so none of it is saved.

## Admin profile hooks run before every save

Lines 269-274

Asked as: profile processing hook; hooks before save; admin profile processing; processing step on save

Both the save with claims and the limited save run the admin profile processing (hooks.ProcessAdminProfile) on the record before they save it. The result of that processing is not shown in this file.

## Project approver must have a project approval limit

Lines 294-316

Asked as: approver needs limit; project approver no limit; approval limit required; approver limit missing

A person who holds the project authorization claim (project_authorization) after the save needs a project approval limit. If the request sends null, or leaves it out when none is stored, Turbo refuses with "A project approver needs a project approval limit."

## Limit sent for a non-approver is ignored

Lines 295-302

Asked as: limit for non approver; limit ignored no claim; why limit not saved; limit on non project user

A person without the project authorization claim after the save needs no limit. A limit sent for them is not saved.

## Project approval limit must be a number

Lines 312-314

Asked as: limit not a number; approval limit text; limit must be numeric; letters in approval limit

A project approval limit that is not a JSON number is refused with "The project approval limit must be a number." This applies to a person who holds the project authorization claim.

## Omitted project limit keeps the stored limit

Lines 315-319

Asked as: limit left out; keep existing limit; approval limit disappeared; limit reset on save

When the request leaves out the project approval limit and one is already stored, Turbo keeps the stored limit. Sending null means no limit and is refused for a project approver.

## Project limit is saved only when it changes

Lines 321-343

Asked as: limit not updated; limit same value; limit record created; approval limit rejected

Turbo creates the limit record if the person has none. It rewrites it only when the new value differs from the stored one. A limit that the limit rules reject is refused on the field project_authorization_max_value.

## Limited save does not change claims or project limit

Lines 357-396

Asked as: limited save claims change; limited save limit change; does limited save touch claims; limited save keeps limit

The limited save changes only the allowed profile fields. It does not read claims or the project approval limit.

## Limited save refuses an unknown profile id

Lines 363-375

Asked as: unknown profile id; profile id not found; wrong profile id limited; bad id limited save

When the profile id in a limited save does not match any admin profile, Turbo refuses with 'admin profile not found'.

## Limited save refuses fields outside the allowed set

Lines 406-416

Asked as: field not permitted; cannot edit this field; permission denied edit fields; field outside allowed list

If any submitted field is outside the person's allowed fields, Turbo refuses the whole save with "you do not have permission to edit one or more admin profile fields".

## Limited save: fields allowed to a person with both claims

Lines 418-431

Asked as: hr and time off both; which fields with both claims; combined claims edit rights; no claims edit nothing

A person who holds the HR claim (hr) may edit the HR field list. A person who holds the time off manager claim (time_off_manager) may edit the four time off manager fields. A person who holds both may edit every field in either list. A person with neither claim may edit no field.

## Claim list is cleaned before it is applied

Lines 433-479

Asked as: duplicate claim ids; blank claim id; claim list spaces; trim claim ids

Turbo trims each claim ID in the list, and ignores blank and repeated IDs, before it compares the list with the person's claims. An empty list removes all the person's claims.

## New claims are created for the person

Lines 485-498

Asked as: add claim to person; give person new claim; assign claim to user; new claim assignment

When the list of claims has a claim that the person does not hold, Turbo creates a claim assignment for that person's uid. Claims that the person already holds are left as they are.
