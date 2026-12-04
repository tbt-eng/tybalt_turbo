<script lang="ts">
  import { onMount } from "svelte";
  import { authorizedAmountNote, authorizedAmountText } from "$lib/poPrint";
  import { printWhenReady } from "$lib/printWhenReady";
  import "$lib/print.css";
  import type { PageData } from "./$types";
  import { shortDate, trimmedOrEmpty } from "$lib/utilities";
  import { allExpensePaymentTypeOptions } from "$lib/expensePaymentTypes";

  let { data }: { data: PageData } = $props();

  const po = $derived(data.po);
  // The vendor sees only the amount chosen in Print options, never the approved
  // amount: it is a ceiling (see the top of $lib/poPrint.ts). Show no other PO
  // total on this page, and no amount at all unless the person asked for one.
  const showAmount = $derived(data.printOptions.showAmount);
  const amountText = $derived(authorizedAmountText(po, data.printOptions));
  const amountNote = $derived(authorizedAmountNote(data.printOptions));

  function displayValue(value: string | null | undefined, fallback = "Not specified"): string {
    return trimmedOrEmpty(value) || fallback;
  }

  const vendorAlias = $derived(trimmedOrEmpty(po.vendor_alias));
  const vendorLine = $derived(
    vendorAlias ? `${displayValue(po.vendor_name)} (${vendorAlias})` : displayValue(po.vendor_name),
  );

  // The label, such as Corporate Credit Card, not the stored value.
  const paymentType = $derived(
    allExpensePaymentTypeOptions.find((option) => option.id === String(po.payment_type))?.name ??
      displayValue(po.payment_type),
  );

  // Blank or only spaces prints nothing.
  const hasScopeOfServices = $derived(trimmedOrEmpty(po.scope_of_services) !== "");

  const recurringDetails = $derived(
    po.type === "Recurring"
      ? [trimmedOrEmpty(po.frequency), po.end_date ? `Until ${shortDate(po.end_date, true)}` : ""]
          .filter(Boolean)
          .join(" / ")
      : "",
  );

  onMount(() => {
    document.title = po.po_number ? `Purchase Order ${po.po_number}` : "Purchase Order";
    return printWhenReady();
  });
</script>

<svelte:head>
  <meta name="robots" content="noindex" />
</svelte:head>

<div class="mx-auto max-w-[8.5in] px-4 pt-4 pb-0" data-print-hide>
  <div
    class="rounded-sm border border-neutral-300 bg-neutral-100 px-4 py-2 text-sm text-neutral-700"
  >
    The print dialog should open automatically. If it does not, use your browser's print command to
    save this purchase order as a PDF.
  </div>
</div>

