<script lang="ts">
  import { onMount, untrack } from "svelte";
  import { globalStore } from "$lib/stores/global";
  import { profiles } from "$lib/stores/profiles";
  import { workflowError } from "$lib/clientEditors";
  import { validProjectLimit, wholeCAD } from "$lib/jobRequests";
  import { pb } from "$lib/pocketbase";
  import { removeProjectApprover, saveProjectApproverLimit } from "$lib/approverLimits";
  import DSActionButton from "$lib/components/DSActionButton.svelte";
  import DSCallout from "$lib/components/DSCallout.svelte";
  import DSHelp from "$lib/components/DSHelp.svelte";
  import DSPicker from "$lib/components/DSPicker.svelte";
  import DSPopover from "$lib/components/DSPopover.svelte";
  import DSSection from "$lib/components/DSSection.svelte";
  import DSTable, { type DSTableColumn } from "$lib/components/DSTable.svelte";
  import DsLabel from "$lib/components/DsLabel.svelte";
  import ProjectLimitInput from "$lib/components/jobs/ProjectLimitInput.svelte";

  // One active project approver. id is the claim assignment, which keys the
  // limit record; uid is the person, which the HR routes take.
  type Approver = {
    id: string;
    uid: string;
    given_name: string;
    surname: string;
    has_limit: boolean;
    max_value: number;
  };

  // HR sets, adds and removes project approvers; everyone else reads. The
  // routes give or take the project_authorization claim with the limit: a
  // somewhat circuitous design, see descriptions/approver_claims_and_limits.md.
  const canEdit = $derived($globalStore.claims.includes("hr"));
  let items = $state<Approver[] | null>(null);
  let loadError = $state("");
  let sortColumn = $state("name");
  let ascending = $state(true);
  let controller: AbortController | undefined;

  // Unsaved edits by claim assignment; a row without one shows its saved limit.
  let drafts = $state<Record<string, number | null>>({}),
    saving = $state(""),
    errors = $state<Record<string, string>>({}),
    saved = $state<Record<string, string>>({});

  // Remove: the row waiting for confirmation.
  let removing = $state<Approver | null>(null),
    showRemove = $state(false),
    removeBusy = $state(false),
    removeError = $state<string | null>(null),
    removed = $state("");

  // Add: a person who is not an approver yet, and their limit.
  let newUid = $state(""),
    newLimit = $state<number | null>(null),
    adding = $state(false),
    addErrors = $state<Record<string, { message: string }>>({}),
    added = $state("");

  async function load() {
    controller?.abort();
    const request = new AbortController();
    controller = request;
    loadError = "";
    try {
      const limits = await pb.send<{ items: Approver[] }>("/api/project_authorization/limits", {
        method: "GET",
        signal: request.signal,
        requestKey: null,
      });
      if (request.signal.aborted) return;
      items = limits.items;
    } catch {
      if (!request.signal.aborted) loadError = "Could not load project approvers. Try again.";
    }
  }

  onMount(() => {
    void load();
    return () => controller?.abort();
  });

  // Only HR adds approvers, from the list of people.
  $effect(() => {
    if (canEdit) untrack(() => profiles.init());
  });

  const name = (row: Approver) => `${row.given_name} ${row.surname}`.trim();
  const current = (row: Approver) => (row.has_limit ? row.max_value : null);
  const valueFor = (row: Approver) => (row.id in drafts ? drafts[row.id] : current(row));

  function edit(id: string, next: number | null) {
    drafts[id] = next;
    saved[id] = "";
    errors[id] = "";
  }

  // Save and Cancel show only on a row whose field differs from its saved limit.
  const changed = (row: Approver) => valueFor(row) !== current(row);

  function cancel(id: string) {
    delete drafts[id];
    errors[id] = "";
  }

  async function save(row: Approver, event: SubmitEvent) {
    event.preventDefault();
    const id = row.id,
      value = valueFor(row);
    if (!validProjectLimit(value) || value === current(row)) return;
    saving = id;
    saved[id] = "";
    errors[id] = "";
    try {
      await saveProjectApproverLimit(row.uid, value);
      row.has_limit = true;
      row.max_value = value;
      delete drafts[id];
      saved[id] = `Saved. ${name(row)} can now approve projects up to ${wholeCAD(value)}.`;
    } catch (e) {
      errors[id] = workflowError(e);
    } finally {
      saving = "";
    }
  }

  function askRemove(row: Approver) {
    removing = row;
    removeError = null;
    removed = "";
    showRemove = true;
  }

  async function confirmRemove() {
    if (!removing) return;
    const row = removing;
    removeBusy = true;
    removeError = null;
    try {
      await removeProjectApprover(row.uid);
      items = (items ?? []).filter((item) => item.id !== row.id);
      removed = `${name(row)} is no longer a project approver.`;
      showRemove = false;
      removing = null;
    } catch (e) {
      removeError = workflowError(e);
    } finally {
      removeBusy = false;
    }
  }

  // People who are not approvers already; a DSPicker needs an id.
  const candidates = $derived.by(() => {
    const approvers = new Set((items ?? []).map((item) => item.uid));
    return $profiles.items
      .filter((profile) => !approvers.has(profile.uid))
      .map((profile) => ({ ...profile, id: profile.uid }));
  });

  async function add(event: SubmitEvent) {
    event.preventDefault();
    addErrors = {};
    added = "";
    if (!newUid) {
      addErrors = { person: { message: "Choose a person." } };
      return;
    }
    if (!validProjectLimit(newLimit)) {
      addErrors = { new_limit: { message: "Enter whole dollars, $1 or more." } };
      return;
    }
    adding = true;
    try {
      await saveProjectApproverLimit(newUid, newLimit);
      const person = candidates.find((candidate) => candidate.id === newUid);
      added = `Added. ${person ? `${person.given_name} ${person.surname}` : "The person"} can now approve projects up to ${wholeCAD(newLimit)}.`;
      newUid = "";
      newLimit = null;
      await load();
    } catch (e) {
      addErrors = { new_limit: { message: workflowError(e) } };
    } finally {
      adding = false;
    }
  }

  // People without a limit stay last in both directions of the limit sort.
  const rows = $derived(
    [...(items ?? [])].sort((a, b) => {
      const names = `${a.surname} ${a.given_name}`.localeCompare(`${b.surname} ${b.given_name}`);
      if (sortColumn === "name") return ascending ? names : -names;
      if (a.has_limit !== b.has_limit) return a.has_limit ? -1 : 1;
      const comparison = a.max_value - b.max_value;
      return (ascending ? comparison : -comparison) || names;
    }),
  );

  // HR edits the limit in its cell, so it is not a right-aligned amount.
  const columns = $derived<DSTableColumn<Approver>[]>([
    { id: "name", label: "Name", rowHeader: true },
    { id: "limit", label: "Limit", numeric: !canEdit, firstSort: "descending" },
  ]);
