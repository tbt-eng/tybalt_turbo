<script lang="ts">
  import Icon from "@iconify/svelte";
  import DSActionButton from "$lib/components/DSActionButton.svelte";
  import DSHelp from "$lib/components/DSHelp.svelte";
  import DsTextInput from "$lib/components/DSTextInput.svelte";
  import { formatCurrencyAmount } from "$lib/utilities";
  import {
    fromCents,
    regimeFields,
    taxesAreDefault,
    taxFieldLabels,
    toCents,
    type TaxCents,
    type TaxField,
    type TaxRegime,
  } from "$lib/expenseTaxes";

  // The taxes in an expense's total, under the Total field (issue 153, section
  // 7). While Turbo's amounts stand they are one line of text. The amounts open
  // as a row that reads subtotal + taxes = total when the user must enter one
  // (PST), has corrected one, asks to change them, or they don't add up.
  let {
    regime,
    amounts,
    totalCents,
    currencyCode,
    problems,
    onamount,
  }: {
    regime: TaxRegime | "";
    amounts: Record<TaxField, number | string>;
    totalCents: number;
    currencyCode: string;
    // What doesn't add up, keyed by field, from taxProblems.
    problems: Partial<Record<TaxField | "tax_regime", string>>;
    onamount: (field: TaxField, value: number | string) => void;
  } = $props();

  // Set when the user asks for the row or types in it, so it stays open.
  let opened = $state(false);

  const fields = $derived(regime === "" ? [] : regimeFields(regime));
  const taxFields = $derived(fields.filter((field) => field !== "subtotal"));
  const cents = $derived.by<TaxCents>(() => {
    const result = { subtotal: 0, hst: 0, gst: 0, pst: 0 };
    for (const field of fields) result[field] = toCents(amounts[field]);
    return result;
  });
  const messages = $derived([
    ...new Set(fields.map((field) => problems[field]).filter((message) => !!message)),
  ]);
  const open = $derived(
    taxFields.length > 0 &&
      (opened ||
        regime === "GST_PST" ||
        messages.length > 0 ||
        (regime !== "" && !taxesAreDefault(regime, totalCents, cents))),
  );
  const money = (value: number) => formatCurrencyAmount(fromCents(value), currencyCode);
  const hint = $derived(
    regime === "GST_PST"
      ? "Enter the PST from the receipt, or leave it at 0 for GST only. For PST only, set GST/TPS to 0."
      : "HST is 13/113 of the total. Correct it if the receipt differs.",
  );

  function change(field: TaxField, value: number | string) {
    opened = true;
    onamount(field, value);
  }
</script>

{#if regime !== ""}
  {#if open}
    <div class="flex flex-wrap items-end gap-2">
      {#each fields as field, index (field)}
        {#if index > 0}<span class="pb-1 text-neutral-500" aria-hidden="true">+</span>{/if}
        <div class="min-w-24 flex-1">
          <DsTextInput
            bind:value={() => amounts[field], (value) => change(field, value)}
            errors={{}}
            fieldName={field}
            uiName={taxFieldLabels[field]}
            type="number"
            step={0.01}
            placeholder="0.00"
            stacked
          />
        </div>
      {/each}
      <span class="pb-1 text-neutral-500" aria-hidden="true">=</span>
      <div class="flex flex-col gap-1">
        <span class="text-sm font-semibold">Total</span>
        <span class="py-1">{money(totalCents)}</span>
      </div>
    </div>
    <div class="flex items-start justify-between gap-2 text-sm">
      {#if messages.length > 0}
        <span class="text-red-600" role="alert">{messages.join(" ")}</span>
      {:else}
        <span class="flex items-center gap-1 text-neutral-600">
          <Icon icon="mdi:check" width="16px" class="shrink-0 text-green-700" />
          The amounts add up. {hint}
        </span>
      {/if}
      <DSHelp doc="expense-taxes#correct-the-amounts" iconOnly />
    </div>
  {:else}
    <div class="flex flex-wrap items-center justify-between gap-2 text-sm">
      {#if taxFields.length === 0}
        <span class="text-neutral-600">No Canadian tax in this total.</span>
      {:else if totalCents <= 0}
        <span class="text-neutral-600">Turbo works out the HST from the total.</span>
      {:else}
        <span class="text-neutral-600">
          Includes {taxFields
            .map((field) => `${taxFieldLabels[field]} ${money(cents[field])}`)
            .join(" and ")} · subtotal {money(cents.subtotal)}
        </span>
      {/if}
      <span class="flex items-center gap-2">
        {#if taxFields.length > 0 && totalCents > 0}
          <DSActionButton variant="plain" action={() => (opened = true)}>
            Change taxes
          </DSActionButton>
        {/if}
        <DSHelp doc="expense-taxes#tax-regimes" iconOnly />
      </span>
    </div>
  {/if}
{/if}