<article class="print-page">
  <!-- Header -->
  <div class="border-b-2 border-black pb-4" style="overflow: hidden;">
    <div class="border border-black px-4 py-3 text-sm" style="float: right; min-width: 225px;">
      <div class="font-semibold uppercase">Issue Date</div>
      <div class="mt-1">{shortDate(po.date, true)}</div>
      <div class="mt-3 font-semibold uppercase">Status</div>
      <div class="mt-1">{po.status}</div>
    </div>
    <div class="mr-6 grid grid-cols-[auto_1fr] items-center gap-3">
      <img src="/logo.svg" alt="TBT Engineering Limited" class="h-12 w-12" />
      <div>
        <div class="text-lg font-bold tracking-wide">TBT Engineering Limited</div>
        <div class="text-sm font-semibold tracking-[0.2em] uppercase">Purchase Order</div>
      </div>
    </div>
    <h1 class="print-title mt-2">{displayValue(po.po_number, "Pending Number")}</h1>
    <p class="mt-1 text-sm text-neutral-700">
      {#if showAmount}
        This document confirms authorization for goods or services up to the stated amount.
      {:else}
        This document confirms authorization for the goods or services described.
      {/if}
    </p>
  </div>

  <!-- Vendor + Summary -->
  <table
    style="width: calc(100% + 2rem); margin: 1rem -1rem 0; border-collapse: separate; border-spacing: 1rem 0;"
  >
    <tbody>
      <tr>
        <td style="width: 50%; vertical-align: top; border: 1px solid black; padding: 1rem;">
          <h2 class="text-xs font-semibold tracking-[0.2em] text-neutral-600 uppercase">Vendor</h2>
          <div class="mt-2 text-xl font-semibold">{vendorLine}</div>
        </td>
        <td style="vertical-align: top; border: 1px solid black; padding: 1rem;">
          <h2 class="text-xs font-semibold tracking-[0.2em] text-neutral-600 uppercase">
            Purchase Order Summary
          </h2>
          <table class="mt-2 text-sm" style="width: 100%; border-collapse: collapse;">
            <tbody>
              <tr>
                <td
                  colspan={showAmount ? 1 : 2}
                  style="padding: 0.25rem 0.5rem 0.25rem 0; vertical-align: top; width: 50%;"
                >
                  <div class="font-semibold">PO Type</div>
                  <div>{po.type}</div>
                </td>
                {#if showAmount}
                  <td style="padding: 0.25rem 0; vertical-align: top;">
                    <div class="font-semibold">Authorized Amount</div>
                    <div>{amountText}</div>
                    {#if amountNote}<div class="text-xs">{amountNote}</div>{/if}
                  </td>
                {/if}
              </tr>
              <tr>
                <td style="padding: 0.25rem 0.5rem 0.25rem 0; vertical-align: top;">
                  <div class="font-semibold">Owner</div>
                  <div>{displayValue(po.uid_name)}</div>
                </td>
                <td style="padding: 0.25rem 0; vertical-align: top;">
                  <div class="font-semibold">Payment Type</div>
                  <div>{paymentType}</div>
                </td>
              </tr>
              <tr>
                <td colspan="2" style="padding: 0.25rem 0; vertical-align: top;">
                  <div class="font-semibold">Division</div>
                  <div>
                    {#if trimmedOrEmpty(po.division_code) && trimmedOrEmpty(po.division_name)}
                      {po.division_code} - {po.division_name}
                    {:else}
                      {displayValue(po.division_name || po.division)}
                    {/if}
                  </div>
                </td>
              </tr>
              {#if recurringDetails}
                <tr>
                  <td colspan="2" style="padding: 0.25rem 0; vertical-align: top;">
                    <div class="font-semibold">Recurring Schedule</div>
                    <div>{recurringDetails}</div>
                  </td>
                </tr>
              {/if}
            </tbody>
          </table>
        </td>
      </tr>
    </tbody>
  </table>

  <!-- Description + Job/Client -->
  <table
    style="width: calc(100% + 2rem); margin: 1rem -1rem 0; border-collapse: separate; border-spacing: 1rem 0;"
  >
    <tbody>
      <tr>
        <td style="width: 60%; vertical-align: top; border: 1px solid black; padding: 1rem;">
          <h2 class="text-xs font-semibold tracking-[0.2em] text-neutral-600 uppercase">
            Description
          </h2>
          <div class="mt-2 text-sm leading-6 whitespace-pre-wrap">
            {displayValue(po.description)}
          </div>
        </td>
        <td style="vertical-align: top; border: 1px solid black; padding: 1rem;">
          <h2 class="text-xs font-semibold tracking-[0.2em] text-neutral-600 uppercase">
            Job / Client Context
          </h2>
          <div class="mt-2 space-y-2 text-sm">
            {#if trimmedOrEmpty(po.job_number)}
              <div>
                <div class="font-semibold">Job</div>
                <div>
                  {po.job_number}
                  {#if trimmedOrEmpty(po.job_description)}
                    - {po.job_description}
                  {/if}
                </div>
              </div>
            {/if}

            {#if trimmedOrEmpty(po.client_name)}
              <div>
                <div class="font-semibold">Client</div>
                <div>{po.client_name}</div>
              </div>
            {/if}

            {#if trimmedOrEmpty(po.category_name)}
              <div>
                <div class="font-semibold">Category</div>
                <div>{po.category_name}</div>
              </div>
            {/if}

            {#if !trimmedOrEmpty(po.job_number) && !trimmedOrEmpty(po.client_name) && !trimmedOrEmpty(po.category_name)}
              <div>None provided.</div>
            {/if}
          </div>
        </td>
      </tr>
    </tbody>
  </table>

  <!-- Scope of Services: fixed-width, with the spaces and line breaks the
  creator typed. Svelte 5 drops the template whitespace around the value, so
  pre-wrap shows only the text itself. -->
  {#if hasScopeOfServices}
    <div class="print-box p-4" style="border: 1px solid black; margin-top: 1rem;">
      <h2 class="text-xs font-semibold tracking-[0.2em] text-neutral-600 uppercase">
        Scope of Services
      </h2>
      <div class="mt-2 font-mono text-sm leading-6 break-words whitespace-pre-wrap">
        {po.scope_of_services}
      </div>
    </div>
  {/if}

  <!-- Billing Instructions -->
  <div class="p-4" style="border: 1px solid black; margin-top: 1rem;">
    <h2 class="text-xs font-semibold tracking-[0.2em] text-neutral-600 uppercase">
      Billing Instructions
    </h2>
    <table
      class="mt-3 text-sm"
      style="width: 100%; border-collapse: collapse; table-layout: fixed;"
    >
      <tbody>
        <tr>
          <td
            style="width: 33.333%; vertical-align: top; padding-right: 0.75rem; border-right: 1px solid #d4d4d4;"
          >
            <div class="font-semibold">Submit Invoices</div>
            <p class="mt-1 leading-5">
              <span class="font-semibold">accounting@tbte.ca</span>
            </p>
            <p class="mt-2 leading-5">
              TBT Engineering Limited<br /> 1918 Yonge Street<br /> Thunder Bay, ON P7E 6T9
            </p>
            <p class="mt-2 leading-5">T: 1-866-624-8378</p>
          </td>
          <td
            style="width: 33.333%; vertical-align: top; padding: 0 0.75rem; border-right: 1px solid #d4d4d4;"
          >
            <div class="font-semibold">Payment Details</div>
            <p class="mt-1 leading-5">
              Include available payment options with your invoice, such as mailing address or
              banking information.
            </p>
            <p class="mt-2 leading-5">TBTE can issue payment by credit card, cheque, or EFT.</p>
          </td>
          <td style="width: 33.333%; vertical-align: top; padding-left: 0.75rem;">
            <div class="font-semibold">PO Requirements</div>
            <p class="mt-1 leading-5">
              Include PO
              <span class="font-semibold">{displayValue(po.po_number, "number")}</span>
              on each invoice. Invoices received without POs will be declined.
            </p>
            <p class="mt-2 leading-5">
              {#if showAmount}
                Supply goods or services only within the authorized amount and terms shown on this
                PO.
              {:else}
                Supply goods or services only within the terms shown on this PO.
              {/if}
            </p>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</article>
