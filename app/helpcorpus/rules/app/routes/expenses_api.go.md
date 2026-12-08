<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/expenses_api.go","sha256":"9377e770c34c2290e0fc665665c89606bd683165ce8638788d5c1c3b25482bc2","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/expenses_api.go

## My expenses list shows owned or created expenses

Lines 43-44

Asked as: my expenses not showing; which expenses are mine; expenses I created; filter expenses by PO; expenses I own list

The expenses list returns only expenses where the caller is the owner (uid) or the creator. An optional purchase_order filter narrows it to one PO. A caller who is not signed in gets 'unauthorized'.

## Pending expenses are those awaiting the caller's approval

Lines 45-45

Asked as: expenses waiting for my approval; to approve list; expenses needing my sign off; pending approvals; submitted expenses for me

The pending list returns expenses where the caller is the approver, the expense is submitted and it is not yet approved. It is sorted by date, newest first.

## Approved expenses list shows those the caller approved

Lines 46-46

Asked as: expenses I already approved; approved history; list of my approvals; expenses I signed off; which expenses I approved

The approved list returns expenses where the caller is the approver and the expense has an approved date, newest date first.

## Who can see an expense's details

Lines 64-70

Asked as: who can view expense; cannot open expense details; why can't I see expense; expense visibility rules; access to someone's expense

Turbo shows an expense's details to its owner (uid) or creator, and to its approver once it is submitted. A commit claim holder (the commit claim) sees it once it is approved, and a report claim holder (the report claim) once it is committed. Being the owner, approver or second approver of the linked PO does not grant access.

## Approver sees submitted expenses in details

Lines 65-69

Asked as: approver cannot view expense; can't open submitted expense; approver access to expense; view expense after approval; expense details for approver

An expense's approver can view its details only while the expense is submitted. A commit holder sees it once approved. A report holder sees it once committed.

## Admin holders see committed expenses and uncommit requests only

Lines 77-82

Asked as: admin cannot open expense; admin view uncommitted expense; admin access to expenses; why admin sees nothing; uncommit request visibility

An admin claim holder (the admin claim) can open an expense's details only if it is committed or has an uncommit request on record. Other uncommitted expenses stay hidden from them.

## Payables staff see expenses only while in settlement queue

Lines 91-93

Asked as: payables cannot open expense; payables access lost; finance staff expense receipt; settlement queue access; rejected expense hidden from payables

Payables staff (the payables_admin claim) can open an expense and its receipt only while it is in the settlement queue, settled or not. Once it is committed or rejected, they lose access. The condition is expenseSettlementQueueCondition, defined elsewhere.

## Expense details and receipt use the same access rule

Lines 95-101

Asked as: receipt and details access same; expense not found error; cannot download receipt; list versus details access; not authorized on expense

The expense details and the receipt download both use the shared rule plus the admin and payables extras. Lists use only the shared rule. A person who fails the check gets 'expense not found or not authorized'.

## My expenses list ignores the limit parameter

Lines 283-298

Asked as: limit ignored on expenses; expenses list batch size; why list shows 50; change page size expenses; expenses list limit param

The expenses list ignores any limit the caller sends. Committed expenses come in fixed batches of 50 (expensesListCommittedOverflowLimit).

## Expense lists and details need a signed-in user

Lines 301-303

Asked as: expenses need login; expense list logged out; unauthorized expense error; not signed in expenses; session required for expenses

The expense list, PO expense list, expense details, receipt, pending and approved lists all refuse a caller who is not signed in with 'unauthorized'.

## Expenses list pages: invalid page number falls back to 1

Lines 306-312

Asked as: invalid page on expenses; page zero expenses list; expenses list wrong page; page text instead of number; bad page number expenses

On the expenses list, a page value that is not a whole number above 0 is ignored and Turbo shows page 1.

## Later pages of the expenses list show committed expenses only

Lines 308-312

Asked as: page two of expenses; next page expenses committed; expenses second page; more expenses pagination; page 2 shows committed only

