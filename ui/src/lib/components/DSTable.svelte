<script lang="ts" module>
  export interface DSTableColumn<T> {
    id: string;
    label: string;
    // The row's name. It is a row header and stays in view while the other
    // columns scroll sideways.
    rowHeader?: boolean;
    // Right aligned, tabular figures and no wrapping, for amounts.
    numeric?: boolean;
    // At least 10rem wide, for a list of chips or a long label.
    wide?: boolean;
    // A cell that holds no real value, such as $0.00, shows in muted grey.
    muted?: (row: T) => boolean;
    // The order of the first click. Defaults to ascending; amounts usually
    // start largest first.
    firstSort?: "ascending" | "descending";
    // False for a column that the table is not sorted by, such as actions.
    sortable?: boolean;
  }
</script>

<script lang="ts" generics="T">
  import type { Snippet } from "svelte";

  // A titled table of records with sortable columns and striped rows, such as
  // PO Approvers. The caller owns the order: it sorts rows by sortColumn and
  // ascending, which this table changes when a header is selected.
  let {
    title,
    titleExtra,
    label,
    caption,
    columns,
    rows,
    key,
    cell,
    sortColumn = $bindable(),
    ascending = $bindable(true),
    emptyMessage,
  }: {
    title: string;
    // The right side of the title bar: a note and the page help.
    titleExtra?: Snippet;
    // The accessible name of the scrolling region.
    label: string;
    // Read by screen readers only.
    caption: string;
    columns: DSTableColumn<T>[];
    rows: T[];
    key: (row: T) => string;
    cell: Snippet<[T, DSTableColumn<T>]>;
    sortColumn: string;
    ascending?: boolean;
    // Shown in place of the table when rows is empty.
    emptyMessage: string;
  } = $props();

  function sort(column: DSTableColumn<T>) {
    ascending =
      column.id === sortColumn ? !ascending : (column.firstSort ?? "ascending") === "ascending";
    sortColumn = column.id;
  }

  function ariaSort(column: DSTableColumn<T>) {
    if (column.id !== sortColumn) return "none";
    return ascending ? "ascending" : "descending";
  }

  function headerClass(column: DSTableColumn<T>) {
    if (column.rowHeader) return "sticky left-0 z-10 min-w-40 bg-neutral-100 px-3 py-3 text-left";
    if (column.numeric) return "px-3 py-3 text-right";
    return `${column.wide ? "min-w-40 " : ""}px-3 py-3 text-left`;
  }
</script>

<div
  class="flex flex-wrap items-center justify-between gap-x-3 border-b border-blue-300 bg-blue-200 px-2 text-neutral-700"
>
  <h1>{title}</h1>
  {#if titleExtra}
    <div class="flex items-center gap-2 text-sm">{@render titleExtra()}</div>
  {/if}
</div>

{#if rows.length === 0}
  <p class="p-4 text-neutral-600">{emptyMessage}</p>
{:else}
  <!-- svelte-ignore a11y_no_noninteractive_tabindex (Keyboard users need to focus this region to scroll the table.) -->
  <div class="overflow-x-auto" role="region" aria-label={label} tabindex="0">
    <table class="w-full text-sm">
      <caption class="sr-only">{caption}</caption>
      <thead class="bg-neutral-100">
        <tr>
          {#each columns as column (column.id)}
            {#if column.sortable === false}
              <th scope="col" class={headerClass(column)}>{column.label}</th>
            {:else}
              <th scope="col" class={headerClass(column)} aria-sort={ariaSort(column)}>
                <button
                  type="button"
                  onclick={() => sort(column)}
                  class={column.rowHeader ? "whitespace-nowrap hover:underline" : "hover:underline"}
                  >{column.label}
                  {column.id === sortColumn ? (ascending ? "↑" : "↓") : ""}</button
                >
              </th>
            {/if}
          {/each}
        </tr>
      </thead>
      <tbody>
        {#each rows as row (key(row))}
          <tr class="odd:bg-neutral-200 even:bg-neutral-100">
            {#each columns as column (column.id)}
              {#if column.rowHeader}
                <th
                  scope="row"
                  class="sticky left-0 z-10 max-w-52 min-w-40 bg-inherit px-3 py-3 text-left font-semibold"
                  >{@render cell(row, column)}</th
                >
              {:else}
                <td
                  class="px-3 py-3"
                  class:text-right={column.numeric}
                  class:whitespace-nowrap={column.numeric}
                  class:tabular-nums={column.numeric}
                  class:text-neutral-600={column.muted?.(row)}>{@render cell(row, column)}</td
                >
              {/if}
            {/each}
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
{/if}
