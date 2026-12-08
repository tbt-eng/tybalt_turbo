<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/hooks/hooks.go","sha256":"ca245dd332b641d476b0b6f53f0b5de3460ad865fed6a1e8334df546d91f2555","model":"claude-sonnet-5-5"} -->

# Rules in app/hooks/hooks.go

## Purchase order notification sent only after save succeeds

Lines 27-72

Asked as: po email sent though save failed; no notification after po save; purchase order alert went out wrongly; po notification failed to send

When a purchase order is created or updated, Turbo may queue a notification during the checks. It sends the notification right after the save succeeds. If the save fails, Turbo deletes the queued notification so it is never delivered for a PO write that did not persist. A failed send does not undo the save.

## Deleting expenses, POs and vendors needs expenses editing on

Lines 81-92

Asked as: cannot delete expense; delete button not working; expenses editing disabled error; can't delete purchase order; can't delete vendor

Turbo refuses to delete an expense, a purchase order or a vendor when the expenses editing feature flag is off. It gives the expenses-editing-disabled error (ErrExpensesEditingDisabled).

## Microsoft first login builds name, email and username

Lines 126-224

Asked as: new microsoft user blank name; username looks like users123456; first microsoft sign in email missing; microsoft login duplicate account

When a new user signs in with Microsoft, Turbo fills in any blank email, name and username. Email is the Microsoft mail, or userPrincipalName if mail is blank. Name is built from the Microsoft name data. Username is built to be unique from the email, not the PocketBase default usersNNNNNN. If a user with the same Microsoft identity already exists, Turbo relinks that user instead of creating one.

## Microsoft login syncs identity, time claim and admin profile

Lines 226-280

Asked as: name not updating after microsoft login; no admin profile after microsoft sign in; microsoft login new user setup; microsoft sign in time claim missing

After each Microsoft login Turbo syncs the user's name and email from Microsoft. The username is not renamed on later logins. For a brand-new user Turbo also assigns the initial time claim. Every successful Microsoft login leaves the user with an admin profile (admin_profiles). Turbo does not create a profile (profiles) here. The whole flow runs in one transaction, so a failure leaves no half-onboarded user.

## Inactive accounts cannot sign in

Lines 304-316

Asked as: inactive account can't log in; account is inactive message; valid password but login refused; deactivated user sign in

On every login Turbo checks the user's admin profile. If the profile is not active, Turbo refuses with 'this account is inactive' and issues no token, even when the credentials are valid.

## Missing admin profile at login

Lines 317-329

Asked as: account setup incomplete; login refused no profile; failed to complete user onboarding; onboarding error at login

If a user has no admin profile, a non-OAuth login is refused with 'account setup incomplete'. An OAuth2 login instead has the missing admin profile created, and the login continues. If that creation fails, Turbo says 'failed to complete user onboarding'.

## Time entry create and update run time entry checks

Lines 333-344

Asked as: time entry won't save; timesheet entry rejected on save; time entry validation error; time entry update fails

Turbo runs ProcessTimeEntry on every create and every update of a time entry before it saves the record. If that check returns an error, Turbo refuses the save and returns the error. The file does not show which checks ProcessTimeEntry applies.

## Deleting time entries or amendments needs time editing on

Lines 345-379

Asked as: can't delete time entry; delete timesheet amendment fails; time editing disabled error; remove time entry not allowed

Turbo refuses to delete a time entry or a time amendment when the time editing feature flag is off. It gives the time-editing-disabled error (ErrTimeEditingDisabled). Creating and updating run the time entry and time amendment checks (ProcessTimeEntry, ProcessTimeAmendment).

## Purchase order create and update run purchase order checks

Lines 381-404

Asked as: purchase order won't save; po save validation error; po create rejected; po update fails checks

Turbo runs ProcessPurchaseOrder on every create and every update of a purchase order before it saves the record. If that check fails, Turbo refuses the save and returns the error. The file does not show which checks ProcessPurchaseOrder applies.

## Job create and update run job checks

Lines 412-423

Asked as: job save error; can't save job changes; job validation failed; job update rejected

Turbo runs ProcessJob on every create and every update of a job before it saves the record. If that check fails, Turbo refuses the save and returns the error.

## Profile create and update run profile checks

Lines 425-436

Asked as: profile won't save; profile update rejected; error saving user profile; profile create fails

Turbo runs ProcessProfile on every create and every update of a profile before it saves the record. If that check fails, Turbo refuses the save and returns the error.

## Currency create and update run currency checks

Lines 438-449

Asked as: currency won't save; currency create error; currency update rejected; currency save fails

Turbo runs ProcessCurrency on every create and every update of a currency before it saves the record. If that check fails, Turbo refuses the save and returns the error.

## Admin profile creation checks permissions first

Lines 451-465

Asked as: can't create admin profile; admin profile permission denied; who can make admin profiles; admin profile creation blocked

When someone creates an admin profile, Turbo first runs EnforceAdminProfileRequestPermissions and returns its error if it fails. Then it runs ProcessAdminProfile. An admin profile update runs ProcessAdminProfile only and has no separate permission check in this file.