Pages after 1 return only committed expenses, 50 per page, continuing after the first 50 shown on page 1. A page number that is missing, not a number or below 1 counts as page 1.

## Expenses list can be filtered by purchase order

Lines 313-326

Asked as: expenses for one PO; filter expenses by purchase order; expenses on this PO; PO filter in expenses list; only expenses for PO

When a purchase_order is given, the my-expenses list shows only the caller's own expenses (owner or creator) on that PO. Without it, it shows all the caller's expenses.

## Expenses list total counts all the caller's expenses

Lines 328-333

Asked as: expenses total count wrong; how many expenses total; expense count on list; total expenses number; count includes uncommitted

The total on the my-expenses list counts every matching expense, committed or not. Only the page count is based on committed expenses.

## Expenses list order

Lines 340-365

Asked as: expense list sort order; order of expenses list; which expenses come first; expenses sorted newest; committed expenses order

On the first page, uncommitted expenses come first, newest date first. Committed expenses follow, ordered by commit time, then date, newest first. Later pages use the same committed order.

## First page lists all uncommitted expenses plus 50 committed

Lines 341-356

Asked as: first page more than 50; uncommitted expenses at top; why page one long; first page expenses shown; page one rows count

Page 1 of the expenses list returns every uncommitted expense, newest date first, then up to 50 committed expenses, newest commit first. Page 1 can therefore hold more than 50 rows.

## Later list pages skip the first 50 committed expenses

Lines 357-365

Asked as: page two repeats expenses; expenses skipped on page two; offset for later pages; second page missing items; pages after first 50

For page 2 and beyond, Turbo skips the 50 committed expenses already on page 1 and then returns 50 committed expenses per page.

## Expenses list page count is based on committed expenses

Lines 367-371

Asked as: how many pages expenses; expense page count wrong; pages in expenses list; uncommitted adds pages; page total for expenses

The expenses list has 1 page when there are 50 or fewer committed expenses. Each further 50 committed expenses adds one page. Uncommitted expenses do not add pages.

## PO participants do not automatically see every linked expense

Lines 386-417

Asked as: PO owner cannot see expenses; why PO shows more expenses; committed expense count mismatch; PO approver can't see expense; linked expenses hidden on PO

A purchase order's creator, approver or second approver can open the PO but does not see its linked expenses for that reason alone. Such a caller sees an expense only if an expense rule allows it. These rules cover the expense owner or creator, the expense approver while the expense is submitted, a committer (the commit claim) once the expense is approved, and a report holder (the report claim) once it is committed. The PO's expense counts, such as committed_expenses_count, can therefore be higher than the number of expenses the caller sees.

## PO related expenses require a visible PO first

Lines 418-439

Asked as: PO expenses not found; cannot see PO expenses; purchase order not visible; PO id required error; expenses for PO error

Turbo lists the expenses of a PO only if the caller can see that PO. Otherwise it answers 'purchase order not found or not visible'. A missing PO id gives 'purchase order id is required'.

## PO expense list needs a PO id

Lines 418-421

Asked as: PO expense list blank id; no PO id expenses; expenses for PO missing id; PO id missing error; related expenses needs id

The PO related-expenses route refuses a request with no purchase order id and answers 'purchase order id is required'.

## PO expense list shows only expenses the caller may see

Lines 441-464

Asked as: PO page missing expenses; expenses shown on PO page; PO expense rows hidden; who sees PO expenses; recently committed expenses on PO

On a PO's details page, the list holds only the linked expenses that the caller can see under the expense visibility rule. PO owners and approvers do not see other people's expenses. Counts such as committed_expenses_count can be higher than the rows shown. The list has no paging, and puts the most recently committed first.

## Expense details need an id

Lines 482-485

Asked as: expense id required; no expense id; expense details missing id; open expense without id; id error on expense

Expense details and the receipt route refuse a request with no id and answer 'id is required'.

## Expense details hidden from unauthorized callers

Lines 493-498

