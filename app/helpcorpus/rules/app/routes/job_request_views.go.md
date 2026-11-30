<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/job_request_views.go","sha256":"6acd82d7be3fb14f85d4c34fc68c8818adedb9b828f518d3900764bbd51a0517","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/job_request_views.go

## Request detail shows linked records

Lines 27-42

Asked as: request page will not open; linked records missing on request; project request page error; request details fail to load

The project request detail page includes the linked records of the request. These are the client, job owner, contact, manager, alternate manager, creator, approver, branch, rate sheet, parent job, proposal and invoicing profile (invoicing_information). A linked record that cannot be found makes the page fail.

## Billing contact comes from the invoicing profile

Lines 43-51

Asked as: billing contact missing; who gets the invoice contact; invoice contact not showing; billing person blank on request

When a project request has an invoicing profile whose contact is set, the detail page shows that contact as the billing contact (billing_contact). A request without an invoicing profile, or a profile without a contact, has none.

## Bill-to name follows the invoicing profile

Lines 52-65

Asked as: bill to name wrong; alias showing on invoice; wrong billing name on request; invoice name looks different

The bill-to name of a request comes from the client and the chosen invoicing profile (utilities.BillingName), so it can be the official name or the alias.

## Request rates list highest first

Lines 66-80

Asked as: rates in wrong order; highest rate not at top; rate list sorting; rates shown out of order

The rate sheet entries of a request are listed with the highest rate first, with role names and overtime rates.

## Proposed rates are added to the request's rate list

Lines 81-84

Asked as: proposed rates missing; rates from proposal not showing; extra rates on request; rates not added to request

After the rate sheet's entries, Turbo calls requestProposedRates, which can add to the rate list and related data for a request with proposed rates. The result is returned as rate_sheet_entries. The file does not show what that function adds.

## People on a request take their name and phone from their profile

Lines 87-96

Asked as: wrong name on request; approver name shows wrong; phone number missing on request; manager name not updated

For each person linked to a project request (manager, alternate manager, creator, approver), Turbo shows the user's name, email and an empty phone. When the person has a profile, Turbo replaces the name with the profile's given name and surname, and takes the phone from the profile.

## Review token and what makes an approval stale

Lines 98-264

Asked as: approval lost after edit; need to approve again; approval reset after change; changed request after approval

An approval is bound to a digest of the request's data and its submission token. A request with an empty submission token cannot be approved or created. The digest leaves out the invoicing profile, billing contact and bill-to name, so procurement can change them after approval. It also leaves out the proposal's status, so awarding the proposal does not stale the approval. A change to the client, the rates, the allocations or the document does make it stale.

## Older approvals still match

Lines 140-154

Asked as: old approval still valid; approval still counts after update; approval from before still works

An approval saved with an older form of the digest still counts as current if it matches an older form of the same data.

## Request detail loads only a request the user may see

Lines 268-297

Asked as: cannot open request; request not found for me; can't see request details; request hidden from me

The project request detail page loads the request with loadVisibleRequest for the signed-in user. It also loads the attachment and the hour allocations, and shows each allocation's division by code and name. All of this is read in one transaction.

## Project request detail: who can create the job

Lines 299-340

Asked as: create job from request; create job button missing; procurement cannot make job; no job option on request

A person with the job claim (procurement) can create the job from a project request only when approval is enabled and its status is Awaiting creation (can_create).

## Project request deletion permission

Lines 303-340

Asked as: delete project request; remove abandoned request; cannot delete my request; get rid of old request

The creator can delete a request while they can edit it and approval is enabled. A person with the admin claim can also delete an abandoned request (abandonedRequest).

## Project request detail: who can edit, submit, recall

Lines 311-340

Asked as: edit request button missing; submit request option gone; withdraw my request; take back request; send request for approval

On a project request's detail, only the creator can edit it, and only while its status is Draft, Recalled or Rejected. The creator can submit it in Draft or Recalled, but not Rejected (can_submit). The creator can recall it while it is Awaiting approval or Awaiting creation (can_recall). All of these need project request approval to be enabled.

## Project request detail: who can approve

Lines 313-340

Asked as: approve button missing; cannot approve request; who can sign off request; approver rights on request

A person can approve a project request (can_approve) only when approval is enabled, the status is Awaiting approval, they are the selected approver, and their project authorization limit covers the project value.

## Reason shown when approver cannot approve

Lines 322-335

Asked as: why no approve button; approval limit message; why can't I approve; approval amount too low

The selected approver of a request Awaiting approval, whose limit does not cover the project value, sees no Approve button and gets a reason. The reason is 'You do not have project approval authority.' when they lack the project authorization claim. Otherwise it is 'Your approval limit does not cover this project value.' Nobody else sees it, and it appears only when approval is enabled.

## Request queues and the claim each needs

Lines 348-387

Asked as: request queue empty; approval queue not showing; unknown queue error; list of my requests

The 'mine' queue (also the default) lists the requests the person created. The 'creation' queue needs the job claim and approval enabled. The 'all' queue needs the job claim. The 'approval' and 'approved' queues need the project authorization claim and list requests where the person is the approver, with status Awaiting approval or Awaiting creation. The 'abandoned' queue needs the admin claim. Any other queue name gives 'Unknown request queue.'

## Abandoned requests queue cutoff

Lines 371-376

Asked as: abandoned requests showing; how long until abandoned; old requests list; stale requests cutoff

The abandoned queue lists requests whose last edit is at or before JOB_REQUEST_ABANDONMENT_DAYS days ago (the cutoff includes the equal time).

## Request list paging and order

Lines 394-423

Asked as: request list order; how many requests per page; requests sorted wrong; page size for requests

The request list shows newest submitted first, then newest created. The page defaults to 1. The page size (perPage) defaults to 50 and falls back to 50 if it is below 1 or above 100. Each row shows the client name.

## Who can load project request form options

Lines 434-444

Asked as: cannot use project requests; new request form blocked; no access to request form; request form not allowed

Only a person with the time, job, project_authorization or admin claim can load the request form options. Anyone else gets 'You cannot use project requests.'

## Request form option lists

Lines 448-511

Asked as: missing rate sheet option; people list in request form; proposal not in dropdown; form choices missing

The form lists omit the rate sheets that belong to a request (proposed rates). The people list holds only staff with an active admin profile, named from their profile when there is one. The proposals list holds only proposals (number starting with P) with status In Progress, Submitted or Awarded.

## Authorization approvers lookup

Lines 520-545

Asked as: who can approve amount; find approver for value; approver list empty; approver for project value

The approver lookup needs a positive whole-dollar project value, or it says 'Enter a positive whole-dollar project value.' It lists staff with the project authorization claim whose limit covers that value, each with their max value. Staff whose limit does not cover it are left out.

## Project workflow badge counts

Lines 547-587

Asked as: request count badge; pending approvals number; approval notification count; how many requests waiting

A person with the job claim sees a count of requests Awaiting creation, when approval is enabled. A person with the project authorization claim sees a count of requests Awaiting approval where they are the approver (only when enabled). They also see a count of pending value-change attachments assigned to them, even when approval is off.