## Admin profile changes revoke the user's sign-in tokens

Lines 466-468

Asked as: logged out after deactivating user; sessions ended when profile deactivated; tokens revoked on user deletion; kicked out after admin change

Turbo runs a token revocation when an admin profile is created as inactive, when an admin profile is deactivated, and when an admin profile is deleted. The functions are RevokeTokensOnInactiveProfileCreate, RevokeTokensOnDeactivation and RevokeTokensOnProfileDelete.

## Client create and update run client checks

Lines 470-481

Asked as: client won't save; client update error; client create rejected; client changes not saving

Turbo runs ProcessClient on every create and every update of a client before it saves the record. If that check fails, Turbo refuses the save and returns the error.

## Client notes are checked on create only

Lines 483-488

Asked as: client note edit not allowed; can't edit client note; client note update fails; change existing client note

Turbo runs ProcessClientNote when someone creates a client note. This file has no matching check on client note updates.

## Approver claims follow the limits that HR sets

Lines 489-491

Asked as: approver claim not set; can't give po approver claim; project authorization claim manually; approver claims not updating

The po_approver and project_authorization claim assignments follow the approval limits that HR sets. The collection API cannot write these claims. Turbo sets them through addLimitDrivenClaimGuards.

## PO approver limits cannot be written through the collection API

Lines 492-506

Asked as: approver limits can't edit; po approver props api error; change approval limit; approval limit not saving

The collection API cannot create or update po_approver_props records. These hooks run ProcessPOApproverProps only for a superuser. The approver limits route calls ProcessPOApproverProps itself.

## Expense saves run in one transaction with upload cleanup

Lines 508-539

Asked as: expense save failed uploads; receipt uploads left behind; expense attachments deleted on error; expense request failed cleanup

Creating or updating an expense runs its checks (ProcessExpense) and the save in one transaction. If the request fails, Turbo cleans up the uploaded expense documents.

## Vendor create and update need expenses editing on

Lines 551-561

Asked as: cannot edit vendor; vendor default currency changed by; vendor save blocked; vendor update refused expenses editing

Turbo refuses to create or update a vendor when expenses editing is off. When it is on, Turbo also records who changed the vendor's default currency (ProcessVendorDefaultCurrency).

## New rate sheet must pass effective date check

Lines 564-579

Asked as: rate sheet effective date error; can't create rate sheet; rate sheet date rejected; rate sheet effective date check

Creating a rate sheet runs the effective date check (ValidateRateSheetEffectiveDate) before the other rate sheet checks. Updating a rate sheet skips the effective date check and runs only the other rate sheet checks (ProcessRateSheet).

## Job writeback marked not imported on related changes

Lines 582-618

Asked as: job marked not imported; job not imported after client change; category change resets job import; contact edit job not imported

Creating or deleting a category marks its job as not imported. Updating a client marks the jobs that use it as client or as job owner not imported. Updating a client contact marks the jobs that use it as contact not imported. For clients and contacts this happens only when something other than the _imported field changed.

## Notification records update their status on every save

Lines 620-634

Asked as: notification status update error; notification save fails; notification record error; notification status not updating

Turbo runs WriteStatusUpdated on every create and every update of a notification record, and returns its error if it fails. Notifications are not exposed to the API, so these are internal record events.

## Time sheet reviewer must be an active user

Lines 636-806

Asked as: reviewer not active; can't share time sheet; share timesheet with reviewer fails; reviewer inactive error

When a time sheet is shared with a reviewer, Turbo refuses if the reviewer is not active. The message is 'reviewer must be an active user' (reviewer_not_active: 'the selected reviewer is not an active user'). Only the time sheet's approver can share it. After a share is created, Turbo queues a notification to the reviewer naming the approver as the sharer. A failure to queue does not fail the share.

## Committing an absorb is blocked by a parent absorb

Lines 670-701

Asked as: cannot commit absorb; absorb blocked by parent; vendor absorb commit refused; commit absorb error parent

Turbo refuses to commit an absorb while an absorb for a parent collection exists. The message is 'cannot commit X absorb while Y absorb exists; commit or undo the Y absorb first'. Which collections are parents comes from absorb.GetCommitBlockers. A vendor absorb commit is also refused when expenses editing is off.

## Absorb commit needs the collection's claims

Lines 703-723

Asked as: no permission to commit absorb; absorb commit permission denied; commit absorb claim missing; can't commit absorb access

When the collection has its own claim sets, committing its absorb requires those claims (checked by absorb.HasRequiredClaims). Without them Turbo says 'you do not have permission to commit a X absorb'. Collections without claim sets rely on the collection rule, which needs the absorb claim.

## Committing an absorb records history and settles proposals

Lines 725-768

Asked as: absorb history not recorded; proposal closed after absorb; absorb commit outcome notifications; absorb commit left partial changes

A commit runs in one transaction. Turbo copies the action into absorb history with who absorbed and who committed. It then runs the collection's commit step and deletes the action. For collections whose absorb can be proposed, the commit also accepts the proposal it carries out and closes proposals that name an absorbed record. Turbo then queues outcome notifications for those proposals. Any failure leaves nothing behind.
