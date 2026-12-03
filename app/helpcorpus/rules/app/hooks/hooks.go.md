<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/hooks.go","sha256":"e1edf0214a17813649f5ea7a23f0c8ae970fdf965c488706c8f65edaf3f2e750","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/hooks.go

## Purchase order notification is sent only after save

Lines 27-72

Asked as: purchase order notification sent too early; PO notification after failed save; notification for unsaved PO; cron sending PO alert

When a PO create or update creates a notification, Turbo sends it right after the save succeeds. If the save fails, Turbo deletes that pending notification so cron never sends it for a PO that was not saved. A send failure is logged and does not undo the save.

## Deleting expenses, POs and vendors needs expenses editing enabled

Lines 81-92

Asked as: cannot delete expense; delete button not working; expenses editing disabled; can't remove a PO or vendor

Turbo refuses to delete an expense, a purchase order or a vendor when the expenses editing flag is off. It returns the expenses-editing-disabled error (ErrExpensesEditingDisabled).

## Only Microsoft logins get the custom onboarding

Lines 127-129

Asked as: Microsoft onboarding not showing; Google login onboarding; other provider sign-up flow; OAuth provider setup screen

Turbo applies this onboarding only when the OAuth provider is Microsoft. Other providers use the normal PocketBase flow.

## Microsoft first sign-in is all or nothing

Lines 135-140

Asked as: half onboarded user; Microsoft sign-in partly failed; account stuck after first login; rollback first Microsoft sign-in

Turbo runs a Microsoft sign-in for the users collection as a single transaction. If a later step fails, such as creating the admin profile or updating the user after save, Turbo rolls back the whole sign-in. A user is never left half onboarded.

## Microsoft login relinks an existing user

Lines 150-177

Asked as: existing user Microsoft login; linking Microsoft account; account already exists on Microsoft login; can't connect my Microsoft account

If PocketBase finds no user by provider id, Turbo looks for an existing user to relink. When it finds one, it relinks the Microsoft account to that user and treats the login as a returning login, not a new user. Failures show "failed to look up existing Microsoft user" or "failed to relink Microsoft account".

## New Microsoft users get email, name and username filled in

Lines 179-224

Asked as: blank email after Microsoft login; username generated automatically; missing name from Microsoft; user123456 username

On the first Microsoft login, Turbo fills a blank email from Microsoft (mail, else userPrincipalName fallback) and a blank name from the Microsoft full name. It builds a unique username when none is given, and does not use PocketBase's generated usersNNNNNN.

## Microsoft login syncs identity and sets up new users

Lines 226-280

Asked as: Microsoft login profile missing; new user missing manager profile; first login time claim; identity not updated after Microsoft sign-in

After a Microsoft login Turbo syncs the user's identity (name and email) and creates an admin profile if one is missing. A first-time user also gets an initial time claim. Turbo does not create a profile record, because the manager must be collected later in the app. Everything runs in one transaction, so a failure leaves no half-onboarded user.

## Inactive accounts cannot sign in

Lines 304-316

Asked as: cannot log in valid password; account disabled sign-in; deactivated user can't sign in; locked out of account

When a user signs in, Turbo checks the admin profile (admin_profiles) for the user. If the profile is not active, Turbo refuses the sign-in with "this account is inactive", even when the credentials are valid.

## Password sign-in without an admin profile is refused

Lines 317-323

Asked as: account setup incomplete; login refused no profile; password login not working for new user; missing admin profile on sign-in

A user who signs in by a method other than Microsoft/OAuth2 and has no admin profile gets "account setup incomplete". Turbo does not create the admin profile for them.

## OAuth2 sign-in repairs a missing admin profile

Lines 321-330

Asked as: OAuth2 login onboarding failed; user onboarding error on login; missing profile after Google sign-in; fix profile on sign-in

A user who signs in with OAuth2 and has no admin profile gets one created, then the sign-in continues. If the creation fails, Turbo shows "failed to complete user onboarding".

## Time entry saves run Turbo's time entry checks

Lines 332-344

Asked as: time entry not saving; timesheet entry refused; time entry blocked by checks; entry rejected on save

Before Turbo creates or updates a time entry, it runs ProcessTimeEntry. If that function refuses, Turbo returns its error and does not save the entry. This file does not show the checks themselves.

## Deleting time entries or amendments needs time editing enabled

Lines 345-379

Asked as: cannot delete timesheet entry; can't remove time amendment; time editing disabled; delete hours locked

Turbo refuses to delete a time entry or a time amendment when the time editing setting is off. It returns the time-editing-disabled error (ErrTimeEditingDisabled).

## Time amendment saves run Turbo's amendment checks

Lines 356-368

Asked as: amendment not saving; time amendment refused; amendment rejected; correction won't save

Before Turbo creates or updates a time amendment, it runs ProcessTimeAmendment. If that function refuses, Turbo returns its error and does not save the amendment. This file does not show the checks themselves.

## Purchase order saves run PO checks

Lines 380-404

Asked as: PO won't save; purchase order rejected; PO save error; order validation failed

Before Turbo creates or updates a purchase order, it runs ProcessPurchaseOrder. If that function refuses, Turbo returns its error and does not save the PO.

## Project, rate sheet and notification hooks are registered

Lines 405-411

Asked as: which hooks run for projects; rate sheet hooks registered; notification setup hooks; where are project rules

Turbo registers separate hook sets for client setup, project workflow, job rate sheets, rate sheet drafts, codes and entries. Their rules are in other files.

