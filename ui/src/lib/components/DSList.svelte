<script lang="ts" generics="T extends { id: string; expand?: unknown }">
  // TODO: a better type parameter for BaseSystemFields than any?
  import type { Snippet } from "svelte";
  import { groupBy } from "lodash";
  import DSInListHeader from "./DSInListHeader.svelte";
  let {
    items,
    search = false,
    searchTerm = $bindable(""),
    searchText,
    searchFn,
    searchPlaceholder = "search...",
    pagination = false,
    page = $bindable(1),
    perPage = $bindable(20),
    pageSizes = [10, 20, 50],
    onStateChange,
    emptyMessage,
    highlightId,
    inListHeader,
    groupHeader,
    groupField, // if groupField is set, group the items by this field
    groupSort, // optional sorting order for group keys: 'ASC' | 'DESC'
    groupFooter,
    processorFn,
    stripeKey,
    anchor,
    headline,
    byline,
    line1,
    line2,
    line3,
    actions,
    searchBarExtra,
    filters,
    empty,
    inListHeaderExtra,
  }: {
    items: T[];
    search?: boolean;
    searchTerm?: string;
    searchText?: (item: T) => string;
    // Replaces the default match (the term anywhere in the item's text). It
    // gets every item and the term, and returns the matches in display order.
    searchFn?: (items: T[], term: string) => T[];
    searchPlaceholder?: string;
    pagination?: boolean;
    page?: number;
    perPage?: number;
    // The sizes the Rows menu offers. One size fixes the page size and hides
    // the menu.
    pageSizes?: number[];
    onStateChange?: (state: { searchTerm: string; page: number; perPage: number }) => void;
    // Shown when nothing matches, grouped or not. Paginated lists fall back to
    // a default; other lists show nothing unless given a message.
    emptyMessage?: string;
    highlightId?: string;
    inListHeader?: string;
    groupHeader?: Snippet<[string]>;
    groupField?: string;
    groupSort?: "ASC" | "DESC";
    groupFooter?: Snippet<[string, T[]]>; // New group footer snippet that receives the group key and group items
    processorFn?: Function;
    anchor?: Snippet<[T]>;
    headline: Snippet<[T]>;
    byline?: Snippet<[T]>;
    line1?: Snippet<[T]>;
    line2?: Snippet<[T]>;
    line3?: Snippet<[T]>;
    actions?: Snippet<[T]>;
    stripeKey?: (item: T) => string;
    searchBarExtra?: Snippet;
    // A full-width line under the search box and searchBarExtra, for filter
    // controls such as DSFilterChips. Shown only with the search bar.
    filters?: Snippet;
    // Shown in place of emptyMessage when nothing matches, for a message
    // that needs a control, such as one that clears a filter.
    empty?: Snippet;
    // Sits at the far right of the inListHeader row. Use it for page help on a
    // list that has no search bar.
    inListHeaderExtra?: Snippet;
  } = $props();

  function searchString(item: T) {
    if (item === undefined || item === null) {
      return "";
    }
    if (searchText) return searchText(item).toLowerCase();
    const fields = [] as string[];
    if (item.expand !== undefined) {
      // if the item has an expand property, get all the keys from the expand
      // property, and then for each key, get Object.values(item.expand[key])
      // and add that to the fields array
      const _ex = item.expand as Record<string, Record<string, any>>;
      if (_ex !== undefined) {
        const expandKeys = Object.keys(_ex);
        expandKeys.forEach((key) => {
          if (_ex[key] !== undefined && _ex[key] !== null) {
            const y = _ex[key];
            const vals = Object.values(y).filter((v) => v !== undefined && v !== null);
            fields.push(...vals);
          }
        });
      }
    }
    // get all the values from the item object and add them to the fields array
    const { expand, ...rest } = item;
    const vals = Object.values(rest)
      .filter((v) => v !== undefined && v !== null)
      .map((v) => v.toString());
    fields.push(...vals);

    return fields.join(",").toLowerCase();
  }

  function matching() {
    // shallow copy https://github.com/vuejs/vuefire/issues/244
    if (searchFn) return searchFn(items.slice(), searchTerm);
    return items.slice().filter((p) => searchString(p).indexOf(searchTerm.toLowerCase()) >= 0);
  }
  const processedItems = $derived.by(() => {
    if (processorFn !== undefined && typeof processorFn === "function") {
      return processorFn(items.slice());
    }
    if (groupField !== undefined) return groupBy(matching(), groupField);
    return matching();
  });

  // Pagination is opt-in and applies after filtering the complete flat list.
  const canPaginate = $derived(pagination && groupField === undefined && processorFn === undefined);
  const safePerPage = $derived(
    pageSizes.includes(perPage) ? perPage : pageSizes.includes(20) ? 20 : pageSizes[0],
  );
  // A list that fits on the smallest page needs no page controls.
  const showPageControls = $derived(canPaginate && processedItems.length > Math.min(...pageSizes));
  const totalPages = $derived(
    canPaginate ? Math.max(1, Math.ceil(processedItems.length / safePerPage)) : 1,
  );
  const activePage = $derived(
    Math.min(Math.max(1, Number.isSafeInteger(page) ? page : 1), totalPages),
  );
  const visibleItems = $derived(
    canPaginate
      ? processedItems.slice((activePage - 1) * safePerPage, activePage * safePerPage)
      : processedItems,
  );
  function changeList(nextPage = 1) {
    page = nextPage;
    onStateChange?.({ searchTerm, page, perPage: safePerPage });
  }

  // groupKeys
  // Computes the ordered list of group headers to render when `groupField` is set.
  //
  // Behavior:
  // - If `groupSort` is undefined, preserve the natural key enumeration order
  //   from `Object.keys(processedItems)`, which corresponds to insertion order
  //   of the first occurrence of each group produced by lodash `groupBy`.
  // - If `groupSort` is provided ('ASC' | 'DESC'), sort group keys using a
  //   numeric-aware comparator:
  //     * If both keys can be parsed as finite numbers, compare numerically
  //       (e.g., "2" < "10").
  //     * Otherwise, fall back to case-insensitive `localeCompare` with
  //       `{ numeric: true }` so mixed strings like "A2" < "A10" sort as
  //       expected.
  //   The final order is reversed when `groupSort === 'DESC'`.
  //
  // Notes:
  // - Group keys originate from `groupBy(filteredItems, groupField)` and are
  //   strings; the comparator handles numeric-like strings gracefully.
  // - This only affects the order of group headers. The items within each
  //   group retain their original order from the input collection.
  const groupKeys = $derived.by(() => {
    if (groupField === undefined) return [] as string[];
    const keys = Object.keys(processedItems as Record<string, T[]>);
    if (groupSort === undefined) return keys;
    const cmp = (a: string, b: string) => {
      const an = Number(a);
      const bn = Number(b);
      if (!Number.isNaN(an) && !Number.isNaN(bn)) return an - bn;
      return a.localeCompare(b, undefined, { numeric: true, sensitivity: "base" });
    };
    const sorted = keys.slice().sort(cmp);
    return groupSort === "DESC" ? sorted.reverse() : sorted;
  });

  // When stripeKey is provided, compute a map of item.id -> background class
  // based on the key's position among unique keys (not run order), so items
  // with the same key always share a color even if they aren't contiguous.
  const stripeMap = $derived.by(() => {
    if (!stripeKey) return null;
    const map = new Map<string, string>();

    const applyStripe = (list: T[]) => {
      // Build ordered set of unique keys (preserving first-occurrence order)
      const uniqueKeys: string[] = [];
      const seen = new Set<string>();
      for (const item of list) {
        const key = stripeKey(item);
        if (!seen.has(key)) {
          seen.add(key);
          uniqueKeys.push(key);
        }
      }
      // Assign color by key position
      const keyIndex = new Map(uniqueKeys.map((k, i) => [k, i]));
      for (const item of list) {
        const idx = keyIndex.get(stripeKey(item))!;
        map.set(item.id, idx % 2 === 0 ? "bg-neutral-100" : "bg-neutral-200");
      }
    };

    if (groupField !== undefined) {
      for (const group of groupKeys) {
        applyStripe((processedItems as Record<string, T[]>)[group]);
      }
    } else {
      applyStripe(processedItems as T[]);
    }
    return map;
  });
