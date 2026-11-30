<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/jobRequests.ts","sha256":"5bfccb1f1ed7efacd2d10e08a60fd49c9a1857441dd3aed9480a861fb302405d","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/jobRequests.ts

## Other statuses show no next-step message

Lines 23-67

Asked as: request status no next step; blank next step message; next step message empty; no message on request status

A request status other than Draft, Recalled, Awaiting approval, Awaiting creation or Rejected gives an empty next-step message. A missing name is left out and never replaced by a role.

## Unawarded linked proposal blocks job creation

Lines 34-56

Asked as: can't create job; job creation blocked; proposal not awarded; award proposal first; create job button stuck

If the linked proposal is not yet Awarded, the Awaiting creation message names it. Procurement sees "Approved. Award proposal <number>, then create the job." Others see that procurement must award the proposal and create the job. The job cannot be created until procurement awards the proposal.

## Next-step message for a draft project request

Lines 41-43

Asked as: draft request not submitted; who hasn't submitted request; request still in draft; not submitted yet message

A Draft request shows the creator "You have not submitted this request." Others see "<creator> has not submitted this request." If the creator's name is missing, they see "Not submitted yet."

## Next-step message for a recalled project request

Lines 44-48

Asked as: recalled request resubmit; sent back to creator; request recalled what next; submit recalled request again

A Recalled request shows the creator "Recalled. You have not submitted it again." Others see "Recalled. <creator> has not submitted it again." If the name is missing, they see "Recalled. Not submitted again yet."

## Next-step message while awaiting approval

Lines 49-51

Asked as: waiting for approval who; who needs to approve; approver not shown; pending approval message

For an Awaiting approval request, the selected approver sees "Waiting for your approval." Others see "Waiting for approval by <approver>." If the approver's name is missing, they see "Waiting for approval."

## Next-step message when approved and awaiting creation

Lines 52-59

Asked as: approved who creates job; procurement create job next; job not created after approval; approved waiting creation

An Awaiting creation request tells a procurement user who can create jobs "Approved. Waiting for you or another procurement user to create the job." Others see "Approved. Waiting for procurement to create the job."

## Next-step message for a rejected request

Lines 60-64

Asked as: request rejected what now; rejected fix and resubmit; rejected waiting for correction; sent back rejected

A Rejected request shows the creator "Rejected. Correct the request, then submit it again." Others see "Rejected. Waiting for <creator> to correct it." If the name is missing, they see "Rejected. Waiting for a correction."

## Proposal statuses a project request can link

Lines 68-72

Asked as: can't link proposal; proposal won't link; proposal status not allowed; link proposal error

A project request can link a proposal only if the proposal is In Progress, Submitted or Awarded. The server refuses a proposal in any other status when the request is saved.

## Copied allocations skip inactive divisions

Lines 77-94

Asked as: allocations missing from copy; copied hours not showing; inactive division dropped; divisions missing after copy

A request started from a proposal or parent job copies that job's allocations (division and hours). Rows whose division is not active in the request's division list are left out, because a save refuses an inactive division. Hours that are not a number become 0.

## Rows without a division don't count as allocations

Lines 95-99

Asked as: empty allocation rows; allocation without division; blank division row; allocation row ignored

Allocation rows with no division chosen do not count as allocations. A proposal chosen later can still fill the list.

## Contact shows a note when the client has no email

Lines 103-106

Asked as: contact email missing; no email shown for contact; client contact blank email; contact has no address

A contact shows its email address. If it has none but is marked no email (no_email), it shows "No email address". Otherwise it shows nothing.

## Billing address falls back to the client's address

Lines 110-123

Asked as: billing address empty; invoice address missing; address not on invoice; use client address for billing

The billing address is the invoicing profile's address. If that is empty, Turbo uses the client's address. An address joins address, city, province/state, postal code and country with commas and skips empty parts.

## Whole-dollar CAD display

Lines 124-132

Asked as: dollar amount shows not provided; cents showing on amount; money format wrong; value shows not provided

A positive whole number shows as Canadian dollars with no cents. Zero, negatives, decimals and non-numbers show "Not provided".

## Project approval limit must be a whole number of at least $1

Lines 133-137

Asked as: approval limit rejected; approval limit cents; approval limit zero not accepted; limit must be whole dollars

A project approval limit must be a whole number of CAD dollars, $1 or more. The server and the project_authorization_props collection apply the same check.

## Print needs client name and description

Lines 142-143

Asked as: can't print authorization; print button blocked; missing items before print; what stops printing

Before the Project Authorization can print, the request lists "Client name" and "Description" as missing if either is empty or blank.

## Print needs a valid Plus Code location

Lines 144-148

Asked as: location not accepted; plus code invalid; location format error; plus code wrong

The location must be a Plus Code: 8 characters, a plus sign, then 2 or 3 characters, all from 23456789CFGHJMPQRVWX, in either case. Otherwise the request lists "Valid Plus Code location" as missing.

## Print checks project and billing contacts

Lines 149-158

Asked as: contact blocks printing; billing contact email error; print says email invalid; contact missing email print

The project contact needs a name and an email. The billing contact is checked only if the request has one, because the invoicing profile is optional. A contact marked no email needs no email. Otherwise the email must look like name@domain.tld, or "<label> email" is listed as missing.

## Print needs a positive whole-dollar project value

Lines 159-160

Asked as: project value print error; project value not accepted; value must be whole dollars; print value zero

The project value must be a whole number above 0, or "Positive whole-dollar project value" is listed as missing.

## Print needs the fee basis chosen

Lines 161-162

Asked as: fee basis not set; time and materials missing; print says fee basis; choose billing type

The fee basis (time and materials or not) must be set explicitly, or "Fee basis" is listed as missing.

## Print needs a ready rate sheet

Lines 163-170

Asked as: rate sheet not ready; rate sheet error print; proposed rates missing role; inactive rate sheet

A rate sheet must be chosen. Proposed rates are ready when no role lacks a rate. A chosen existing sheet must be active. Otherwise "Rate sheet" is listed as missing.

## Time and materials print needs client billing rates

Lines 171-180

Asked as: billing rates missing print; no overtime rate; time and materials rates blank; rate entries incomplete

For a time and materials request, the rate sheet needs entries, and each entry needs a numeric rate and overtime rate. Otherwise "Client billing rates" is listed as missing.

## Job creation queue visibility

Lines 183-190

Asked as: no creation queue; can't see job queue; job queue missing; procurement queue hidden

The job creation queue shows only if project requests are enabled, the user has the job claim (procurement), and the server supplied a count for the creation queue.
