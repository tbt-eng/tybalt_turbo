<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/admin_profiles_save.go","sha256":"349a75cbd17b3bdfc397ae7f85a44fe7a7cb0d3a94401f4fafeeadefa5962f72","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/admin_profiles_save.go

## HR can edit only a fixed list of admin profile fields

Lines 22-38

Asked as: hr edit profile fields; what can hr change; hr limited profile fields; hr allowed fields list

A person with the HR claim (hr) can change only these admin profile fields through the limited save: active, allow_personal_reimbursement, default_branch, default_charge_out_rate, job_title, mobile_phone, off_rotation_permitted, opening_date, opening_op, opening_ov, payroll_id, personal_vehicle_insurance_expiry, salary, skip_min_time_check and time_sheet_expected.

## Time off manager can edit only opening balances and payroll ID

Lines 40-45

Asked as: time off manager edit; time off manager allowed fields; change opening balance; time off payroll id

A time off manager (the time_off_manager claim) can change only four admin profile fields through the limited save: opening_date, opening_op, opening_ov and payroll_id.

## Only admins can save an admin profile with claims

Lines 49-55

Asked as: save profile with claims denied; cannot save claims on profile; no permission save claims; only admins save claims

Saving an admin profile together with its claims requires the admin claim. Anyone else gets the message "you do not have permission to save admin profiles with claims".

## Claim changes and profile save happen together

Lines 67-74

Asked as: claims changed but profile not saved; profile save half done; undo claim changes on failure; partial save profile claims

The admin save with claims runs in one transaction. The claim changes, the admin profile checks (hooks.ProcessAdminProfile) and the profile save all succeed together. If one fails, Turbo undoes the others.

## Saving with claims creates or updates by record id

Lines 86-90

Asked as: save profile creates new record; update existing profile by id; profile id not found; new profile on save

When the request path has no record id, Turbo creates a new admin profile. When it has an id, Turbo updates that profile. If no profile has that id, Turbo answers "admin profile not found".

## Limited admin profile save needs HR or time off manager

Lines 96-106

Asked as: cannot save limited profile fields; no permission edit profile fields; why can't I edit profile; not hr or time off manager

Turbo refuses the limited admin profile save with "you do not have permission to save limited admin profile fields" when the person has neither the HR claim (hr) nor the time off manager claim (time_off_manager).

## Limited admin profile save needs a record id

Lines 108-114

Asked as: record id is required; profile save no id; limited save missing id; which id to save

The limited admin profile save refuses a request with no record id. The message is "record id is required" (missing_record_id).

## Limited admin profile save needs at least one change

Lines 123-131

Asked as: no profile changes sent; empty profile update; at least one field needed; nothing to change on profile

The limited admin profile save refuses a request whose admin profile has no fields, or is missing. The message is "at least one admin profile field change is required" (missing_admin_profile_changes).

## Limited save refuses fields outside the person's allowed set

Lines 133-135

Asked as: not allowed to edit this field; field permission denied profile; cannot change some profile fields; whole save refused fields

If a request changes any field that the person's claims do not allow, Turbo refuses the whole save with "you do not have permission to edit one or more admin profile fields". A person with both claims can edit the fields of both lists together. A person with a claim sees only their allowed fields in the response.

## Limited save response shows only the person's editable fields

Lines 157-160

Asked as: why fewer fields in response; response missing profile fields; limited save returns what; which fields come back

After a limited save, Turbo returns the record id and only the fields that the person's claims let them edit. It does not return the other admin profile fields.

## Admin save with claims reports a missing profile

Lines 177-194

Asked as: admin profile not found on save; wrong id profile save; empty id creates profile; save profile bad id

When an admin saves with a record id that does not exist, Turbo refuses with "admin profile not found". An empty id creates a new profile.

## Admin save with claims loads every sent profile field

Lines 196-199

Asked as: admin save overwrites all fields; no field limits admin save; admin profile fields all saved; admin save every field

When an admin saves a profile with claims, Turbo loads every field in the request's admin_profile onto the record. A missing admin_profile counts as empty. The admin save has no list of allowed fields, unlike the limited save.

