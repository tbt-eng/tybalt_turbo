<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/hooks.go","sha256":"9e7e91e21fb8bcd11398d4e8a360d75fed9259303f11d8fe8ff4c3fcd279c129","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/hooks.go

## Hook errors return their message to the user

Lines 19-25

Asked as: vague error message on save; hook error text; error message not shown; save failed with message

When a save hook fails with a hook error, Turbo sends that error's own message and data to the user. Other errors pass through unchanged.

## Purchase order saves send a notification only after success

Lines 27-72

Asked as: PO email sent but save failed; notification for unsaved purchase order; alert sent for failed PO; PO notice despite error

When a PO save creates a notification, Turbo sends it immediately after the save. If the save fails, Turbo deletes the pending notification, so no notice goes out for a PO that was not saved. A failure to send is logged and does not undo the save.

## Deleting expenses, POs and vendors needs expenses editing enabled

Lines 81-92

Asked as: cannot delete expense; can't delete vendor; delete button blocked; deletion locked expenses

Turbo refuses to delete an expense, a purchase order or a vendor while expenses editing is disabled. It returns the expenses-editing-disabled error (ErrExpensesEditingDisabled).

## Microsoft first login builds name, email and username

Lines 126-224

Asked as: name missing after microsoft signup; new account no email; username strange after sign in; microsoft account fields empty

For a new user signing in with Microsoft, Turbo sets the email from Microsoft's mail, or from userPrincipalName when mail is blank. It sets the name from the full name Microsoft gives. It sets the username from the email local-part, made unique, and not as usersNNNNNN. Turbo fills these only when the field is empty. Other OAuth providers get none of this.

## Microsoft login relinks an existing user

Lines 150-177

Asked as: microsoft login creates duplicate user; existing user treated as new; microsoft account not linked; relink microsoft account error

When a Microsoft login has no provider-id match, Turbo looks for an existing user to relink. If it finds one, it relinks the Microsoft account to that user and treats the login as an existing user, not a new one. If the lookup or relink fails, Turbo refuses with "failed to look up existing Microsoft user" or "failed to relink Microsoft account".

## Microsoft login syncs identity and onboards in one transaction

Lines 226-280

Asked as: name not updated after microsoft login; username stays the same; user half set up; microsoft email not verified

After a Microsoft login, Turbo syncs the user's name and email from Microsoft, and marks the user verified when the stored email matches the Microsoft identity. Turbo does not rename the username on later logins. Turbo ensures an admin profile exists, but creates no profile record. The whole flow runs in one transaction, so a failure leaves no half-onboarded user. Failures give "failed to sync Microsoft identity" or "failed to complete Microsoft user onboarding".

## New Microsoft users get an initial time claim

Lines 226-267

Asked as: new user no time claim; time claim missing for new hire; initial claim not assigned

When a Microsoft login creates a new user, Turbo assigns the initial time claim. If this fails, Turbo refuses with "failed to assign initial time claim".

## Inactive accounts cannot sign in

Lines 304-316

Asked as: can't log in deactivated account; login refused, account off; disabled user cannot sign in; account turned off login

When a user signs in with valid credentials, Turbo checks their admin profile. If the profile is not active, Turbo refuses with "this account is inactive" and issues no token.

## Missing admin profile blocks password login

Lines 317-323

Asked as: password login setup incomplete; can't sign in with password; new account login blocked; account setup message on login

If a user signs in by a method other than Microsoft OAuth and has no admin profile, Turbo refuses with "account setup incomplete".

## Missing admin profile is repaired on OAuth login

Lines 321-329

Asked as: oauth login missing profile; onboarding failed at login; microsoft login no profile; profile missing after sign in

If a user signs in with OAuth2 and has no admin profile, Turbo creates the admin profile and then lets them sign in. If the creation fails, Turbo refuses with "failed to complete user onboarding".

## Time entries are checked before save

Lines 333-368

Asked as: time entry rejected on save; timesheet entry validation error; why won't time entry save; time amendment save error

Turbo runs ProcessTimeEntry on every create and update of a time entry. Time amendments run ProcessTimeAmendment. Its checks are in other files. A failure returns its error.

## Deleting time entries or amendments needs time editing enabled

Lines 345-379

Asked as: cannot delete timesheet entry; time amendment delete not allowed; time editing locked delete; can't remove time entry

Turbo refuses to delete a time entry or a time amendment while time editing is disabled. It returns the time-editing-disabled error (ErrTimeEditingDisabled).

## Purchase order save runs ProcessPurchaseOrder

Lines 381-404

Asked as: purchase order won't save; PO validation fails; PO rejected on save; PO save error

Turbo runs ProcessPurchaseOrder on every PO create and update. A failure there is returned and the save does not happen. The rules are in another file.

## Other record hooks run on create and update

Lines 405-449

Asked as: job won't save; client invoice save refused; currency change rejected; invoice line delete blocked

Turbo runs its own checks before it saves a job, profile, currency, client, client note, PO approver setting, invoice and invoice line. A failed check refuses the save with its message. Invoices are also checked before delete, and invoice lines too. The checks themselves live in other files.

## Admin profile creation checks the requester's permissions

Lines 450-468

