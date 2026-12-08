<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/utilities/po_approvers.go","sha256":"9708f4088f339b3d1eb447a60ccbb6ff7bad44af679afe34573e85400c3a031d","model":"claude-sonnet-5-5"} -->

# Rules in app/utilities/po_approvers.go

## Owner is never added to the approver lists

Lines 39-43

Asked as: owner listed as approver; own PO approver list; owner in approver list; owner hidden from approvers

Turbo keeps the owner who may self-approve apart from the first-stage and second-stage approver lists (ownerSelfApprover). The owner does not appear in the approver lists for other people's purchase orders. Only the owner's own purchase order accepts them as approver.

## Pool membership decides first-stage or second-stage approver

Lines 45-53

Asked as: first stage or second stage approver; which stage am I approver; not in approver pool; approver pool membership

Turbo treats a person as a first-stage approver of a purchase order (PO) only when they are in that PO's first-stage pool (firstStageLimits). It treats them as a second-stage approver only when they are in the second-stage pool (secondStageLimits). The pools are built from the PO's amount, kind, job and division.

## Eligible approver lookup covers only people with a positive limit for the PO

Lines 55-63

Asked as: no eligible approver record; not showing as eligible approver; approver limit not counted; eligible approver list missing

Turbo counts a person as having a non-zero limit for the PO's kind (HasNonZeroLimitForKind) only if they are in the eligible list. That list holds approvers with a limit above zero for the PO's kind and job type, whose divisions list is empty or includes the PO's division. A person outside it has no eligible-approver record for that PO.

## Owner can approve own PO as first approver in two cases

Lines 65-88

Asked as: approve my own PO; owner approving own purchase order; requester exception approval; self approve as first approver

The PO owner is a valid first-stage approver of their own PO, outside the pool, in two cases. In the first, the owner self-approval rule applies, and the approval is final. In the second, second approval is required and the owner has a limit above 0 for the kind (the requester exception). The approver must be the owner, and blank IDs are refused.

## Final approval limit check is inclusive

Lines 105-113

Asked as: final approval limit too low; can't give final approval; approve for full amount; second stage approval refused

A person can give final approval to a PO only if they are in the second-stage pool and their limit is greater than or equal to the amount.

## Second approval needed only above the kind's threshold

Lines 115-117

Asked as: why does my PO need second approval; second approval threshold; PO needs another approver; exact threshold amount approval

A PO needs a second approval when its expenditure kind has a second approval threshold (second_approval_threshold) above 0 and the PO amount is greater than that threshold. An amount equal to the threshold needs no second approval. A kind with a threshold of 0 or none never needs one.

## Unknown or blank expenditure kind is refused

Lines 119-166

Asked as: no approvers found for PO; expenditure kind missing; division blank error; PO kind unknown

Turbo cannot work out PO approvers when the expenditure kind is blank or does not exist (ErrUnknownExpenditureKind). A blank division is also refused with 'division is required'.

## Who can be a PO approver for a division

Lines 169-197

Asked as: who can approve POs; PO approver candidates missing; approver not showing for division; approver sort order

A PO approver must hold the PO approver claim (po_approver), have an active admin profile, and have a limit above 0 for the PO's limit column. The approver's divisions list must be empty (all divisions) or include the PO's division. Candidates are sorted by surname, then given name.

## Single-stage PO: approver limit must cover the amount

Lines 223-232

Asked as: single stage PO approvers; one approval only; approver limit equals amount; no second approval approvers

When a PO needs no second approval, only eligible approvers whose limit is at least the PO amount appear as approvers. An approver whose limit equals the amount qualifies. Their approval is final.

## Two-stage PO: first and second approver pools are separate

Lines 234-245

Asked as: two stage approvers; approver below amount limit; separate first second approver lists; same person both approver pools

When a PO needs second approval, eligible approvers with a limit below the amount can approve at the first stage only. Those whose limit is at least the amount are second-stage (final) approvers. A person is never in both pools.

## Conditions for owner to approve own PO

Lines 250-274

Asked as: when can I approve my own PO; owner final approver own PO; capital no job self approve; project job own approval

The owner can be final approver of their own PO when the kind is Capital with no job or Project with a job, the amount is under the no-PO limit, and second approval is not required. The owner must also hold the time claim and have an active admin profile. The po_approver claim, approver limits and divisions do not matter. The owner is never added to the approver pools of other people's POs.

## No-PO expense limit can be off or zero

Lines 276-289

Asked as: no PO limit is zero; non PO expenses off; expenses need PO always; LIMIT_NON_PO_AMOUNTS disabled

The no-PO expense limit is 0 when the LIMIT_NON_PO_AMOUNTS setting is false, or when the configured limit is 0 or negative. A limit of 0 means every expense needs a PO.

## Owner self-approval amount must be strictly under no-PO limit

Lines 291-302

Asked as: self approval at limit amount; amount equal to no PO limit; just under no PO limit; self approve limit boundary

The amount (approval_total_home, which is total times occurrences for a Recurring PO) must be strictly less than the no-PO limit. An amount equal to the limit does not qualify. It never qualifies when no limit is in force.

## Owner self-approval applies only to Capital without job or Project with job

Lines 304-320

Asked as: which expense kinds self approve; computer PO self approval; blank kind self approval; capital job read as project

Owner self-approval allows only Capital POs with no job and Project POs with a job. Every other kind, including Computer with or without a job, is excluded. A blank kind is read as Capital or Project depending on whether there is a job. A Capital kind with a job is read as Project.

## Owner self-approval needs no PO approver claim or division match

Lines 322-348

Asked as: self approve without PO approver claim; owner approve small PO no claim; self approval ignores division; small PO without approver role

An owner can approve their own small purchase order without the PO approver claim (po_approver). The rule ignores the approver limits (po_approver_props) and the approver's divisions. It still needs the time claim and an active admin profile.

## Owner self-approval is off when second approval is required

Lines 352-368

Asked as: self approval blocked second approval; owner cannot approve own small PO; blank owner self approval; no self approval above threshold

Turbo gives no self-approval when the owner is blank. It also gives none when the amount needs a second approval. In both cases the owner cannot approve their own purchase order, even under the no-PO limit. Turbo checks the no-PO limit only after these two checks.

## Owner self-approval needs time claim and active admin profile

Lines 370-393

Asked as: self approval not applying; missing time claim self approval; inactive admin profile owner; self approve access denied

Turbo accepts an owner for self-approval only if they hold the time claim and have an active admin profile. Without either, self-approval does not apply.

## Self-approved small PO cannot be exceeded by expenses

Lines 395-410

Asked as: expense over PO total; expense exceeds self approved PO; allowed excess on expenses; claim more than PO amount

A Capital PO with no job, or a Project PO with a job, that its owner approved and whose approval total is under the current no-PO limit does not get the allowed excess. An expense may not exceed that PO's total. It is worked out each time and no field stores it.

## What counts as a PO under revision

Lines 412-420

Asked as: PO can be edited; unapproved PO revision; PO still being revised; legacy manual PO editing

A PO is under revision when its status is Unapproved, it already has a PO number, and it is not a legacy manual entry (legacy_manual_entry).
