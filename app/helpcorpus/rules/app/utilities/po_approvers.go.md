<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/utilities/po_approvers.go","sha256":"b4a5a9bfd224dbcd70e3358ee9541a97395d16fbd1b32512424f6386d19399c4","model":"claude-sonnet-5-5"} -->

# Rules in app/utilities/po_approvers.go

## Requester may take the first stage of their own PO

Lines 65-88

Asked as: approve my own PO; owner approves own purchase order; first stage own PO; my own manager approval; self approve first stage

The owner of a PO can approve it at the first stage outside the first-stage pool when second approval is required and the owner has a limit above 0 for the kind. The approver must be the owner. A blank approver or owner is refused.

## Owner self-approval of small POs is final

Lines 65-94

Asked as: self approval final; owner approves small PO; approve my own small PO; no second approver needed; own PO final approval

When owner self-approval applies, the owner is accepted as approver even without the PO approver claim. The approval is final. The owner is never added to the approver lists of other people's POs.

## Final approval requires a sufficient limit

Lines 105-113

Asked as: final approval limit too low; second approver cannot approve; approver limit not enough; can't give final approval; limit below PO amount

A second-stage approver passes the final limit check only when they are in the second-stage pool and their limit is greater than or equal to the PO amount.

## Second approval needed only above the kind's threshold

Lines 115-117

Asked as: when does PO need second approval; second signature required; PO needs two approvers; amount over threshold approval; why second approver asked

A purchase order needs a second approval when its expenditure kind has a second approval threshold above 0 and the PO amount is strictly greater than that threshold. An amount equal to the threshold needs only one approval. A kind with no threshold (null or 0) never needs a second approval.

## Unknown or blank expenditure kind is refused

Lines 119-161

Asked as: unknown expenditure kind error; expenditure kind missing; blank kind on PO; division is required error; kind not recognised

When Turbo looks up a kind's second approval threshold, a blank kind or a kind not found in expenditure kinds gives an unknown expenditure kind error. Building the approver list also needs a non-blank division and kind, otherwise it fails with 'division is required' or the unknown kind error.

## Missing expenditure kind threshold counts as zero

Lines 128-141

Asked as: kind has no threshold; blank second approval threshold; threshold empty means; no threshold set kind; null threshold approval

If a kind has no second-approval threshold, Turbo reads it as 0. A threshold of 0 means the kind never needs second approval.

## Division is required to find purchase order approvers

Lines 150-152

Asked as: no division on PO; approver list division error; PO has no division; can't find approvers division; missing division PO

When Turbo builds the approver list for a purchase order, it refuses a blank division. The error is "division is required".

## Approver limit column depends on kind and whether PO has a job

Lines 158-161

Asked as: which approver limit column; limit column for PO; approver limit depends on job; PO with job limit used; which limit applies to PO

Turbo picks the limit column (LimitColumn) from the PO's expenditure kind and whether it has a job. Which column applies comes from ResolvePOApproverLimitColumn, which is in another file.

## Who is eligible to approve a purchase order

Lines 169-193

Asked as: who can approve my PO; why approver not listed; approver not showing on PO; eligible approvers for PO; approver missing from list

An eligible approver holds the PO approver claim and has an active admin profile. Their PO approver limit for the PO's kind (and job or no job) must be above 0. Their divisions list must be empty (all divisions) or include the PO's division. Approvers are sorted by surname, then given name.

## Approver division list limits which approvers qualify

Lines 184-191

Asked as: approver only some divisions; approver division restriction; approver not allowed this division; divisions list approver; approver can't see division

An approver with an empty list of divisions can approve POs in any division. An approver with a list qualifies only for a PO whose division is in that list.

## Approver lists are sorted by surname, then given name

Lines 192-192

Asked as: approver list order; why approvers in this order; sort approvers by name; approver names sorted; approver list alphabetical

Turbo lists eligible approvers in order of surname, then given name.

## Eligible approvers are recorded even when excluded from pools

Lines 215-217

Asked as: approver not in either pool; approver excluded from pools; eligible but not in pool; approver hidden from pool; requester exception approver

Turbo treats every approver who passes the claim, limit and division filter as eligible for the PO's kind. In single-approval POs, an approver whose limit is below the amount is eligible but is in neither pool. The requester exception relies on this.

## Single-approval POs: approver limit must cover the amount

