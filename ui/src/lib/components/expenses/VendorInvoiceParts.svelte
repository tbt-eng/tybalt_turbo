<script lang="ts">
  import { resolve } from "$app/paths";
  import DSList from "$lib/components/DSList.svelte";
  import DSStatusLabel from "$lib/components/DSStatusLabel.svelte";
  import DSFieldList from "$lib/components/DSFieldList.svelte";
  import DSField from "$lib/components/DSField.svelte";
  import { formatCurrencyAmount, formatDateTime, shortDate } from "$lib/utilities";
  import { taxFieldLabels } from "$lib/expenseTaxes";
  import { partStatus, type VendorInvoicePart, type VendorInvoiceView } from "./vendorInvoice";

  // Every expense on a vendor invoice, so the people splitting or approving it
  // can see which expenses share it and how much of it is accounted for. Parts
  // the viewer may not open are listed without a link.
  let {
    invoice,
    currentExpenseId = "",
  }: {
    invoice: VendorInvoiceView;
    // The expense being viewed or edited, marked in the list.
    currentExpenseId?: string;
  } = $props();

  const money = (amount: number) => formatCurrencyAmount(amount, invoice.currency_code);
  const remaining = $derived(
    Math.round((invoice.vendor_invoice_total - invoice.allocated) * 100) / 100,
  );
  // The tax the expenses add up to, to compare with the tax on the invoice.
  // Only the kinds of tax that some expense has are listed.
  const taxSum = $derived.by(() => {
    const parts = [
      { label: taxFieldLabels.hst, amount: invoice.allocated_hst },
      { label: taxFieldLabels.gst, amount: invoice.allocated_gst },
      { label: taxFieldLabels.pst, amount: invoice.allocated_pst },
    ].filter((part) => Math.round(part.amount * 100) !== 0);
    const total = Math.round(parts.reduce((sum, part) => sum + part.amount * 100, 0)) / 100;
    return {
      value: money(total),
      hint: parts.map((part) => `${part.label} ${money(part.amount)}`).join(" · "),
    };
  });
  const taxedParts = $derived(
    invoice.parts.filter((part) => !part.rejected).length - invoice.untaxed_parts,
  );
</script>

<div class="flex w-full flex-col gap-2">
  <DSFieldList>
    <!-- An invoice without details has no total to account against yet. -->
    <DSField
      label="Accounted for"
      value={invoice.vendor_invoice_total > 0
        ? `${money(invoice.allocated)} of ${money(invoice.vendor_invoice_total)}`
        : `${money(invoice.allocated)} on expenses so far`}
      hint={invoice.vendor_invoice_total > 0 && remaining > 0
        ? `${money(remaining)} not yet on an expense`
        : undefined}
    />
    {#if taxedParts > 0}
      <DSField
        label="Tax on these expenses"
        value={taxSum.value}
        hint={[
          taxSum.hint,
          invoice.untaxed_parts > 0
            ? `${invoice.untaxed_parts} ${invoice.untaxed_parts === 1 ? "expense has" : "expenses have"} no taxes recorded`
            : "",
        ]
          .filter((text) => text !== "")
          .join(" · ") || undefined}
      />
    {/if}
    {#if invoice.recorded_by_name}
      <DSField
        label="Invoice details set by"
        value={invoice.recorded_by_name}
        hint={invoice.vendor_invoice_recorded
          ? formatDateTime(invoice.vendor_invoice_recorded)
          : undefined}
      />
    {/if}
  </DSFieldList>

  <DSList items={invoice.parts} inListHeader="Expenses on this invoice">
    {#snippet headline(part: VendorInvoicePart)}
      {#if part.can_open && part.id !== currentExpenseId}
        <a class="link" href={resolve(`/expenses/${part.id}/details`)}
          >{part.po_number ? `PO ${part.po_number}` : "No PO"}</a
        >
      {:else}
        {part.po_number ? `PO ${part.po_number}` : "No PO"}
      {/if}
      · {money(part.total)}
      {#if part.id === currentExpenseId}(this expense){/if}
    {/snippet}
    {#snippet byline(part: VendorInvoicePart)}
      <DSStatusLabel status={partStatus(part)} kind="expense" />
    {/snippet}
    {#snippet line1(part: VendorInvoicePart)}
      {shortDate(part.date, true)} · for {part.for_name || "unknown"}
      {#if part.entered_by_name && part.entered_by_name !== part.for_name}
        · entered by {part.entered_by_name}
      {/if}
    {/snippet}
  </DSList>
</div>
