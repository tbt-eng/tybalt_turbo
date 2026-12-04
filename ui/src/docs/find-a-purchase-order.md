# Find and print a purchase order

These lists are under **Purchase Orders**. Only payables staff see **Stale** and **Expiring (Recurring)**.

## Fix a rejected PO

**Rejected (Mine)** lists your POs that an approver rejected. The red label shows who rejected the PO, and why.

1. Open **Rejected (Mine)**.
2. Select **Edit and Resubmit**.
3. Correct the PO.
4. Select **Save**.

Turbo sends the PO for approval again. You can delete a rejected PO that has no PO number.

## Search for a PO

1. Open **Search**.
2. Type two or more characters of the PO number, vendor, job, client, description or owner.
3. Select **Active**, **Closed** or **Cancelled**.

Search doesn't list a PO before its approval. Only the owner, the approvers, the managers of the job and staff who can view reports see a Closed or Cancelled PO.

## Stale POs

A PO list shows a **Stale** label on each Active PO that got its approval more than 30 days ago. Don't need yours? [Close or cancel it](/docs/close-a-purchase-order). **Provisional Remaining** is the total less all expenses, also the ones that aren't committed.

Payables staff list them all in **Stale**. **Expense only** lists the POs that people pay for themselves.

## Recurring POs that end soon

A PO list shows **Expiring** on an Active Recurring PO that ends in the next 30 days, and **Expired** after its end date. Turbo refuses an expense dated after the end date. You can't extend a Recurring PO. Create a new PO.

Payables staff list them all in **Expiring (Recurring)**, and can change the number of days.

## Print a PO

You can print an Active PO.

1. Open the PO.
2. Select **Print**.
3. To show an amount to the vendor, tick **Show authorized amount**.
4. Select **Proceed**.

If you don't tick it, the printed PO shows no amount. See [Amounts on a printed PO](#amounts-on-a-printed-po).

## Amounts on a printed PO

**Amount to print** starts at the approved amount. For a Cumulative PO, it starts at the total less the committed expenses. The approved amount can be higher than the quoted price, to allow for a price rise. Enter the quoted price to hide the approved amount from the vendor. The printed PO shows only the amount that you chose.

## Tax and shipping on a printed PO

Tick **Plus tax** or **Plus shipping** if the vendor adds them on top of the printed amount. The extra cost must fit in the rest of the approved amount. A higher cost needs a new approved PO. If you tick neither, the printed PO says that the amount includes applicable taxes and shipping.

## Scope of Services

**Scope of Services** is optional. Use it for more detail than the description holds. The vendor sees it on the printed PO, under the description.

Turbo shows it in a fixed-width font and keeps your spaces and line breaks. Use them to line up lists and columns.

## See who can approve POs

PO approvers and staff who can view reports see **PO Approvers** under **Business**. It lists each approver's limit for each kind of PO, and their divisions.

Select a division to see who can approve for it. **Not configured** means that an admin has not set the person's limits. Select **Help** on that screen to see how a limit applies.
