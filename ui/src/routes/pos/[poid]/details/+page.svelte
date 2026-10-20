<script lang="ts">
  import DSCardGrid from "$lib/components/DSCardGrid.svelte";
  import BilledToClient from "$lib/components/invoices/BilledToClient.svelte";
  import type { PageData } from "./$types";
  import DsActionButton from "$lib/components/DSActionButton.svelte";
  import DsLabel from "$lib/components/DsLabel.svelte";
  import DSCallout from "$lib/components/DSCallout.svelte";
  import PORevisionStatus from "$lib/components/PORevisionStatus.svelte";
  import {
    isPORevision,
    poMayBeCancelledBy,
    poMayBeClosedBy,
    poRevisionWaitingOn,
  } from "$lib/poVisibility";
  import DSPopover from "$lib/components/DSPopover.svelte";
  import DSHelp from "$lib/components/DSHelp.svelte";
  import RejectModal from "$lib/components/RejectModal.svelte";
  import Icon from "@iconify/svelte";
  import POPrintButton from "$lib/components/POPrintButton.svelte";
  import {
    formatCurrencyAmount,
    formatCurrencyEquivalent,
    pocketBaseFileHref,
    shortDate,
    trimmedOrEmpty,
  } from "$lib/utilities";
  import DsList from "$lib/components/DSList.svelte";
  import DSField from "$lib/components/DSField.svelte";
  import DSFieldList from "$lib/components/DSFieldList.svelte";
  import { globalStore } from "$lib/stores/global";
  import { canViewPOGroups } from "$lib/poGroups";
  import { expensesEditingEnabled } from "$lib/stores/appConfig";
  import { pb } from "$lib/pocketbase";
  import { goto, invalidateAll } from "$app/navigation";
  import { resolve } from "$app/paths";
  import POEndPopover from "$lib/components/POEndPopover.svelte";
  import { poOccurrenceUsage } from "$lib/poUsage";
  let { data }: { data: PageData } = $props();
  const viewerId = pb.authStore.record?.id ?? "";
  let rejectModal: RejectModal;
  let showSecondApproverWhy = $state(false);
  let showBudgetCoverageHelp = $state(false);
  let showConvertPopover = $state(false);
  let convertError = $state<string | null>(null);
  let isConvertingToCumulative = $state(false);
  const formatAmount = (value: number) =>
    Number.isFinite(value) ? value.toFixed(2) : String(value);
  const secondApproverMeta = $derived(data.secondApproverDiagnostics?.meta ?? null);
  const hasSecondApproverAlert = $derived(secondApproverMeta?.status === "required_no_candidates");
  const isRejected = $derived(data.po.status === "Unapproved" && data.po.rejected !== "");
  const isAwaitingFirstApproval = $derived(
    data.po.status === "Unapproved" && !isRejected && data.po.approved === "",
  );
  const isFirstApprovedPending = $derived(
    data.po.status === "Unapproved" &&
      !isRejected &&
      data.po.approved !== "" &&
      data.po.second_approval === "",
  );
  const displayStatus = $derived(
    isRejected
      ? "Rejected"
      : isAwaitingFirstApproval
        ? "Awaiting first approval"
        : isFirstApprovedPending
          ? secondApproverMeta?.second_approval_required === true
            ? "Awaiting second approval"
            : secondApproverMeta?.second_approval_required === false
              ? "Awaiting activation"
              : "Approval pending"
          : data.po.status,
  );
  const isOwner = $derived(data.po.uid === viewerId);
  // A revision returns an Active PO to Unapproved but keeps its po_number.
  const isRevisionPending = $derived(isPORevision(data.po));
  const revisionWaitingOn = $derived(poRevisionWaitingOn(data.po));
  const canRevise = $derived(isOwner && $expensesEditingEnabled && data.po.revisable);
  const canCancelRejectedRevision = $derived(
    isOwner && isRejected && isRevisionPending && $expensesEditingEnabled,
  );
  const canApproveOrReject = $derived(data.canApproveOrReject);
  const hasProjectJob = $derived.by(() =>
    Boolean(data.po.job && data.po.job_number && !data.po.job_number.toUpperCase().startsWith("P")),
  );
  const isPayablesAdmin = $derived(
    $globalStore.showAllUi || $globalStore.claims.includes("payables_admin"),
  );
  // Imported legacy POs carry closed_by_system = true with a placeholder date
  // before this cutover, so their cause of closure is unknown.
  const TURBO_CLOSURE_CUTOVER = Date.parse("2026-03-12T00:00:00Z");
  const showSystemClosureReason = $derived(
    data.po.closed_by_system &&
      Date.parse(data.po.closed.replace(" ", "T")) >= TURBO_CLOSURE_CUTOVER,
  );
  // A One-Time PO closes when its expense is committed. Converting reopens it.
  const isReopenableOneTime = $derived(data.po.status === "Closed" && showSystemClosureReason);
  const canConvertToCumulative = $derived(
    isPayablesAdmin &&
      data.po.type === "One-Time" &&
      (data.po.status === "Active" || isReopenableOneTime),
  );
  // A Recurring PO closes on its count of committed expenses, not its amount.
  const occurrenceUsage = $derived(poOccurrenceUsage(data.po));
  // Commit-time auto-close leaves closer blank and sets closed_by_system. Say
  // which limit closed the PO so the owner knows why it is no longer usable.
  const systemClosureReason = $derived.by(() => {
    switch (data.po.type) {
      case "One-Time":
        return "when its expense was committed";
      case "Recurring":
        return data.po.recurring_expected_occurrences > 0
          ? `after all ${data.po.recurring_expected_occurrences} expenses were committed`
          : "after all expected expenses were committed";
      case "Cumulative":
        return "when committed expenses reached the PO total";
      default:
        return "";
    }
  });

  async function refreshDetails() {
    await invalidateAll();
  }

  function getErrorMessage(error: unknown, fallback: string): string {
    if (typeof error === "object" && error !== null && "response" in error) {
      const response = (error as { response?: { message?: unknown } }).response;
      if (typeof response?.message === "string" && response.message !== "") {
        return response.message;
      }
    }
    if (error instanceof Error && error.message !== "") {
      return error.message;
    }
    return fallback;
  }

  async function approvePo() {
    try {
      await pb.send(`/api/purchase_orders/${data.po.id}/approve`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
      });
      await globalStore.refreshAttentionCounts();
      await goto(resolve("/pos/pending"));
    } catch (error: unknown) {
      globalStore.addError(getErrorMessage(error, "Approve failed"));
    }
  }

  function openRejectModal() {
    rejectModal?.openModal(data.po.id);
  }

  // Closing and cancelling are final, so each opens a confirmation first.
  let endAction = $state<"close" | "cancel">("cancel");
  let showEndPopover = $state(false);
  function confirmEnd(action: "close" | "cancel") {
    endAction = action;
    showEndPopover = true;
  }
  // The owner sees Close or Cancel only when the PO allows it. Payables staff
  // have both under Admin Actions, where the server explains a refusal.
  const ownerMayCancel = $derived(
    isOwner && !isPayablesAdmin && poMayBeCancelledBy(data.po, [], viewerId),
  );
  const ownerMayClose = $derived(
    isOwner && !isPayablesAdmin && poMayBeClosedBy(data.po, [], viewerId),
  );

  function openConvertPopover() {
    convertError = null;
    showConvertPopover = true;
  }

  function closeConvertPopover() {
    if (isConvertingToCumulative) return;
    convertError = null;
    showConvertPopover = false;
  }

  async function convertToCumulative() {
    convertError = null;
    isConvertingToCumulative = true;

    try {
      await pb.send(`/api/purchase_orders/${data.po.id}/make_cumulative`, { method: "POST" });
      showConvertPopover = false;
      await refreshDetails();
    } catch (error: unknown) {
      const message = getErrorMessage(error, "Failed to convert purchase order to Cumulative.");
      convertError = message;
      globalStore.addError(message);
    } finally {
      isConvertingToCumulative = false;
    }
  }
