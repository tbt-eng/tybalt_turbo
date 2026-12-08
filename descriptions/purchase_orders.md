# Purchase Orders System (Current Model)

This document describes the current PO approval model implemented in February 2026.

PO creation is open to any authenticated user; approval gates activation. Current policy also allows users to submit expenses against any `Active` PO, subject to the validation rules described later in this document.

## Core Approval Model

Approval is stage-based and kind-aware.

- Stage 1 is a vetting step.
- Stage 2 is final approval.
- A PO requires Stage 2 only when:
  - `expenditure_kinds.second_approval_threshold > 0`, and
  - `approval_total > second_approval_threshold`.

Global `po_approval_thresholds` tiers are no longer used.

### Threshold = 0 Implication (Explicit)

- If `expenditure_kinds.second_approval_threshold` is `0` (or null-coalesced to `0`), dual approval is never required for that kind.
- In that case, there is no first-stage/second-stage split: first-stage candidates are all eligible approvers with `limit >= approval_total`.
- A high-authority approver normally appears only as a second approver when both conditions are true:
  - `second_approval_threshold > 0`
  - `approval_total > second_approval_threshold`
- The final-qualified requester exception can also add that approver to the Primary Approver list for their own PO.

## Expenditure Kinds and Limit Columns

The PO `kind` determines which `po_approver_props` limit column is used:

- `capital` (no job, `allow_job=false`): `max_amount`
- `project` (requires job, `allow_job=true`): `project_max`
- `sponsorship`: `sponsorship_max`
- `staff_and_social`: `staff_and_social_max`
- `media_and_event`: `media_and_event_max`
- `computer`: `computer_max`

`kind` handling differs by surface:

- Approver lookup endpoints default missing `kind` to `capital` (no job) or `project` (with job).
- PO create/update validation requires a non-empty, valid `kind`; save fails if `kind` is missing or invalid.

## Authority Matrix

| Activity                               | All Staff   | Designated Personnel / Branch Administrators | Managers / Team Leads | Branch Managers                  | Executives |
| -------------------------------------- | ----------- | -------------------------------------------- | --------------------- | -------------------------------- | ---------- |
| Capital Expense                        | < 100$      | < 500$ w/PO                                  | < 500$ w/PO           | < 2500$ w/PO                     | w/PO       |
| Project Expense (references a job)     | < 100$ w/PO | < 5000$ w/PO                                 | < 5000$ w/PO          | < 25000$ w/PO                    | w/PO       |
| Sponsorships                           |             |                                              |                       | < budget<sup>1</sup> w/PO        | w/PO       |
| Staff Appreciation or Social Committee |             |                                              |                       | < 500$ w/PO                      | w/PO       |
| Media Advertising and Event Fees       |             |                                              |                       |                                  | w/PO       |
| Computer and Software Acquisition      |             |                                              |                       | w/PO and IT approval<sup>2</sup> | w/PO       |

- <sup>1.</sup> Turbo does not currently enforce sponsorship budget limits. The `sponsorship_max` column in `po_approver_props` caps individual PO approval authority, but there is no aggregate budget check. A branch manager could exceed the annual budget by approving multiple POs. It is the responsibility of the branch manager to manage this budget.
- <sup>2.</sup> It will be given an approval amount for computers up to $500 and thus can act as first approver and vet computer/software purchases for branch managers.
- All Staff `< 100$` for Capital means a Capital purchase under the no-PO limit needs no PO. Some vendors ask for a PO number anyway, so the owner of such a PO may approve it themself (see Owner Self-Approval below). The `100$` is `no_po_expense_limit` in `app_config` (default $100).
- All Staff `< 100$ w/PO` for Project means a purchase on a job under the same limit still needs a PO (an expense with a job needs one at any amount), and the owner of that Project PO may approve it themself (see Owner Self-Approval below).

### Owner Self-Approval

The owner (`uid`) of a purchase order may be its final approver, without the `po_approver` claim, when all are true:

- The kind is `capital` and the PO has no job, or the kind is `project` and the PO has a job. The rule keys on the kind: `computer` also allows a job and is excluded with or without one, as is every other kind. The kind is normalized first (`NormalizeExpenditureKindID`): a blank kind is `capital` without a job and `project` with one, and a `capital` kind with a job (which save refuses) counts as `project`.
- `approval_total_home < no_po_expense_limit`, the same strict test as the no-PO rule for expenses. For a Recurring PO this is the whole scheduled value (`total * occurrences`).
- There is an effective positive no-PO limit: `LIMIT_NON_PO_AMOUNTS` is on and the limit is above 0. Otherwise the rule does not apply.
- The PO does not require second approval. With the default settings this is always true, because the Capital and Project thresholds are above the no-PO limit.
- The owner holds the `time` claim and has an active admin profile.

It does not use `po_approver`, `po_approver_props` or divisions, and it makes the owner an approver of their own PO only. It never adds anyone to the pools of another person's PO.

- `utilities.OwnerSelfApprovalApplies` is the rule. `utilities.GetPOApproverPolicyForOwner` builds the policy for a PO's owner and applies it, so `IsValidFirstStageViaBypass(approver, uid)` accepts the owner. Save validation, the approve and reject routes and the approvers endpoint use it. `po_visibility_base.sql` repeats the rule for the pending queue, with the limit bound as `ownerSelfApprovalLimit`. There the owner is the signed-in caller, who is always active, so the query does not check the admin profile.
- `GET /api/purchase_orders/approvers` adds the requester to the list. The editor treats them as it treats a requester in the pool: it hides the Approver field and saves the owner as `approver`.
- Saving never approves. The owner then runs the normal approve action.
- The PO group upload does not offer the owner, because the owner differs from row to row.
- An expense may not exceed such a PO at all (see One-Time and Recurring below).

### Implementation Notes

Each of the 6 activities maps to columns in `po_approver_props`. `capital` uses `max_amount` (no job allowed). `project` uses `project_max` (job required). Other kinds use dedicated columns: `sponsorship_max`, `staff_and_social_max`, `media_and_event_max`, `computer_max`.

In the UI:

- **Purchase Orders editor**: Kind is selectable via toggle, except on a revision, where the editor hides it (see Revision). If selected kind has `allow_job = false`, Job is hidden and cleared; switching back to an `allow_job = true` kind restores the in-editor Job value.
- **Expenses editor**: Kind is never selectable. It is display-only: inherited from the linked PO when a PO is present, otherwise defaulted by job presence (`project` when job is set, `capital` otherwise).

Operational dependency:

- Approval eligibility depends on synchronized `po_approver_props` data. In mixed Turbo/legacy operation, authoritative values flow through `poApproverProps` writeback -> Firestore `TurboPoApproverProps` -> MySQL `TurboPoApproverProps` -> `import_data --users` (Turbo values take precedence per user, synthesis is fallback only).

## approval_total

`approval_total` is computed in hooks and drives stage requirements:

- `One-Time`: `approval_total = total`
- `Cumulative`: `approval_total = total`
- `Recurring`: `approval_total = total * occurrences`

The hooks also store `approval_total_home`, which is `approval_total` converted to the home currency at the currency's rate. Save validation, the approver-list endpoints, the approve and reject routes, and the `pending`/`visible` queries compare `approval_total_home` with the threshold and the limits. It equals `approval_total` for a home-currency PO. The daily second-approval reminder view compares `approval_total`.

## Stage Pools

Eligibility always requires:

- `po_approver` claim
- active user
- division authorization (`divisions` empty means all divisions)
- strictly positive value in the resolved limit column (`limit > 0`)

If dual approval is required:

- First-stage pool: eligible approvers with `limit < approval_total`
- Second-stage pool: eligible approvers with `limit >= approval_total`

The first-stage pool can include an approver whose limit is greater than the
second-approval threshold. This rule lets a person who is close to the purchase
vet the request. The second-stage approver still has the financial authority to
approve the full amount.

If dual approval is not required:

- First-stage pool includes eligible approvers with `limit >= approval_total` (single-stage approver is a final approver)

Owner self-approval (see Authority Matrix) never changes the pools. The owner is a valid approver of their own PO outside them.

## Second Approver Endpoint Contract

`GET /api/purchase_orders/second_approvers` returns candidates who can final-approve the evaluated amount.

Behavior by policy state:

- If second approval is not required: `200` with metadata indicating `not_required`.
- If second approval is required and requester is self-qualified:
  - `200` with metadata indicating `requester_qualifies`
  - `approvers` is intentionally returned as an empty list for UI auto-self handling.
- If second approval is required and the requester is not self-qualified:
  - if at least one final-capable candidate exists: `200` with candidates/meta
  - if no final-capable candidate exists: `400` with `code = second_pool_empty`

## First Approver Endpoint Contract

`GET /api/purchase_orders/approvers` returns the first-stage pool for the evaluated PO context.

- If requester is in the first-stage pool, UI may auto-assign requester.
- For dual-required contexts, if the requester can give final approval, the endpoint also includes the requester as an extra candidate. This rule supports owner self-assignment.
- For a single-stage Capital PO with no job or Project PO with a job under the no-PO limit, a requester outside the pool who meets the owner self-approval rule is added. The UI assigns them as for a requester in the pool.
- If no first-stage approvers qualify and requester is not included via the rules above, endpoint returns `200` with an empty list (`[]`).

## Editor UX (Current)

- Second-approver UI is shown only when second approval is required.
- If required and second-stage candidates are available, show the `priority_second_approver` selector.
- If required and no second-stage candidates are available, show an error state with explanation/diagnostics ("Why?").
- If second approval is not required, no second-approver status hint is shown.
- Own-PO automatic assignment: when the first approver list includes the requester (in the pool, or by the owner self-approval rule), hide the approver selector and persist `approver = requester`. The editor re-evaluates on each change to the amount, currency, kind, job, division or recurrence: a requester who is no longer listed is cleared and the selector shows again (`firstApproverChoice` in `ui/src/lib/poFirstApprover.ts`). On create, or on an edit that changes the saved approver to the requester, the editor says "You will be set as the approver."
- Own-PO automatic assignment, dual-required: when the PO is dual-required and the requester can give final approval (`requester_qualifies`), hide both approver selectors. Persist `approver = requester` and `priority_second_approver = requester`.
- Final-qualified requester exception: for a dual-required PO, a requester who can give final approval can also be the first approver.
- Vendor default currency: picking a vendor on a new PO fills in the vendor's default currency, a note warns when the PO's currency differs, and a pin makes the PO's currency the vendor's default. See section 12 of `foreign_currencies.md`.

## Required Assignment Rules on Save

For dual-required POs (`approval_total > second_approval_threshold`):

- `approver` is required and must be in the first-stage pool, except for the final-qualified requester exception below
- `priority_second_approver` is required and must be in second-stage pool
- first-stage pool must be non-empty unless `approver` is valid through the final-qualified requester exception below
- second-stage pool must be non-empty
- Final-qualified requester exception: allow `approver = uid` outside the first-stage pool when all are true:
  - PO is dual-required
  - `uid` is in the second-stage pool and can give final approval

For single-stage POs:

- `priority_second_approver` is cleared
- `approver` must be in the first-stage pool, or equal `uid` when the owner self-approval rule applies

### Validation and Approval Error Codes

Machine-readable error codes returned by create/update hooks and approval endpoints:

| Code                                         | When                                                                      |
| -------------------------------------------- | ------------------------------------------------------------------------- |
| `priority_second_approver_required`          | Dual-required PO saved without `priority_second_approver`                 |
| `first_pool_empty`                           | Dual-required but no first-stage candidates configured                    |
| `second_pool_empty`                          | Dual-required but no second-stage candidates can final-approve the amount |
| `invalid_approver_for_stage`                 | Selected first approver invalid after recompute/stage check               |
| `invalid_priority_second_approver_for_stage` | Selected priority second approver invalid after recompute/stage check     |
| `insufficient_final_limit`                   | Caller attempted final approval without `limit >= approval_total`         |

Timeout config read failures are non-fatal and resolve to default `24` hours.

## Editability Rules

Direct record updates are allowed only when all of the following are true:

- Caller is the PO creator (`uid = @request.auth.id`)
- `status = Unapproved`
- `second_approval = ""`
- Submitted `status` must remain `Unapproved` (hook-level validation rejects create/update requests that attempt `Active`/`Cancelled`/`Closed`)

Direct record deletion is allowed only when all of the following are true:

- Caller is the PO creator (`uid = @request.auth.id`)
- `status = Unapproved`
- `po_number = ""` (a revised PO keeps its number and cannot be deleted; see Revision)

Create-path guardrails (collection API rules):

- New POs must be created with `status = Unapproved`.
- Approval/cancellation/closure fields must not be submitted on create.
- UI delete action is shown only when the caller meets the delete rule above (creator + `Unapproved` + no `po_number`).

Implications:

- First-approved POs that are still `Unapproved` are editable by the creator.
- Fully approved / final-state records remain non-editable.
- Rule-denied updates can surface as a generic `404 The requested resource wasn't found.` response from PocketBase.
- While a PO is still editable, save-time cleaning clears rejection fields (`rejected`, `rejector`, `rejection_reason`) to support resubmission after changes.

### Editability Matrix