Lines 219-228

Asked as: single approval approver limit; one approver PO limit too low; approver can't approve alone; no second approval approver list; approver list empty one approval

When a PO needs no second approval, only eligible approvers whose limit is at least the PO amount are in the approver list. An approver whose limit equals the amount qualifies. Their approval is final.

## Approver limit comparison with the amount is inclusive

Lines 219-241

Asked as: limit equal to PO amount; approver exactly at amount; limit same as PO total; boundary approver limit amount; approver limit matches amount

When a PO needs one approval, an approver whose limit equals the amount qualifies. In two-stage approval, an approver whose limit equals the amount goes in the final-approval pool. Only a limit below the amount puts the approver in the first-stage pool.

## Two-stage approval splits approvers by limit

Lines 230-241

Asked as: first stage pool; second stage pool; which approvers vet request; two stage approval approvers; approver pools split

When a PO needs a second approval, eligible approvers whose limit is below the amount form the first-stage pool, which vets the request. Approvers whose limit is at least the amount form the second-stage pool, which gives final approval. The two pools do not overlap.

## Owner self-approval never adds the owner to the approver lists

Lines 246-270

Asked as: owner listed as approver; owner shows in approver list; why I am in approver list; own name in approvers; owner appears on other PO

When Turbo builds the approver policy for a purchase order's owner (GetPOApproverPolicyForOwner), the first-stage and second-stage approver lists are the same as for anyone else. Turbo records the owner as the self-approver (ownerSelfApprover) apart from those lists. The owner does not appear in the lists of other people's purchase orders.

## Owner self-approval is worked out with the PO's second-approval requirement

Lines 259-269

Asked as: owner self approver not set; no policy for owner; self approver blank error; owner policy missing; second approval stops self approval

For a purchase order's owner, Turbo first works out whether second approval is required for the amount. It passes that result to the owner self-approval test. If second approval is required, the owner is not a self-approver. If the self-approval check fails with an error, Turbo returns no policy.

## No-PO expense limit can be off or zero

Lines 272-298

Asked as: no PO limit zero; expense needs PO always; non PO limit setting off; no PO expense limit; expenses without PO allowed

The effective no-PO expense limit is 0 when the LIMIT_NON_PO_AMOUNTS setting is false or when the stored limit is 0 or less. A limit of 0 means every expense needs a PO. With no limit in force, no PO counts as under the limit.

## Under the no-PO limit is a strict comparison

Lines 287-298

Asked as: under no PO limit; exactly at no PO limit; recurring PO amount limit; expense equal to limit; just under limit no PO

A PO is under the no-PO limit only when its home-currency amount is strictly less than the limit. An amount equal to the limit is not under it. For a Recurring PO, the amount is total times occurrences.

## Only Capital without job or Project with job allow self-approval

Lines 300-316

Asked as: self approval not allowed kind; computer PO self approve; which kinds self approve; capital job self approval; blank kind self approval

Other kinds, such as Computer, never allow owner self-approval, with or without a job. A blank kind counts as Capital or Project depending on the job. A Capital kind with a job is read as Project.

## Conditions for owner self-approval

Lines 318-389

Asked as: can I approve my own PO; why can't I self approve; self approval conditions; owner approve without approver claim; time claim self approve

An owner may approve their own PO only if all hold: the kind is Capital with no job, or Project with a job; the amount (approval total in home currency) is strictly under the no-PO limit; second approval is not required; and the owner holds the time claim and has an active admin profile. PO approver claim, limits and divisions do not matter. A blank owner never qualifies.

## Self-approved small POs get no allowed excess on expenses

Lines 391-406

Asked as: expense over PO total; no excess allowed on expense; allowed excess expense PO; expense more than self approved PO; self approved PO expense limit

A PO is treated as owner self-approved under the no-PO limit when its approver is its owner, it is Capital without a job or Project with a job, and its approval total in home currency is under the current no-PO limit. An expense may not exceed the total of such a PO, so the allowed excess does not apply. Turbo works this out each time from the record, and it is not stored.

## When a purchase order counts as under revision

Lines 408-416

Asked as: PO under revision; why PO can be edited; unapproved PO revision; PO still editable; revise unapproved purchase order

A PO is under revision when its status is Unapproved, it already has a PO number, and it is not a legacy manual entry.
