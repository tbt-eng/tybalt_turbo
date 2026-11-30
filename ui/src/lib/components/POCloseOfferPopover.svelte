<script lang="ts">
  // After a commit, offers to close the expense's Cumulative or Recurring
  // purchase order (see $lib/poCloseOffer). Keep open is the first button, so
  // Enter and Escape keep the PO open. There is no offer while other expenses
  // block closing, so Close PO can always be tried. The page goes on as before when the
  // person closes the PO or keeps it open; ondone tells it.
  import { pb } from "$lib/pocketbase";
  import { globalStore } from "$lib/stores/global";
  import type { POCloseOffer } from "$lib/poCloseOffer";
  import { poCommittedAmount, poOccurrenceUsage } from "$lib/poUsage";
  import { formatCurrencyAmount, trimmedOrEmpty } from "$lib/utilities";
  import DSField from "$lib/components/DSField.svelte";
  import DSFieldList from "$lib/components/DSFieldList.svelte";
  import DSPopover from "$lib/components/DSPopover.svelte";

  let {
    show = $bindable(),
    offer,
    ondone,
  }: {
    show: boolean;
    offer: POCloseOffer | null;
    // Called once the PO is closed or kept open.
    ondone?: () => void | Promise<void>;
  } = $props();

  let submitting = $state(false);
  let error = $state<string | null>(null);
  let wasOpen = false;

  $effect(() => {
    if (show && !wasOpen) error = null;
    wasOpen = show;
  });

  const po = $derived(offer?.po);
  const occurrences = $derived(po ? poOccurrenceUsage(po) : null);
  const committed = $derived(po ? poCommittedAmount(po) : null);
  const vendor = $derived.by(() => {
    if (!po) return "";
    const alias = trimmedOrEmpty(po.vendor_alias);
    return alias ? `${po.vendor_name} (${alias})` : po.vendor_name;
  });

  async function finish() {
    show = false;
    await ondone?.();
  }

  async function closePO() {
    if (!po) return;
    submitting = true;
    error = null;
    try {
      await pb.send(`/api/purchase_orders/${po.id}/close`, { method: "POST" });
    } catch (e) {
      // The server says why, such as an expense that now awaits approval.
      const failure = e as { response?: { message?: string }; message?: string };
      error = failure?.response?.message || failure?.message || "Close failed";
      submitting = false;
      return;
    }
    submitting = false;
    await globalStore.refreshAttentionCounts();
    await finish();
  }
</script>

{#if po}
  <DSPopover
    bind:show
    title="Close PO {po.po_number}?"
    subtitle="The expense is committed. Close this PO if no more expenses will use it."
    {error}
    {submitting}
    danger
    submitLabel="Close PO"
    cancelLabel="Keep open"
    onSubmit={closePO}
    onCancel={finish}
  >
    <DSFieldList columns={2}>
      <DSField label="Type" value={po.type} />
      <DSField label="Vendor" value={vendor} />
      {#if occurrences}
        <DSField
          label="Expenses used"
          value="{occurrences.used} of {occurrences.expected}"
          hint="{occurrences.remaining} left"
        />
      {/if}
      {#if committed !== null}
        <DSField
          label="Committed"
          value="{formatCurrencyAmount(committed, po.currency_code)} of {formatCurrencyAmount(
            po.total,
            po.currency_code,
          )}"
        />
      {/if}
    </DSFieldList>
    <DSFieldList>
      <DSField label="Description" value={po.description} />
    </DSFieldList>
    <p>Closing is permanent. No more expenses can use this PO.</p>
  </DSPopover>
{/if}
