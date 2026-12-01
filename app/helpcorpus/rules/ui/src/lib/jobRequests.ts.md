<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/jobRequests.ts","sha256":"9644af76a4389b045af8d81bafa96f85861109784c1dc5d2fe75c22b817b0af1","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/jobRequests.ts

## Next-step message for a draft project request

Lines 41-43

Asked as: still a draft; request saved not submitted; who has not submitted; draft project request status

For a Draft request, the creator sees "You have not submitted this request." Others see "{creator} has not submitted this request." When the creator's name is missing, they see "Not submitted yet."

## Next-step message for a recalled project request

Lines 44-48

Asked as: I recalled my request; recalled request what now; resubmit recalled request; recalled request status

For a Recalled request, the creator sees "Recalled. You have not submitted it again." Others see the creator's name in the message. When the name is missing, they see "Recalled. Not submitted again yet."

## Next-step message while awaiting approval

Lines 49-51

Asked as: who approves my request; stuck waiting for approval; approver name missing; request waiting on who

For an "Awaiting approval" request, the selected approver sees "Waiting for your approval." Others see "Waiting for approval by {approver}." When the approver's name is missing, they see "Waiting for approval." The message never uses a role in place of a missing name.

## Next-step message when awaiting job creation

Lines 52-59

Asked as: approved but no job; who creates the job; job not created yet; approved request next step

For an "Awaiting creation" request, a person who can create (procurement) sees "Approved. Waiting for you or another procurement user to create the job." Others see "Approved. Waiting for procurement to create the job."

## Next-step message when a linked proposal is not awarded

Lines 53-56

Asked as: proposal not awarded yet; cannot create job from proposal; award proposal before job; linked proposal blocking job

When the linked proposal is not yet Awarded, the job cannot be created until procurement awards it. A person who can create sees "Approved. Award proposal {number}, then create the job." Others see "Approved. Waiting for procurement to award proposal {number} and create the job."

## Next-step message for a rejected request

Lines 60-64

Asked as: request was rejected what next; why was my request rejected; fix rejected request; rejected who must correct

For a Rejected request, the creator sees "Rejected. Correct the request, then submit it again." Others see "Rejected. Waiting for {creator} to correct it." When the creator's name is missing, they see "Rejected. Waiting for a correction."

## No next-step message for other statuses

Lines 65-66

Asked as: no next step shown; blank status message; empty next step box; status shows no message

For any status other than Draft, Recalled, Awaiting approval, Awaiting creation or Rejected, the next-step message is empty.

## Proposal statuses a request can link

Lines 68-72

Asked as: cannot link proposal; proposal not allowed on request; server refuses proposal status; which proposals can link

A project request can link a proposal only when its status is In Progress, Submitted or Awarded. The server refuses a proposal in any other status when the request is saved.

## Copied divisions from a proposal or parent job

Lines 76-91

Asked as: divisions copied from proposal; division hours missing; inactive division removed; divisions copied from parent job

A request started from a proposal or parent job copies that job's divisions but not their hours. Turbo no longer takes division hours, and a new division on the request saves 0. Inactive divisions are left out, because a save refuses them.

## Empty division rows do not count

Lines 92-96

Asked as: blank division rows; empty division row; extra empty division; division list not counting

On a project request, rows with no division chosen do not count as divisions. A proposal chosen later can still fill the list.

## Contact email display

Lines 100-103

Asked as: contact has no email; no email address shown; contact missing email; email shows nothing

A contact shows its email address. When it has none but is marked as having no email (no_email), Turbo shows "No email address". Otherwise it shows nothing.

## Billing address falls back to the client address

Lines 107-120

Asked as: billing address empty; invoice address missing; address taken from client; billing address blank fields

The billing address is the invoicing profile's address. When that is empty, Turbo uses the client's address. An address joins its non-empty parts with commas: address, city, province or state, postal code and country.

## Whole-dollar CAD display

Lines 121-129

Asked as: amount shows not provided; dollar value not provided; cents not showing; value displays as not provided

A value shows as whole Canadian dollars only when it is a whole number above 0. Any other value shows as "Not provided".

## Project approval limit must be whole dollars of $1 or more

Lines 130-134

Asked as: approval limit rejected; project limit with cents; limit minimum one dollar; cannot save approval limit

A project approval limit must be a whole number of CAD dollars, and at least $1. A limit of exactly $1 is valid. The server and the project_authorization_props collection check the same.

## Print checks: client, description and location

Lines 139-145

Asked as: print check missing client; invalid plus code location; print missing description; location plus code error

A project request lacks print data when the client name or the description is blank. It also lacks print data when the location is not a valid Plus Code: 8 characters, a "+", then 2 or 3 characters from the Plus Code alphabet. Turbo lists these as "Client name", "Description" and "Valid Plus Code location".

## Print checks: project and billing contacts

Lines 146-155

Asked as: print missing billing contact; contact email invalid print; printout billing details missing; project contact print warning

The project contact must have a name and an email. The billing contact gets the same checks only when the request has one. The email must look like name@domain.tld unless the contact is marked as having no email. Missing items show as "Project contact name", "Project contact email", "Billing contact name" or "Billing contact email". The invoicing profile is optional, so without one the printout leaves out the billing details.

## Print checks: project value and fee basis

Lines 156-159

Asked as: print project value error; fee basis not set; project value not whole dollars; print warning fee basis

The project value must be a whole number above 0, or Turbo lists "Positive whole-dollar project value". The fee basis must be set, or Turbo lists "Fee basis". Fee basis counts as set only when time_and_materials_set is true and time_and_materials is a true/false value.

## Print check: rate sheet readiness

Lines 160-167

Asked as: rate sheet not ready; print rate sheet warning; proposed rates missing role; rate sheet inactive print

Turbo lists "Rate sheet" when no rate sheet is chosen or the sheet is not ready. Proposed rates are ready when no role lacks a rate. A chosen existing rate sheet must be active. Proposed rates stay inactive until the job is created.

## Print check: client billing rates for time and materials

Lines 168-177

Asked as: overtime rate missing; time and materials rates print; client billing rates error; rate sheet entry missing rate

When the fee basis is time and materials, the rate sheet needs at least one entry. Every entry needs a rate and an overtime rate, or Turbo lists "Client billing rates".

## Job creation queue visibility

Lines 180-187

Asked as: cannot see creation queue; job creation queue missing; no queue for procurement; creation queue hidden

A person sees the job creation queue only when requests are enabled, they hold the job claim (procurement), and the server has sent a count for "/job-requests?queue=creation".
