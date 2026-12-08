<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/claims_api.go","sha256":"31a61ef034ccec96f6d2282ee954cc2903a844a46cba16a979a89e6ea20523c4","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/claims_api.go

## Only admins can view claim details, assignable users or bulk assign

Lines 70-79

Asked as: permission denied claim details; can't view claim details; non-admin claim access; why can't I see claim; not allowed to view claim

Viewing a claim's details, viewing who can be assigned a claim, and bulk assigning a claim all need an admin (the admin claim). Anyone else gets the message "you do not have permission to view claim details", "you do not have permission to view claim assignment details" or "you do not have permission to bulk assign claims", depending on the action.

## Claim details list the claim and the users who hold it

Lines 81-110

Asked as: who holds a claim; claim holders list; see users with claim; claim not found; view claim description

An admin who views a claim sees its name, its description and the list of users who hold it. If the claim does not exist, Turbo says "claim not found".

## Assignable users view shows who can receive a claim

Lines 112-138

Asked as: who can be assigned claim; assignable users list; claim assignment options; which users can get claim; claim assignment permission denied

An admin who views a claim's assignment details sees the claim's name and description and the users who can be assigned it. If the claim does not exist, Turbo says "claim not found". Which users count as assignable comes from the claim_assignable_users.sql query, which is not in this file.

## Bulk assign refuses claims that come with an approval limit

Lines 151-158

Asked as: bulk assign po approver; can't bulk assign limit claim; project authorization bulk assign; approval limit claim refused; HR set limit claim

Bulk assign refuses a claim for which utilities.IsLimitDrivenClaim returns true. The code comment names po_approver and project_authorization as these claims, because they come only with a limit that HR sets. The refusal message comes from limitDrivenClaimError, which is defined in another file.

## Bulk assign gives a claim to many users and skips holders

Lines 160-227

Asked as: give claim to many users; skipped users bulk assign; assigned count skipped count; duplicate users bulk assignment; mass assign claim users

An admin sends a list of user IDs, and Turbo gives the claim to each user. A user who already holds the claim is skipped, not given it twice. The response reports assigned_count and skipped_count. Turbo removes duplicate IDs from the list first, using normalizeDistinctRecordIDs (defined in another file). An empty list assigns nothing and returns 0 and 0.

## Bulk assign rejects an unreadable request body

Lines 160-166

Asked as: invalid request body; bulk assign body error; request body unreadable; bad json bulk assign; invalid_request_body error

If the request body cannot be read, bulk assign answers with the message "invalid request body" (code invalid_request_body). This check runs after the check for limit-driven claims.

## Bulk assign is all or nothing

Lines 168-197

Asked as: bulk assign failed nothing assigned; partial bulk assignment; user not found bulk assign; bulk assign rollback; failed to bulk assign claim

Bulk assign runs in one transaction. If any user ID is not found or any save fails, Turbo gives no claim to anyone and shows "failed to bulk assign claim".

## Claims list has no permission check in this file

Lines 229-237

Asked as: list all claims; claims list no permission; who can see claims list; claim count per claim; every claim listed

The claims list handler returns every claim with its id, name, description and holder count. It does not check the caller's claims. Any restriction would come from how the route is registered, which is in another file.