</script>

<div class="mx-auto space-y-4 p-4">
  <div class="flex items-center justify-between gap-2">
    <h1 class="text-2xl font-bold">Purchase Order Details</h1>
    <!-- One Help for the page. It opens the section that says what this viewer
         can do with the PO in its current status. Each reference is plain text
         so that the docs test can check it. -->
    {#if isRevisionPending && isRejected}
      <DSHelp doc="revise-a-purchase-order#if-a-revision-is-rejected" label="Help" />
    {:else if isRevisionPending}
      <DSHelp doc="revise-a-purchase-order#while-it-is-under-revision" label="Help" />
    {:else if isRejected}
      <DSHelp doc="find-a-purchase-order#fix-a-rejected-po" label="Help" />
    {:else if data.po.status === "Unapproved" && canApproveOrReject}
      <DSHelp doc="purchase-orders#approve-a-po" label="Help" />
    {:else if data.po.status === "Unapproved"}
      <DSHelp doc="purchase-orders#change-a-po" label="Help" />
    {:else if data.po.status === "Active"}
      <DSHelp doc="purchase-orders#use-an-active-po" label="Help" />
    {:else}
      <DSHelp doc="purchase-orders#po-statuses" label="Help" />
    {/if}
  </div>

  <div class="overflow-hidden rounded-sm">
    <div class="flex items-center justify-between bg-neutral-200 p-2">
      <div class="flex items-center gap-3">
        <span>{data.po.po_number === "" ? "no po number" : data.po.po_number}</span>
        {#if data.po.uid_name}
          <span class="text-sm text-slate-600">Owner: {data.po.uid_name}</span>
        {/if}
      </div>
      <div class="flex items-center gap-2">
        {shortDate(data.po.date, true)}
        {#if data.po.legacy_manual_entry}
          <DsLabel color="cyan">Manually created</DsLabel>
        {/if}
        {#if data.po.po_group && canViewPOGroups($globalStore.claims)}
          <a class="link" href={resolve(`/pos/groups/${data.po.po_group}`)}>PO group</a>
        {/if}
        {#if hasSecondApproverAlert}
          <button
            type="button"
            class="rounded-sm border border-red-400 bg-red-100 px-2 py-0.5 text-red-700 hover:bg-red-200"
            title="Second approval ownership issue"
            onclick={() => {
              showSecondApproverWhy = !showSecondApproverWhy;
            }}
          >
            !
          </button>
        {/if}
        {#if $expensesEditingEnabled && data.po.status === "Active"}
          <DsActionButton
            action={`/expenses/add/${data.po.id}`}
            icon="mdi:add-bold"
            title="Create Expense"
            color="green"
          />
        {/if}
        {#if isRevisionPending}
          <PORevisionStatus poId={data.po.id} showDetailsLink={false} />
        {:else if data.po.status}
          <DsLabel
            color={displayStatus === "Active"
              ? "green"
              : displayStatus === "Closed"
                ? "gray"
                : displayStatus === "Cancelled"
                  ? "gray"
                  : displayStatus === "Rejected"
                    ? "red"
                    : "yellow"}
          >
            {displayStatus}
          </DsLabel>
        {/if}
      </div>
    </div>

    <div class="space-y-2 bg-neutral-100 p-4">
      {#if isRevisionPending && !isRejected}
        <DSCallout tone="info" title="Revision awaiting approval">
          {data.po.po_number} keeps its number, but no expenses can be added to it until the revision
          is approved. Waiting on {revisionWaitingOn.name} for {revisionWaitingOn.reason.toLowerCase()}.
        </DSCallout>
      {/if}
      {#if isRejected}
        <DSCallout tone="danger" title="This purchase order was rejected.">
          <p>
            {data.po.rejector_name || "An approver"} rejected it on {shortDate(data.po.rejected)}.
          </p>
          {#if data.po.rejection_reason}
            <p>Reason: {data.po.rejection_reason}</p>
          {/if}
          {#snippet actions()}
            {#if isOwner && $expensesEditingEnabled && !data.po.legacy_manual_entry}
              <DsActionButton action={`/pos/${data.po.id}/edit`} color="red">
                Edit and Resubmit
              </DsActionButton>
              {#if canCancelRejectedRevision}
                <DsActionButton action={() => confirmEnd("cancel")} color="gray">
                  Cancel Purchase Order
                </DsActionButton>
              {/if}
            {/if}
          {/snippet}
        </DSCallout>
      {/if}

      {#if hasSecondApproverAlert && secondApproverMeta}
        <div class="rounded-sm border border-red-300 bg-red-50 p-2 text-sm text-red-800">
          <div class="font-semibold">{secondApproverMeta.reason_message}</div>
          <div class="mt-1">
            <button
              type="button"
              class="underline hover:text-red-900"
              onclick={() => {
                showSecondApproverWhy = !showSecondApproverWhy;
              }}
            >
              {showSecondApproverWhy ? "Hide why" : "Why?"}
            </button>
          </div>
          {#if showSecondApproverWhy}
            <div class="mt-2 space-y-0.5 text-xs">
              <div>reason code: {secondApproverMeta.reason_code || "n/a"}</div>
              <div>evaluated amount: ${formatAmount(secondApproverMeta.evaluated_amount)}</div>
              <div>
                second-approval threshold: ${formatAmount(
                  secondApproverMeta.second_approval_threshold,
                )}
              </div>
              <div>
                second-stage timeout (hours): {secondApproverMeta.second_stage_timeout_hours}
              </div>
              <div>eligibility limit rule: {secondApproverMeta.limit_column || "n/a"}</div>
              <div>division: {data.po.division_code || data.po.division || "n/a"}</div>
              <div>kind: {data.po.kind_label || data.po.kind_name || "n/a"}</div>
              <div>has job: {data.po.job ? "yes" : "no"}</div>
            </div>
          {/if}
        </div>
      {/if}

      {#if data.po.description}
        <div>{data.po.description}</div>
      {/if}

      <!-- The vendor sees this on the printed PO. It shows in a fixed-width
      font with its spaces and line breaks, as typed in the editor. -->
      {#if trimmedOrEmpty(data.po.scope_of_services)}
        <DSFieldList>
          <DSField
            label="Scope of Services (the vendor sees this)"
            value={data.po.scope_of_services}
            preformatted
          />
        </DSFieldList>
      {/if}

      <!-- Grouped Type, Total, and Approval Total -->
      <div class="flex flex-wrap gap-4">
        <div>
          <span class="font-semibold">Type:</span>
          {data.po.type}
          {#if data.po.type === "Recurring"}
            — {data.po.frequency}
            {#if data.po.end_date}
              until {shortDate(data.po.end_date, true)}
            {/if}
          {/if}
        </div>
        <div>
          <span class="font-semibold">Total:</span>
          {formatCurrencyAmount(data.po.total, data.po.currency_code)}
        </div>
        {#if occurrenceUsage || data.po.status !== "Closed"}
          <div>
            <span class="font-semibold">Remaining:</span>
            {#if occurrenceUsage}
              {occurrenceUsage.remaining} of {occurrenceUsage.expected}
              expenses{#if data.po.status !== "Closed"},{/if}
            {/if}
            {#if data.po.status !== "Closed"}
              {formatCurrencyAmount(data.po.remaining_amount, data.po.currency_code)}
              <span class="text-sm text-neutral-500"
                >provisional (includes uncommitted expenses)</span
              >
            {/if}
          </div>
        {/if}
        {#if data.po.type === "Recurring"}
          <div>
            <span class="font-semibold">Approval Total:</span>
            {formatCurrencyAmount(data.po.approval_total, data.po.currency_code)}
          </div>
        {/if}
        {#if data.po.currency_code !== "CAD"}
          <div>
            <span class="font-semibold">CAD Equivalent:</span>
            {formatCurrencyEquivalent(
              data.po.approval_total_home || data.po.total * data.po.currency_rate,
              data.po.currency_rate,
              data.po.currency_rate_date,
            )}
          </div>
        {/if}
      </div>

      {#if data.po.vendor}
        <div>
          <span class="font-semibold">Vendor:</span>
          <a
            href={resolve(`/vendors/${data.po.vendor}/details`)}
            class="text-blue-600 hover:underline"
          >
            {data.po.vendor_name}
            {#if trimmedOrEmpty(data.po.vendor_alias)}
              <span class="opacity-60">({trimmedOrEmpty(data.po.vendor_alias)})</span>
            {/if}
          </a>
        </div>
      {/if}

      {#if data.po.division_code}
        <div>
          <span class="font-semibold">Division:</span>
          {data.po.division_code} — {data.po.division_name}
        </div>
      {/if}

      <div>
        <span class="font-semibold">Kind:</span>
        {data.po.kind_label || data.po.kind_name || "Not recorded"}
      </div>

      <div>
        <span class="font-semibold">Branch:</span>
        {#if data.po.branch_code && data.po.branch_name}
          {data.po.branch_code} — {data.po.branch_name}
        {:else}
          {data.po.branch_name || data.po.branch_code || "Not recorded"}
        {/if}
      </div>

      <div>
        <span class="font-semibold">Assigned Approver:</span>
        {data.po.approver_name || "Not assigned"}
      </div>

      {#if data.po.payment_type}
        <div><span class="font-semibold">Payment Type:</span> {data.po.payment_type}</div>
      {/if}

      {#if data.po.approved}
        <div>
          <span class="font-semibold">Approved:</span>
          {shortDate(data.po.approved)} by {data.po.approver_name}
        </div>
      {/if}

      {#if data.po.second_approval}
        <div>
          <span class="font-semibold">Second Approval:</span>
          {shortDate(data.po.second_approval)} by {data.po.second_approver_name}
        </div>
      {/if}

      {#if data.po.rejected}
        <div>
          <span class="font-semibold">Rejected:</span>
          {shortDate(data.po.rejected)} — {data.po.rejection_reason}
        </div>
      {/if}

      {#if data.po.attachment}
        <div>
          <span class="font-semibold">Attachment:</span>
          <!-- eslint-disable svelte/no-navigation-without-resolve -->
          <a
            href={pocketBaseFileHref("purchase_orders", data.po.id, data.po.attachment)}
            class="text-blue-600 hover:underline"
            target="_blank"
            rel="noopener noreferrer">Download</a
          >
          <!-- eslint-enable svelte/no-navigation-without-resolve -->
        </div>
      {/if}

      {#if data.po.cancelled}
        <div>
          <span class="font-semibold">Cancelled:</span>
          {shortDate(data.po.cancelled)}{#if data.po.canceller}
            by {data.po.canceller_name || data.po.canceller}{/if}
        </div>
      {/if}

      {#if data.po.closed}
        <div>
          <span class="font-semibold">Closed:</span>
          {shortDate(data.po.closed, true)}
          {#if data.po.closer}
            by {data.po.closer_name || data.po.closer}
          {:else if showSystemClosureReason}
            automatically {systemClosureReason}
          {/if}
        </div>
      {/if}

      {#if data.po.job || data.po.client_name}
        <div class="flex flex-wrap items-center gap-4">
          {#if data.po.job}
            <div class="space-y-2">
              <span class="font-semibold">Job:</span>
              <div class="flex flex-wrap items-center gap-2">
                <a
                  href={resolve(`/jobs/${data.po.job}/details`)}
                  class="text-blue-600 hover:underline"
                >
                  {data.po.job_number}
                </a>
                {#if data.po.job_description}
                  <span>— {data.po.job_description}</span>
                {/if}
              </div>
            </div>
          {/if}

          {#if data.po.category_name}
            <DsLabel color="teal">{data.po.category_name}</DsLabel>
          {/if}

          {#if data.po.client_id}
            <div>
              <span class="font-semibold">Client:</span>
              <a
                href={resolve(`/clients/${data.po.client_id}/details`)}
                class="text-blue-600 hover:underline"
              >
                {data.po.client_name}
              </a>
            </div>
          {:else if data.po.client_name}
            <div><span class="font-semibold">Client:</span> {data.po.client_name}</div>
          {/if}
        </div>
      {/if}

      {#if hasProjectJob}
        <div class="space-y-2">
          <div class="flex flex-wrap items-center gap-3">
            <span class="inline-flex items-center gap-1 font-semibold">
              <span>Covered within project budget:</span>
              <button
                type="button"
                class="inline-flex items-center text-slate-500 transition-colors hover:text-slate-700"
                aria-label="Covered within project budget explanation"
                aria-expanded={showBudgetCoverageHelp}
                aria-haspopup="dialog"
                onclick={() => {
                  showBudgetCoverageHelp = !showBudgetCoverageHelp;
                }}
              >
                <Icon icon="mdi:information-outline" width="15px" />
              </button>
            </span>
            <span class="inline-flex items-center gap-2">
              <input
                type="checkbox"
                checked={data.po.covered_within_project_budget}
                disabled
                class="h-4 w-4"
              />
              <span>{data.po.covered_within_project_budget ? "Confirmed" : "Not confirmed"}</span>
            </span>
          </div>
          {#if showBudgetCoverageHelp}
            <div class="rounded-sm border border-sky-200 bg-sky-50 p-2 text-sm text-sky-950">
              I have verified that this expense is covered within the project budget.
            </div>
          {/if}
        </div>
      {/if}

      {#if data.po.committed_expenses_count !== undefined}
        <div>
          <span class="font-semibold">Committed Expenses:</span>
          {data.po.committed_expenses_count}
        </div>
      {/if}

      {#if data.po.parent_po_number}
        <div>
          <span class="font-semibold">Parent PO:</span>
          <a
            href={resolve(`/pos/${data.po.parent_po}/details`)}
            class="text-blue-600 hover:underline">{data.po.parent_po_number}</a
          >
        </div>
      {/if}

      {#if data.po.priority_second_approver_name}
        <div>
          <span class="font-semibold">Priority Second Approver:</span>
          {data.po.priority_second_approver_name}
        </div>
      {/if}

      {#if data.po.rejector_name}
        <div><span class="font-semibold">Rejector:</span> {data.po.rejector_name}</div>
      {/if}
    </div>
  </div>
  <DSCardGrid>
    <BilledToClient kind="po" id={data.po.id} />
  </DSCardGrid>
  <!-- A rejected PO's Edit and Resubmit is in the rejection notice above. -->
  {#if data.po.status === "Unapproved" && $expensesEditingEnabled && !isRejected}
    <div class="flex flex-wrap gap-2">
      {#if isOwner && !data.po.legacy_manual_entry}
        <DsActionButton action={`/pos/${data.po.id}/edit`} color="blue">
          Edit Purchase Order
        </DsActionButton>
      {/if}
      {#if canApproveOrReject}
        <DsActionButton action={() => approvePo()} color="green">Approve</DsActionButton>
        <DsActionButton action={() => openRejectModal()} color="orange">Reject</DsActionButton>
      {/if}
    </div>
  {/if}

  {#if data.po.status === "Active"}
    <div class="flex flex-wrap gap-2">
      <POPrintButton poId={data.po.id} />
      {#if canRevise}
        <DsActionButton action={`/pos/${data.po.id}/revise`} color="blue">Revise</DsActionButton>
      {/if}
      {#if $expensesEditingEnabled && ownerMayCancel}
        <DsActionButton action={() => confirmEnd("cancel")} color="red"
          >Cancel Purchase Order</DsActionButton
        >
      {/if}
      {#if $expensesEditingEnabled && ownerMayClose}
        <DsActionButton action={() => confirmEnd("close")} color="gray"
          >Close Purchase Order</DsActionButton
        >
      {/if}
    </div>
  {/if}

  {#if isPayablesAdmin}
    <div class="mt-4 rounded-sm border border-neutral-300 bg-neutral-50 p-4">
      <h3 class="font-bold text-neutral-800">Admin Actions</h3>
      <div class="mt-2 flex gap-2">
        {#if canConvertToCumulative}
          <DsActionButton action={openConvertPopover} color="cyan">
            Convert to Cumulative
          </DsActionButton>
        {/if}
        <DsActionButton action={() => confirmEnd("cancel")} color="red"
          >Cancel Purchase Order</DsActionButton
        >
        <DsActionButton action={() => confirmEnd("close")} color="gray"
          >Close Purchase Order</DsActionButton
        >
      </div>
    </div>
  {/if}

  <POEndPopover
    bind:show={showEndPopover}
    action={endAction}
    po={data.po}
    ondone={() => goto(resolve("/pos/list"))}
  />

  <DSPopover
    bind:show={showConvertPopover}
    title="Convert PO to Cumulative"
    subtitle="This will change the purchase order from One-Time to Cumulative."
    error={convertError}
    submitting={isConvertingToCumulative}
    submitLabel="Convert"
    onSubmit={convertToCumulative}
    onCancel={closeConvertPopover}
  >
    <div class="rounded-sm border border-cyan-300 bg-cyan-50 p-3 text-sm text-cyan-950">
      <p class="font-semibold">Review what will change if you continue:</p>
      <ul class="mt-2 list-disc space-y-1 pl-5">
        <li>This purchase order will allow multiple expenses instead of a single expense.</li>
        <li>The total PO amount stays the same and becomes the cumulative spending limit.</li>
        {#if isReopenableOneTime}
          <li>The purchase order reopens, and its committed expense stays committed.</li>
        {/if}
        <li>The updated type will display after the page refreshes.</li>
      </ul>
    </div>
  </DSPopover>

  <!-- Expenses referencing this PO -->
  <section class="mt-6 space-y-2">
    <h2 class="text-xl font-semibold">Visible Expenses ({data.expenses.length})</h2>
    <DsList items={data.expenses} search={false}>
      {#snippet anchor(ex)}
        <a href={resolve(`/expenses/${ex.id}/details`)} class="text-blue-600 hover:underline">
          {shortDate(ex.date)}
        </a>
      {/snippet}
      {#snippet headline(ex)}
        {ex.description || "Expense"}
        {#if ex.committed}
          <DsLabel color="blue">Committed</DsLabel>
        {/if}
      {/snippet}
      {#snippet byline({ total })}
        <span>${total}</span>
      {/snippet}
    </DsList>
  </section>

  <RejectModal
    collectionName="purchase_orders"
    bind:this={rejectModal}
    on:refresh={refreshDetails}
  />
</div>
