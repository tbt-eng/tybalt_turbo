<script lang="ts">
  import type { Snippet } from "svelte";
  import DSTextInput from "$lib/components/DSTextInput.svelte";
  import DsLabel from "$lib/components/DsLabel.svelte";
  import { validProjectLimit, wholeCAD } from "$lib/jobRequests";

  // A project approval limit on one line: the field, then the amount it holds
  // with commas, then any actions. Project Approvers and the admin profile
  // editor both edit the limit with it, so the two look and behave the same.
  // An empty field or one that is not a number gives null.
  let {
    value = $bindable(null),
    uiName,
    fieldName,
    errors = {},
    hideLabel = false,
    required = false,
    noLimit = false, // show "No limit set" while the field is empty
    actions,
  }: {
    value: number | null;
    uiName: string;
    fieldName: string;
    errors?: Record<string, { message: string }>;
    hideLabel?: boolean;
    required?: boolean;
    noLimit?: boolean;
    actions?: Snippet;
  } = $props();
</script>

<div class="flex items-center gap-2">
  <!-- A shown label needs room beside the digits. -->
  <div class="{hideLabel ? 'w-32' : 'w-80'} shrink-0">
    <DSTextInput
      type="number"
      min={1}
      step={1}
      {hideLabel}
      {uiName}
      {required}
      placeholder="e.g. 250000"
      {errors}
      {fieldName}
      bind:value={
        () => value ?? "",
        (next) => (value = typeof next === "number" && !Number.isNaN(next) ? next : null)
      }
    />
  </div>
  <span class="shrink-0" data-testid="limit-value">
    {#if value === null}
      {#if noLimit}<DsLabel tone="warning" size="sm">No limit set</DsLabel>{/if}
    {:else if validProjectLimit(value)}
      {wholeCAD(value)}
    {:else}
      Enter whole dollars, $1 or more.
    {/if}
  </span>
  {@render actions?.()}
</div>
