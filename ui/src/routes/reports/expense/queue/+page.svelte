<script lang="ts">
  import DSHelp from "$lib/components/DSHelp.svelte";
  import { resolve } from "$app/paths";
  import { pb } from "$lib/pocketbase";
  import { globalStore } from "$lib/stores/global";
  import type { ExpenseCommitQueueRow } from "$lib/svelte-types";
  import DsList from "$lib/components/DSList.svelte";
  import DsActionButton from "$lib/components/DSActionButton.svelte";
  import DsLabel from "$lib/components/DsLabel.svelte";
  import RejectModal from "$lib/components/RejectModal.svelte";
  import POCloseOfferPopover from "$lib/components/POCloseOfferPopover.svelte";
  import { loadPOCloseOfferForExpense, type POCloseOffer } from "$lib/poCloseOffer";
  import {
    formatCurrencyAmount,
    formatJobLabel,
    openExpenseAttachment,
    shortDate,
  } from "$lib/utilities";
  import type { PageData } from "./$types";
  import { untrack } from "svelte";

  let { data }: { data: PageData } = $props();

  // No counts; page shows all submitted, uncommitted expenses in the commit queue.

  let rows: ExpenseCommitQueueRow[] = $state(untrack(() => data.items || []));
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

<DsList items={rows} search={true} inListHeader="Expense Commit Queue">
  {#snippet searchBarExtra()}
    <DSHelp doc="commit-expenses#commit-an-expense" label="Help" />
  {/snippet}
  {#snippet headline(r: ExpenseCommitQueueRow)}
    <a href={resolve(`/expenses/${r.id}/details`)} class="underline">{r.surname}, {r.given_name}</a>
    {#if r.rejected !== ""}
      <DsLabel color="red">Rejected</DsLabel>
    {/if}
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
