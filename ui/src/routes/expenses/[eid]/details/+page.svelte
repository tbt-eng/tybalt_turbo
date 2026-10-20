<script lang="ts">
  import type { PageData } from "./$types";
  import { pb } from "$lib/pocketbase";
  import { globalStore } from "$lib/stores/global";
  import DsActionButton from "$lib/components/DSActionButton.svelte";
  import DsLabel from "$lib/components/DsLabel.svelte";
  import DSField from "$lib/components/DSField.svelte";
  import DSFieldList from "$lib/components/DSFieldList.svelte";
  import VendorInvoiceParts from "$lib/components/expenses/VendorInvoiceParts.svelte";
  import {
    loadVendorInvoice,
    type VendorInvoiceView,
  } from "$lib/components/expenses/vendorInvoice";
  import StoredFileHashRepairPopover from "$lib/components/StoredFileHashRepairPopover.svelte";
  import RejectModal from "$lib/components/RejectModal.svelte";
  import UncommitConfirmPopover from "$lib/components/UncommitConfirmPopover.svelte";
  import DSCallout from "$lib/components/DSCallout.svelte";
  import ExpenseUncommitRequestPopover from "$lib/components/ExpenseUncommitRequestPopover.svelte";
  import {
    expenseUncommitBlockText,
    expenseUncommitOutcomeLabel,
    expenseUncommitReasonText,
  } from "$lib/expenseUncommitRequests";
  import DSPageHeader from "$lib/components/DSPageHeader.svelte";
  import DSStatusLabel from "$lib/components/DSStatusLabel.svelte";
  import { advanceExpenseApprovalQueue } from "$lib/expenseApprovalQueue";
  import { expenseTitle } from "$lib/expenseTitle";
  import { getApiErrorMessage } from "$lib/errors";
  import Icon from "@iconify/svelte";
  import {
    formatCurrencyAmount,
    formatCurrencyEquivalent,
    openExpenseAttachment,
    shortDate,
    trimmedOrEmpty,
  } from "$lib/utilities";
  import { goto } from "$app/navigation";
  import { resolve } from "$app/paths";
  import { expensesEditingEnabled } from "$lib/stores/appConfig";
  import POCloseOfferPopover from "$lib/components/POCloseOfferPopover.svelte";
  import { loadPOCloseOffer, type POCloseOffer } from "$lib/poCloseOffer";

  export let data: PageData;
  const viewerId = pb.authStore.record?.id ?? "";
  let rejectModal: RejectModal;
  let expense = data.expense;
  // Moving through the approval queue reuses this component, so follow data.
  $: expense = data.expense;
  let hasCommitAccess = false;
  let hasAdminAccess = false;
  let hasBookKeeperAccess = false;
  let isOwner = false;
  let isApprover = false;
  let showUncommitConfirm = false;
  let showHashRepairPopover = false;
  let uncommitSubmitting = false;
  let uncommitError: string | null = null;
  let showUncommitRequest = false;
  let closeOffer: POCloseOffer | null = null;
  let showCloseOffer = false;

  $: uncommitRequest = expense.uncommit_request;
  $: holdsCommitClaim = $globalStore.claims.includes("commit");
  $: holdsAdminClaim = $globalStore.claims.includes("admin");
  $: hasCommitAccess = $globalStore.showAllUi || $globalStore.claims.includes("commit");
  $: hasAdminAccess = $globalStore.showAllUi || $globalStore.claims.includes("admin");
  $: hasBookKeeperAccess = $globalStore.claims.includes("book_keeper");
  $: isOwner = expense.creator === viewerId;
  $: isApprover = expense.approver === viewerId;
  $: hasAttachmentRepairTarget = Boolean(expense.attachment || expense.attachment_document);

  // The vendor invoice and every expense that shares it.
  let invoiceView: VendorInvoiceView | null = null;
  async function loadInvoice(id: string, number: string) {
    invoiceView = null;
    if (!number) return;
    try {
      invoiceView = await loadVendorInvoice(id);
    } catch {
      invoiceView = null;
    }
  }
  $: loadInvoice(expense.id, expense.vendor_invoice_number);

  async function refreshExpense() {
    try {
      expense = await pb.send(`/api/expenses/details/${expense.id}`, { method: "GET" });
    } catch (error: any) {
      globalStore.addError(error?.response?.error || "Failed to refresh expense details");
    }
  }

  async function submitExpense() {
    try {
      await pb.send(`/api/expenses/${expense.id}/submit`, { method: "POST" });
      await globalStore.refreshAttentionCounts();
      await refreshExpense();
    } catch (error: any) {
      globalStore.addError(error?.response?.error || "Submit failed");
    }
  }

  async function recallExpense() {
    try {
      await pb.send(`/api/expenses/${expense.id}/recall`, { method: "POST" });
      await globalStore.refreshAttentionCounts();
      await refreshExpense();
    } catch (error: any) {
      globalStore.addError(error?.response?.error || "Recall failed");
    }
  }

  async function approveExpense() {
    try {
      await pb.send(`/api/expenses/${expense.id}/approve`, { method: "POST" });
      await globalStore.refreshAttentionCounts();
    } catch (error: any) {
      globalStore.addError(error?.response?.error || "Approve failed");
      return;
    }
    await moveToNextPending("approved");
  }

  // Only an approver working through their pending queue moves on after a
  // reject; a commit holder rejecting an approved expense stays here.
  async function handleRejected() {
    if (isApprover && expense.approved === "") {
      await moveToNextPending("rejected");
    } else {
      await refreshExpense();
    }
  }

  async function moveToNextPending(verb: "approved" | "rejected") {
    try {
      await advanceExpenseApprovalQueue(expense, verb);
    } catch (error) {
      globalStore.addError(getApiErrorMessage(error, "Failed to load the next pending expense"));
      await refreshExpense();
    }
  }

  async function commitExpense() {
    try {
      await pb.send(`/api/expenses/${expense.id}/commit`, { method: "POST" });
      await globalStore.refreshAttentionCounts();
    } catch (error: any) {
      globalStore.addError(error?.response?.error || "Commit failed");
      return;
    }
    // Offer to close a Cumulative or Recurring PO that is still Active. No
    // offer, or a failed lookup, goes straight to the queue as before.
    closeOffer = await loadPOCloseOffer(expense.purchase_order, {
      claims: $globalStore.claims,
      userId: viewerId,
    });
    if (closeOffer) {
      showCloseOffer = true;
    } else {
      await goToCommitQueue();
    }
  }

  async function goToCommitQueue() {
    try {
      await goto(resolve("/reports/expense/queue"));
    } catch (error) {
      globalStore.addError(getApiErrorMessage(error, "Failed to open the commit queue"));
    }
  }

  async function uncommitExpense() {
    uncommitSubmitting = true;
    uncommitError = null;
    try {
      await pb.send(`/api/expenses/${expense.id}/uncommit`, { method: "POST" });
      showUncommitConfirm = false;
      await globalStore.refreshAttentionCounts();
      await refreshExpense();
    } catch (error: any) {
      uncommitError = error?.response?.error || "Uncommit failed";
    } finally {
      uncommitSubmitting = false;
    }
  }

  async function deleteExpense() {
    try {
      await pb.collection("expenses").delete(expense.id);
      goto(resolve("/expenses/list"));
    } catch (error: any) {
      globalStore.addError(error?.response?.message || "Delete failed");
    }
  }

  function openRejectModal() {
    rejectModal?.openModal(expense.id);
  }

  function openUncommitConfirm() {
    uncommitError = null;
    showUncommitConfirm = true;
  }

  function closeUncommitConfirm() {
    uncommitError = null;
    showUncommitConfirm = false;
  }

  async function uncommitRequested() {
    await globalStore.refreshAttentionCounts();
    await refreshExpense();
  }

  async function cancelUncommitRequest(id: string) {
    try {
      await pb.send(`/api/expense_uncommit_requests/${id}/cancel`, { method: "POST" });
      await uncommitRequested();
    } catch (error) {
      globalStore.addError(getApiErrorMessage(error, "Cancel failed"));
    }
  }

  function openHashRepairPopover() {
    showHashRepairPopover = true;
  }

  function closeHashRepairPopover() {
    showHashRepairPopover = false;
  }

  function poDiffers(expenseVal: string, poVal: string): boolean {
    return !!expense.purchase_order && !!poVal && expenseVal !== poVal;
  }

  function paymentTypeLabel(pt: string) {
    switch (pt) {
      case "CorporateCreditCard":
        return "Corporate Credit Card";
      case "OnAccount":
        return "On Account";
      case "PersonalReimbursement":
        return "Personal Reimbursement";
      default:
        return pt;
    }
  }

  function personLabel(name: string, uid: string, fallback: string): string {
    return trimmedOrEmpty(name) || trimmedOrEmpty(uid) || fallback;
  }

  $: hasSettledCadTotal = Number(expense.settled_total ?? 0) > 0;
  $: showIndicativeCadEquivalent = expense.currency_code !== "CAD" && !hasSettledCadTotal;

  // Expenses have no status field; derive the one the header shows.
  $: status = expense.committed
    ? "Committed"
    : expense.rejected
      ? "Rejected"
      : expense.approved
        ? "Approved"
        : expense.submitted
          ? "Submitted"
          : "Draft";
  $: pendingMyApproval =
    isApprover &&
    expense.submitted &&
    expense.approved === "" &&
    expense.rejected === "" &&
    expense.committed === "";
