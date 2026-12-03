<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/jobRequests.ts","sha256":"b818745558b50bb56917a84c6a595e117c4e39f8f21aa18410b5df2a2a75bad1","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/jobRequests.ts

## Checklist starts with every answer false

Lines 14-16

Asked as: checklist already unchecked; questions won't tick; can't continue request; checkboxes start unanswered

A new checklist for a request stage starts with every question unanswered (false). Each question must be answered true to continue, for approval or for job creation.

## Linked proposal must be awarded before job creation

Lines 42-64

Asked as: proposal not awarded yet; can't create job; job blocked by proposal; proposal still pending

If the request links a proposal that is not yet Awarded, the next-step message tells procurement to award proposal [number] and then create the job. Other users are told that procurement must award the proposal and create the job. The job cannot be created until procurement awards the proposal.

## Next-step message for a draft request

Lines 49-51

Asked as: request still in draft; who must submit request; request never sent; not submitted message

For a Draft project request, the creator sees "You have not submitted this request." Others see "[creator] has not submitted this request." If the creator's name is missing, they see "Not submitted yet."

## Next-step message for a recalled request

Lines 52-56

Asked as: request was recalled; recalled what now; resubmit recalled request; recall message wrong

For a Recalled request, the creator sees "Recalled. You have not submitted it again." Others see the creator's name in the message. If the name is missing, they see "Recalled. Not submitted again yet."

## Next-step message while awaiting approval

Lines 57-59

Asked as: who is approving; stuck waiting approval; approver name missing; waiting on approver

For an Awaiting approval request, the selected approver sees "Waiting for your approval." Others see "Waiting for approval by [approver]." If the approver's name is missing, they see "Waiting for approval." and no role is named instead.

## Next-step message when approved and awaiting creation

Lines 60-67

Asked as: approved but no job; who creates the job; why can't I make job; approved, now what

For an Awaiting creation request, a user who can create jobs (procurement) sees "Approved. Waiting for you or another procurement user to create the job." Others see "Approved. Waiting for procurement to create the job." Whether the viewer is procurement depends on a permission, not on being a person on the request.

## Next-step message for a rejected request

Lines 68-72

Asked as: request got rejected; what to fix rejected; sent back for changes; rejected, who corrects

For a Rejected request, the creator sees "Rejected. Correct the request, then submit it again." Others see "Rejected. Waiting for [creator] to correct it." If the creator's name is missing, they see "Rejected. Waiting for a correction."

## Statuses that accept a linked proposal

Lines 76-80

Asked as: can't link proposal; proposal missing from link list; which proposals can attach; proposal won't attach

A project request can link a proposal only when the proposal's status is In Progress, Submitted or Awarded. The server refuses the other statuses when the request is saved.

## Copying divisions from a proposal or parent job

Lines 84-99

Asked as: divisions copied from proposal; division hours missing; inactive division disappeared; copied divisions wrong

A request started from a proposal or a parent job copies that job's divisions, not their hours. Turbo no longer takes division hours, and a new division on the request saves 0. Inactive divisions are left out of the copy, because a save refuses them.

## Empty division rows do not count

Lines 100-104

Asked as: blank division row; empty division lines; extra empty division; division row won't clear

Division rows with no division chosen do not count as divisions on a request. A proposal chosen later can still fill the list.

## Contact email display

Lines 108-111

Asked as: contact email blank; no email showing; email missing on contact; contact shows no email

A contact shows its email address. If it has none but is marked no email, it shows "No email address". Otherwise the field is blank.

## Invoicing address falls back to the client address

Lines 115-128

Asked as: billing address wrong; invoice address missing; where billing address comes from; invoice goes to wrong address

The billing address is the invoicing profile's address. If that is empty, Turbo uses the client's address. Addresses are built from address, city, province/state, postal code and country, leaving out blanks.

## Whole-dollar CAD display

Lines 129-137

Asked as: amount shows not provided; dollar amount no cents; money shows not provided; CAD shows wrong

A positive whole number shows as CAD with no cents. Zero, negative, fractional or non-number values show "Not provided".

## Project approval limit must be a whole dollar amount of at least 1

Lines 138-142

Asked as: approval limit rejected; approval limit cents; approval limit minimum; approval limit won't save

A project approval limit must be a whole number of CAD dollars, $1 or more. The equal value 1 is allowed. The server and the project_authorization_props collection check the same.

## Project Authorization print requires a client name and description

Lines 147-148

Asked as: can't print project authorization; print missing client name; print blocked description; print says missing

Before printing, Turbo lists "Client name" and "Description" as missing when either is blank.

## Project Authorization needs a valid Plus Code location

Lines 149-153

Asked as: location plus code invalid; plus code format; project auth location error; location won't validate

The location must be a Plus Code: 8 characters, a plus sign, then 2 or 3 characters, from 23456789CFGHJMPQRVWX, in either case. Otherwise Turbo lists "Valid Plus Code location" as missing.

## Contacts need a name and an email for printing

Lines 154-163

Asked as: can't print contact missing; billing contact missing print; contact email blocks print; print says contact missing

The project contact, and the billing contact if there is one, must have a name. Each also needs a valid email unless it is marked no email. Missing items are listed as "[Project contact|Billing contact] name" or "... email". An invoicing profile is optional, so without a billing contact the billing details are left out.

## Project value must be a positive whole dollar amount

Lines 164-165

Asked as: project value not accepted; project value decimal; value must be whole dollars; project value error print

The project value must be a whole number above 0, or Turbo lists "Positive whole-dollar project value" as missing.

## Fee basis must be set

Lines 166-167

Asked as: time and materials not set; fee basis missing; T&M checkbox unset; fee basis blocks print

Time and materials must be explicitly set to true or false. Otherwise Turbo lists "Fee basis" as missing.

## Rate sheet readiness for printing

Lines 168-175

Asked as: rate sheet missing print; rate missing for role; rate sheet not active; rate sheet blocks print

With proposed rates, the sheet is ready only when no role lacks a rate. With a chosen sheet, it must be active. Otherwise Turbo lists "Rate sheet" as missing. A request with no rate sheet is also missing it.

## Time and materials needs client billing rates

Lines 176-185

Asked as: T&M rates missing; overtime rate required; client billing rates missing; time and materials rates error

For a time and materials request, the rate sheet needs at least one entry, and every entry needs a regular rate and an overtime rate. Otherwise Turbo lists "Client billing rates" as missing.

## Job creation queue visibility

Lines 188-195

Asked as: can't see creation queue; job queue missing menu; no job creation tab; where is job queue

A user sees the job creation queue only when requests are enabled, they hold the job claim, and the server has sent the creation queue count (/job-requests?queue=creation).
