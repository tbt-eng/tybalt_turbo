<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/utilities/approver_claims.go","sha256":"6526f1af0332cff45e6d21e2829d9f4d7755a071ee095df78c0c212dfc6cb019","model":"claude-sonnet-5-5"} -->

# Rules in app/utilities/approver_claims.go

## PO approver and project authorization claims follow approval limits

Lines 5-18

Asked as: remove approver limit; approver claim disappeared; po approver access removed; approval limit removed; why lost approver rights

The PO approver claim (po_approver) and the project authorization claim (project_authorization) mark a person who has approval limits. HR sets a limit and Turbo gives the claim with it. When HR removes the approver, the claim goes, and the limit goes with it. The limit is the real authority, and the claim only flags the approver.

## Only approver limit routes may give or take these claims

Lines 5-27

Asked as: cannot grant po approver; manually add approver claim; assign project authorization; approver permission not editable; claims screen approver missing

Turbo lists po_approver and project_authorization as limit-driven claims (LimitDrivenClaimNames). Only the approver limit routes may give or take them. Every other path that assigns claims keeps out of them, so nobody manages them as ordinary claims.
