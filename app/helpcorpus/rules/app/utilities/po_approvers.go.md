<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/utilities/po_approvers.go","sha256":"919cf1dd1b06c93dd5696347fd927dc12ab41346b32e822f28eb76c879aeaffe","model":"claude-sonnet-5-5"} -->

# Rules in app/utilities/po_approvers.go

## Checks of first and second stage approvers use the pools

Lines 49-57

Asked as: first stage approver pool; wrong approver pool; approver not in pool; which pool am I in

A person is a first-stage approver only if they are in the first-stage pool, and a second-stage approver only if they are in the second-stage pool. Turbo checks the limit that the pool recorded for them.

## Only an approver with a limit for the kind is eligible

Lines 59-67

Asked as: not showing as approver; no limit for kind; approver not eligible; can't see me as approver

Turbo knows an eligible approver for the kind of a purchase order only if their limit for the kind is positive. Everyone who passes the eligibility query is recorded, whatever the stage pool.

## Requester can approve own PO in the first stage

Lines 69-92

Asked as: approve my own PO first stage; my own manager approves; self approval first stage; I am the first approver

A PO's owner can be the first-stage approver outside the first-stage pool when second approval is required and the owner has a positive limit for the kind. Only the owner can use this exception, not another person.

## Owner is the final approver under owner self-approval

Lines 76-98

Asked as: final approval my own PO; approve own purchase order; owner approves own PO; self approve final

When the policy was built for a PO's owner and owner self-approval applies, the owner is a valid approver of their own PO, and that approval is final. The owner's own ID must match the approver.

## Owner approver check needs both IDs

Lines 76-84

Asked as: blank approver ID; owner check fails; can't self approve mismatch; approver and owner differ

The bypass that lets an owner approve their own PO returns false when the approver ID or the owner ID is blank, or when the two differ.

## Final approval needs a sufficient second-stage limit

Lines 109-117

Asked as: not enough final limit; limit too low to finalise; second stage limit short; final approver limit insufficient

A person has a sufficient final limit only if they are in the second-stage pool and their limit is at least the amount (equal passes).

## When a PO needs second approval

Lines 119-145

Asked as: when does PO need second approval; second sign off needed; two signatures required; threshold for second approver

A PO needs second approval only when its expenditure kind's second-approval threshold (second_approval_threshold) is above 0 and the amount is strictly greater than it. An amount equal to the threshold needs no second approval. A kind with no threshold set counts as 0, so it never needs one.

## Second approval threshold of a kind defaults to 0

Lines 123-145

Asked as: second approval threshold blank; threshold zero kind; no second approval set; default approval threshold

Turbo reads the second approval threshold from the expenditure kind. A blank threshold counts as 0, and a kind with a threshold of 0 never needs second approval.

## PO approver pools need a division and a known kind

Lines 154-170

Asked as: approver list error; division is required error; unknown expenditure kind; approvers won't load

Turbo refuses to build the approver lists when the division is blank ("division is required"). It also refuses when the expenditure kind is blank or unknown (unknown expenditure kind).

## Approver search runs only with a PO division

Lines 154-156

Asked as: no approvers found blank division; approver search fails; division missing on PO; empty division approvers error

Turbo refuses to build the list of purchase order approvers when the division is blank, and returns the error "division is required". A blank or spaces-only division counts as blank.

## Which approver limit applies depends on kind and job

Lines 162-165

Asked as: which limit column used; approver limit wrong column; job or kind limit; limit depends on job

Turbo chooses the approver limit column (LimitColumn) with ResolvePOApproverLimitColumn from the expenditure kind and whether the purchase order has a job. Which column each case uses is decided outside this file.

## Who can approve a purchase order: eligibility

Lines 173-197

Asked as: why can't I approve PO; who can approve purchase order; not offered as approver; not on approver list

A person can be offered as a PO approver only if they hold the PO approver claim (po_approver), have an active admin profile, and have a limit above 0 for the PO's kind and job setting. Their divisions list must be empty (all divisions) or include the PO's division. Turbo lists approvers by surname, then given name.

## An approver's limit counts as 0 when it is not set

Lines 178-187

Asked as: blank approver limit; limit not set; zero limit approver; approver limit missing

A purchase order approver whose limit for the kind is blank counts as 0 (COALESCE(pap.limit, 0)). A limit of 0 or less excludes the person from the approver pools, so only a positive limit qualifies.

## Approvers must have an active admin profile and the PO approver claim

Lines 179-187

Asked as: inactive user can't approve; no PO approver claim; approver profile inactive; missing approver permission

