<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/visible_po_by_id.sql","sha256":"cb97c4a5b96168c8cde3ebdb3da1a466baea3fe0dfd9826d3ee42a0bb2d69dcf","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/visible_po_by_id.sql

## Purchase order detail includes names, totals and currency

Lines 4-77

Asked as: PO detail missing names; purchase order totals and currency; PO shows approval totals; display names on purchase order

The purchase order returned by ID carries these calculated values: approval totals, currency and rate, committed expense count and total, recurring occurrences, remaining amount and print maximum amount. It also carries the display names of the people, vendor, job, client, division, category, branch and kind. The calculations come from the visibility base query, which is not in this file.

## When a purchase order can be revised

Lines 78-87

Asked as: can't revise my PO; why is revise greyed out; PO not revisable; cannot edit approved purchase order

Turbo marks a purchase order as revisable (revisable) only when all of these are true. Its status is 'Active'. It is not a legacy manual entry (legacy_manual_entry = 0). It has no PO group (po_group is empty). It was not imported (_imported = 1). No expense uses it. It has no child PO whose status is not 'Cancelled'. A cancelled child PO does not block a revision. This flag only says whether the revise route can accept the PO. The creator check and the other validation still run when the revision is submitted.

## Who can open a purchase order by its ID

Lines 89-100

Asked as: can't see PO by ID; purchase order not found; PO ID returns nothing; no access to this PO

Turbo returns a purchase order by its ID only when the person passes at least one visibility check. The checks are active (is_active_visible), closed or cancelled (is_closed_cancelled_visible), unapproved direct (is_unapproved_direct_visible), unapproved second stage eligible (is_unapproved_second_stage_eligible), revision (is_revision_visible), legacy (is_legacy_visible) and group (is_group_visible). If none passes, Turbo returns no purchase order. The checks are defined in the __PO_VISIBILITY_BASE__ query, which is not in this file.
