<script lang="ts">
  import { onMount, untrack } from "svelte";
  import { ClientResponseError } from "pocketbase";
  import DSCard from "./DSCard.svelte";
  import DSCallout from "./DSCallout.svelte";
  import DSPicker from "./DSPicker.svelte";
  import DsCheck from "./DsCheck.svelte";
  import DSActionButton from "./DSActionButton.svelte";
  import DSFieldList from "./DSFieldList.svelte";
  import DSField from "./DSField.svelte";
  import DSHelp from "./DSHelp.svelte";
  import { managers } from "$lib/stores/managers";
  import { authStore } from "$lib/stores/auth";
  import { globalStore } from "$lib/stores/global";
  import { shortDate } from "$lib/utilities";
  import { getApiErrorMessage } from "$lib/errors";
  import {
    loadSubmissionBlock,
    saveSubmissionBlock,
    submissionBlockSaveSummary,
    type SubmissionBlockPerson,
    type SubmissionBlockState,
  } from "$lib/submissionBlock";

  // Do Not Accept Submissions for one person: on their own profile, or on
  // their admin profile for HR and admin. The server checks who may save it,
  // moves the items that wait on the person and keeps who set it. Shown only
  // for a person who approves time sheets, or who has the block on.
  let { uid }: { uid: string } = $props();

  managers.init();

  let block = $state<SubmissionBlockState | null>(null);
  let blocked = $state(false);
  let cover = $state("");
  let errors = $state<Record<string, { message: string }>>({});
  let saving = $state(false);
  let summary = $state("");
  let loadError = $state("");

  function reset(next: SubmissionBlockState) {
    block = next;
    blocked = next.do_not_accept_submissions;
    cover = next.cover?.id ?? "";
  }

  onMount(async () => {
    try {
      reset(await loadSubmissionBlock(uid));
    } catch (error: unknown) {
      // A person with no profile yet has no block to show.
      if (error instanceof ClientResponseError && error.status === 404) return;
      loadError = getApiErrorMessage(error, "Failed to load the submission block");
    }
  });

  // Turning the block on offers the person's Alternate Manager, if they can
  // cover. It is offered once each time the box is ticked: clearing the
  // choice to search for another person must not bring it back.
  let offered = false;
  $effect(() => {
    if (!block) return;
    if (!blocked) {
      offered = false;
      return;
    }
    if (offered) return;
    offered = true;
    if (untrack(() => cover) !== "") return;
    const standing = block.alternate_manager?.id ?? "";
    if (block.candidates.some((candidate) => candidate.id === standing)) cover = standing;
  });

  // The picker searches the managers index, so it offers the manager records
  // of the people the server says can cover.
  const candidateManagers = $derived.by(() => {
    const ids = new Set(block?.candidates.map((candidate) => candidate.id) ?? []);
    return $managers.items.filter((manager) => ids.has(manager.id));
  });

  const changed = $derived(
    block !== null &&
      (blocked !== block.do_not_accept_submissions ||
        (blocked && cover !== (block.cover?.id ?? ""))),
  );

  // The server's time is UTC. Show the day in the reader's own time zone.
  function localDay(when: string): string {
    const date = new Date(when.replace(" ", "T"));
    if (Number.isNaN(date.getTime())) return when.slice(0, 10);
    const month = String(date.getMonth() + 1).padStart(2, "0");
    const day = String(date.getDate()).padStart(2, "0");
    return `${date.getFullYear()}-${month}-${day}`;
  }

  function setBy(person: SubmissionBlockPerson | null, when: string): string {
    if (!person) return "";
    return when ? `${person.name}, ${shortDate(localDay(when), true)}` : person.name;
  }

  async function save() {
    saving = true;
    summary = "";
    try {
      const result = await saveSubmissionBlock(uid, blocked, cover);
      errors = {};
      reset(result.state);
      summary = submissionBlockSaveSummary(result);
      // A save moves pending items, so the counts in the menu change.
      void globalStore.refreshAttentionCounts();
      if (uid === $authStore?.model?.id) {
        globalStore.setSubmissionBlock(
          result.state.do_not_accept_submissions,
          result.state.cover?.id ?? "",
          result.state.cover?.name ?? "",
          result.state.cover_problem_text,
        );
      }
    } catch (error: unknown) {
      errors = error instanceof ClientResponseError ? (error.data?.data ?? {}) : {};
      if (Object.keys(errors).length === 0) {
        errors = { cover: { message: getApiErrorMessage(error, "Save failed") } };
      }
    } finally {
      saving = false;
    }
  }
</script>

{#if loadError}
  <DSCallout tone="danger">{loadError}</DSCallout>
{:else if block && (block.is_approver || block.do_not_accept_submissions)}
  <DSCard title="Submissions">
    {#snippet actions()}
      <DSHelp doc="profile#block-submissions" label="Help" />
    {/snippet}
    {#if block.do_not_accept_submissions && block.cover_problem}
      <DSCallout tone="warning" title="Submissions are refused">
        {block.cover?.name ?? "No one"} can't approve now: {block.cover_problem_text}. Staff who
        report to {block.name} can't submit time sheets or expenses until you choose another person.
      </DSCallout>
    {/if}
    {#if block.do_not_accept_submissions && block.covering_for.length > 0}
      <DSCallout tone="warning" title="A cover is needed">
        {block.name} covers for {block.covering_for.map((person) => person.name).join(", ")}. Their
        staff can't submit time sheets or expenses until someone chooses another cover for them.
        Turbo told HR.
      </DSCallout>
    {/if}
    <DsCheck
      bind:value={blocked}
      {errors}
      fieldName="do_not_accept_submissions"
      uiName="Do Not Accept Submissions"
    />
    {#if blocked && $managers.index !== null}
      <DSPicker
        bind:value={cover}
        items={candidateManagers}
        index={$managers.index}
        {errors}
        fieldName="cover"
        uiName="Cover"
        empty
        required
      >
        {#snippet option(person)}{person.given_name} {person.surname}{/snippet}
      </DSPicker>
    {/if}
    {#if block.do_not_accept_submissions}
      <DSFieldList columns={2}>
        <DSField label="Cover" value={block.cover?.name} />
        <DSField label="Blocked By" value={setBy(block.block_set_by, block.block_set)} />
        <DSField label="Cover Chosen By" value={setBy(block.cover_set_by, block.cover_set)} />
      </DSFieldList>
    {/if}
    {#if summary}
      <DSCallout tone="success">{summary}</DSCallout>
    {/if}
    <div class="flex items-center gap-2">
      <DSActionButton action={save} loading={saving} disabled={!changed} variant="primary">
        Save Submissions
      </DSActionButton>
    </div>
  </DSCard>
{/if}