| PO State                                               | Editable by Creator?                                                                                    | Notes                                                                                                                                |
| ------------------------------------------------------ | ------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `Unapproved`, `approved = ""`, `second_approval = ""`  | Yes                                                                                                     | Draft / pending first approval                                                                                                       |
| `Unapproved`, `approved != ""`, `second_approval = ""` | Yes                                                                                                     | First-approved, pending second approval                                                                                              |
| `Unapproved`, `second_approval != ""`                  | No                                                                                                      | Final approval complete; update rule blocks                                                                                          |
| `Unapproved`, `po_number != ""`                        | Total, currency, approvers, description, scope of services, division, category, job and attachment only | A revision awaiting approval or rejected; see Revision                                                                               |
| `Active`                                               | No                                                                                                      | Use approve/cancel/close lifecycle actions, or revise the total, currency, job, description, scope of services, division or category |
| `Cancelled`                                            | No                                                                                                      | Terminal                                                                                                                             |
| `Closed`                                               | No                                                                                                      | Terminal                                                                                                                             |

### Meaningful Edit Detection

Approval reset behavior is gated by `utilities.RecordHasMeaningfulChanges(...)` with PO-specific skipped fields:

- `approved`, `second_approval`, `second_approver`
- `rejector`, `rejected`, `rejection_reason`
- `cancelled`, `canceller`
- `closed`, `closer`, `closed_by_system`
- `po_number`, `status`

`created`/`updated` are always skipped by the shared utility.

### Approval Reset on Editable Updates

When a first-approved editable PO is updated and the change is meaningful:

- approval state is reset (`approved`, `second_approval`, `second_approver` cleared)
- first-stage assignment is reset and revalidated (`approver`)
- approver assignment is revalidated against current policy
- a new `po_approval_required` notification is sent to the selected first-stage approver

Because `approver` is not in the skipped-field list, changing `approver` on a first-approved editable PO is always treated as a meaningful change and triggers this reset/re-notification flow.

When the update is a no-op (no meaningful business-field change), approval state is preserved and no new approval notification is sent.

When the PO is still a draft (`approved = ""`), edits do not trigger this reset/re-notification flow. This suppresses repeated notification spam during iterative drafting.

### Save vs Approve

- Creating or saving a PO does **not** approve it.
- This is true even when the creator is also approval-qualified and assigns themself as approver.
- A saved PO remains editable by the creator while it stays `Unapproved` and not second-approved.
- Approval only happens when the explicit approve action is executed (`POST /api/purchase_orders/{id}/approve`).
- Therefore, managers can draft and save their own POs, review/edit them, and only lock them once they intentionally run approval.

## UI Action Placement (Current)

Paths:

- List surfaces: `ui/src/lib/components/PurchaseOrdersList.svelte` (used by `/pos/list`, `/pos/pending`, `/pos/active`, etc.)
- Details surface: `/pos/{id}/details`

Rules:

- Review actions are details-first for non-owners.
- On list views, non-owners do not get `Approve`/`Reject` controls for `Unapproved` POs.
- Owner exception on list views:
  - owner may still run `Approve` when that PO is currently in the caller's pending-approval set
  - owner may still edit directly from list (`Edit` or `Edit and Resubmit`, depending on rejection state)
- There is no dedicated PO "recall" endpoint. Returning an in-flight PO to approval flow is done by editing/saving an editable `Unapproved` record (which resets approvals when the edit is meaningful).

Details page behavior:

- `Approve` and `Reject` buttons are shown on `/pos/{id}/details` when the caller can currently approve that PO (`/api/purchase_orders/pending/{id}` visibility).
- Owner edit action remains available on details for editable `Unapproved` records.

## Approve Endpoint Behavior

Route: `POST /api/purchase_orders/{id}/approve`

### Stage 1 (normal path)

When PO is not first-approved yet (`approved` empty):

- Caller must equal assigned `approver`
- Assigned `approver` must still be a valid first-stage approver. For a dual-required PO, a final-qualified requester can also be the assigned first approver. For a small Capital or Project PO, the owner can be the assigned approver when the owner self-approval rule applies.
- Sets:
  - `approved = now`
  - `approver = caller`
- If PO is single-stage, it is activated immediately and receives `po_number`

### Stage 2 (normal path)

When PO is first-approved and still pending second approval:

- Caller must be valid second-stage approver
- Hard safety gate: caller's resolved limit must be `>= approval_total`
- Sets:
  - `second_approval = now`
  - `second_approver = caller`
- Activates PO and assigns `po_number`

### Combined Dual Approval (bypass fast path)

When PO is dual-required, not yet first-approved, and caller already qualifies for second stage:

- API allows one-call full approval
- Sets in one action:
  - `approver = caller`
  - `approved = now`
  - `second_approver = caller`
  - `second_approval = now`
  - `status = Active`
  - `po_number` generated/applied

## Pending Queue Visibility (`GET /api/purchase_orders/pending*`)

Visibility is stage-based and denoising-oriented.

### Stage 1 visibility

Before first approval (`approved` empty):

- Only assigned `approver` sees the PO in pending
- The owner of a small Capital or Project PO who is its assigned approver sees it in pending when the owner self-approval rule applies, without the `po_approver` claim. The list Approve button and the details page read this queue.

### Stage 2 exclusive visibility

After first approval and before second approval:

- `priority_second_approver` gets exclusive visibility for timeout window `T`

### Stage 2 fallback visibility

After `approved + T`:

- Any second-stage eligible approver may see it

`T` comes from `app_config.purchase_orders.second_stage_timeout_hours`.

Fallback behavior:

- missing/invalid/non-positive config value uses `24` hours

## Broad Visibility (`GET /api/purchase_orders/visible*`)

The `visible` endpoints use broader read semantics than `pending`:

- `Active`: visible to any authenticated user
- `Cancelled`/`Closed`: visible to creator, approvers (`approver` and `second_approver`), the manager and the alternate manager of the PO's job, and `report` claim holders
- `Unapproved`:
  - direct visibility:
    - creator (including rejected)
    - rejector for rejected records
    - for non-rejected records: assigned first approver (pre/post first approval) and priority second approver (post-first-approval)
  - plus policy-based second-stage visibility for eligible second-stage approvers on first-approved/not-second-approved records (not timeout-gated)
- Purchase order group members (`po_group` set): visible in every status to `super_po` and `admin` claim holders
- Legacy manual entries (`legacy_manual_entry` set): visible in every status to `legacy_po_create_update` claim holders
- Revisions (`Unapproved` with a `po_number`): visible to any authenticated user, because they were visible while `Active`; see Revision

The `stale` and `expiring` scopes are company-wide lists for payables staff: a caller without the `payables_admin` claim gets 403 `unauthorized_scope`, and the Stale and Expiring (Recurring) menu items and pages are for that claim only. Every other PO list (`PurchaseOrdersList`) shows the same facts as labels on the row: **Stale**, **Expiring** and **Expired** (a Recurring PO past its end date). The label rules are in `ui/src/lib/poAge.ts` and match the two scopes, with 30 days for each.

`GET /api/purchase_orders/visible` supports `scope`:

- `all` (default)
- `mine` (where `uid = caller`)
- `active` (status `Active`, plus revisions)
- `rejected` (status `Unapproved`, `rejected != ''`, `uid = caller`)
- `stale` (status `Active` and `approved` earlier than `stale_before`; requires `stale_before` query parameter. A `second_approval` earlier than `stale_before` also matches, but a later `second_approval` does not keep the PO out)
- `expiring` (status `Active`, type `Recurring`, `end_date <= expiring_before`; requires `expiring_before` query parameter; sorted by `end_date ASC`)
- `group` (`po_group = group`; requires `group` query parameter)
- `approved_by_me_awaiting_second` (status `Unapproved`, not rejected, `approver = caller`, first-approved and not second-approved; sorted by `approved DESC`)

Note:

- Collection `list/view` rules are direct-only for unapproved records, except revisions that are not rejected; the broader policy-based second-stage visibility above is implemented by the custom `/visible*` SQL endpoints.

## priority_second_approver

`priority_second_approver` is mandatory for dual-required POs and defines the Stage 2 priority owner for the pending queue during the timeout window.

This is noise control, not an authorization bypass. Approval authorization is still policy-based:

- final approval requires second-stage eligibility and sufficient limit
- approve-route authorization is not restricted to `priority_second_approver` during the timeout window

## Notifications

Daily second-approval reminder recipients are sourced from:

- `pending_items_for_qualified_po_second_approvers`

That view follows the same stage-2 eligibility model:

- first-approved
- not second-approved
- still unapproved
- beyond timeout
- second-stage eligible for kind/division/amount

## Data/View Model Changes

Removed:

- `po_approval_thresholds`
- threshold-derived view fields (`lower_threshold`, `upper_threshold`)
- `user_po_permission_data`

Current canonical views:

- `user_claims_summary`: global claims/navigation context
- `user_po_approver_profile`: PO approver profile context (limits/divisions/claims)

## Lifecycle Summary

1. PO created as `Unapproved`
2. Stage 1 performed by the assigned first approver, the final-qualified requester, or the combined-approval fast path
3. If dual-required, pending queue ownership is priority-owner first, then broader pool after timeout; final approval authorization remains any second-stage-eligible approver
4. PO becomes `Active` only when approval requirements are fully satisfied
5. Active PO is later cancelled/closed per existing status rules, or revised back to `Unapproved` while it has no expenses

## Revision

Route: `POST /api/purchase_orders/:id/revise` with body `{ "total": number, "currency"?: id, "approver"?: id, "priority_second_approver"?: id, "job"?: id, "description"?: string, "division"?: id, "category"?: id, "covered_within_project_budget"?: bool }`

The creator of an `Active` PO can change its total, currency, job, description, division or category. In one transaction the PO returns to `Unapproved`, keeps its `po_number`, and goes through approval again. An approval only matters once an expense uses it, so a PO with no expenses loses nothing by being approved again.

Conditions (otherwise HTTP 4xx and the PO is unchanged):

- Caller is the creator (`unauthorized_revision`).
- PO is `Active` (`po_not_active`).
- PO is not a legacy manual entry or an imported record (`legacy_po_not_revisable`).
- PO is not a member of a purchase order group (`group_po_not_revisable`). Someone else made it for its owner and set its amount for the whole group, and the rules for a pending revision assume that the owner made the revision. Nobody can revise it, including the group's creator; cancel it and create another.
- PO has no expenses (`po_has_expenses`) and no child POs that are not `Cancelled` (`po_has_child_pos`).
- The total, currency, job, description, scope of services, division or category differs from the current one (`revision_unchanged`). A blank currency means the home currency. The approvers alone can't start a revision.
- A new job replaces another job. A PO without a job can't get one (`revision_job_add_not_allowed`), the job can't be removed (`revision_job_removal_not_allowed`), and a child PO keeps its parent's job (`child_po_job_locked`). `kind` can't change.
- `covered_within_project_budget` changes only with a new job (`revision_requires_job_change`).
- The PO passes the same cleaning and validation as an edit, including the description length, an active division, approver checks for the new amount, division and job, a foreign currency's exchange rate and a child PO matching its parent's currency, description and category. An omitted field keeps its current value.
- The attachment can't change on the route, which takes JSON. The creator replaces it while the revision awaits approval.

On success:

- `total`, `currency`, `approval_total` and `approval_total_home` reflect the new values. `approval_total_home` uses the currency's current rate.
- With a new job, `branch` follows the job (CleanPurchaseOrder). When the job or the division changes, the division must be allocated to the job: either change makes `shouldValidateJobDivisionAllocationOnRecord` run the check. A category belongs to one job and the budget confirmation was given for one job, so a new job clears `category` and `covered_within_project_budget` unless the request sets them. A new category must belong to the PO's job (`must_match_job`), so a PO without a job can't get one. `ValidatePurchaseOrder` checks this on every PO save that creates the PO or changes its job or category, because the collection API rules check only a category that the request sends, and the revise and legacy routes don't go through them. A save that changes neither skips the check, so an older PO whose category doesn't match can still be edited.
- `status = Unapproved`; `approved`, `second_approval`, `second_approver` and the rejection fields are cleared.
- The assigned first approver gets a `po_revision_approval_required` email, which says the PO was revised and gives the PO number, description, vendor, job (number and description) and approval total. It adds the previous description, job, division, category and approval total, each only when it differs, and a line when the attachment was added, replaced or removed. A previous value that was blank shows as "none". Showing both totals with their currencies keeps a currency change from going unnoticed when the amount stays the same. Notifications queued before a field was added to the template lack its key, so the template reads the optional keys with `index`. If the email can't be created, the revision still succeeds and the error is logged.

While a revision awaits approval:

- No expenses can be added, because expenses require an `Active` PO.
- The creator can edit only `total`, `currency`, `approver`, `priority_second_approver`, `description`, `scope_of_services`, `division`, `category`, `job` and `attachment`, and `covered_within_project_budget` together with a new `job`. The update hook rejects any other change with code `revision_field_locked`. A job change follows the same rules as on the route: job to job only, not on a child PO, the division allocated to the new job, and the category and budget confirmation cleared unless the request sends them. A new division must be allocated to the job, and a new category must belong to it.
- The attachment goes through the normal save path: the hook normalizes the file name, computes `attachment_hash` and refuses a file that another PO already has (`duplicate_file`). `attachment_hash` itself stays locked, because the lock check runs before the hook computes it. An attachment change alone can't start a revision, because the revise route takes no file.
- An edit that changes the total, currency, job, description, division, category, attachment or approver sends the approver the same email. So does resubmitting after a rejection, which also clears any first approval. Any of these edits after a first approval clears it, as any meaningful edit does.
- The approve route keeps the existing `po_number` when it activates the PO.
- A grouped PO gets the single-PO second-approval email, not the group email.
- The PO is not exported to the legacy system, which exports only non-`Unapproved` POs, so the legacy copy keeps its last approved values until the revision is approved.
- Any signed-in user can still see it, so that it doesn't look deleted. It appears on the job POs tab, the vendor page, Search (under Active), `/pos/active`, and by direct link, with an "Under revision" status that opens a popup saying who it is waiting on. It stays out of the pending queue for anyone who can't act on it, the stale and expiring lists, the payables spreadsheet and the legacy export. The job PO summary leaves it out of the total and reports it in `revision_count`.
- `rejection_reason` is returned only to the creator, the approver and the rejector. The `/visible*` SQL blanks it. The collection `list/view` rules leave out a rejected revision for anyone else, because the collection API can't hide a field from filters. That also leaves it off the vendor page for them.

