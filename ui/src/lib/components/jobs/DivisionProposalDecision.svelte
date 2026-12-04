<script lang="ts">
  import DSActionButton from "$lib/components/DSActionButton.svelte";
  import DSPopover from "$lib/components/DSPopover.svelte";
  import DSTextInput from "$lib/components/DSTextInput.svelte";
  import { globalStore } from "$lib/stores/global";
  import {
    acceptDivisionProposal,
    declineDivisionProposal,
    proposalError,
    type DivisionProposal,
  } from "$lib/divisionProposals";

  // Accept and Decline on an open division proposal, for a user who can
  // decide it. The list and the job page both use it. Decline asks for the
  // reason, which the proposer is sent. onchange reloads the caller's data.
  let { proposal, onchange }: { proposal: DivisionProposal; onchange: () => void | Promise<void> } =
    $props();

  let accepting = $state(false);
  let showDecline = $state(false);
  let reason = $state("");
  let declining = $state(false);
  let declineError = $state<string | null>(null);

  const subject = $derived(`${proposal.division_code} on job ${proposal.job_number}`);

  async function changed() {
    await globalStore.refreshAttentionCounts();
    await onchange();
  }

  async function accept() {
    accepting = true;
    try {
      await acceptDivisionProposal(proposal.id);
      await changed();
    } catch (error) {
      globalStore.addError(proposalError(error, "Accept failed"));
      await changed();
    } finally {
      accepting = false;
    }
  }

  function openDecline() {
    reason = "";
    declineError = null;
    showDecline = true;
  }

  async function decline() {
    declining = true;
    declineError = null;
    try {
      await declineDivisionProposal(proposal.id, reason);
      showDecline = false;
      await changed();
    } catch (error) {
      declineError = proposalError(error, "Decline failed");
    } finally {
      declining = false;
    }
  }
</script>

<span class="flex flex-wrap items-center gap-2">
  <DSActionButton action={accept} loading={accepting} disabled={accepting} color="green"
    >Accept</DSActionButton
  >
  <DSActionButton action={openDecline} disabled={accepting} color="orange">Decline</DSActionButton>
</span>

<DSPopover
  bind:show={showDecline}
  title="Decline Proposal"
  subtitle={subject}
  error={declineError}
  submitting={declining}
  submitLabel="Decline"
  submitDisabled={reason.trim() === ""}
  onSubmit={decline}
>
  <DSTextInput
    bind:value={reason}
    errors={{}}
    fieldName="reason"
    uiName="Why"
    placeholder="This goes to the person who proposed it"
    required
  />
</DSPopover>