</script>

<ul
  class="grid grid-cols-[auto_minmax(0,1fr)_auto] {stripeMap
    ? ''
    : '[&>li:not(.inlistheader):nth-child(even)]:bg-neutral-100 [&>li:not(.inlistheader):nth-child(odd)]:bg-neutral-200'}"
>
  {#if search && processorFn === undefined}
    <li
      data-listbar
      class="col-span-3 flex items-center gap-x-2 p-2 max-[639px]:flex-wrap max-[639px]:gap-2"
      class:flex-wrap={filters !== undefined}
      class:gap-y-2={filters !== undefined}
      class:bg-neutral-200={!!stripeMap}
    >
      <input
        type="search"
        aria-label={searchPlaceholder}
        placeholder={searchPlaceholder}
        bind:value={searchTerm}
        oninput={(event) => {
          searchTerm = event.currentTarget.value;
          changeList();
        }}
        class="flex-1 rounded-sm border border-neutral-300 px-1 py-1 text-base max-[639px]:basis-full max-[639px]:px-2 max-[639px]:py-2 max-[639px]:text-lg"
      />
      {#if groupField === undefined}
        <span>{processedItems.length} items</span>
      {:else}
        <span>
          <!-- when grouping, get the sum of the length of the lists for every key in processed items -->
          {Object.keys(processedItems).reduce((acc, key) => acc + processedItems[key].length, 0)} items
        </span>
      {/if}
      {#if searchBarExtra}
        {@render searchBarExtra()}
      {/if}
      {#if filters}
        <div class="basis-full">{@render filters()}</div>
      {/if}
    </li>
  {/if}
  {#if inListHeader !== undefined}
    <DSInListHeader value={inListHeader} extra={inListHeaderExtra} />
  {/if}

  {#snippet itemList(_processedItems: T[])}
    {#each _processedItems as item}
      <li
        class="contents"
        class:bg-neutral-100={stripeMap?.get(item.id) === "bg-neutral-100"}
        class:bg-neutral-200={stripeMap?.get(item.id) === "bg-neutral-200"}
      >
        <div
          data-highlighted={item.id === highlightId ? "true" : undefined}
          class="col-span-3 grid grid-cols-subgrid items-center {item.id === highlightId
            ? 'bg-green-100'
            : 'bg-inherit'}"
        >
          {#if anchor !== undefined}
            <div class="flex min-w-24 items-center justify-center p-2">
              {@render anchor(item)}
            </div>
          {:else}
            <div class="w-4"></div>
          {/if}
          <div class="flex min-w-0 flex-col py-2 break-words">
            <div class="headline_wrapper flex flex-wrap items-center gap-2">
              <span class="font-bold">{@render headline(item)}</span>
              {#if byline !== undefined}
                <span class="byline">{@render byline(item)}</span>
              {/if}
            </div>
            {#if line1 !== undefined}
              <div class="firstline">{@render line1(item)}</div>
            {/if}
            {#if line2 !== undefined}
              <div class="secondline">{@render line2(item)}</div>
            {/if}
            {#if line3 !== undefined}
              <div class="thirdline">{@render line3(item)}</div>
            {/if}
          </div>
          {#if actions !== undefined}
            <div class="flex items-center gap-1 p-2">{@render actions(item)}</div>
          {/if}
        </div>
      </li>
    {/each}
  {/snippet}

  {#snippet emptyRow()}
    <li class="col-span-3 p-3 text-neutral-600">
      {#if empty}
        {@render empty()}
      {:else}
        {emptyMessage ?? "No matching items."}
      {/if}
    </li>
  {/snippet}

  {#if groupField !== undefined}
    {#each groupKeys as group}
      {#if groupHeader !== undefined}
        <DSInListHeader value={group} snippet={groupHeader} />
      {:else}
        <DSInListHeader value={group} />
      {/if}
      {@render itemList(processedItems[group])}
      {#if groupFooter !== undefined}
        <li class="contents">
          <div
            class="col-span-3 grid grid-cols-subgrid items-center bg-inherit"
            class:!bg-neutral-200={!!stripeMap}
          >
            {@render groupFooter(group, processedItems[group])}
          </div>
        </li>
      {/if}
    {/each}
    {#if groupKeys.length === 0 && (emptyMessage !== undefined || empty !== undefined)}
      {@render emptyRow()}
    {/if}
  {:else}
    {@render itemList(visibleItems)}
    {#if processedItems.length === 0 && (canPaginate || emptyMessage !== undefined || empty !== undefined)}
      {@render emptyRow()}
    {/if}
  {/if}
</ul>
{#if showPageControls}
  <div class="flex flex-wrap items-center justify-between gap-2 bg-neutral-100 p-2">
    {#if pageSizes.length > 1}
      <label class="flex items-center gap-2">
        Rows
        <select
          aria-label={`${searchPlaceholder} rows per page`}
          class="rounded-sm border border-neutral-300 bg-white p-1"
          value={safePerPage}
          onchange={(event) => {
            perPage = Number(event.currentTarget.value);
            changeList();
          }}
        >
          {#each pageSizes as size}<option value={size}>{size}</option>{/each}
        </select>
      </label>
    {/if}
    <span>Page {activePage} / {totalPages}</span>
    <div class="flex gap-2">
      <button
        type="button"
        class="rounded-sm bg-neutral-200 px-2 py-1 hover:bg-neutral-300 disabled:opacity-40"
        disabled={activePage <= 1}
        onclick={() => changeList(activePage - 1)}>← Prev</button
      >
      <button
        type="button"
        class="rounded-sm bg-neutral-200 px-2 py-1 hover:bg-neutral-300 disabled:opacity-40"
        disabled={activePage >= totalPages}
        onclick={() => changeList(activePage + 1)}>Next →</button
      >
    </div>
  </div>
{/if}
