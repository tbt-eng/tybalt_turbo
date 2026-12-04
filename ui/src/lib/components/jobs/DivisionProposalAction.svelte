<script lang="ts">
  import DSActionButton from "$lib/components/DSActionButton.svelte";
  import {
    checkDivisionProposal,
    openProposalFromError,
    proposalError,
    proposeDivision,
    type DivisionProposalCheck,
  } from "$lib/divisionProposals";

  // Sits beside an editor's "Division X is not on this job" or "This job has
  // no divisions" error. One click proposes the division for the job, or adds
  // it for a user who can decide. When someone already proposed it, it says
  // who asked and who can decide, in place of the button. The entry is not
  // held: the user saves it again once the division is on the job.
  let { job, division }: { job: string; division: string } = $props();

  let check = $state<DivisionProposalCheck | null>(null);
  let sending = $state(false);
  let done = $state("");
  let error = $state("");

  $effect(() => {
    const [j, d] = [job, division];
    check = null;
    done = "";
    error = "";
    if (!j || !d) return;
    let current = true;
    checkDivisionProposal(j, d)
      .then((result) => {
        if (current) check = result;
      })
      .catch((e) => {
        if (current) error = proposalError(e, "Could not check this division.");
      });
    return () => {
      current = false;
    };
  });

  async function send() {
    sending = true;
    error = "";
    try {
      const result = await proposeDivision(job, division);
      done =
        result.result === "added"
          ? "Division added. Save again."
          : "Proposal sent. Save again after the division is added.";
    } catch (e) {
      const open = openProposalFromError(e);
      if (open && check) check = { ...check, open };
      else error = proposalError(e, "Could not send the proposal.");
    } finally {
      sending = false;
    }
  }
</script>

{#if done}
  <span role="status">{done}</span>
{:else if error}
  <span role="alert">{error}</span>
{:else if check?.on_job}
  <span role="status">The division is now on this job. Save again.</span>
{:else if check?.open && !check.can_decide}
  <span role="status">{check.open.message}</span>
{:else if check}
  <DSActionButton action={send} loading={sending} disabled={sending} color="blue"
    >{check.can_decide ? "Add this division" : "Propose this division"}</DSActionButton
  >
{/if}