## Job, profile, currency, client and approver-limit saves run their own checks

Lines 412-501

Asked as: job save refused; profile save blocked; currency not saving; approver limit won't save

Creating or updating a job (ProcessJob), a profile (ProcessProfile), a currency (ProcessCurrency), a client (ProcessClient) or a PO approver limit record (ProcessPOApproverProps) first runs that record's checks. Creating a client note also runs ProcessClientNote. A refusal stops the save. This file does not show the checks.

## Admin profile creation has an extra permission check

Lines 450-465

Asked as: cannot create admin profile; permission to add admin profile; new admin profile refused; profile creation denied

Creating an admin profile first runs EnforceAdminProfileRequestPermissions, then ProcessAdminProfile. Updating one runs only ProcessAdminProfile. Both checks can refuse the save; this file does not show their rules.

## Admin profile changes revoke sign-in tokens

Lines 466-468

Asked as: user logged out after profile change; tokens revoked deactivation; deactivated user still logged in; session ended when profile deleted

Turbo revokes the user's tokens when an admin profile is created inactive, when an existing one is deactivated, and when it is deleted. The details sit in other functions (RevokeTokensOnInactiveProfileCreate, RevokeTokensOnDeactivation, RevokeTokensOnProfileDelete).

## Expense saves run expense checks

Lines 502-534

Asked as: expense not saving; expense upload removed; receipt deleted after failed save; expense save error

Creating or updating an expense runs ProcessExpense inside a transaction. If it fails, Turbo cleans up the uploaded expense documents.

## Expense saves run in one transaction with upload cleanup

Lines 503-534

Asked as: expense half saved; attachments gone after failure; expense receipt cleanup; partial expense save

Turbo creates and updates expenses in one transaction. If it fails, Turbo cleans up the uploaded expense documents.

## Vendor changes need expenses editing enabled

Lines 545-556

Asked as: vendor can't be saved; vendor edit blocked; default currency change not recorded; vendor update refused

Creating or updating a vendor is refused when the expenses editing flag is off. Turbo also runs ProcessVendorDefaultCurrency to record who changed the default currency.

## Rate sheet updates run checks, creation also checks effective date

Lines 558-574

Asked as: rate sheet won't update; rate sheet save error; rate sheet code missing; rate sheet name taken

Updating a rate sheet runs ProcessRateSheet. Creating one first runs ValidateRateSheetEffectiveDate, then ProcessRateSheet. Turbo gives the sheet its code and checks its name in model hooks.

## New rate sheets must pass the effective date check

Lines 559-574

Asked as: new rate sheet refused; effective date error; rate sheet date rejected; start date not accepted

On creating a rate sheet, Turbo first validates the effective date (ValidateRateSheetEffectiveDate), then runs ProcessRateSheet. Updates skip the effective date check and run only ProcessRateSheet.

## Changes to categories, clients and contacts mark jobs not imported

Lines 576-613

Asked as: job marked not imported; jobs need reimport after edit; client change resets import; job import status changed

Creating or deleting a category marks its job as not imported. Updating a client marks the jobs of that client, and the jobs it owns, as not imported. Updating a contact marks the jobs that name it. Turbo ignores a change that touches only the _imported field.

## Notification records update their status on save

Lines 614-629

Asked as: notification status not updating; notification record API access; notification status wrong; can't reach notifications

When a notification record is created or updated, Turbo runs WriteStatusUpdated first. Notifications are not reachable through the API.

## Time sheet reviewer must be an active user

Lines 631-663

Asked as: cannot share timesheet; reviewer not active; share with inactive user; reviewer rejected

When an approver shares a time sheet, the reviewer must be active. Otherwise Turbo refuses with "reviewer must be an active user" ("the selected reviewer is not an active user" on the reviewer field).

## Absorb commit blocked while a parent absorb exists

Lines 665-696

Asked as: cannot commit absorb; absorb blocked by another absorb; commit refused parent absorb; undo other absorb first

Committing an absorb is refused while an absorb exists for a parent collection that blocks it. The message is "cannot commit X absorb while Y absorb exists; commit or undo the Y absorb first".

## Vendor absorb commit needs expenses editing enabled

Lines 670-675

Asked as: vendor absorb won't commit; commit vendor absorb blocked; absorb vendor refused; expenses editing off absorb

Committing a vendor absorb is refused when the expenses editing flag is off.

## Absorb commit needs the collection's claims

Lines 698-718

Asked as: no permission to commit absorb; absorb commit access denied; can't commit absorb; missing claims for absorb

For a collection that has its own claim sets, the committer must hold the required claims. Otherwise Turbo refuses with "you do not have permission to commit a X absorb" (X is the collection name).

## Absorb commit saves history and settles proposals

Lines 720-763

Asked as: absorb history missing; absorb proposal not closed; delete did not happen after commit; absorb outcome notification

Committing an absorb runs in one transaction. It first copies the action into absorb history with who absorbed and who committed, then runs the collection's commit step. For collections whose absorb can be proposed, it also accepts and closes the related absorb proposals. If any step fails, the delete does not happen. After the commit, Turbo queues outcome notifications for the settled proposals.

## Sharing a time sheet notifies the reviewer

Lines 765-801

Asked as: reviewer not notified; share timesheet no alert; sharing notification missing; reviewer alert on share

When a reviewer is added to a time sheet, Turbo queues a notification to that reviewer. The time sheet's approver counts as the sharer. A notification failure does not block the share.
