<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/absorb_proposals.go","sha256":"14d13407951d256991337921e0c0d2f71c655634fa4462d149363218cc01251a","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/absorb_proposals.go

## Decided absorb proposals list is capped at 200

Lines 28-28

Asked as: decided list only shows 200; old approved absorbs missing; history list stops at 200; can't see older declined absorbs

The list of decided absorb proposals (status=decided) shows at most 200 proposals, newest decision first (absorbProposalDecidedListLimit). It includes every proposal that is not pending. Older decided proposals do not appear in the list.

## Absorb access decides who reviews absorb proposals

Lines 67-70

Asked as: who can review absorbs; am I an absorb reviewer; absorb approver rights; can I see all requests

Turbo treats a person as an absorb proposal reviewer only when they hold the absorb claim. A reviewer sees every proposal and can decline pending ones. Anyone else sees only their own proposals.

## Records in an absorb proposal are listed by name

Lines 90-101

Asked as: records in wrong order; order of records in merge; sorting records in absorb; records list order

Each absorb proposal shows its records sorted by record name, then by record ID.

## Who sees absorb proposals in the list

Lines 105-118

Asked as: why can't I see colleagues' requests; only my requests showing; see everyone's absorb requests; missing other people's merges

An absorb holder (the absorb claim) sees every absorb proposal in the list. Anyone else sees only the proposals they requested (requester).

## Absorb proposal list filter by status

Lines 119-129

Asked as: show decided absorbs; pending or decided filter; absorb list status filter; status must be pending or decided

The list shows pending proposals by default, oldest first (by created), or when status=pending. With status=decided it shows every proposal that is not pending, newest decision first (decided_at), up to 200 (absorbProposalDecidedListLimit). Any other status gives the message "status must be pending or decided".

## Who can open one absorb proposal

Lines 137-153

Asked as: can't open someone's request; view a merge request; absorb link shows not found; open colleague's absorb request

An absorb holder (the absorb claim) can open any absorb proposal. The requester can open their own. Anyone else gets "absorb proposal not found", the same as for a proposal that does not exist.

## Any signed-in user can propose an absorb

Lines 156-227

Asked as: how do I merge clients; request to merge duplicate clients; combine two vendors into one; submit a merge request; propose merging contacts

Any signed-in user can propose an absorb of clients, client contacts or vendors, with a target record and the records to absorb. The proposal starts as pending, with the user as requester. Its records are saved with it in one transaction, and each is marked open. absorb.ValidateProposal checks the target and the records; its rules are not in this file.

## Reason for an absorb proposal is optional and limited

Lines 169-180

Asked as: reason text too long; how long can the reason be; optional reason for merge; reason character limit

The reason is optional, and Turbo trims spaces around it. A reason longer than absorb.ProposalTextMaxLength is refused with "the reason is too long".

## Contact proposals store the client

Lines 190-196

Asked as: contact merge client name empty; which client is the contact under; client missing on contact merge; contact request shows no client

When the proposal is for client contacts (client_contacts), Turbo saves the target contact's client (client_id) and the client's name (client_name) on it. If the client cannot be found, the client name stays empty and the proposal is still saved.

## Only pending proposals not yet absorbed can be decided

Lines 229-250

Asked as: request already decided; can't withdraw my request; merge has been absorbed; commit or undo the absorb; already declined request

Withdraw and decline work only on a pending proposal. Turbo refuses a proposal that is already decided with "this absorb proposal has already been decided". It refuses a proposal that an absorb action is carrying out with "this absorb proposal has been absorbed; commit or undo the absorb first". A missing proposal gives "absorb proposal not found".

## Only the requester can withdraw a proposal

Lines 252-271

Asked as: withdraw my request; cancel my merge request; how to cancel absorb request; only requester can withdraw

Only the requester can withdraw their pending proposal. Anyone else gets "only the requester can withdraw this absorb proposal". Withdrawing sets the status to withdrawn (absorb.ProposalWithdrawn) and gives the message "absorb proposal withdrawn".

## Delete an absorb proposal only after it is closed

Lines 273-302

Asked as: delete a merge request; remove old absorb request; can't delete pending request; withdraw before you delete

Only the requester can delete an absorb proposal. Anyone else gets "only the requester can delete this absorb proposal". A pending proposal cannot be deleted, and Turbo says "withdraw this absorb proposal before you delete it". A withdrawn, declined, accepted or obsolete proposal can be deleted, and its records are deleted with it.

## Only an absorb holder can decline a proposal

Lines 304-314

Asked as: who can decline requests; reject a merge request; not authorized to decline; turn down merge request

Only an absorb holder (the absorb claim) can decline a proposal. Anyone else gets "you are not authorized to decline absorb proposals".

## Declining needs a comment of limited length

Lines 322-337

Asked as: decline without a comment; say why declined; decline comment too long; reject needs a reason

A decline needs a comment, and Turbo trims spaces around it. An empty comment is refused with "say why the proposal is declined". A comment longer than absorb.ProposalTextMaxLength is refused with "the comment is too long". The status check on the proposal runs before the comment check.

## Declining notifies the requester

Lines 337-346

Asked as: requester not told about decline; did they get notified of rejection; email after declining merge; decline notification sent

A decline sets the status to declined (absorb.ProposalDeclined) and records the decider and the comment. Turbo then queues a notification of the outcome for the requester. If queueing fails, the decline still stands and the message is "absorb proposal declined".
