<script lang="ts">
  import DSHelp from "$lib/components/DSHelp.svelte";
  import { resolve } from "$app/paths";
  import { pb } from "$lib/pocketbase";
  import { globalStore } from "$lib/stores/global";
  import type { ExpenseCommitQueueRow } from "$lib/svelte-types";
  import DsList from "$lib/components/DSList.svelte";
  import DsActionButton from "$lib/components/DSActionButton.svelte";
  import DsLabel from "$lib/components/DsLabel.svelte";
  import DSFilterChips from "$lib/components/DSFilterChips.svelte";
  import RejectModal from "$lib/components/RejectModal.svelte";
  import POCloseOfferPopover from "$lib/components/POCloseOfferPopover.svelte";
  import { loadPOCloseOfferForExpense, type POCloseOffer } from "$lib/poCloseOffer";
  import {
    formatCurrencyAmount,
    formatJobLabel,
    openExpenseAttachment,
    shortDate,
  } from "$lib/utilities";
  import { allExpensePaymentTypeOptions } from "$lib/expensePaymentTypes";
  import { afterNavigate, replaceState } from "$app/navigation";
  import { page } from "$app/state";
  import type { PageData } from "./$types";
  import { untrack } from "svelte";

  let { data }: { data: PageData } = $props();

  // No counts; page shows all submitted, uncommitted expenses in the commit queue.

  let rows: ExpenseCommitQueueRow[] = $state(untrack(() => data.items || []));

  // Payment type filter. Nothing selected shows every row. The selection is
  // kept in ?type=Expense,Mileage so it survives a reload and can be
  // bookmarked; unknown values are ignored. Counts are of the whole queue.
  const paymentTypeLabels = new Map<string, string>(
    allExpensePaymentTypeOptions.map((option) => [option.id, option.name]),
  );
  function paymentTypeLabel(paymentType: string) {
    return paymentTypeLabels.get(paymentType) ?? paymentType;
  }
  function typesFromUrl(url: URL): string[] {
    const wanted = new Set((url.searchParams.get("type") ?? "").split(","));
    return allExpensePaymentTypeOptions
      .map((option) => option.id as string)
      .filter((id) => wanted.has(id));
  }
  let selectedTypes = $state<string[]>(untrack(() => typesFromUrl(page.url)));
  // A navigation to this page (such as the menu link) sets the selection from
  // its URL. replaceState below is not a navigation, so it doesn't land here.
  afterNavigate(() => {
    selectedTypes = typesFromUrl(page.url);
  });
  // Replaces the URL without a history entry and without running the load.
  function saveTypesInUrl(types: string[]) {
    const otherParams = page.url.search
      .slice(1)
      .split("&")
      .filter((part) => part !== "" && !part.startsWith("type="));
    const query = [...otherParams, ...(types.length > 0 ? [`type=${types.join(",")}`] : [])].join(
      "&",
    );
    // eslint-disable-next-line svelte/no-navigation-without-resolve -- the path is resolved; only the query is added
    replaceState(`${resolve("/reports/expense/queue")}${query ? `?${query}` : ""}`, page.state);
  }
  function clearTypes() {
    selectedTypes = [];
    saveTypesInUrl([]);
  }
  const typeOptions = $derived(
    allExpensePaymentTypeOptions.map((option) => ({
      id: option.id as string,
      label: option.name,
      count: rows.filter((row) => row.payment_type === option.id).length,
    })),
  );
  const visibleRows = $derived(
    selectedTypes.length === 0
      ? rows
      : rows.filter((row) => selectedTypes.includes(row.payment_type)),
  );
  // "Expense", "Expense or Mileage", "On Account, Expense or Mileage"
  const selectedTypeNames = $derived.by(() => {
    const names = selectedTypes.map(paymentTypeLabel);
    return names.length > 1
      ? `${names.slice(0, -1).join(", ")} or ${names[names.length - 1]}`
      : (names[0] ?? "");
  });
  // An empty queue keeps its plain empty list; a filter that hides every row
  // says so and offers to clear it.
  const filterHidesAll = $derived(
    selectedTypes.length > 0 && visibleRows.length === 0 && rows.length > 0,
  );
  let rejectModal: RejectModal;
  const hasCommitAccess = $derived(
    $globalStore.showAllUi || $globalStore.claims.includes("commit"),
  );

  async function refreshRows() {
    rows = (await pb.send("/api/expenses/commit_queue", {
      method: "GET",
    })) as ExpenseCommitQueueRow[];
  }

  // After a commit, offer to close the expense's PO when it is a Cumulative
  // or Recurring PO that is still Active and the viewer may close it. Only an
  // expense with a PO is looked up. The lookup runs while the rows refresh;
  // a failed or slow one shows nothing. Only the latest commit may offer.
  let closeOffer = $state<POCloseOffer | null>(null);
  let showCloseOffer = $state(false);
  let latestCommit = 0;

  async function commit(row: ExpenseCommitQueueRow) {
    const thisCommit = ++latestCommit;
    try {
      await pb.send(`/api/expenses/${row.id}/commit`, { method: "POST" });
      await globalStore.refreshAttentionCounts();
      const offerLookup =
        row.po_number === ""
          ? Promise.resolve(null)
          : loadPOCloseOfferForExpense(row.id, {
              claims: $globalStore.claims,
              userId: pb.authStore.record?.id ?? "",
            });
      await refreshRows();
      const offer = await offerLookup;
      if (offer && thisCommit === latestCommit && !showCloseOffer) {
        closeOffer = offer;
        showCloseOffer = true;
      }
    } catch (error: unknown) {
      const responseError = error as { response?: { error?: string } };
      globalStore.addError(responseError?.response?.error || "Commit failed");
    }
  }

  function openReject(id: string) {
    rejectModal?.openModal(id);
  }

  function canReject(row: ExpenseCommitQueueRow) {
    return hasCommitAccess && row.rejected === "";
  }

  function detailsHref(id: string) {
    return resolve(`/expenses/${id}/details`);
  }

  function openAttachment(id: string, attachment: string) {
    if (!attachment) return;
    return openExpenseAttachment(id, attachment);
  }
