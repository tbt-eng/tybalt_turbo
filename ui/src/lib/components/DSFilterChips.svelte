<script lang="ts" module>
  export type FilterChipOption = { id: string; label: string; count: number };
</script>

<script lang="ts">
  import Icon from "@iconify/svelte";
  import DSActionButton from "./DSActionButton.svelte";

  // A row of toggle chips that narrows a list to some kinds of item. Nothing
  // selected means no filter: every item shows. Selecting a chip adds its
  // kind; selecting it again removes it. Clear shows while any chip is
  // selected. Each chip shows its count, which the caller computes.
  let {
    options,
    selected = $bindable([]),
    label,
    hideEmpty = false,
    onchange,
  }: {
    options: FilterChipOption[];
    // The ids of the selected options, in the order of options.
    selected?: string[];
    // The accessible name of the group, such as "Payment type".
    label: string;
    // Hide an option whose count is 0, unless it is selected, so it can
    // still be unselected.
    hideEmpty?: boolean;
    // Called after the person changes the selection, not when the caller
    // sets selected. Use it to save the selection, such as in the URL.
    onchange?: (selected: string[]) => void;
  } = $props();

  const visible = $derived(
    options.filter((option) => !hideEmpty || option.count > 0 || selected.includes(option.id)),
  );

  function toggle(id: string) {
    const next = selected.includes(id)
      ? selected.filter((selectedId) => selectedId !== id)
      : options
          .filter((option) => option.id === id || selected.includes(option.id))
          .map((option) => option.id);
    selected = next;
    onchange?.(next);
  }

  function clear() {
    selected = [];
    onchange?.([]);
  }
</script>

<div role="group" aria-label={label} class="flex flex-wrap items-center gap-1">
  {#each visible as option (option.id)}
    {@const pressed = selected.includes(option.id)}
    <button
      type="button"
      aria-pressed={pressed}
      onclick={() => toggle(option.id)}
      class="inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-sm {pressed
        ? 'border-blue-500 bg-blue-500 text-white hover:bg-blue-600'
        : 'border-neutral-300 bg-white text-neutral-700 hover:bg-neutral-100'}"
    >
      {#if pressed}
        <Icon icon="mdi:check" width="14px" aria-hidden="true" />
      {/if}
      <span>{option.label}</span>
      <span class="tabular-nums {pressed ? 'text-blue-100' : 'text-neutral-500'}"
        >{option.count}</span
      >
    </button>
  {/each}
  {#if selected.length > 0}
    <DSActionButton variant="plain" action={clear}>Clear</DSActionButton>
  {/if}
</div>