## Admin profile save requires a uid

Lines 201-213

Asked as: uid is blank; profile uid missing; save profile without uid; uid required error

Turbo refuses to save an admin profile with claims when its uid is empty after trimming spaces. The message is "uid is required" (code required).

## Admin profile uid cannot be changed

Lines 214-225

Asked as: change profile uid; uid changed error; edit uid of profile; uid cannot be changed

When an admin updates an existing admin profile, Turbo refuses a uid that differs from the saved one. The message is "uid cannot be changed" (immutable_field).

## Saving with claims makes the person's claims match the list

Lines 227-230

Asked as: remove claims from user; claims list replaces existing; empty claim list removes claims; make claims match list

The admin save with claims gives the person exactly the claims in claim_ids. It removes the claims that are not in the list and adds the missing ones. Blank and duplicate ids are ignored. An empty list removes every claim that is not driven by a limit.

## Admin save with claims runs profile processing before saving

Lines 232-244

Asked as: profile check failed claims undone; hooks error profile save; validation error profile save; claims rolled back on error

After it updates the person's claims, Turbo runs the standard admin profile processing (hooks.ProcessAdminProfile) on the profile and then saves it. A refusal from that processing or a validation error is returned as an error. Because the claim changes and the save share one transaction, the claim changes are rolled back too.

## Limited save changes only the sent fields and cannot create

Lines 255-271

Asked as: limited save creates profile; update only sent fields; limited save profile not found; limited save overwrites fields

The limited save loads the existing admin profile and sets only the fields in the request. It reports "admin profile not found" when the record id does not exist. It never creates a profile.

## Limited admin profile save runs hooks and validates before saving

Lines 273-285

Asked as: limited save validation error; profile checks on hr save; nothing saved after error; hr save runs checks

When HR or a time off manager saves limited admin profile fields, Turbo applies the changes to the profile and runs the standard admin profile processing (hooks.ProcessAdminProfile). It then saves the profile. A refusal from that processing or a validation error is returned as an error and nothing is saved.

## Limited save refusal message for fields outside the allowed set

Lines 298-308

Asked as: fields refused before changes; rejected field no changes made; partly changed profile refused; refusal before saving anything

When the request has a field that the person cannot edit, Turbo refuses the whole save with "you do not have permission to edit one or more admin profile fields". It refuses before it changes anything.

## A limited save lets a person with both claims edit the combined field set

Lines 310-323

Asked as: hr and time off manager fields; combined editable fields; both claims what can edit; union of profile fields

A person who holds both the HR and the time off manager claims can edit every field that either claim allows. The set of editable fields for a limited save is the union of the two claims' lists. A person with neither claim can edit none.

## Admin save with claims ignores blank and duplicate claim IDs

Lines 325-335

Asked as: duplicate claims in list; blank claim id; claim ids cleaned up; repeated claim id error

Turbo trims each claim ID in the list, drops blank IDs and removes duplicates before it compares the list with the person's claims.

## Admin save cannot add a limit-driven claim

Lines 371-381

Asked as: add po approver claim denied; cannot add project authorization; add approver claim not allowed; approver claim not held

Turbo refuses a claim_ids list that includes a limit-driven claim (po_approver or project_authorization) that the person does not hold. This check runs before any claim changes. A person who already holds the claim can have it in the list, and it stays.

## Admin save keeps approver claims that a limit drives

Lines 383-394

Asked as: po approver claim removed by save; project authorization disappeared; keep approver claims; save removed approver claim

The claims that a limit drives (po_approver and project_authorization) stay on a person when the admin save leaves them out of claim_ids. The save never removes them. HR gives and takes them through the approver limit routes.

## Admin save with claims adds only the claims that the person lacks

Lines 396-417

Asked as: claim already exists error; duplicate user claim; add claims to user; new claim record created

For each claim in the list that the person does not already hold, Turbo creates a user claim record for the person's uid. Claims that the person already holds are not created again. An empty claim list creates nothing.