</script>

<!-- No pay period selector; show all pending items -->
<RejectModal collectionName="expenses" bind:this={rejectModal} on:refresh={() => refreshRows()} />
<POCloseOfferPopover bind:show={showCloseOffer} offer={closeOffer} />

{#snippet noTypeMatches()}
  <div class="flex flex-wrap items-center gap-2">
    <span>
      No {selectedTypeNames} items left. {rows.length} of {rows.length === 1
        ? "another type"
        : "other types"}.
    </span>
    <DsActionButton variant="plain" action={clearTypes}>Clear filter</DsActionButton>
  </div>
{/snippet}

<DsList
  items={visibleRows}
  search={true}
  inListHeader="Expense Commit Queue"
  empty={filterHidesAll ? noTypeMatches : undefined}
>
  {#snippet searchBarExtra()}
    <DSHelp doc="commit-expenses#commit-an-expense" label="Help" />
  {/snippet}
  {#snippet filters()}
    <DSFilterChips
      options={typeOptions}
      bind:selected={selectedTypes}
      label="Payment type"
      hideEmpty
      onchange={saveTypesInUrl}
    />
  {/snippet}
  {#snippet headline(r: ExpenseCommitQueueRow)}
    <a href={resolve(`/expenses/${r.id}/details`)} class="underline">{r.surname}, {r.given_name}</a>
    {#if r.rejected !== ""}
      <DsLabel color="red">Rejected</DsLabel>
    {/if}
  {/snippet}
  {#snippet byline(r: ExpenseCommitQueueRow)}
    <DsLabel size="sm">{paymentTypeLabel(r.payment_type)}</DsLabel>
  {/snippet}
  {#snippet line1(r: ExpenseCommitQueueRow)}
    <span class="text-sm text-gray-500">
      Approved by {r.approver_name} on {shortDate(r.approved.split("T")[0], true)}
      {#if r.rejected !== ""}
        · Rejected on {shortDate(r.rejected.split("T")[0], true)}
      {/if}
    </span>
  {/snippet}
  {#snippet line2(r: ExpenseCommitQueueRow)}
    <div class="text-xs text-neutral-600">
      {#if r.allowance_str}
        {r.allowance_str}
      {:else}
        {r.description}
      {/if}
      {#if r.po_number !== ""}
        &nbsp;&middot;&nbsp;PO {r.po_number}
      {/if}
      {#if r.job_number !== ""}
        &nbsp;&middot;&nbsp;
        {formatJobLabel(r)}
      {/if}
    </div>
  {/snippet}
  {#snippet line3(r: ExpenseCommitQueueRow)}
    <div class="flex items-center gap-2 text-xs text-neutral-600">
      <span
        >Date: {shortDate(r.date, true)} · Total: {formatCurrencyAmount(
          r.total,
          r.currency_code,
        )}</span
      >
      {#if r.currency_code !== "CAD"}
        <span>
          Settled CAD: {formatCurrencyAmount(r.settled_total, "CAD")}{#if r.settler_name}
            by {r.settler_name}{/if}
        </span>
      {/if}
      {#if r.attachment !== ""}
        <DsActionButton
          action={() => openAttachment(r.id, r.attachment)}
          title="Open attachment in a new tab"
        >
          Attachment
        </DsActionButton>
      {/if}
    </div>
  {/snippet}
  {#snippet actions(r: ExpenseCommitQueueRow)}
    {#if hasCommitAccess && r.rejected === ""}
      <DsActionButton action={() => commit(r)}>Commit</DsActionButton>
    {/if}
    {#if canReject(r)}
      <DsActionButton action={() => openReject(r.id)}>Reject</DsActionButton>
    {/if}
    <DsActionButton action={() => (window.location.href = detailsHref(r.id))}>View</DsActionButton>
  {/snippet}
</DsList>