Only active staff qualify as purchase order approvers: they hold the PO approver claim (PO_APPROVER_CLAIM_ID), have approver settings, and have an admin profile with active = 1. A person with an inactive admin profile is not offered as an approver.

## Approver divisions: an empty list means every division

Lines 188-195

Asked as: approver only one division; approve all divisions; division restricted approver; can't approve other division

A purchase order approver with no divisions on their approver settings (po_approver_props.divisions) can approve in every division. An approver with divisions can approve only in the division of the purchase order.

## Approver list is sorted by surname, then given name

Lines 196-196

Asked as: approver list order; approvers sorted by name; list of approvers order

When Turbo builds the list of people who can approve a purchase order, it sorts them by surname and then by given name (ORDER BY p.surname, p.given_name).

## Every eligible approver is recorded with their limit

Lines 219-222

Asked as: who is recorded as approver; approver left out of pools; eligible approvers saved

Turbo records each eligible approver, and the limit that applies to the PO's kind, whichever pool they join. An approver who is left out of both pools still counts as eligible for the kind.

## Single-stage PO: approver limit must cover the amount

Lines 223-232

Asked as: single approver limit too low; one stage approval amount; approver can't sign PO amount

When a PO does not need second approval, only eligible approvers whose limit is at least the PO amount (equal passes) can approve it. Approvers with a lower limit are left out. This approval is final.

## Two-stage PO: first and second approver pools are separate

Lines 234-245

Asked as: two stage approval split; who goes first stage; first and second approvers different

When a PO needs second approval, an eligible approver whose limit is below the amount goes in the first-stage pool and vets the PO. An approver whose limit is at least the amount goes in the second-stage pool and gives final approval. No one is in both pools.

## Two-stage approver with a limit equal to the amount gives final approval

Lines 237-245

Asked as: limit equals amount second stage; equal limit final approver; approver same as PO amount

When a purchase order needs second approval, an approver whose limit is below the amount goes in the first-stage pool. An approver whose limit equals or exceeds the amount goes in the second-stage pool.

## Self-approval does not add owner to approver pools

Lines 250-274

Asked as: owner added to approver list; self approval list; owner not showing as approver

The owner self-approval rule does not add the owner to the approver lists. It applies only to POs the person owns.

## No-PO limit comparison is strict and can be off

Lines 276-302

Asked as: no PO limit exceeded; non PO limit wrong; limit exactly equal amount; recurring PO limit total

The no-PO expense limit is in force only if the LIMIT_NON_PO_AMOUNTS setting is on and the configured limit is above 0. A limit of 0, or the setting off, means no limit applies. An amount must be strictly under the limit, so an amount equal to it does not qualify. For a Recurring PO the amount is the total times the occurrences.

## Self-approval kinds: Capital without job, Project with job only

Lines 304-320

Asked as: self approve computer; which kinds self approve; self approval not allowed kind

Self-approval is allowed only for Capital POs with no job and Project POs with a job. Every other kind is excluded, with or without a job, including Computer. A blank kind is read as Capital or Project depending on the job. A Capital kind with a job is read as Project.

## Owner self-approval of small POs

Lines 322-393

Asked as: approve my own small PO; owner final approval small; self approve without claim

An owner can approve their own PO as final approver without the PO approver claim when all of these are true: the PO is Capital with no job, or Project with a job; its home-currency approval total is under the no-PO limit; second approval is not required; and the owner holds the time claim and has an active admin profile. The owner's PO approver limits and divisions do not matter.

## Self-approval is blocked when second approval is required or owner is blank

Lines 360-367

Asked as: self approval blocked; can't self approve blank owner; self approve needs second approval

The self-approval rule does not apply when the purchase order needs second approval or the owner is blank. It also needs the amount under the no-PO limit.

## Self-approval needs the time claim and an active admin profile

Lines 370-393

Asked as: self approve missing time claim; no time claim self approval; self approval inactive profile

The owner of a purchase order may approve it themselves only if they hold the time claim and have an active admin profile. Without both, the self-approval rule does not apply to them.

## Self-approved small PO gets no allowed excess on expenses

Lines 395-410

Asked as: expense over PO total; no excess on expense; self approved PO expense limit

A PO is a self-approved small PO when its owner is its approver, it is Capital with no job or Project with a job, and its home-currency approval total is under the current no-PO limit. An expense may not exceed the total of such a PO, and the usual allowed excess does not apply. Turbo works this out each time from the record, so the limit change can alter the result.

## A PO under revision

Lines 412-420

Asked as: PO is being revised; PO locked unapproved; can't edit unapproved PO; revision status PO

A PO is under revision when its status is Unapproved, it already has a PO number, and it is not a legacy manual entry (legacy_manual_entry).
