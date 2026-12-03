<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/job_request_views.go","sha256":"f53637e94f72d9d65810565a34c9050cb00de4041af30ef0eb9f991b95be154b","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/job_request_views.go

## Request detail shows approver, creator, manager and related records

Lines 27-51

Asked as: who is on this request; billing contact not showing; linked client and contact; related records on request

The project request detail loads the related client, job owner, contact, manager, alternate manager, creator, approver, branch, rate sheet, parent job, proposal and invoicing profile (invoicing_information). People appear with the name, email and phone from their profile when they have one. If the invoicing profile names a contact, the detail also shows it as the billing contact.

## Request detail bill-to name and rates

Lines 52-80

Asked as: wrong bill to name; billing name on request; alias instead of official name

A request's detail shows the bill-to name that the invoicing profile chooses (official name or alias). Without a profile it uses the client alone (utilities.BillingName). Rate sheet rates are listed highest rate first.

## Rates in request detail are listed highest first

Lines 66-84

Asked as: rates in wrong order; highest rate first on request; rate list order

The rates in the request detail come from the rate sheet entries, highest rate first, each with its role, rate and overtime rate. Proposed rates are added to the list by requestProposedRates.

## Person names come from the profile when it exists

Lines 87-96

Asked as: name shows as username; email instead of person name; profile name not showing

When Turbo shows a person on a project request, it uses the given name and surname from that person's profile, joined and trimmed, plus the profile phone. Without a profile it shows the user name, the email and a blank phone.

## Review token changes with every new submission

Lines 98-108

Asked as: resubmitted but approval gone; checklist ticked but rejected; recalled and resubmitted approval stale

The review token of a project request includes a random submission token (submission_token) that only a submit issues. A recall and resubmit of unchanged data and PDF therefore gives a new token, and the old page's checked checklist no longer matches. A draft can have an empty submission token for viewing, but approval and job creation must reject an empty one.

## Review token ignores invoicing profile and First Nations answer

Lines 110-190

Asked as: change billing contact after approval; edit invoicing profile after approval; approval stale after profile edit

The current review token leaves out the invoicing profile, its billing contact, the bill-to name and the First Nations agreement answer (fn_agreement_answer). Procurement can change these before it creates the job without making the approval stale. A change to the client's name or alias still makes the approval stale.

## Older approvals still match

Lines 143-157

Asked as: old approval still valid; previous digest accepted; approval survived system update

An approval stays valid if its saved digest equals the current digest or one of three older forms. The older forms hold more data than the current one.

## Review token excludes data that may change after approval

Lines 176-242

Asked as: approver changed approval still valid; edit creator after approval; approval not stale after change

The review token (digest) binds the approval to the request's data and its submission. It leaves out the invoicing profile, its billing contact and the bill-to name, because procurement can change them until the job is created. It also leaves out the approver and creator, the First Nations agreement answer, and the rate sheet's code, name and updated time. A change to any of these does not make an approval stale.

## Missing roles and approver details excluded from review token

Lines 191-205

Asked as: rename approver after approval; newer rate sheet revision approval; profile edit approval stale

The review token ignores the proposed-rates approver's contact details, the source rate sheet's record, and the missing-role rows. A rename, a profile edit or a newer revision of the source sheet does not change what was approved.

## Review token ignores rate sheet code, name and updated time

Lines 206-217

Asked as: rename rate sheet approval; rate sheet code change stale; rate sheet name change approval

For the rate sheet of a request, the review token leaves out the code, the name and the updated time. A rename or code change does not make the approval stale. A change to the revision, the active flag, the effective date, the reason, the source, the rates approver or the rates makes it stale.

## Awarding the proposal does not stale an approval

Lines 218-229

Asked as: award proposal after approval; proposal status change approval; proposal edited approval stale

The review token leaves out the linked proposal's status, updated time and _imported mark. Procurement can award the proposal after approval and before creation without making the approval stale. Any other edit to the proposal does make it stale.

## Review token includes submission token, rates and attachment

Lines 230-275

Asked as: approval stale after recall; old checklist rejected after resubmit; approval changed after attachment

The review token includes the request version, the submission token that submit issues, the business fields, the division allocations (hours and active state), the rates and the attached document's hash. A recall and resubmit gives a new token, so an old review page's checked checklist is not accepted. A blank Scope of Services is left out of the token.

## Blank Scope of Services is left out of review token

Lines 243-249

Asked as: empty scope of services approval; blank scope field digest; old approvals scope missing

A blank Scope of Services (scope_of_services) is left out of the review token, so approvals saved before the field existed keep their digest. A filled-in one is part of the token.

## Review token covers division hours and the document

Lines 250-269

Asked as: division hours change approval; attachment changed approval stale; division active flag approval

The review token includes each division allocation with its hours and whether the division is active. It also includes the attachment's document hash, when there is an attachment.

## Project request detail opens only if the viewer may see it

Lines 280-302

Asked as: cannot open request; request page access denied; cannot view project request

