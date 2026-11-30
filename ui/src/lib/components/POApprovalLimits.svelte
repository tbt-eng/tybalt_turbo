<script lang="ts">
  import { onMount } from "svelte";
  import { pb } from "$lib/pocketbase";
  import type {
    POApprovalLimitField,
    POApprovalLimitsResponse,
    POApprovalLimitsRow,
  } from "$lib/poApprovalLimits";

  import DSActionButton from "$lib/components/DSActionButton.svelte";
  import DSHelp from "$lib/components/DSHelp.svelte";
  import DSTable, { type DSTableColumn } from "$lib/components/DSTable.svelte";

  let data = $state<POApprovalLimitsResponse | null>(null);
  let loading = $state(true);
  let loadError = $state("");
  let search = $state("");
  let division = $state("");
  // "name", "divisions" or a limit field.
  let sortColumn = $state("name");
  let ascending = $state(true);
  let controller: AbortController | undefined;

  const money = new Intl.NumberFormat("en-CA", { style: "currency", currency: "CAD" });

  async function load() {
    controller?.abort();
    const request = new AbortController();
    controller = request;
    loading = true;
    loadError = "";
    data = null;
    try {
      const response = await pb.send<POApprovalLimitsResponse>(
        "/api/purchase_orders/approval_limits",
        {
          method: "GET",
          signal: request.signal,
          requestKey: null,
        },
      );
      if (!request.signal.aborted) data = response;
    } catch (error) {
      if (!request.signal.aborted) {
        const status = (error as { status?: number }).status;
        loadError =
          status === 403 || status === 401
            ? "You do not have permission to view PO approval limits."
            : "Could not load PO approval limits. Try again.";
      }
    } finally {
      if (!request.signal.aborted) loading = false;
    }
  }

  onMount(() => {
    void load();
    return () => controller?.abort();
  });

  const divisionLabels = $derived(
    new Map(
      data?.divisions.map((d) => [d.id, `${d.code} — ${d.name}${d.active ? "" : " (inactive)"}`]) ??
        [],
    ),
  );
  const divisionCodes = $derived(new Map(data?.divisions.map((d) => [d.id, d.code]) ?? []));
  const rows = $derived.by(() => {
    const term = search.trim().toLocaleLowerCase();
    return (data?.items ?? [])
      .filter((row) => `${row.given_name} ${row.surname}`.toLocaleLowerCase().includes(term))
      .filter(
        (row) =>
          !division ||
          (row.configured && (row.divisions.length === 0 || row.divisions.includes(division))),
      )
      .sort((a, b) => {
        const names = `${a.surname} ${a.given_name}`.localeCompare(`${b.surname} ${b.given_name}`);
        if (sortColumn === "name") return ascending ? names : -names;
        // Keep missing settings last in both sort directions.
        if (a.configured !== b.configured) return a.configured ? -1 : 1;
        const comparison =
          sortColumn === "divisions"
            ? divisionSortLabel(a.divisions).localeCompare(divisionSortLabel(b.divisions))
            : a[sortColumn as POApprovalLimitField] - b[sortColumn as POApprovalLimitField];
        return (ascending ? comparison : -comparison) || names;
      });
  });

  function divisionSortLabel(ids: string[]) {
    return ids.length === 0
      ? "All divisions"
      : ids
          .map((id) => divisionCodes.get(id) || id)
          .sort()
          .join(", ");
  }

  // Names and divisions sort A to Z first, amounts largest first.
  const columns = $derived<DSTableColumn<POApprovalLimitsRow>[]>([
    { id: "name", label: "Name", rowHeader: true },
    ...(data?.categories ?? []).map((category) => ({
      id: category.limit_field,
      label: category.label,
      numeric: true,
      firstSort: "descending" as const,
      muted: (row: POApprovalLimitsRow) => row.configured && row[category.limit_field] === 0,
    })),
    { id: "divisions", label: "Divisions", wide: true },
  ]);
</script>

