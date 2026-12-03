<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/svelte-types.ts","sha256":"04e53324f431dce9230c48885046bbce0790ced55d6e2363b0414c3a9502183c","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/svelte-types.ts

## Purchase order page shows parent PO number and currency

Lines 32-36

Asked as: child PO parent number; parent PO missing on page; parent currency not showing; PO page load error

When a purchase order page opens for a child PO, its page data can carry the parent's PO number (parent_po_number) and currency (parent_currency). The page data can also carry a load error message (loadError).

## Second approver check reports one of four statuses

Lines 37-53

Asked as: second approver status meaning; why second approver needed; who needs second sign off; second approver not found

The second approver lookup for a purchase order returns a status (SecondApproverStatus): not_required, requester_qualifies, candidates_available or required_no_candidates. It also returns whether second approval is required, whether the requester qualifies, the evaluated amount, the number of occurrences, the second approval threshold, the limit column and the second stage timeout in hours (second_stage_timeout_hours).

## Second approver check reports threshold and timeout

Lines 39-53

Asked as: second approval threshold amount; second approver time limit; how long second approver has; second approver deadline hours

The second approver check returns the evaluated amount, the number of occurrences, the second approval threshold, the limit column used and the second stage timeout in hours (second_stage_timeout_hours). It also returns whether second approval is required and whether the requester qualifies.

## Linked PO summary shows recurring occurrences and remaining amount

Lines 60-73

Asked as: recurring PO occurrences left; recurring purchase order balance; how many occurrences remain; linked PO remaining amount

A linked purchase order summary can show the expected and remaining occurrences of a recurring PO, and the remaining amount.

## Currency code of a purchase order defaults to CAD when blank

Lines 65-66

Asked as: PO currency blank; why PO shows CAD; missing currency on purchase order; default currency is CAD

A linked purchase order summary carries a currency code (currency_code), the code of the currency that the PO's amounts are in. When the PO's currency is blank, that code is CAD.

## Project from a proposal lists existing projects

Lines 78-82

Asked as: projects already from proposal; proposal already has project; duplicate project from proposal; see other projects for proposal

When a project is created from a proposal, the page lists any existing projects that already reference that proposal.

## Vendor default currency records who last changed it

Lines 98-101

Asked as: who changed vendor currency; vendor currency changed by; who set default currency; vendor currency last edited

The vendor page data carries the name of the person who last changed the vendor's default currency (default_currency_set_by_name), which comes from /api/vendors/{id}.

## Foreign-currency expense settlement rows show indicative CAD total

Lines 162-185

Asked as: expense CAD equivalent; foreign currency expense total; exchange rate on expense; how old is expense

Expense settlement rows show a total, a settled total, the currency rate and rate date, an indicative CAD total (indicative_cad_total) and the age of the expense in days.

## Expense uncommit request has four statuses

Lines 249-272

Asked as: uncommit request pending; uncommit request declined; uncommit request cancelled; what uncommit reject means

An expense uncommit request is pending, approved, declined or cancelled (status). Each request has an outcome: uncommit_and_reject or uncommit_only.

## Uncommit reasons set default outcome and note rules

Lines 251-257

Asked as: uncommit reason note required; default uncommit outcome; why note needed for uncommit; uncommit reason note prompt

Each uncommit reason sets a default outcome (default_outcome), a note prompt (note_prompt), and whether the note is required (note_required).

## Expense uncommit can be blocked for two reasons

Lines 259-265

Asked as: cannot uncommit expense; uncommit blocked too old; expense too old to uncommit; payroll closed expense uncommit

Turbo blocks an expense uncommit with the code payroll_closed or too_old, and shows a message. The block can include the pay period ending, the pay date and the limit in days (limit_days).

## Expense uncommit request is blank once expense is deleted

Lines 269-270

Asked as: uncommit request empty expense; deleted expense uncommit blank; expense missing from uncommit request; uncommit request lost expense

An expense uncommit request row keeps its expense field blank after the expense is deleted.

## Direct uncommit leaves the reason name blank

Lines 287-288

Asked as: direct uncommit no reason; uncommit reason shows blank; uncommit without reason name; reason blank on uncommit

An uncommit request row written by a direct uncommit has a blank reason name (reason_name).

## Uncommit request state tells if a request is allowed

Lines 294-298

Asked as: can I request uncommit; why uncommit button disabled; uncommit request not allowed; already requested uncommit

The uncommit request state for an expense says whether a request can be made (can_request). It can also give the block that prevents it, or the pending request already made.
