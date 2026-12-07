<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/expenses_api.go","sha256":"794c783bbc0034b9cbdb476453b7400f4ca98155dda373db17cbb627d7e23b33","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/expenses_api.go

## PO participation alone does not show linked expenses

Lines 21-41

Asked as: PO missing expenses; linked expenses not showing; PO count doesn't match; can't see expenses on PO; PO creator no expenses

A person who is the PO's creator, approver or second approver does not see its linked expenses for that reason alone. The person must also pass an expense rule. A PO can therefore count more expenses than a given person can see.

## Who can view an expense in shared visibility

Lines 42-70

Asked as: who can see expense; expense not visible to me; shared expense access; see expense as approver; committer can't see expense

Under the shared expense rule, a person sees an expense if they are its owner (uid) or its creator. The expense's approver sees it once it is submitted. A committer (the commit claim) sees it once it is approved. A reporter (the report claim) sees it once it is committed. PO participation alone gives no access.

## My expenses list: scope and purchase order filter

Lines 43-44

Asked as: my expenses list; my expenses unauthorized; filter expenses by PO; expenses I own; list my claims

The my-expenses list returns expenses where the caller is the owner (uid) or the creator. An optional purchase_order filter narrows it to one PO. A caller who is not signed in is refused with "unauthorized".

## Pending list shows only submitted unapproved expenses assigned to you

Lines 45-46

Asked as: pending expenses to approve; expenses waiting for me; approval queue empty; approved expenses list; expenses assigned to me

The pending expenses list returns expenses whose approver is the caller, that are submitted, and that have no approved value. The approved list returns expenses whose approver is the caller and that have an approved value.

## Expense owner or creator always sees the expense

Lines 64-70

Asked as: can't see my own expense; my expense hidden; expense I created missing; own expense not showing; creator can't open expense

A person always sees an expense that they own (uid) or created (creator) in the shared expense visibility rule. Turbo does not check the status of the expense for this.

## Admin claim holders see committed or uncommit-requested expenses

Lines 72-82

Asked as: admin can't see committed expense; admin view uncommit request; committed expense hidden from admin; admin expense access; admin cannot open expense

On expense details and the receipt, an admin (the admin claim) can also see an expense that is committed. They can also see any expense with an uncommit request on record. Other uncommitted expenses stay hidden from them.

## Payables staff see expenses only in settlement queue

Lines 84-93

Asked as: payables can't open expense; payables access settled expense; foreign currency expense access; payables lost access expense; payables view committed expense

On expense details and the receipt, payables staff (the payables_admin claim) see an expense only while it is in the foreign-currency settlement queue, settled or not. Once the expense is committed or rejected, they lose access. The access uses expenseSettlementQueueCondition, the same condition as the queue.

## Details and receipt use wider visibility than lists

Lines 95-101

Asked as: details differ from list; can open expense but not in list; receipt access wider; expense opens but not listed; why details visible

Expense details and the receipt use the shared rule plus the admin and payables extras. Lists keep the shared rule only.

## Expense lists newest first by date

Lines 107-109

Asked as: expense list order; pending list sorted by date; newest expenses first; expenses wrong order; sort expenses by date

The standard list query for pending and approved expenses sorts by expense date, newest first (e.date DESC). The pending and approved lists page with the limit and offset that the caller gives.

## PO related expenses ignore admin and payables claims

Lines 119-162

Asked as: admin expenses missing on PO; payables PO expenses hidden; PO expense list admin access; admin doesn't see PO expenses; PO expenses for payables

The list of expenses on a purchase order checks only the commit claim and the report claim, plus ownership and approver rules. Admin claim holders and payables staff (payables_admin) get no extra expense access there. The extra access for them applies only when they open one expense or its receipt.

## Expense details flag a PO owner who differs from the expense owner

Lines 229-257

Asked as: owner mismatch warning; PO owner different; expense owner differs from PO; po owner flag; wrong owner on expense

The expense details include a flag (po_owner_uid_mismatch) that compares the expense's owner (uid) with the owner of its purchase order. Another function (expensePurchaseOrderOwnerUIDMismatch) decides the result, and its rule is not in this file.

## Expense details show uncommit request for committed expenses

Lines 258-259

Asked as: uncommit request status; uncommit state missing; show uncommit details; uncommit request not showing; committed expense uncommit info

When a commit or admin claim holder opens a committed expense, the details include the state of its uncommit request (uncommit_request). The field is left out when there is nothing to show.

## Pending and approved list page size default and cap

Lines 275-276

Asked as: page size expenses; how many expenses per page; expense list limit; max expenses per page; limit ignored expenses

The pending and approved expense lists show 20 expenses per page by default (defaultPageLimit). A caller can set a different page size with limit, and Turbo caps it at 200. A limit that is missing, zero, negative or not a number falls back to 20.

## My expenses list ignores limit and pages committed overflow

Lines 278-357

Asked as: my expenses paging; committed expenses pages; limit doesn't work my expenses; next page of expenses; old committed expenses paging

The my-expenses list ignores any limit the caller sends. Page 1 returns all non-committed expenses, newest date first, plus up to 50 committed expenses, most recently committed first. Later pages return the next 50 committed expenses each. An invalid or non-positive page counts as page 1.

## My expenses list total pages calculation

Lines 359-373

Asked as: total pages wrong; how many pages expenses; page count my expenses; total expenses count; pagination total incorrect

Total pages is 1 when the caller has 50 or fewer committed expenses. Otherwise it adds one page for each further batch of 50 committed expenses, rounded up. The total (total) counts all of the caller's expenses, committed or not.

## PO related expenses require a visible PO

Lines 403-431

Asked as: PO not found expenses; purchase order not visible; PO id required; can't list PO expenses; PO expenses error

The list of expenses on a purchase order first checks that the caller can see the PO. If not, Turbo says "purchase order not found or not visible". A missing PO id gives "purchase order id is required".

## PO related expenses are filtered by expense visibility

Lines 433-456

Asked as: PO expenses fewer rows; PO shows fewer expenses; PO expense count differs; missing linked expenses PO; PO expense list paging

The expenses listed on a PO are filtered by expense visibility, not PO visibility. A PO's creator or approver sees only the linked expenses they could otherwise see. Committers and reporters see the linked expenses relevant to them. The list can have fewer rows than the PO's expense counts. It is not paged and shows committed expenses first.

## Expense details access and refusal

Lines 460-499

Asked as: expense not found error; can't open expense details; expense not authorized; expense details refused; expense details missing

Expense details are returned only if the caller passes the details visibility rule. Otherwise Turbo says "expense not found or not authorized". Details also flag when the expense owner differs from the PO owner (po_owner_uid_mismatch). They include the uncommit request state.

## Expense receipt download rules

Lines 501-545

Asked as: download receipt failed; no receipt attached; receipt not opening; attachment missing expense; can't get receipt file

The receipt is available to people who pass the details visibility rule, or Turbo says "expense not found or not authorized". If the expense has no attachment, Turbo says "expense attachment not found". It says the same if the file cannot be read.

## Pending expenses list for approver

Lines 555-609

Asked as: approver pending list; expenses to approve; approval list limit; pending approvals page size; expenses waiting my approval

The pending list shows expenses where the caller is the approver, the expense is submitted and it is not yet approved. The default page size is 20 and the maximum is 200. A larger limit is cut to 200, and an invalid limit gives 20.

## Approved expenses list for approver

Lines 611-663

Asked as: approved expenses for approver; list approved claims; approved list limit; expenses I approved; approved expenses newest first

The approved list shows expenses where the caller is the approver and the expense is approved. The default page size is 20 and the maximum is 200. Results are newest date first.