Asked as: expense not found error; cannot open someone's expense; expense unauthorized message; hidden expense details; expense access denied

If the expense does not exist or the caller fails the details visibility rule, Turbo answers 'expense not found or not authorized'. The receipt route answers the same.

## Expense details warn when owner differs from PO owner

Lines 499-503

Asked as: owner mismatch warning; expense owner differs from PO; PO owner mismatch expense; expense owner warning; mismatch flag on expense

The expense details include po_owner_uid_mismatch, which compares the expense owner with the PO owner using expensePurchaseOrderOwnerUIDMismatch (defined elsewhere). The details also carry the uncommit request state for the caller.

## Expense details include uncommit request state

Lines 500-503

Asked as: uncommit request status on expense; uncommit state in details; expense uncommit info; uncommit request showing; committed expense uncommit

Expense details also load the uncommit request state for the caller. This applies to commit and admin holders viewing a committed expense.

## Expense receipt download hidden from unauthorized callers

Lines 516-532

Asked as: download receipt denied; receipt access error; cannot get receipt file; receipt not allowed; receipt id required

Turbo refuses a receipt download with 'id is required' when no expense id is given. It refuses with 'expense not found or not authorized' when the caller may not open that expense. The caller must pass the same expense access rule as the expense details page, including the admin and payables staff extras.

## Expense receipt download needs an attachment

Lines 533-551

Asked as: receipt file not found; attachment missing on expense; download expense attachment; receipt will not open; receipt filename inline

The receipt download answers 'expense attachment not found' when the expense has no attachment, or when the file cannot be read. It serves the file inline under its own file name.

## Missing receipt gives not found

Lines 533-548

Asked as: no receipt on expense; receipt cannot be opened; missing attachment error; receipt not found message; expense has no file

If the expense has no attachment, or the file cannot be opened, the receipt route answers 'expense attachment not found'.

## Pending and approved lists page and limit rules

Lines 572-588

Asked as: pending list limit; approver list page size max; invalid limit on lists; pending approved paging rules; limit capped 200

Page defaults to 1 when invalid. Limit defaults to 20 and is capped at 200. A limit that is not a positive whole number is ignored.

## Pending and approved lists page size

Lines 579-588

Asked as: pending list 20 per page; how many per page pending; approved list page size; limit above 200; default list size

These lists show 20 expenses per page by default. A limit above 200 becomes 200, and a missing, invalid or non-positive limit gives 20. A page that is missing or below 1 counts as page 1.

## Pending expenses list page count

Lines 596-614

Asked as: pending expenses page count; how many pending pages; pending total number; pending list total; pages waiting approval

The pending expenses list (submitted expenses awaiting the caller's approval) reports its total and its page count. The page count is the total divided by the page size, rounded up.

## Pending and approved lists show most recent first

Lines 602-614

Asked as: pending list order; approved list newest first; sort pending expenses; total pages calculation; latest expenses first list

The pending and approved lists are ordered by expense date, newest first. Total pages is the total divided by the limit, rounded up.

## Approved expenses list falls back to page 1 on a bad page number

Lines 627-649

Asked as: approved list wrong page; approved page zero; approved list page error; approved offset wrong; approved bad page number

On the approved expenses list, a page number that is missing, not a number, or 0 or less shows page 1. The offset is (page - 1) times the page size.

## Approved expenses list page size defaults to 20, maximum 200

Lines 634-643

Asked as: approved list size; approved per page limit; approved list 20 items; change approved list limit; approved limit max

The approved expenses list (expenses the caller approved) shows 20 expenses per page by default. A caller can set a different limit, and any limit above 200 becomes 200. A limit that is not a positive whole number falls back to 20 (defaultPageLimit).

## Approved expenses list total and page count

Lines 651-669

Asked as: approved total count; how many approved expenses; approved pages count; committed approved expenses count; approved list total wrong

The approved expenses list reports the total number of expenses the caller approved. It reports the number of pages as the total divided by the page size, rounded up. Committed expenses also count, because the filter only checks that the expense has an approval date.
