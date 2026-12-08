<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/utilities/project_authorization.go","sha256":"ba99a7d6750b5730405698fc1c29cb2afef9ac0e5461485347cb3422733b6116","model":"claude-sonnet-5-5"} -->

# Rules in app/utilities/project_authorization.go

## Abandonment window for project requests is 60 days

Lines 16-16

Asked as: abandonment window; how long until request abandoned; project request expiry days; when does a project request expire; JOB_REQUEST_ABANDONMENT_DAYS

Turbo sets the project request abandonment window to 60 days (JOB_REQUEST_ABANDONMENT_DAYS). This file only defines the number. It does not show what happens when the window ends.

## Duplicate-work review looks back 365 days

Lines 18-21

Asked as: duplicate work review; duplicate project check; how far back duplicate projects; 365 day lookback; client projects listed in review

The duplicate-work review on a project request covers 365 days (JOB_REQUEST_DUPLICATE_RECENT_DAYS). A project of the request's client is listed only when its award date or its latest time entry falls in this window.

## Project value must be a positive whole dollar amount

Lines 23-35

Asked as: project value must be positive; positive whole dollar amount; refused project value; decimal project value rejected; negative project value error

When Turbo checks an approver's authority, the project value must be a positive whole number of dollars, no larger than 9007199254740991. Otherwise Turbo refuses with "project value must be a positive whole dollar amount". Zero, negative, fractional, NaN and infinite values are all refused.

## Approver must be active

Lines 36-42

Asked as: inactive approver; approver not active; deactivated approver can't approve; disabled manager approving project; approver must be active

A project request or value change approver who is not active is refused with "approver must be active".

## Approver needs the project authorization claim

Lines 43-52

Asked as: can't approve project value; no project authorization; approver lacks authority; project authorization claim missing; approve project without permission

A person without the project_authorization claim cannot approve a project value. Turbo refuses with "approver must have project_authorization authority".

## Approver without a value limit is refused

Lines 43-59

Asked as: approver has no limit; no value limit set; can approve but no limit; project approver missing limit; HR limit for approver

A person who holds the project_authorization claim but has no limit record (project_authorization_props) is refused with "approver has no value limit". The limit decides, so HR must set the claim and the limit together.

## Approver limit must cover the full project value

Lines 61-65

Asked as: approver limit too low; project value over my limit; approval limit not enough; max value below project value; limit does not cover project

The approver's maximum value (max_value) must cover the full proposed value. A limit equal to the value passes. A limit below the value is refused with "approver limit does not cover the full project value".

## Invalid stored approver limit is refused

Lines 61-64

Asked as: approver limit invalid; stored limit wrong; negative approval limit; approver limit error on zero; corrupt approver limit

Turbo also refuses with "approver limit does not cover the full project value" when the stored limit is zero or negative, is not a whole number, or is above 9007199254740991.

## Request contacts need an email or a no-email mark

Lines 68-88

Asked as: add an email address; contact missing email; no_email contact; billing contact needs email; blank email on contact

A project request's project contact must have an email address or be marked as having no email (no_email). The same applies to the billing contact of the request's invoicing profile. Otherwise Turbo refuses with "Add an email address for the [project contact or billing contact], or mark the contact as having no email address." An email of only spaces counts as empty.

## Billing contact is checked only with an invoicing profile

Lines 73-76

Asked as: no invoicing profile; billing contact not checked; project without invoicing profile; billing contact skipped; request missing invoice profile

Turbo checks the billing contact only when the request's invoicing profile is found. A request with no invoicing profile has only its project contact checked.

## Missing contact is refused

Lines 77-81

Asked as: project contact not found; billing contact not found; missing contact record; contact deleted on request; can't find billing contact

If the project contact or the billing contact record cannot be found, Turbo refuses with "The project contact was not found." or "The billing contact was not found.".
