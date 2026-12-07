<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/rateSheetWaitingRequests.ts","sha256":"62a947118f802309d883eacd966ff219fa751550879bbb537e371739d6393c2f","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/rateSheetWaitingRequests.ts

## Rate sheet deactivation blocked by waiting project requests

Lines 1-18

Asked as: can't deactivate rate sheet; rate sheet won't deactivate; waiting project requests blocking; rate sheet requests waiting

Turbo refuses to deactivate a rate sheet while project requests that use it wait for approval or job creation. The refusal is the error code rate_sheet_requests_waiting on the sheet's active field. It lists each waiting request with its id, description and status.

## Other deactivation errors show no waiting-request list

Lines 18-21

Asked as: deactivation error no list; empty waiting requests list; rate sheet error shows nothing; no requests listed

The screen shows the list of waiting project requests only for the rate_sheet_requests_waiting error on the active field. Any other deactivation error gives no list. If the error carries no usable requests list, the screen shows an empty list.
