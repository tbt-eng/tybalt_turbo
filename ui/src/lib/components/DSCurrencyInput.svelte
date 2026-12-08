<script module>
  let idCounter = $state(0);
</script>

<script lang="ts">
  import Icon from "@iconify/svelte";
  import type { Snippet } from "svelte";
  import type { CurrenciesResponse } from "$lib/pocketbase-types";
  import {
    currencyIconHref,
    formatCurrencyEquivalent,
    normalizeCurrencyCode,
  } from "$lib/utilities";
  import DSRequiredMark from "./DSRequiredMark.svelte";

  const thisId = idCounter;
  // eslint-disable-next-line no-useless-assignment -- the next instance reads it
  idCounter += 1;

  let {
    amount = $bindable(),
    currency = $bindable(),
    items = [] as CurrenciesResponse[],
    errors = {} as Record<string, { message: string }>,
    amountFieldName = "total",
    currencyFieldName = "currency",
    uiName = "Total",
    amountStep = 0.01,
    amountMin = 0,
    disabledAmount = false,
    disabledCurrency = false,
    helperText = "",
    homeEquivalent,
    rate,
    rateDate,
    displayCode = "",
    displaySymbol = "",
    required = false,
    warning = "",
    trailing,
    oncurrencychange,
  }: {
    amount: number | string;
    currency: string;
    items?: CurrenciesResponse[];
    errors?: Record<string, { message: string }>;
    amountFieldName?: string;
    currencyFieldName?: string;
    uiName?: string;
    amountStep?: number;
    amountMin?: number;
    disabledAmount?: boolean;
    disabledCurrency?: boolean;
    helperText?: string;
    homeEquivalent?: number | null;
    rate?: number | null;
    rateDate?: string | null;
    displayCode?: string;
    displaySymbol?: string;
    // A red asterisk after the label; the server still validates.
    required?: boolean;
    // An amber note under the field. It never blocks a save.
    warning?: string;
    // Controls after the field on its row, such as a DSDefaultPin.
    trailing?: Snippet<[]>;
    // Called when the user picks a currency by hand, not when a bound value
    // changes it.
    oncurrencychange?: (currency: string) => void;
  } = $props();

  const selectedCurrency = $derived.by(
    () =>
      items.find((item) => item.id === currency) ??
      items.find((item) => item.code === normalizeCurrencyCode(currency)),
  );
  const selectCurrencyValue = $derived.by(() =>
    items.length === 0 ? currency : (selectedCurrency?.id ?? currency),
  );
  const previewCode = $derived.by(
    () =>
      selectedCurrency?.code ??
      (displayCode.trim() !== "" ? displayCode : normalizeCurrencyCode(currency)),
  );
  const previewSymbol = $derived.by(
    () => selectedCurrency?.symbol ?? (displaySymbol.trim() !== "" ? displaySymbol : previewCode),
  );
  const previewEquivalent = $derived.by(() =>
    homeEquivalent !== undefined && homeEquivalent !== null
      ? formatCurrencyEquivalent(homeEquivalent, rate, rateDate)
      : "",
  );
  const shouldShowCurrencyInfo = $derived.by(() => normalizeCurrencyCode(previewCode) !== "CAD");

  const hasError = $derived(
    errors[amountFieldName] !== undefined || errors[currencyFieldName] !== undefined,
  );

  const currencyInfoId = `currency-input-info-${thisId}`;
  let showCurrencyInfo = $state(false);

  $effect(() => {
    if (!shouldShowCurrencyInfo && showCurrencyInfo) {
      showCurrencyInfo = false;
    }
  });
</script>

