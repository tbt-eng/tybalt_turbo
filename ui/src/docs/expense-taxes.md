# Expense taxes

An expense records the taxes in its total. Allowance, Mileage and Personal Reimbursement expenses have no taxes. Turbo fills in the taxes from the total, and you correct them if necessary.

## Tax regimes

| Tax regime      | Use it for                                                  |
| --------------- | ----------------------------------------------------------- |
| HST             | A purchase with HST                                         |
| GST and PST     | A purchase with GST/TPS, PST (TVQ/QST), or only one of them |
| No Canadian tax | A purchase with no Canadian tax, such as in USD             |

Turbo selects **HST** on a CAD expense and **No Canadian tax** on other currencies. You can select a different regime.

## GST only or PST only

Select **GST and PST** for a purchase with only one of the two taxes.

- **GST only, such as in Alberta:** select **GST and PST** and leave the PST at 0.
- **PST only, such as insurance in Ontario:** select **GST and PST**, enter the PST and set **GST/TPS** to 0.

## Enter the taxes

1. Enter the **Total**, with taxes.
2. Select the **Tax regime**.
3. For **GST and PST**, enter the **PST (TVQ/QST)**.
4. Compare the taxes under the total with the receipt or invoice.
5. Select **Save**.

Turbo calculates HST as 13/113 of the total. It calculates GST/TPS as 5/105 of the total less PST. The subtotal is the remainder.

## Correct the amounts

Select **Change taxes**, then change a tax amount to match the receipt. The subtotal follows.

- **A tip:** a tip has no tax. Lower the tax.
- **GST only or PST only:** see [GST only or PST only](/docs/expense-taxes#gst-only-or-pst-only).

Turbo doesn't save amounts that don't add up.

## One invoice on several expenses

Each expense records the taxes of its own total. The sum can differ from the tax on the invoice by a cent. Correct one expense if necessary. **Expenses on this invoice** shows the tax of all the expenses.

## Older expenses

An expense from before taxes existed has none. Turbo fills in the taxes the next time that you edit it. Check them and save.
