<script lang="ts">
  import { untrack } from "svelte";
  import { afterNavigate, goto } from "$app/navigation";
  import { page } from "$app/state";
  import DSActionButton from "$lib/components/DSActionButton.svelte";
  import DSCallout from "$lib/components/DSCallout.svelte";
  import DSDateInput from "$lib/components/DSDateInput.svelte";
  import DSHelp from "$lib/components/DSHelp.svelte";
  import DSPageHeader from "$lib/components/DSPageHeader.svelte";
  import DsCheck from "$lib/components/DsCheck.svelte";
  import DsLabel from "$lib/components/DsLabel.svelte";
  import DsList from "$lib/components/DSList.svelte";
  import DsTextInput from "$lib/components/DSTextInput.svelte";
  import { getApiErrorMessage } from "$lib/errors";
  import { pb } from "$lib/pocketbase";
  import type {
    ClientsResponse,
    DivisionsResponse,
    JobsResponse,
    TimeEntriesResponse,
    TimeSheetsResponse,
    TimeTypesResponse,
  } from "$lib/pocketbase-types";
  import { authStore } from "$lib/stores/auth";
  import {
    ENTRY_SEARCH_PAGE_SIZE,
    entrySearchDateError,
    entrySearchFilter,
    entrySearchParams,
    entrySheetStatus,
    readEntrySearch,
    type EntrySearch,
    type EntrySheetStatus,
  } from "$lib/timesheets/entrySearch";
  import { formatJobLabel, shortDate } from "$lib/utilities";

  type FoundEntry = TimeEntriesResponse<{
    job?: JobsResponse<{ client?: ClientsResponse }>;
    time_type?: TimeTypesResponse;
    division?: DivisionsResponse;
    tsid?: TimeSheetsResponse;
  }>;

  const statusTones: Record<EntrySheetStatus, "neutral" | "info" | "success" | "danger"> = {
    "Not submitted": "neutral",
    Pending: "info",
    Approved: "success",
    Rejected: "danger",
    Committed: "neutral",
  };

  const userId = $derived($authStore?.model?.id ?? "");

  // The form. Search writes it to the URL, and the URL runs the search, so
  // Back from a time sheet returns to the same results.
  const initial = readEntrySearch(new URLSearchParams(page.url.search));
  let text = $state(initial.text);
  let from = $state(initial.from);
  let to = $state(initial.to);
  let noJob = $state(initial.noJob);
  const dateError = $derived(entrySearchDateError(from, to));

  // The search that the results are for.
  let searched = $state<EntrySearch | null>(null);
  let items = $state<FoundEntry[]>([]);
  let pageNumber = $state(0);
  let hasMore = $state(false);
  let loading = $state(false);
  let error = $state("");
  // Each search gets a new number, so a late answer to an older one is dropped.
  let generation = 0;

  // SvelteKit cannot change the URL until its router has started.
  let routerReady = $state(false);
  afterNavigate(() => (routerReady = true));

  async function loadPage(search: EntrySearch, next: number, run: number) {
    loading = true;
    error = "";
    try {
      const { expression, params } = entrySearchFilter(userId, search);
      const result = await pb
        .collection("time_entries")
        .getList<FoundEntry>(next, ENTRY_SEARCH_PAGE_SIZE, {
          filter: pb.filter(expression, params),
          sort: "-date,id",
          expand: "job,job.client,time_type,division,tsid",
          // A count would run the list rule over every match. A full page means
          // there may be more.
          skipTotal: true,
          requestKey: null,
        });
      if (run !== generation) return;
      items = next === 1 ? result.items : [...items, ...result.items];
      pageNumber = next;
      hasMore = result.items.length === ENTRY_SEARCH_PAGE_SIZE;
    } catch (reason: unknown) {
      if (run !== generation) return;
      error = getApiErrorMessage(reason, "The search failed.");
    } finally {
      if (run === generation) loading = false;
    }
  }

  // Run the search in the URL when the page opens and after each Search.
  $effect(() => {
    const search = readEntrySearch(new URLSearchParams(page.url.search));
    if (!userId) return;
    untrack(() => {
      text = search.text;
      from = search.from;
      to = search.to;
      noJob = search.noJob;
      generation += 1;
      searched = search;
      items = [];
      hasMore = false;
      if (entrySearchDateError(search.from, search.to)) {
        loading = false;
        return;
      }
      loadPage(search, 1, generation);
    });
  });

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (dateError || !routerReady) return;
    const query = entrySearchParams({ text, from, to, noJob }).toString();
    // eslint-disable-next-line svelte/no-navigation-without-resolve -- same page, only the query changes
    goto(`?${query}`, { replaceState: true, keepFocus: true, noScroll: true });
  }

  function loadMore() {
    if (!searched || loading) return;
    return loadPage(searched, pageNumber + 1, generation);
  }

  function hoursString(item: FoundEntry) {
    const parts = [];
    if (item.hours) parts.push(`${item.hours} hrs`);
    if (item.meals_hours) parts.push(`${item.meals_hours} hrs meals`);
    return parts.join(" + ");
  }