<div class="flex w-full flex-col gap-2 {hasError ? 'bg-red-200' : ''}">
  <div class="flex items-center gap-1">
    <label for={`currency-input-${thisId}`}
      >{uiName}{#if required}<DSRequiredMark />{/if}</label
    >
    {#if shouldShowCurrencyInfo}
      <div class="relative">
        <button
          type="button"
          class="inline-flex items-center text-slate-500 transition-colors hover:text-slate-700"
          aria-label={`Foreign currency guidance for ${uiName}`}
          aria-controls={currencyInfoId}
          aria-expanded={showCurrencyInfo}
          aria-haspopup="dialog"
          onclick={() => (showCurrencyInfo = !showCurrencyInfo)}
        >
          <Icon icon="mdi:information-outline" width="15px" />
        </button>

        {#if showCurrencyInfo}
          <div
            id={currencyInfoId}
            class="absolute top-full left-0 z-20 mt-2 w-80 max-w-[calc(100vw-2rem)] rounded-md border border-sky-200 bg-sky-50 p-3 text-sm text-slate-700 shadow-lg"
            role="dialog"
            aria-label="Foreign currency guidance"
          >
            <p class="font-semibold text-slate-800">Foreign currency basics</p>
            <ul class="mt-2 list-disc space-y-1 pl-4">
              <li>
                Enter the original amount in the currency shown on the quote, receipt, or invoice.
              </li>
              <li>
                Purchase orders can be issued in a foreign currency when the vendor is billing that
                way.
              </li>
              <li>PO approvals are based on the CAD equivalent, not only the foreign amount.</li>
              <li>
                Expenses can be submitted in a foreign currency, but settlement and reimbursement
                must be finalized in CAD.
              </li>
              <li>
                Corporate Credit Card and On Account expenses are settled to CAD by payables admins.
              </li>
              <li>
                Expense payment types must be settled to CAD by the person who created the expense
                before submission.
              </li>
              <li>
                The CAD equivalent shown here is indicative. Final card or bank settlement can
                change with rate timing or fees.
              </li>
              <li>
                Keep support that shows both the foreign amount and the settled CAD amount for
                reconciliation.
              </li>
            </ul>
          </div>
        {/if}
      </div>
    {/if}
  </div>
  <!-- The row wraps, so on a narrow screen trailing content drops below the
  amount instead of squeezing it. -->
  <div class="flex flex-wrap items-center gap-1">
    <div
      class="flex min-w-48 flex-1 items-center overflow-hidden rounded border border-neutral-300 bg-white focus-within:ring-2 focus-within:ring-blue-500"
    >
      <!-- Currency selector (left) -->
      {#if selectedCurrency?.icon}
        <img
          src={currencyIconHref(selectedCurrency.id, selectedCurrency.icon)}
          alt={`${previewCode} icon`}
          class="ml-1 h-6 w-6 rounded-full border border-neutral-200 object-cover"
        />
      {/if}
      <select
        name={currencyFieldName}
        value={selectCurrencyValue}
        onchange={(event) => {
          currency = (event.currentTarget as HTMLSelectElement).value;
          oncurrencychange?.(currency);
        }}
        class="border-none bg-transparent py-1 pr-1 pl-2 text-sm font-semibold focus:outline-none disabled:cursor-not-allowed disabled:opacity-60"
        disabled={disabledCurrency}
      >
        {#if items.length === 0}
          <option value={currency}>{previewCode}</option>
        {:else}
          {#each items as item (item.id)}
            <option value={item.id}>{item.code}</option>
          {/each}
        {/if}
      </select>

      <!-- Divider -->
      <span class="h-5 w-px bg-neutral-300"></span>

      <!-- Amount input (center) -->
      <input
        id={`currency-input-${thisId}`}
        name={amountFieldName}
        type="number"
        bind:value={amount}
        min={amountMin}
        step={amountStep}
        aria-required={required || undefined}
        class="min-w-0 flex-1 border-none bg-transparent px-2 py-1 focus:outline-none disabled:cursor-not-allowed disabled:opacity-60"
        disabled={disabledAmount}
      />

      <!-- Symbol badge (right) -->
      <span class="border-l border-neutral-300 bg-neutral-100 px-2 py-1 text-sm text-neutral-600">
        {previewSymbol}
      </span>
    </div>
    {#if trailing !== undefined}
      {@render trailing()}
    {/if}
  </div>

  {#if errors[amountFieldName]}
    <span class="text-sm text-red-600">{errors[amountFieldName].message}</span>
  {/if}
  {#if errors[currencyFieldName]}
    <span class="text-sm text-red-600">{errors[currencyFieldName].message}</span>
  {/if}
  {#if warning}
    <span class="flex items-start gap-1 text-sm text-amber-800" role="note">
      <Icon icon="mdi:alert-outline" width="16px" class="mt-0.5 shrink-0" />
      {warning}
    </span>
  {/if}

  {#if helperText || previewEquivalent}
    <div class="text-sm text-neutral-600">
      {#if helperText}
        <div>{helperText}</div>
      {/if}
      {#if previewEquivalent}
        <div>CAD equivalent: {previewEquivalent}</div>
      {/if}
    </div>
  {/if}

  {#if shouldShowCurrencyInfo && showCurrencyInfo}
    <button
      type="button"
      class="fixed inset-0 z-10 cursor-default"
      aria-label="Close foreign currency guidance"
      onclick={() => (showCurrencyInfo = false)}
    ></button>
  {/if}
</div>