<div>
  {#if loading}
    <p role="status" class="p-4 text-neutral-600">Loading PO approval limits…</p>
  {:else if loadError}
    <div role="alert" class="rounded-sm border border-red-200 bg-red-50 p-4">
      <p class="text-red-800">{loadError}</p>
      <div class="mt-2"><DSActionButton action={load} color="neutral">Retry</DSActionButton></div>
    </div>
  {:else if data}
    <!-- Match the list toolbar. Keep all three controls the same height. -->
    <div class="flex flex-wrap items-center gap-2 bg-neutral-200 p-2">
      <input
        type="search"
        aria-label="Search"
        placeholder="Search by name…"
        bind:value={search}
        class="h-9 min-w-0 flex-1 basis-64 rounded-sm border border-neutral-300 bg-white px-2 text-base"
      />
      <p role="status" class="order-3 whitespace-nowrap sm:order-none">
        {rows.length} of {data.items.length} approvers
      </p>
      <div class="relative order-2 min-w-0 flex-1 basis-48 sm:order-none sm:max-w-72">
        <!-- Inset the arrow without changing the native select behavior. -->
        <select
          aria-label="Division"
          bind:value={division}
          class="h-9 w-full appearance-none rounded-sm border border-neutral-300 bg-white pr-8 pl-2 text-base"
        >
          <option value="">All divisions</option>
          {#each data.divisions as d (d.id)}
            <option value={d.id}>{divisionLabels.get(d.id)}</option>
          {/each}
        </select>
        <svg
          aria-hidden="true"
          class="pointer-events-none absolute top-1/2 right-2 h-4 w-4 -translate-y-1/2 text-neutral-600"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"><path d="m6 9 6 6 6-6" /></svg
        >
      </div>
      <button
        type="button"
        onclick={load}
        class="order-1 h-9 rounded-sm border border-neutral-300 bg-white px-3 text-base hover:bg-neutral-100 sm:order-none"
        >Refresh</button
      >
    </div>

    <DSTable
      title="PO Approvers"
      label="PO approval limits"
      caption="PO approval limits by person and spending category, in CAD"
      {columns}
      {rows}
      key={(row) => row.id}
      bind:sortColumn
      bind:ascending
      emptyMessage={data.items.length === 0
        ? "No active PO approvers found."
        : "No approvers match your search and division."}
    >
      {#snippet titleExtra()}
        <span>Maximum approval · CAD</span>
        <DSHelp label="Help" title="How limits apply">
          <div class="mt-2 space-y-2">
            <p>
              Each amount is the person's final approval limit for that spending category. $0.00
              means no approval authority in that category. “Not configured” means the approval
              settings are missing.
            </p>
            <p>
              Division restrictions apply to every category. An empty division assignment means all
              divisions. The division filter also includes these approvers. Point to a division code
              for its name, or use the division filter to select it by name.
            </p>
            <p>
              Turbo uses the PO approval total in CAD. For recurring POs, this includes all periods.
              Some POs require two approval steps: a person with a lower nonzero limit can review
              the first step, then a person with a sufficient limit gives final approval.
            </p>
            <p>
              A second approval is required when the approval total exceeds the category threshold
              below. “None” means that category has no second-approval threshold.
            </p>
            <ul class="list-inside list-disc">
              {#each data?.categories ?? [] as category (category.id)}
                <li>
                  {category.label}: {category.second_approval_threshold > 0
                    ? money.format(category.second_approval_threshold)
                    : "None"}
                </li>
              {/each}
            </ul>
          </div>
        </DSHelp>
      {/snippet}
      {#snippet cell(row, column)}
        {#if column.id === "name"}
          {row.given_name} {row.surname}
        {:else if column.id === "divisions"}
          {#if !row.configured}
            Not configured
          {:else if row.divisions.length === 0}
            All divisions
          {:else}
            <ul class="flex max-w-56 flex-wrap gap-1">
              {#each row.divisions as id (id)}<li>
                  <abbr
                    title={divisionLabels.get(id) ?? `Unknown division (${id})`}
                    class="cursor-help rounded-sm bg-neutral-100 px-1.5 py-0.5 no-underline"
                    >{divisionCodes.get(id) || id}</abbr
                  >
                </li>{/each}
            </ul>
          {/if}
        {:else}
          {row.configured ? money.format(row[column.id as POApprovalLimitField]) : "Not configured"}
        {/if}
      {/snippet}
    </DSTable>
  {/if}
</div>
