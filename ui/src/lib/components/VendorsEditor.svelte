<script lang="ts">
  import DSRequiredLegend from "$lib/components/DSRequiredLegend.svelte";
  import { pb } from "$lib/pocketbase";
  import DsTextInput from "$lib/components/DSTextInput.svelte";
  import DsSelector from "$lib/components/DSSelector.svelte";
  import DsActionButton from "./DSActionButton.svelte";
  import { goto } from "$app/navigation";
  import { resolve } from "$app/paths";
  import type { VendorsPageData } from "$lib/svelte-types";
  import { untrack } from "svelte";
  import { expensesEditingEnabled } from "$lib/stores/appConfig";
  import DsEditingDisabledBanner from "./DsEditingDisabledBanner.svelte";
  import { currencies } from "$lib/stores/currencies";
  import { shortDate } from "$lib/utilities";
  import type { CurrenciesResponse } from "$lib/pocketbase-types";

  currencies.init();

  let { data }: { data: VendorsPageData } = $props();

  let errors = $state({} as Record<string, { message: string; code?: string }>);
  let item = $state(untrack(() => data.item));

  // Who last changed the default currency and when. The server records them
  // on every change, from this editor or from the pin in the PO and expense
  // editors, and ignores what this form sends back for them. A backfilled
  // default has neither, so the line is hidden.
  const defaultCurrencyChange = $derived.by(() => {
    const changed = (data.item.default_currency_set ?? "").trim();
    if (!data.editing || changed === "") return "";
    const name = (data.default_currency_set_by_name ?? "").trim();
    const date = shortDate(changed, true);
    return name === "" ? `Last changed on ${date}.` : `Last changed by ${name} on ${date}.`;
  });

  async function save(event: Event) {
    event.preventDefault();

    try {
      if (data?.editing && data?.id !== null) {
        await pb.collection("vendors").update(data.id, item);
      } else {
        await pb.collection("vendors").create(item);
      }
      errors = {};
      goto(resolve("/vendors/list"));
    } catch (error: unknown) {
      errors =
        (error as { data?: { data?: Record<string, { message: string; code?: string }> } }).data
          ?.data ?? {};
    }
  }
</script>

{#if !$expensesEditingEnabled}
  <DsEditingDisabledBanner
    message="Vendor editing is currently disabled during a system transition."
  />
{/if}

<form
  class="flex w-full flex-col items-center gap-2 p-2 max-lg:[&_button]:text-base max-lg:[&_input]:text-base max-lg:[&_label]:text-base max-lg:[&_select]:text-base max-lg:[&_textarea]:text-base"
  enctype="multipart/form-data"
  onsubmit={save}
>
  <h1 class="w-full text-xl font-bold text-neutral-800">
    {#if data.editing}
      {#if item.name}
        Editing {item.name}
      {:else}
        Editing Vendor
      {/if}
    {:else}
      Create Vendor
    {/if}
  </h1>

  <div class="w-full">
    <DSRequiredLegend />
  </div>

  <DsTextInput bind:value={item.name as string} {errors} fieldName="name" uiName="Name" required />

  <DsTextInput bind:value={item.alias as string} {errors} fieldName="alias" uiName="Alias" />

  <DsSelector
    bind:value={item.status as string}
    items={[
      { id: "Active", name: "Active" },
      { id: "Inactive", name: "Inactive" },
    ]}
    {errors}
    fieldName="status"
    uiName="Status"
  >
    {#snippet optionTemplate(item)}
      {item.name}
    {/snippet}
  </DsSelector>

  <DsSelector
    bind:value={item.default_currency as string}
    items={$currencies.items}
    {errors}
    fieldName="default_currency"
    uiName="Default Currency"
    clear={true}
    helperText={defaultCurrencyChange}
  >
    {#snippet optionTemplate(currency: CurrenciesResponse)}
      {currency.code}
    {/snippet}
  </DsSelector>

  <div class="flex w-full flex-col gap-2 {errors.global !== undefined ? 'bg-red-200' : ''}">
    <span class="flex w-full gap-2">
      <DsActionButton type="submit">Save</DsActionButton>
      <DsActionButton action="/vendors/list">Cancel</DsActionButton>
    </span>
    {#if errors.global !== undefined}
      <span class="text-red-600">{errors.global.message}</span>
    {/if}
  </div>
</form>