Asked as: can't create admin profile; profile creation permission denied; new admin profile error; no rights to add admin

Before creating an admin profile through the API, Turbo runs EnforceAdminProfileRequestPermissions, then ProcessAdminProfile. Updates run only ProcessAdminProfile. Turbo revokes tokens when a profile is created inactive, deactivated or deleted.

## Admin profile create and update run checks

Lines 450-465

Asked as: admin profile save fails; admin profile update error; admin profile check failed; editing admin profile blocked

Creating an admin profile first checks the requester's permissions (EnforceAdminProfileRequestPermissions). Then ProcessAdminProfile checks the profile. Updating an admin profile runs ProcessAdminProfile only. The results of these checks are defined in other files.

## Client create and update run client checks

Lines 469-481

Asked as: client won't save; client update refused; client save error; new client rejected

Turbo runs ProcessClient before it saves a client, on create and on update. A failed check refuses the save with its message.

## Invoice and invoice line changes run checks

Lines 489-519

Asked as: invoice can't be deleted; invoice line won't add; invoice save refused; invoice change blocked

Turbo runs checks before it creates, updates or deletes a client invoice. It also runs checks before it creates or deletes an invoice line. A failed check refuses the action. The checks are defined in other files.

## PO approver settings are checked on save

Lines 520-532

Asked as: approver setting not saving; PO approver rejected; approver settings error; save approver setup fails

Turbo runs ProcessPOApproverProps before it creates or updates a PO approver setting. A failed check refuses the save.

## Expense saves run in a transaction and clean up uploads

Lines 533-565

Asked as: expense receipts left behind; expense save failed attachments; expense upload cleanup; expense files not removed

Turbo runs ProcessExpense on every expense create and update inside one transaction. If the save fails, Turbo cleans up the uploaded expense documents.

## Vendor create and update need expenses editing enabled

Lines 576-588

Asked as: can't add vendor; vendor update blocked; vendor currency change not saved; vendor save locked

Turbo refuses to create or update a vendor while expenses editing is disabled. Otherwise it records who changed the vendor's default currency, through ProcessVendorDefaultCurrency.

## Rate sheet checks on create and update

Lines 589-605

Asked as: rate sheet won't save date; rate sheet effective date error; rate sheet update fails; rate sheet save error

On creating a rate sheet, Turbo first checks the effective date, then runs ProcessRateSheet. On update, Turbo runs only ProcessRateSheet. The code and name checks come from model hooks.

## Changes to categories, clients and contacts mark jobs not imported

Lines 607-644

Asked as: job showing not imported; job needs reimport after client change; category change resets job; job status changed unexpectedly

Creating or deleting a category marks its job as not imported (MarkJobNotImported). Updating a client or client contact marks the jobs that refer to it as not imported, only when a field other than _imported changed. For a client this covers jobs where it is the client or the job owner. For a contact it covers jobs that use it as contact.

## Notification writes update their status

Lines 645-660

Asked as: notification status not updating; notification status wrong; status stuck on notification

Turbo runs WriteStatusUpdated whenever a notification is created or updated. Notifications cannot be reached through the API, so Turbo's own code makes these writes.

## Sharing a time sheet needs an active reviewer

Lines 662-694

Asked as: can't share timesheet with reviewer; reviewer inactive share fails; share timesheet error reviewer; reviewer not available to share

When an approver shares a time sheet, the reviewer must be an active user. Otherwise Turbo refuses with "reviewer must be an active user" (reviewer_not_active: "the selected reviewer is not an active user").

## Absorb commit is blocked while a parent absorb exists

Lines 696-727

Asked as: cannot commit absorb; absorb blocked by another absorb; parent absorb commit error; absorb commit refused

Committing an absorb is refused while an absorb for a parent collection exists. The message is "cannot commit X absorb while Y absorb exists; commit or undo the Y absorb first". The parent collections come from absorb.GetCommitBlockers.

## Vendor absorb commit needs expenses editing enabled

Lines 701-706

Asked as: vendor absorb won't commit; vendor merge commit blocked; commit vendor absorb locked

Turbo refuses to commit a vendor absorb while expenses editing is disabled.

## Absorb commit needs the collection's claims

Lines 729-749

Asked as: no permission to commit absorb; absorb commit access denied; can't commit absorb claims

If the collection has its own claim sets, the committer must hold the required claims. Otherwise Turbo refuses with "you do not have permission to commit a X absorb".

## Absorb commit saves history and settles proposals

Lines 751-793

Asked as: absorb history missing; proposals not closed after absorb; absorb commit failed partway; absorb proposal outcome notice

Committing an absorb runs in one transaction. Turbo first copies the action into the absorb history with who absorbed and who committed. It then runs the collection's commit step. For collections that can be proposed, it also settles the proposals: it accepts the one the action carries out and closes those naming an absorbed record. A failed delete leaves nothing behind. Turbo then queues an outcome notification for each settled proposal.

## New reviewer is notified of the shared time sheet

Lines 796-832

Asked as: reviewer not notified; no email when sharing timesheet; share notification missing; reviewer didn't get alert

When a reviewer row is added, Turbo queues a notification to the reviewer. The time sheet's approver is named as the sharer. If the notification fails, the share still goes through.