Turbo opens a project request's detail page only for a request that loadVisibleRequest allows the signed-in viewer to see. Turbo sends the request's attachment, its division allocations (with each division's code and name) and its related records only after that check passes. This file does not show which viewers pass the check.

## Review token and checklist sent with request detail

Lines 303-356

Asked as: review checklist on request page; review questions shown; review token on request

The request detail includes a review token and the current review checklist (version and questions) for the request's scope. The detail page always shows the First Nations agreement answer to every viewer who can see the request.

## Only procurement can create the job from a request

Lines 311-356

Asked as: create job button missing; who can create job; no create job option

The create action (can_create) shows only to a holder of the job claim (procurement) when the request status is Awaiting creation.

## Who can delete a project request

Lines 315-356

Asked as: delete project request; remove abandoned request; cannot delete my request

The creator can delete a request they can edit, while approval is enabled. An admin can also delete a request that is abandoned (abandonedRequest), even when approval is off.

## Reject action availability

Lines 319-356

Asked as: no reject button; cannot reject request; reject option missing

The reject action shows only when approval is enabled and canRejectRequest allows it for the viewer. That function is in another file.

## Project request detail: which actions a viewer can take

Lines 323-356

Asked as: why no edit button; submit button missing; what can I do on request

The project request detail page tells the viewer which actions they may take (the permissions object). Every action except setting the invoicing profile needs project request approval to be switched on (enabled, IsJobRequestApprovalRequired). Edit and submit need that the viewer is the request's creator and the status is Draft, Recalled or Rejected. Submit is not offered on a Rejected request.

## Recall a project request only when submitted

Lines 324-356

Asked as: recall button missing; take back submitted request; withdraw request after submit

The creator can recall a project request only while its status is Awaiting approval or Awaiting creation. Nobody else gets the recall action (can_recall).

## Only the selected approver can approve a project request

Lines 325-356

Asked as: approve button missing; cannot approve request; approve option not showing

The approve action (can_approve) shows only when the request is Awaiting approval, the viewer is the selected approver, and the viewer's project authorization limit covers the project value (ProjectAuthorizationLimit returns no error).

## Approver told why Approve is missing

Lines 334-347

Asked as: why can't I approve; approval limit message; no approval authority reason

When the selected approver's authority does not cover a request that is Awaiting approval, the page gives only that approver a reason. The reason is "You do not have project approval authority." if they lack the project approval claim (project_authorization). Otherwise it is "Your approval limit does not cover this project value."

## First Nations agreement answer shown with who set it

Lines 365-384

Asked as: who set first nations answer; first nations answer shown; first nations answer blank

Every viewer of a project request sees the First Nations agreement answer. The answer is empty until approval. The person who set it and the time come from the attachment, and are blank for approvals saved before issue 220.

## Project request queues and who can open them

Lines 386-425

Asked as: request queue unknown; approval queue empty; where are my approvals

The project request list has these queues. "mine" (the default) shows requests the person created. "creation" needs approval enabled and the job claim. "approval" needs the project approval claim and shows requests assigned to the person that are Awaiting approval. "approved" needs the project approval claim and shows the person's requests that are Awaiting creation. "all" needs the job claim. "abandoned" needs the admin claim. Any other name gives "Unknown request queue."

## Abandoned requests queue cutoff

Lines 409-414

Asked as: abandoned requests list; requests not edited for days; abandoned queue cutoff

The abandoned queue lists requests whose last edit is on or before JOB_REQUEST_ABANDONMENT_DAYS days ago. The comparison includes the cutoff time itself.

## Request list defaults to your own requests

Lines 420-424

Asked as: my requests list empty; request list default view; requests list shows only mine

With no queue or the queue 'mine', the list shows the requests that the person created. An unknown queue gives the message 'Unknown request queue.'

## Project request list paging and order

Lines 432-461

Asked as: request list paging; how many requests per page; request list sort order

The request list is sorted by newest submitted, then newest created. Pages hold 50 requests by default. A perPage below 1 or above 100 gives 50, and a page below 1 gives page 1. Each row shows the client's name.

## Request form options need a work-related claim

Lines 472-482

Asked as: cannot use project requests; no access to request form; request form forbidden

The project request form's option lists load only for someone with the time, job, project approval or admin claim. Anyone else gets "You cannot use project requests."

## Request form option lists contents

Lines 486-549

Asked as: dropdown empty request form; proposal missing from list; people missing in request form

The form's option lists hold invoicing profiles, branches, divisions, contacts and rate sheets. Rate sheets that belong to a request's proposed rates are left out. The people list holds only people whose admin profile is active. A person's name comes from their profile when there is one. The proposals list holds only proposals (number starts with P) with status In Progress, Submitted or Awarded.

## Eligible approvers for a project value

Lines 558-583

Asked as: approver list empty; project value must be whole dollars; who can approve this amount

The approver list for a project value needs a positive whole-dollar value, or it gives "Enter a positive whole-dollar project value." It lists people with the project approval claim whose limit covers that value, each with their maximum value (max_value). Those whose limit does not cover it are left out.

## Project workflow badge counts

Lines 585-624

Asked as: menu badge count; no approval badge; project notification count

Menu badges count project requests waiting for the viewer. The creation queue badge shows for holders of the job claim when approval is enabled. Holders of the project approval claim see the count of requests awaiting their approval (when approval is enabled). They also see a count of pending project value changes assigned to them (job attachments), whether or not approval is enabled.
