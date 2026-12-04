<script lang="ts">
  import DSActionButton from "$lib/components/DSActionButton.svelte";
  import DSPopover from "$lib/components/DSPopover.svelte";
  import DSSelector from "$lib/components/DSSelector.svelte";
  import DsLabel from "$lib/components/DsLabel.svelte";
  import DivisionProposalDecision from "$lib/components/jobs/DivisionProposalDecision.svelte";
  import {
    proposalError,
    proposeDivision,
    type JobDivisionProposals,
  } from "$lib/divisionProposals";

  // A job's open division proposals, shown beside its divisions on the job
  // page, with who asked. A user who can decide gets Accept and Decline. The
  // action below proposes a division, or adds it for a user who can decide,
  // and asks which one: an active division that is not on the job and has no
  // open proposal.
  let {
    job,
    proposals,
    onchange,
  }: {
    job: string;
    proposals: JobDivisionProposals;
    // Reloads the job and its proposals.
    onchange: () => void | Promise<void>;
  } = $props();

  let show = $state(false);
  let division = $state("");
  let sending = $state(false);
  let error = $state<string | null>(null);
  let done = $state("");

  const actionLabel = $derived(proposals.can_decide ? "Add a division" : "Propose a division");

  function open() {
    division = "";
    error = null;
    done = "";
    show = true;
  }

  async function submit() {
    sending = true;
    error = null;
    try {
      const result = await proposeDivision(job, division);
      show = false;
      done = result.result === "added" ? "Division added." : "Proposal sent.";
      await onchange();
    } catch (e) {
      error = proposalError(e, "Could not send the proposal.");
    } finally {
      sending = false;
    }
  }
</script>

{#if proposals.items.length > 0}
  <ul class="flex flex-col gap-2">
    {#each proposals.items as proposal (proposal.id)}
      <li class="flex flex-wrap items-center gap-2">
        <DsLabel tone="warning" size="sm" title={proposal.division_name}
          >{proposal.division_code} proposed</DsLabel
        >
        <span>by {proposal.proposer_name}</span>
        {#if proposal.can_decide}
          <DivisionProposalDecision {proposal} {onchange} />
        {/if}
      </li>
    {/each}
  </ul>
{/if}
{#if done}
  <span role="status">{done}</span>
{/if}
{#if proposals.can_add && proposals.divisions.length > 0}
  <div>
    <DSActionButton action={open} color="blue">{actionLabel}</DSActionButton>
  </div>
{/if}

<DSPopover
  bind:show
  title={actionLabel}
  {error}
  submitting={sending}
  submitLabel={proposals.can_decide ? "Add" : "Propose"}
  submitDisabled={division === ""}
  onSubmit={submit}
>
  <DSSelector
    bind:value={division}
    items={proposals.divisions}
    errors={{}}
    fieldName="division"
    uiName="Division"
    required
  >
    {#snippet optionTemplate(item)}{item.code} - {item.name}{/snippet}
  </DSSelector>
</DSPopover>