If the revision is rejected, the creator can edit and resubmit it, or cancel it after confirming (see Cancellation). It cannot be deleted.

`GET /api/purchase_orders/visible/:id` returns `revisable`, which says whether the route can accept this PO. The UI shows **Revise** only to the creator of a revisable PO. The revise form shows the description, scope of services, division and, when the PO has a job, the category. It shows the job picker when the PO has a job and is not a child PO, and the budget confirmation once the job changes. The form that edits a pending revision also shows the attachment.

## Purchase Order Types and Behaviors

| PO Type    | Description                                                                  | May be Closed Manually                         | May be Canceled if status is Active                               | Closed Automatically                     |
| ---------- | ---------------------------------------------------------------------------- | ---------------------------------------------- | ----------------------------------------------------------------- | ---------------------------------------- |
| One-Time   | Valid for a single expense                                                   | No                                             | Yes, by the owner or `payables_admin` if no expenses are attached | When an expense is committed             |
| Recurring  | Valid for a fixed number of expenses not exceeding specified value           | Yes, subject to the manual closure rules below | Yes, by the owner or `payables_admin` if no expenses are attached | When final expected expense is committed |
| Cumulative | Valid for multiple expenses where sum of values does not exceed the PO total | Yes, subject to the manual closure rules below | Yes, by the owner or `payables_admin` if no expenses are attached | When committed total reaches PO total    |

Operational handlers:

- close: `createClosePurchaseOrderHandler` (`app/routes/close_purchase_order.go`)
- cancel: `createCancelPurchaseOrderHandler` (`app/routes/purchase_orders.go`)
- convert one-time to cumulative: `createConvertToCumulativePurchaseOrderHandler` (`app/routes/purchase_orders.go`)

## When a Purchase Order Is Required

Expenses require a linked PO under two independent rules, enforced in `validate_expenses.go`:

### Rule 1: Job-based requirement (line 315)

Any expense with a `job` requires a PO, **except** these payment types which are exempt:

- `Mileage`
- `FuelCard`
- `PersonalReimbursement`
- `Allowance`

### Rule 2: Amount-based requirement (line 329)

When `LIMIT_NON_PO_AMOUNTS` is enabled (currently `true`), any expense at or above the configured limit requires a PO. The limit is exclusive (e.g., $99.99 is allowed without a PO when the limit is $100).

The limit is configurable via `app_config` under the `"expenses"` domain:

```json
{ "no_po_expense_limit": 100.0 }
```

- Positive number: limit enforced at that amount
- Zero: PO required for all non-exempt expenses (strictest policy)
- Absent/null: defaults to `constants.NO_PO_EXPENSE_LIMIT` (`100.0`)
- Negative: ignored, uses default

Read by `utilities.GetNoPOExpenseLimit(app)` in `app/utilities/config.go`.

**Exempt payment types** (no amount cap, PO never required by this rule):

- `Mileage`
- `FuelCard`
- `PersonalReimbursement`
- `Allowance`

**Payables admin bypass**: Users with the `payables_admin` claim can exceed the limit without a PO, but **only** when `payment_type = OnAccount`.

### Combined effect

| Scenario                                                                                | PO Required?     |
| --------------------------------------------------------------------------------------- | ---------------- |
| Has job, payment type is `OnAccount` / `Expense` / `CorporateCreditCard`                | Yes (any amount) |
| Has job, payment type is `Mileage` / `FuelCard` / `PersonalReimbursement` / `Allowance` | No               |
| No job, total >= configured limit (default $100), not exempt type                       | Yes              |
| No job, total < configured limit (default $100)                                         | No               |
| No job, total >= configured limit (default $100), `OnAccount` + `payables_admin` claim  | No               |

## Expense Validation Against PO Totals

When saving an expense linked to a PO, validation behavior depends on PO type.

Baseline gate:

- The referenced PO must be `Active` or save fails.
- The expense must be in the PO's currency, or save fails with code `must_match_purchase_order` on `currency`. This is checked before the amount checks below, because they add and compare amounts in one currency.

### One-Time and Recurring

For `One-Time` and `Recurring` POs, a small overage is allowed, except on an owner self-approved PO (below).

- Allowed maximum for a single expense is:
  - `po.total * (1 + MAX_PURCHASE_ORDER_EXCESS_PERCENT)`, capped by
  - `po.total + MAX_PURCHASE_ORDER_EXCESS_VALUE`
- By default, the lower of those two limits is used (`lesser_of` mode).
- The excess calculation is configurable via `app_config` under the `"expenses"` domain with a `po_expense_allowed_excess` object supporting `percent`, `value`, and `mode` fields. `mode` can be `"lesser_of"` (default) or `"greater_of"`.
- Default constants are:
  - `MAX_PURCHASE_ORDER_EXCESS_PERCENT = 0.05` (5%)
  - `MAX_PURCHASE_ORDER_EXCESS_VALUE = 100.0` ($100)
- The fixed value is in CAD. On a foreign-currency PO it is converted to the
  PO's currency with the rate of its stored home total
  (`approval_total_home / approval_total`) before the mode compares it. See
  `app_config.md`.
- If expense total exceeds that limit, save fails with a `total` validation error:
  - `expense exceeds purchase order total of $... by more than ...`
  - On a foreign-currency PO the amounts carry their currency codes, for
    example `expense exceeds purchase order total of 1,500.00 USD by more than
100.00 CAD (74.07 USD)`.

Owner self-approved Capital or Project PO: when the PO's `approver` equals its `uid`, it is `capital` with no job or `project` with a job, and its `approval_total_home` is under the current no-PO limit (`utilities.IsOwnerSelfApprovedUnderNoPOLimit`), an expense may not exceed `po.total` at all (whole cents). Save fails with code `exceeds_self_approved_po_total` on `total`. Turbo works this out from those fields each time; no field stores it. It also removes the overage from a `po_approver` holder's own small Capital or Project PO that they approved themself. Commit does not repeat this check, the same as for the usual overage.

Recurring-specific date rules still apply (expense date must be within PO date and end date range).

### Cumulative

For `Cumulative` POs, overage is checked against the running sum of associated expenses:

- `new_total = existing_expenses_total + new_expense_total`
- `existing_expenses_total` is the sum of the other expenses of the PO. On an update, the stored total of the expense being saved is left out, so the expense counts once.
- If `new_total > po.total` (in whole cents), save fails immediately with code `cumulative_po_overflow`, and `overflow_amount = new_total - po.total`.
- The error payload includes:
  - `purchase_order`
  - `po_number`
  - `po_total`
  - `overflow_amount`

Notes:

- The running total check currently uses all associated expenses (not just committed ones) during create/update validation.
- This overflow error is used by the expense UI to trigger the child-PO overflow workflow.
- Commit uses the same limit: the committed expenses plus the expense being committed must not exceed `po.total` (in whole cents), or commit fails with code `exceeded_purchase_order_total`. The One-Time and Recurring allowance does not apply to a Cumulative PO, at save or at commit. Until November 2026 commit allowed that excess, a leftover from before January 2025, when save allowed it too.
- Because every save keeps all expenses at or under the total, commit can only go over through a path that skips the save check. Conversion from One-Time is the known one, so conversion checks the expenses (see Closure below). A mileage expense is another: commit works out its total again.

### Known Limitation

- `One-Time` is described as "single expense", but current validation does not yet hard-block creating a second expense against the same one-time PO.
- There is an existing TODO in validation code to enforce this.

## Child PO Semantics

- A purchase order may reference `parent_po`.
- Child POs must match parent values for:
  - `job`
  - `payment_type`
  - `category`
  - `description`
  - `scope_of_services`
  - `vendor`
  - `kind`
- Child POs must be of type `One-Time`.
- Child POs use number format `YYMM-NNNN-XX` and support up to 99 children per parent.

## Cancellation

Route: `POST /api/purchase_orders/:id/cancel`

- Caller must be the owner of the PO (`uid`) or have the `payables_admin` claim.
- PO must be `Active`.
- PO must have no associated expenses.
- Exception: the creator (and only the creator) may cancel a rejected revision, an `Unapproved` PO with a `po_number` and a `rejected` timestamp.
- On success:
  - `canceller` is set
  - `cancelled` timestamp is set
  - `status` becomes `Cancelled`

## Closure

Route: `POST /api/purchase_orders/:id/close`

Manual closure rules:

- Caller must be the owner of the PO (`uid`) or have the `payables_admin` claim. The rules below are the same for both.
- Only `Recurring` and `Cumulative` POs may be manually closed.
- PO must be `Active`.
- PO must have at least one associated **committed** expense.
- No associated expense may be submitted, uncommitted, and not rejected. This includes approved expenses that still await commitment or foreign-currency settlement.
- Rejected expenses, drafts, and recalled expenses do not block closure. Rejection retains `submitted` and can retain `approved`, so the check must exclude rejected expenses explicitly.
- The server checks pending expenses in the closure transaction. A blocked request returns HTTP 400 with code `pending_expenses` and leaves the PO unchanged. A failed expense lookup also prevents closure.
- The message identifies the pending work:
  - Awaiting approval: `This PO has one or more expenses awaiting approval by {list of names}.`
  - Awaiting commitment: `This PO has one or more approved expenses awaiting commitment.`
  - If both states are present, both sentences are returned, with the approval sentence first.
- Names come from the assigned expense approvers, not the PO approvers. Each person is listed once, sorted by display name, with user ID as a stable tie-breaker. A missing profile or blank name is represented by `an approver whose name is unavailable`; it never removes the block.
- The list, search, and detail screens display the server message. The Close button remains available for otherwise eligible POs so the user can see why closure is blocked.
- On success:
  - `closer` is set
  - `closed` timestamp is set
  - `status` becomes `Closed`

Cancellation and closure are final: there is no route back to `Active`. The UI therefore asks for confirmation first. The list, search and detail screens open one dialog (`ui/src/lib/components/POEndPopover.svelte`) that says what happens and that it can't be undone, and sends the request only when the person confirms. A refusal from the server shows in the dialog. `canceller`/`cancelled` and `closer`/`closed` record who did it and when. `ui/src/lib/poVisibility.ts` (`poMayBeCancelledBy`, `poMayBeClosedBy`) decides who sees the buttons.

After closure, drafts and corrected rejected expenses cannot be submitted against this PO because expense submission requires an active PO. These manual closure rules also apply to legacy POs.

Automatic closure rules:

- `One-Time`: closes when a committed expense is recorded.
- `Recurring`: closes when all expected expenses are committed.
- `Cumulative`: closes when committed total reaches PO total.

Automatic close sets `status = Closed`, `closed` to the commit timestamp of the closing expense and `closed_by_system = true`, and leaves `closer` blank. The PO details page shows it as closed automatically and names the limit that was reached. Uncommitting an expense that reopens the PO clears all three fields. It does not use the manual pending-expense check and can still leave other expenses pending when the amount or recurrence limit is reached.

A `payables_admin` holder can convert a One-Time PO to Cumulative while it is `Active`, or after an automatic close. Converting an automatically closed PO reopens it and leaves its committed expense alone. It is refused when committed expenses already use the full PO total, and for imported POs, whose real cause of closure is unknown. Conversion of an `Active` or closed PO is also refused, with code `po_expenses_over_total`, when the expenses of the PO, committed or not, total more than the PO total. Those expenses were saved under the One-Time allowance, and nothing checks them again after the conversion.

### Offer to close after a commit (issue #166)

After a successful commit, the expense details page and the commit queue offer to close the expense's PO in one dialog (`ui/src/lib/components/POCloseOfferPopover.svelte`; the lookup is `ui/src/lib/poCloseOffer.ts`). The commit and the close stay separate requests.

- The offer shows only for a `Cumulative` or `Recurring` PO that is still `Active` after the commit (commit can close it automatically), to a viewer who may close it: its owner or a `payables_admin` holder, the same rule as the close route (`poMayBeClosedBy`). Show all UI does not widen this, because the offer interrupts the commit flow and the server would refuse.
- The lookup reads `GET /api/purchase_orders/visible/:id` and then `GET /api/purchase_orders/close_blockers/:id`. The commit queue row has no PO id, so the queue first reads the expense details, and only for a row with a PO number. A failed lookup, or one slower than 3 seconds, shows no offer, and the page goes on as before. The queue does not wait for the lookup to refresh its rows, and only the latest commit may open the dialog.
- `close_blockers` returns the message the close route would refuse with for pending expenses (`pendingPurchaseOrderExpensesMessage`), or an empty message. Only the owner and `payables_admin` holders may read it, so it shows nothing the close route would not. The UI reads it to decide whether to offer, because expense lists hide expenses that await approval from commit and `payables_admin` holders.
- While that message is not empty there is no offer, so the dialog never appears when the close would be refused. Committing several expenses of one PO from the queue offers once, after the last. A refusal from the close route shows in the dialog. Keep open is the first button, so Enter and Escape keep the PO open. Either way the details page then goes to the commit queue, and the queue stays as refreshed.
- Usage comes from `ui/src/lib/poUsage.ts`, which the PO details page also uses: committed expenses against the expected number for Recurring, and the committed amount against the total for Cumulative (`total - print_max_amount`).