</script>

<div class="mx-auto space-y-4 p-4">
  <DSPageHeader title={expenseTitle(expense)} subtitle={expense.description}>
    {#snippet badges()}
      <DSStatusLabel {status} kind="expense" />
    {/snippet}
    {#snippet context()}
      {expense.uid_name} · {shortDate(expense.date)}
      {#if pendingMyApproval}
        · Pending your approval
        {#if data.leftToReview > 1}
          · {data.leftToReview} left to review, including this one
        {:else if data.leftToReview === 1}
          · the last one
        {/if}
      {/if}
    {/snippet}
    {#snippet actions()}
      {#if $expensesEditingEnabled}
        {#if hasAdminAccess && expense.committed !== ""}
          <DsActionButton
            action={() => openUncommitConfirm()}
            icon="mdi:undo"
            title="Uncommit"
            color="orange"
          />
        {/if}
        <!-- An admin holder has Uncommit above, so a request would only ask themselves. -->
        {#if uncommitRequest?.can_request && !holdsAdminClaim}
          <DsActionButton
            action={() => (showUncommitRequest = true)}
            icon="mdi:undo"
            title="Request uncommit"
            color="orange"
          />
        {/if}

        <!-- Owner draft actions: an unsubmitted expense can still be edited and submitted. -->
        {#if isOwner && !expense.submitted}
          <DsActionButton
            action={`/expenses/${expense.id}/edit`}
            icon="mdi:pencil"
            title="Edit"
            color="blue"
          />
          <DsActionButton
            action={() => submitExpense()}
            icon="mdi:send"
            title="Submit"
            color="blue"
          />
        {/if}

        <!-- Owner recall: allowed for submitted-but-unapproved expenses and rejected expenses until committed. -->
        {#if isOwner && ((expense.submitted && expense.approved === "") || expense.rejected !== "") && expense.committed === ""}
          <DsActionButton
            action={() => recallExpense()}
            icon="mdi:rewind"
            title="Recall"
            color="orange"
          />
        {/if}

        <!-- Owner delete: only available while the expense is still a draft. -->
        {#if isOwner && !expense.submitted && expense.committed === ""}
          <DsActionButton
            action={() => deleteExpense()}
            icon="mdi:delete"
            title="Delete"
            color="red"
          />
        {/if}

        <!-- Approver approve: only the assigned approver can approve a submitted, unrejected, uncommitted expense. -->
        {#if pendingMyApproval}
          <DsActionButton
            action={() => approveExpense()}
            icon="mdi:approve"
            title="Approve"
            color="green"
          />
        {/if}

        <!-- Reject behavior: approvers may reject any submitted, uncommitted expense; commit holders may reject approved ones. -->
        {#if (isApprover || (hasCommitAccess && expense.approved !== "")) && expense.submitted && expense.rejected === "" && expense.committed === ""}
          <DsActionButton
            action={() => openRejectModal()}
            icon="mdi:cancel"
            title="Reject"
            color="orange"
          />
        {/if}

        <!-- Commit behavior: commit holders can commit only once the submitted expense has been approved. -->
        {#if hasCommitAccess && expense.submitted && expense.approved !== "" && expense.rejected === "" && expense.committed === ""}
          <DsActionButton
            action={() => commitExpense()}
            icon="mdi:check-all"
            title="Commit"
            color="green"
          />
        {/if}
      {/if}
    {/snippet}
  </DSPageHeader>

  {#if uncommitRequest?.pending}
    <DSCallout tone="info" title="Uncommit requested">
      {uncommitRequest.pending.requester_name} asked for
      {expenseUncommitOutcomeLabel(uncommitRequest.pending.outcome).toLowerCase()}.
      {expenseUncommitReasonText(uncommitRequest.pending)}.
      <a class="link" href={resolve("/expenses/uncommit-requests")}>View the queue</a>
      {#snippet actions()}
        {#if uncommitRequest?.pending?.requester === viewerId && $expensesEditingEnabled}
          <DsActionButton action={() => cancelUncommitRequest(uncommitRequest.pending.id)}>
            Cancel request
          </DsActionButton>
        {/if}
      {/snippet}
    </DSCallout>
  {:else if uncommitRequest?.blocked && holdsCommitClaim}
    <DSCallout tone="warning" title="Uncommit can't be requested here">
      {expenseUncommitBlockText(uncommitRequest.blocked)} Message Dean on Teams.
    </DSCallout>
  {/if}

  <div class="space-y-2 rounded-sm bg-neutral-100 p-4">
    {#if expense.creator && expense.creator !== expense.uid}
      <div><span class="font-semibold">Submitted for:</span> {expense.uid_name}</div>
      <div><span class="font-semibold">Entered by:</span> {expense.creator_name}</div>
    {:else}
      <div><span class="font-semibold">Submitted By:</span> {expense.uid_name}</div>
    {/if}

    {#if expense.po_owner_uid_mismatch}
      <div class="rounded-sm border border-amber-300 bg-amber-50 p-3 text-sm text-amber-900">
        <div class="flex items-center gap-2 font-semibold">
          <Icon icon="mdi:alert-outline" width="18" />
          UID mismatch with linked purchase order
        </div>
        <div class="mt-1">
          This expense was submitted by
          {personLabel(expense.uid_name, expense.uid, "unknown submitter")}, but the linked PO
          {#if expense.purchase_order_number}
            {expense.purchase_order_number}
          {/if}
          is owned by
          {personLabel(expense.po_uid_name, expense.po_uid, "unknown PO owner")}.
        </div>
      </div>
    {/if}

    <!-- The header shows the description; repeat it here only to flag a PO mismatch. -->
    {#if poDiffers(expense.description, expense.po_description)}
      <div>
        <span class="font-semibold">Description:</span>
        {expense.description}
        <span
          class="ml-1 inline-block rounded-sm border border-amber-300 bg-amber-100 px-2 py-0.5 text-xs text-amber-600"
          >PO: {expense.po_description}</span
        >
      </div>
    {/if}

    <div>
      <span class="font-semibold">Total:</span>
      {formatCurrencyAmount(expense.total, expense.currency_code)}
      {#if expense.purchase_order && expense.po_total && expense.total !== expense.po_total}
        <span
          class="ml-1 inline-block rounded-sm border border-amber-300 bg-amber-100 px-2 py-0.5 text-xs text-amber-600"
          >PO: {formatCurrencyAmount(
            expense.po_total,
            expense.po_currency_code || expense.currency_code,
          )}</span
        >
      {/if}
    </div>

    {#if showIndicativeCadEquivalent}
      <div>
        <span class="font-semibold">Indicative CAD Equivalent:</span>
        {formatCurrencyEquivalent(
          expense.total * expense.currency_rate,
          expense.currency_rate,
          expense.currency_rate_date,
        )}
      </div>
    {/if}

    {#if hasSettledCadTotal}
      <div>
        <span class="font-semibold">Settled Total:</span>
        {formatCurrencyAmount(expense.settled_total, "CAD")}
      </div>
    {/if}

    {#if expense.payment_type}
      <div>
        <span class="font-semibold">Payment Type:</span>
        {paymentTypeLabel(expense.payment_type)}
        {#if poDiffers(expense.payment_type, expense.po_payment_type)}
          <span
            class="ml-1 inline-block rounded-sm border border-amber-300 bg-amber-100 px-2 py-0.5 text-xs text-amber-600"
            >PO: {paymentTypeLabel(expense.po_payment_type)}</span
          >
        {/if}
      </div>
    {/if}

    {#if expense.cc_last_4_digits}
      <div>
        <span class="font-semibold">Card:</span>
        ****{expense.cc_last_4_digits}
      </div>
    {/if}

    {#if expense.vendor}
      <div>
        <span class="font-semibold">Vendor:</span>
        <a
          href={resolve(`/vendors/${expense.vendor}/details`)}
          class="text-blue-600 hover:underline"
        >
          {expense.vendor_name}
          {#if trimmedOrEmpty(expense.vendor_alias)}
            <span class="opacity-60">({trimmedOrEmpty(expense.vendor_alias)})</span>
          {/if}
        </a>
        {#if poDiffers(expense.vendor, expense.po_vendor)}
          <span
            class="ml-1 inline-block rounded-sm border border-amber-300 bg-amber-100 px-2 py-0.5 text-xs text-amber-600"
          >
            PO: {expense.po_vendor_name}
            {#if trimmedOrEmpty(expense.po_vendor_alias)}
              ({trimmedOrEmpty(expense.po_vendor_alias)})
            {/if}
          </span>
        {/if}
      </div>
    {/if}

    {#if expense.purchase_order}
      <div>
        <span class="font-semibold">Purchase Order:</span>
        <a
          href={resolve(`/pos/${expense.purchase_order}/details`)}
          class="text-blue-600 hover:underline"
        >
          {expense.purchase_order_number}
        </a>
      </div>
    {/if}

    {#if expense.job}
      <div>
        <span class="font-semibold">Job:</span>
        <a href={resolve(`/jobs/${expense.job}/details`)} class="text-blue-600 hover:underline">
          {expense.job_number}
          {#if expense.job_description}
            <span class="opacity-60">— {expense.job_description}</span>
          {/if}
        </a>
        {#if poDiffers(expense.job, expense.po_job)}
          <span
            class="ml-1 inline-block rounded-sm border border-amber-300 bg-amber-100 px-2 py-0.5 text-xs text-amber-600"
            >PO: {expense.po_job_number}{#if expense.po_job_description}
              — {expense.po_job_description}{/if}</span
          >
        {/if}
      </div>
    {/if}

    {#if expense.client_name}
      <div><span class="font-semibold">Client:</span> {expense.client_name}</div>
    {/if}

    {#if expense.division_code}
      <div>
        <span class="font-semibold">Division:</span>
        {expense.division_code} — {expense.division_name}
        {#if poDiffers(expense.division, expense.po_division)}
          <span
            class="ml-1 inline-block rounded-sm border border-amber-300 bg-amber-100 px-2 py-0.5 text-xs text-amber-600"
            >PO: {expense.po_division_code} — {expense.po_division_name}</span
          >
        {/if}
      </div>
    {/if}

    {#if expense.category_name}
      <div>
        <span class="font-semibold">Category:</span>
        {expense.category_name}
        {#if poDiffers(expense.category, expense.po_category)}
          <span
            class="ml-1 inline-block rounded-sm border border-amber-300 bg-amber-100 px-2 py-0.5 text-xs text-amber-600"
            >PO: {expense.po_category_name}</span
          >
        {/if}
      </div>
    {/if}

    {#if expense.kind_name}
      <div>
        <span class="font-semibold">Kind:</span>
        {expense.kind_name}
        {#if poDiffers(expense.kind, expense.po_kind)}
          <span
            class="ml-1 inline-block rounded-sm border border-amber-300 bg-amber-100 px-2 py-0.5 text-xs text-amber-600"
            >PO: {expense.po_kind_name}</span
          >
        {/if}
      </div>
    {/if}

    {#if expense.branch_name}
      <div>
        <span class="font-semibold">Branch:</span>
        {expense.branch_name}
        {#if poDiffers(expense.branch_name, expense.po_branch_name)}
          <span
            class="ml-1 inline-block rounded-sm border border-amber-300 bg-amber-100 px-2 py-0.5 text-xs text-amber-600"
            >PO: {expense.po_branch_name}</span
          >
        {/if}
      </div>
    {/if}

    {#if expense.payment_type === "Mileage"}
      <div><span class="font-semibold">Distance:</span> {expense.distance} km</div>
    {/if}

    {#if expense.allowance_types && expense.allowance_types !== "[]"}
      <div>
        <span class="font-semibold">Allowance Types:</span>
        {expense.allowance_types}
      </div>
    {/if}

    {#if expense.vendor_invoice_number}
      <!-- Vendor invoice details are stored on the attached document. -->
      <DSFieldList>
        <DSField label="Vendor invoice" value={expense.vendor_invoice_number} />
        <DSField
          label="Invoice date"
          value={expense.vendor_invoice_date ? shortDate(expense.vendor_invoice_date, true) : ""}
        />
        <DSField
          label="Invoice total"
          value={formatCurrencyAmount(expense.vendor_invoice_total, expense.currency_code)}
        />
      </DSFieldList>
      {#if invoiceView && invoiceView.parts.length > 0}
        <VendorInvoiceParts invoice={invoiceView} currentExpenseId={expense.id} />
      {/if}
    {/if}

    {#if expense.attachment}
      <div class="flex items-center gap-2">
        <span class="font-semibold">Attachment:</span>
        <DsActionButton
          action={() => openExpenseAttachment(expense.id, expense.attachment)}
          icon="mdi:download"
        >
          Download
        </DsActionButton>
        {#if hasBookKeeperAccess}
          <DsActionButton
            action={`/pos/search?source_expense=${encodeURIComponent(expense.id)}`}
            icon="mdi:file-document-plus-outline"
            title="Create another expense with this attachment"
            color="green"
          />
        {/if}
        {#if hasAdminAccess}
          <button
            type="button"
            class="font-mono text-sm text-blue-700 underline decoration-dotted underline-offset-2 hover:text-blue-900"
            title="Audit attachment hash"
            on:click={openHashRepairPopover}
          >
            {expense.attachment_hash ? expense.attachment_hash.slice(0, 8) : "No hash"}
          </button>
        {:else if expense.attachment_hash}
          <span class="font-mono text-sm opacity-70">{expense.attachment_hash.slice(0, 8)}</span>
        {/if}
        {#if expense.attachment_hash}
          <button
            type="button"
            class="text-neutral-500 hover:text-neutral-700"
            title="Copy full hash"
            on:click={() => navigator.clipboard.writeText(expense.attachment_hash)}
          >
            <Icon icon="mdi:content-copy" width="16" />
          </button>
        {/if}
      </div>
    {:else if expense.attachment_missing_reason}
      <div class="flex items-start gap-2">
        <span class="font-semibold">Attachment:</span>
        <div
          class="max-w-2xl rounded-sm border border-amber-300 bg-amber-50 px-3 py-2 text-sm text-amber-900"
        >
          <div class="font-semibold">Missing historical attachment</div>
          <div>{expense.attachment_missing_reason}</div>
        </div>
        {#if hasAdminAccess}
          <button
            type="button"
            class="font-mono text-sm text-blue-700 underline decoration-dotted underline-offset-2 hover:text-blue-900"
            title="Review attachment missing reason"
            on:click={openHashRepairPopover}
          >
            Review
          </button>
        {/if}
      </div>
    {:else if hasAdminAccess && expense.attachment_document}
      <div class="flex items-start gap-2">
        <span class="font-semibold">Attachment:</span>
        <div
          class="max-w-2xl rounded-sm border border-red-300 bg-red-50 px-3 py-2 text-sm text-red-900"
        >
          <div class="font-semibold">Attachment document issue</div>
          <div>The linked document has no downloadable attachment.</div>
        </div>
        <button
          type="button"
          class="font-mono text-sm text-blue-700 underline decoration-dotted underline-offset-2 hover:text-blue-900"
          title="Review attachment document issue"
          on:click={openHashRepairPopover}
        >
          Review
        </button>
      </div>
    {/if}

    {#if expense.pay_period_ending}
      <div>
        <span class="font-semibold">Pay Period Ending:</span>
        {shortDate(expense.pay_period_ending)}
      </div>
    {/if}

    <div>
      <span class="font-semibold">Submitted:</span>
      {expense.submitted ? "Yes" : "No"}
    </div>

    {#if expense.approved}
      <div>
        <span class="font-semibold">Approved:</span>
        {shortDate(expense.approved)} by {expense.approver_name}
      </div>
    {/if}

    {#if expense.rejected}
      <div class="space-y-1 rounded-sm border border-red-300 bg-red-50 p-3">
        <div class="flex items-center gap-2">
          <DsLabel color="red">
            <Icon icon="mdi:cancel" width="16" class="inline-block" /> Rejected
          </DsLabel>
          <span>{shortDate(expense.rejected)} by {expense.rejector_name}</span>
        </div>
        {#if expense.rejection_reason}
          <div class="text-red-700">{expense.rejection_reason}</div>
        {/if}
      </div>
    {/if}

    {#if expense.committed}
      <div>
        <span class="font-semibold">Committed:</span>
        {shortDate(expense.committed)}
        {#if expense.committer_name}
          by {expense.committer_name}
        {/if}
        {#if expense.committed_week_ending}
          (Week ending {shortDate(expense.committed_week_ending)})
        {/if}
      </div>
    {/if}
  </div>

  <RejectModal collectionName="expenses" bind:this={rejectModal} on:refresh={handleRejected} />
  <ExpenseUncommitRequestPopover
    bind:show={showUncommitRequest}
    expenseId={expense.id}
    onRequested={uncommitRequested}
  />
  <UncommitConfirmPopover
    bind:show={showUncommitConfirm}
    recordLabel="expense"
    pendingRequest={uncommitRequest?.pending}
    submitting={uncommitSubmitting}
    error={uncommitError}
    onSubmit={uncommitExpense}
    onCancel={closeUncommitConfirm}
  />
  <POCloseOfferPopover bind:show={showCloseOffer} offer={closeOffer} ondone={goToCommitQueue} />
  <StoredFileHashRepairPopover
    show={showHashRepairPopover}
    recordId={expense.id}
    hasAttachment={hasAttachmentRepairTarget}
    currentHash={expense.attachment_hash}
    currentUpdated={expense.updated}
    missingReason={expense.attachment_missing_reason}
    auditPath={`/api/expenses/${expense.id}/attachment_hash/audit`}
    replacePath={`/api/expenses/${expense.id}/attachment_hash/replace`}
    markMissingPath={`/api/expenses/${expense.id}/attachment_missing/mark`}
    onClose={closeHashRepairPopover}
    onRepaired={refreshExpense}
  />
</div>
