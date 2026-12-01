<script lang="ts" generics="T">
  /*
  Pick several records from a search index. Each chosen record is a chip with
  a remove button, and one search box under the chips adds more. The caller
  owns the list: `ids` are the chosen ids, `add` and `remove` change them.
  */
  import type { Snippet } from "svelte";
  import type MiniSearch from "minisearch";
  import type { SearchResult } from "minisearch";
  import DsActionButton from "./DSActionButton.svelte";
  import DsAutoComplete from "./DSAutoComplete.svelte";
  import DsLabel, { type LabelColor } from "./DsLabel.svelte";

  let {
    ids,
    index,
    label,
    add,
    remove,
    errors,
    fieldName,
    uiName,
    removeTitle = "Remove",
    filter,
    disabled = false,
    color = "purple",
  }: {
    ids: string[];
    index: MiniSearch<T>;
    // How one record reads, in its chip and in the search results.
    label: Snippet<[SearchResult]>;
    add: (id: string) => void;
    remove: (id: string) => void;
    errors: Record<string, { message: string }>;
    fieldName: string;
    // The label of the search box, such as "Add division".
    uiName: string;
    removeTitle?: string;
    // Limits what the search offers; a chosen record is shown either way.
    filter?: (item: T) => boolean;
    disabled?: boolean;
    color?: LabelColor;
  } = $props();

  let search = $state("");
  const chosen = $derived(ids.filter((id) => id !== ""));

  // A record the index does not hold still gets a chip, showing what is known.
  function record(id: string): SearchResult {
    const stored = index.has(id) ? index.getStoredFields(id) : undefined;
    return { ...(stored ?? {}), id } as SearchResult;
  }
</script>

<div class="flex w-full flex-col gap-2">
  {#if chosen.length > 0}
    <div class="flex flex-wrap gap-2">
      {#each chosen as id (id)}
        <DsLabel {color}>
          {@render label(record(id))}
          {#if !disabled}
            <DsActionButton
              transparentBackground={true}
              icon="feather:x"
              title={removeTitle}
              color="red"
              action={() => remove(id)}
            />
          {/if}
        </DsLabel>
      {/each}
    </div>
  {/if}
  <DsAutoComplete
    bind:value={search}
    {index}
    {errors}
    {fieldName}
    {uiName}
    {filter}
    {disabled}
    excludeIds={chosen}
    multi={true}
    choose={(id) => add(id.toString())}
    resultTemplate={label}
  />
</div>