## API Endpoints (Non-approver-list)

Implemented in `app/routes/purchase_orders.go` and `app/routes/close_purchase_order.go`, and registered in `app/routes/routes.go`.

- `POST /api/purchase_orders/:id/approve`
- `POST /api/purchase_orders/:id/reject`
- `POST /api/purchase_orders/:id/cancel`
- `POST /api/purchase_orders/:id/close`
- `POST /api/purchase_orders/:id/make_cumulative`
- `POST /api/purchase_orders/:id/revise` (in `app/routes/revise_purchase_order.go`; see Revision)
- `GET /api/purchase_orders/pending`
- `GET /api/purchase_orders/pending/:id`
- `GET /api/purchase_orders/visible`
- `GET /api/purchase_orders/visible/:id`
- `GET /api/purchase_orders/close_blockers/:id` (see Closure: offer to close after a commit)
- `GET /api/purchase_orders/groups`, `GET /api/purchase_orders/groups/:id`, `POST /api/purchase_orders/groups/preview`, `POST /api/purchase_orders/groups` (see Purchase Order Groups)

## Scope of Services

`scope_of_services` (issue #217) is optional multi-line text, at most 5000 characters, for more detail than the description holds. The vendor sees it: the printed PO shows it under Description when it has text other than spaces.

- The editor, the details page and the printed PO show it in a fixed-width font, and the details page and print page keep runs of spaces and line breaks (`white-space: pre-wrap`), so text lined up with spaces looks the same everywhere. The details page shows it in `DSCodeBlock`.
- It is saved through the collection API on create and edit, like `description`. A change to it is a meaningful change, so it resets a first approval.
- `GET /api/purchase_orders/visible/:id` returns it (`visible_po_by_id.sql`) only when it is filled in. The list routes leave it out, so long text doesn't travel with every row.
- Duplicating a PO (`/pos/add?template=`) copies it. A child PO copies it from its parent, and the create and update hooks require it to match (see Child PO Semantics).
- `CleanPurchaseOrder` stores it with `utilities.NormalizeScopeOfServices`: blank lines at the start and whitespace at the end are dropped, and text of only whitespace is blank. Project requests store their scope the same way.
- A revision can change it, except on a child PO. The approval email does not carry the text: it says that the scope was added, changed or removed (`ScopeOfServices`).
- Legacy manual entries, PO groups and the legacy writeback don't carry it.

## Purchase Order Groups

A `super_po` claim holder can create one purchase order for each of many staff at once (issue #168), such as a yearly workwear allowance, from `/pos/groups/add`. Implemented in `app/routes/purchase_order_groups.go`. The PO Groups page (`/pos/groups`) lists groups for `super_po` and `admin` holders; only `super_po` holders can create them.

- The creator fills out a template (One-Time or Cumulative, no job) and ticks which fields come from a CSV upload: `total`, `description`, `division` (code) and `branch` (name or code). The `email` column, which picks each owner, is always required. The page offers a header-only template CSV for the ticked fields and explains the flow at the top.
- After the upload, the creator chooses the approver and, when some row needs one, a priority second approver from dropdowns, as in the PO editor. The preview lists only the people who could approve every row: it intersects each row's first-stage pool (and, for rows over the second approval threshold, second-stage pool) from the same `GetPOApproverPolicy` that validation uses. The owner self-approval bypass isn't offered because the owner differs from row to row.
- The creator sets the branch, in the template or the upload. It is never filled from the owner's default branch, and it is checked against the creator's branch claims rather than the owner's. The owner didn't choose it, so `EnsureUserCanUseRecordBranch` doesn't check it against the owner's claims either: an owner can edit their group purchase order while it keeps that branch, and charge expenses to it, even on a branch such as Corporate that they couldn't choose themselves.
- `POST /api/purchase_orders/groups/preview` builds every row's purchase order with the same cleaning and validation as a normal create, owned by that row's staff member, and reports per-row errors (unknown, inactive or repeated email, unparseable or missing values, a branch the creator can't use, approver not valid for the amount, missing second approver) plus the active staff missing from the upload and the approvers it can offer (`approvers`, `second_approvers`, `second_approval_required`). It doesn't need an approver yet; until one is chosen, rows aren't faulted for the approvers. Creating does need one. Nothing is saved. The page asks again after each pause in editing, and a newer request cancels the one in flight.
- `POST /api/purchase_orders/groups` repeats the checks and, only when every row passes, creates a `purchase_order_groups` record (`creator` = caller, `description` = the template's, blank when descriptions come from the upload) and one `Unapproved` purchase order per row with `po_group` set, in one transaction. The rows are checked before the transaction starts, so a large upload doesn't hold the write lock. The client generates `group_id`, so a repeated request returns `409 group_exists` and creates nothing.
- The approver gets one `po_group_approval_required` email for the whole group, with the count, description, vendor and total, linking to Pending My Approval. The per-purchase-order `po_approval_required` email is not sent for group members.
- Each purchase order is then approved on its own through the normal approve endpoint, which assigns its PO number and sends the owner the usual `po_active` email.
- When the first of a group's purchase orders needing second approval is first-approved, the priority second approver gets one `po_group_second_approval_required` email for the whole group instead of a `po_priority_second_approval_required` email for each. The daily `po_second_approval_required` reminder is already one email per approver.
- A group purchase order can't be revised after approval (see Revision).
- `po_group` can't be set or changed through the collection API (`ProcessPurchaseOrder` rejects it), so an owner can edit or delete their unapproved group purchase order but not move it out of the group.
- `super_po` and `admin` holders can read every group purchase order through the collection API as well as the visibility routes, which also sends the group page realtime events. The `purchase_order_groups` collection has no API rules; groups are read through the group routes.
- The migration adds these access clauses by wrapping each existing rule whole (`(existing) || (clause)`), so it works whatever the live rules look like, and its rollback removes the wrapper and the claim's `user_claims` records before the claim.

## PO Number Format

Parent POs: `YYMM-NNNN`

- `YY`: 2-digit year
- `MM`: 2-digit month
- `NNNN`: sequential 4-digit auto-generated number (`0001`-`4999`)
- `5000+` values are reserved for manually assigned/imported PO numbers

Child POs: `YYMM-NNNN-XX`

- `XX`: sequential 2-digit child suffix (`01`-`99`)

## Pocketbase Collection Schema (`purchase_orders`)

| Field                    | Type                          | Description                                                               |
| ------------------------ | ----------------------------- | ------------------------------------------------------------------------- |
| po_number                | string                        | `YYMM-NNNN` or `YYMM-NNNN-XX`; required for `Active`/`Cancelled`/`Closed` |
| status                   | enum                          | `Unapproved`, `Active`, `Cancelled`, `Closed`                             |
| uid                      | relation -> users             | Creator                                                                   |
| type                     | enum                          | `One-Time`, `Cumulative`, `Recurring`                                     |
| kind                     | relation -> expenditure_kinds | Expenditure kind; drives limit-column resolution                          |
| date                     | string                        | Start date (`YYYY-MM-DD`)                                                 |
| end_date                 | string                        | End date for recurring POs                                                |
| frequency                | enum                          | `Weekly`, `Biweekly`, `Monthly`                                           |
| division                 | relation -> divisions         | Division context                                                          |
| description              | string                        | Minimum 5 chars                                                           |
| scope_of_services        | string                        | Optional, at most 5000 chars; printed for the vendor (see below)          |
| total                    | number                        | User-entered PO amount                                                    |
| approval_total           | number                        | Computed amount used for approval policy                                  |
| payment_type             | enum                          | `OnAccount`, `Expense`, `CorporateCreditCard`                             |
| vendor                   | relation -> vendors           | Vendor                                                                    |
| job                      | relation -> jobs              | Optional job                                                              |
| category                 | relation -> categories        | Optional category; must belong to the PO's job                            |
| branch                   | relation -> branches          | Job's branch; with no job, the chosen branch or the creator's default     |
| attachment               | file                          | Optional file                                                             |
| approver                 | relation -> users             | Assigned first-stage approver                                             |
| approved                 | datetime                      | First-approval timestamp                                                  |
| second_approver          | relation -> users             | Final approver                                                            |
| second_approval          | datetime                      | Final-approval timestamp                                                  |
| priority_second_approver | relation -> users             | Exclusive stage-2 owner during timeout window                             |
| rejector                 | relation -> users             | Rejecting user                                                            |
| rejected                 | datetime                      | Rejection timestamp                                                       |
| rejection_reason         | string                        | Rejection explanation                                                     |
| canceller                | relation -> users             | Cancelling user                                                           |
| cancelled                | datetime                      | Cancellation timestamp                                                    |
| closer                   | relation -> users             | Manual closer                                                             |
| closed                   | datetime                      | Closure timestamp                                                         |
| closed_by_system         | boolean                       | Whether closure was automatic                                             |
| parent_po                | relation -> purchase_orders   | Parent pointer for child POs                                              |

## Pocketbase Collection Schema (`expenditure_kinds`)

| Field                     | Type   | Description                                                   |
| ------------------------- | ------ | ------------------------------------------------------------- |
| id                        | string | PocketBase record ID                                          |
| name                      | string | Semantic key (`capital`, `project`, `sponsorship`, etc.)      |
| description               | string | Human-readable description                                    |
| ui_order                  | number | Display ordering                                              |
| en_ui_label               | string | UI label                                                      |
| allow_job                 | bool   | Whether this kind permits a `job` on PO                       |
| second_approval_threshold | number | Threshold above which dual approval is required for this kind |

## `po_approver_props` Limit Columns

HR sets these, with the divisions, through `/api/approver_limits/{uid}/po_approver`,
which also gives the `po_approver` claim. See `approver_claims_and_limits.md`.

| Column                 | Used for kind      | When   |
| ---------------------- | ------------------ | ------ |
| `max_amount`           | `capital`          | Always |
| `project_max`          | `project`          | Always |
| `sponsorship_max`      | `sponsorship`      | Always |
| `staff_and_social_max` | `staff_and_social` | Always |
| `media_and_event_max`  | `media_and_event`  | Always |
| `computer_max`         | `computer`         | Always |

## Known Issues / Discrepancies

The PO visibility model is currently split between:

- PocketBase collection `listRule`/`viewRule` on `purchase_orders`
- Custom SQL-backed route visibility (`/api/purchase_orders/visible*`)

Those two surfaces are not fully aligned yet.

Current known mismatches:

1. First approver visibility after first approval (still `Unapproved`)

- `visible*` route behavior: first approver can still view the PO.
- PocketBase collection rule behavior: the same. The rule lets the assigned `approver` read an `Unapproved` PO before and after first approval, so this is no longer a mismatch.

2. Non-priority second-stage approver visibility

- `visible*` route behavior: eligible non-priority second-stage approvers can view first-approved, not-second-approved POs (not timeout-gated).
- PocketBase collection rule behavior: direct-only for unapproved records; non-priority second-stage users do not get this broader read path.

3. Rejected unapproved PO visibility semantics differ

- `visible*` route behavior: rejected unapproved POs are directly visible to creator and rejector; non-rejected direct approver/priority paths are gated by `rejected = ''`.
- PocketBase collection rule behavior: the rule also lets the creator and the `rejector` read the PO. It has no `rejected` guard in the unapproved direct path, so the assigned approver and the priority second approver can still read a rejected PO through the collection API, but not through the route.

4. Mixed client access paths

- Most PO read/list/detail pages use `/api/purchase_orders/visible*` and `/pending*`.
- Some UI flows still use native `pb.collection("purchase_orders")` operations (`getOne`, `create`, `update`, `delete`, realtime subscription), so rule differences can still surface in edge paths.

Notes:

- Tests intentionally cover some of these differences (for example, collection API denied while `visible*` allows, in second-stage cases).
- Long-term cleanup options are either:
  - fully align PocketBase rules to the route visibility contract, or
  - eliminate remaining native PO reads so all PO visibility comes from one route contract.

## Printed PO amounts

The Print action on an Active PO opens print options. The amount defaults to the
approved amount for One-Time POs, the amount per period for Recurring POs, or the
remaining balance after committed expenses for Cumulative POs. The read-only
`print_max_amount` API field supplies this limit in the PO currency. The existing
`remaining_amount` field still includes uncommitted expenses.

Users can enter a lower positive amount and select Plus tax, Plus shipping, or
both. An unchecked charge is included in the printed amount, if applicable.
Additional charges require a lower printed amount and acknowledgement of the
warning. The allowance is the print limit minus the printed amount; tax and
shipping share this allowance when both are selected. Changing any option clears
the acknowledgement. Zero or negative balances prevent printing.

The print page reads the current PO and validates the options again. Invalid or
incomplete options fail without opening the print dialog. A changed limit requires
a new acknowledgement when additional charges are selected. A direct print link
without options uses the current default amount and no additional charges.

The approved amount is a ceiling, not the price. A person can ask for approval
of more than the quote, so that a price rise, tax or shipping does not need a
second PO and a second approval. The vendor must not see that room.

The vendor sees the selected Authorized Amount and terms. Internal approval
limits, unused allowances, and warnings are omitted. Recurring POs retain the
period label but omit Maximum Authorized Total. This lets users match the vendor's
quote without showing the unused internal approval allowance.

Print options are held in the new tab only. The page address contains an opaque
key, so browser print footers cannot expose the internal approval allowance.
Options reset for each new Print action. A generated document keeps its values
for repeat printing. Printing does not change the stored PO or expense rules.