</script>

<svelte:head>
  <title>Search Time Entries</title>
</svelte:head>

{#snippet anchor(item: FoundEntry)}{shortDate(item.date, true)}{/snippet}

{#snippet headline({ expand }: FoundEntry)}
  {#if expand?.time_type?.code === "R"}
    <span>{expand?.division?.name}</span>
  {:else}
    <span>{expand?.time_type?.name}</span>
  {/if}
{/snippet}

{#snippet byline(item: FoundEntry)}
  <span>{hoursString(item)}</span>
{/snippet}

{#snippet line1({ expand }: FoundEntry)}
  {#if expand?.job}
    <span>
      {formatJobLabel({
        number: expand.job.number,
        client: expand.job.expand?.client?.name,
        description: expand.job.description,
      })}
    </span>
  {/if}
{/snippet}

{#snippet line2({ description }: FoundEntry)}
  <span class="opacity-50">{description}</span>
{/snippet}

{#snippet line3({ expand, week_ending }: FoundEntry)}
  {@const status = entrySheetStatus(expand?.tsid)}
  <span class="flex flex-wrap items-center gap-1">
    <DsLabel tone={statusTones[status]}>{status}</DsLabel>
    <span>Week ending {shortDate(week_ending, true)}</span>
  </span>
{/snippet}

{#snippet actions({ tsid }: FoundEntry)}
  {#if tsid}
    <DSActionButton
      action={`/time/sheets/${tsid}/details`}
      icon="mdi:file-document-outline"
      title="Open the time sheet"
      color="neutral"
    />
  {/if}
{/snippet}

<main class="flex w-full flex-col gap-2 p-2">
  <DSPageHeader title="Search Time Entries">
    {#snippet context()}
      Your time entries. Time amendments are not included.
    {/snippet}
    {#snippet actions()}
      <DSHelp doc="time#search-your-time-entries" label="Help" />
    {/snippet}
  </DSPageHeader>

  <form class="flex flex-col gap-2" onsubmit={submit}>
    <DsTextInput
      bind:value={text}
      errors={{}}
      fieldName="q"
      uiName="Words"
      placeholder="description, job number, job or client"
    />
    <div class="flex flex-wrap items-center gap-4">
      <label class="flex items-center gap-2">
        From
        <DSDateInput name="from" bind:value={from} max={to || undefined} required />
      </label>
      <label class="flex items-center gap-2">
        To
        <DSDateInput name="to" bind:value={to} min={from || undefined} required />
      </label>
      <div>
        <DsCheck bind:value={noJob} errors={{}} fieldName="nojob" uiName="No job" />
      </div>
      <DSActionButton type="submit" variant="primary" disabled={!!dateError}>Search</DSActionButton>
    </div>
  </form>

  {#if dateError}
    <DSCallout tone="warning">{dateError}</DSCallout>
  {:else if error}
    <DSCallout tone="danger">{error}</DSCallout>
  {/if}

  {#if searched && !entrySearchDateError(searched.from, searched.to)}
    {#if items.length > 0 || !loading}
      <DsList
        {items}
        inListHeader="Time Entries"
        emptyMessage={error ? undefined : "No time entries match."}
        {anchor}
        {headline}
        {byline}
        {line1}
        {line2}
        {line3}
        {actions}
      />
    {/if}
    {#if loading}
      <p role="status">Searching…</p>
    {:else if hasMore}
      <div class="flex justify-center">
        <DSActionButton action={loadMore} variant="secondary">Show more</DSActionButton>
      </div>
    {/if}
  {/if}
</main>