</script>

<svelte:head><title>Project Approvers</title></svelte:head>

<main aria-label="Project Approvers">
  {#if loadError}
    <div role="alert">
      <DSCallout tone="danger">
        {loadError}
        {#snippet actions()}
          <DSActionButton action={() => load()} color="neutral">Retry</DSActionButton>
        {/snippet}
      </DSCallout>
    </div>
  {:else if items === null}
    <p role="status" class="p-4">Loading project approvers…</p>
  {:else}
    <DSTable
      title="Project Approvers"
      label="Project approval limits"
      caption="Project approval limits by person, in whole CAD before tax"
      {columns}
      {rows}
      key={(row) => row.id}
      bind:sortColumn
      bind:ascending
      emptyMessage="No active project approvers."
    >
      {#snippet titleExtra()}
        <span>Limit · CAD before tax</span>
        <DSHelp doc="project-approvers#approval-limits" label="Help" />
      {/snippet}
      {#snippet cell(row, column)}
        {#if column.id === "name"}
          {name(row)}
        {:else if canEdit}
          {@const value = valueFor(row)}
          <div class="space-y-2">
            <!-- One line: the field, then the amount it holds with commas, as
                 readers see it, then Save and Cancel once it changes, or
                 Remove while it does not. -->
            <form onsubmit={(event) => save(row, event)}>
              <ProjectLimitInput
                hideLabel
                uiName={`Limit for ${name(row)}`}
                fieldName={`limit-${row.id}`}
                noLimit={!row.has_limit}
                bind:value={() => value, (next) => edit(row.id, next)}
              >
                {#snippet actions()}
                  {#if changed(row)}
                    <DSActionButton
                      type="submit"
                      color="green"
                      loading={saving === row.id}
                      disabled={(saving !== "" && saving !== row.id) || !validProjectLimit(value)}
                      >Save</DSActionButton
                    >
                    <!-- The default chip: a neutral one is lost on the grey rows. -->
                    <DSActionButton action={() => cancel(row.id)} disabled={saving === row.id}
                      >Cancel</DSActionButton
                    >
                  {:else}
                    <DSActionButton
                      action={() => askRemove(row)}
                      icon="mdi:delete"
                      title={`Remove ${name(row)}`}
                      color="red"
                      disabled={saving !== "" || removeBusy}
                    />
                  {/if}
                {/snippet}
              </ProjectLimitInput>
            </form>
            {#if saved[row.id]}
              <div role="status"><DSCallout tone="success">{saved[row.id]}</DSCallout></div>
            {/if}
            {#if errors[row.id]}
              <div role="alert"><DSCallout tone="danger">{errors[row.id]}</DSCallout></div>
            {/if}
          </div>
        {:else if row.has_limit}
          {wholeCAD(row.max_value)}
        {:else}
          <DsLabel tone="warning" size="sm">No limit set</DsLabel>
        {/if}
      {/snippet}
    </DSTable>
    {#if removed}
      <div role="status" class="p-4"><DSCallout tone="success">{removed}</DSCallout></div>
    {/if}
    {#if canEdit}
      <div class="p-4">
        <DSSection title="Add a project approver">
          <form class="space-y-2" onsubmit={add}>
            <DSPicker
              bind:value={newUid}
              items={candidates}
              index={$profiles.index}
              errors={addErrors}
              fieldName="person"
              uiName="Person"
              empty
            >
              {#snippet option(person)}{person.given_name} {person.surname}{/snippet}
            </DSPicker>
            <ProjectLimitInput
              bind:value={newLimit}
              uiName="Project Approval Limit"
              fieldName="new_limit"
              errors={addErrors}
              required
            >
              {#snippet actions()}
                <DSActionButton type="submit" color="green" loading={adding}>Add</DSActionButton>
              {/snippet}
            </ProjectLimitInput>
            {#if added}
              <div role="status"><DSCallout tone="success">{added}</DSCallout></div>
            {/if}
          </form>
        </DSSection>
      </div>
    {/if}
  {/if}
</main>

<DSPopover
  bind:show={showRemove}
  title="Remove project approver"
  subtitle={removing ? `${name(removing)} can no longer approve projects.` : ""}
  error={removeError}
  submitting={removeBusy}
  submitLabel="Remove"
  danger
  onSubmit={confirmRemove}
>
  <p>Their project approval limit is removed too.</p>
</DSPopover>
