<script lang="ts">
  import { untrack } from "svelte";
  import { resolve } from "$app/paths";
  import { pb } from "$lib/pocketbase";
  import { globalStore } from "$lib/stores/global";
  import { workflowError } from "$lib/clientEditors";
  import { wholeCAD } from "$lib/jobRequests";
  import type { ProjectAuthorizationPropsResponse } from "$lib/pocketbase-types";
  import DSActionButton from "$lib/components/DSActionButton.svelte";
  import DSCallout from "$lib/components/DSCallout.svelte";
  import DSHelp from "$lib/components/DSHelp.svelte";
  import DSTable, { type DSTableColumn } from "$lib/components/DSTable.svelte";
  import DSTextInput from "$lib/components/DSTextInput.svelte";
  import DsLabel from "$lib/components/DsLabel.svelte";

  // One active holder of the project_authorization claim. id is the claim
  // assignment, which keys the limit record.
  type Approver = {
    id: string;
    given_name: string;
    surname: string;
    has_limit: boolean;
    max_value: number;
  };

  const isAdmin = $derived($globalStore.claims.includes("admin"));
  let items = $state<Approver[] | null>(null);
  let loadError = $state("");
  // Admins only: the limit record of each claim assignment, so a save updates
  // it or creates one, and the claim that the assign link opens.
  let propIds = $state<Record<string, string>>({});
  let claimId = $state("");
  let sortColumn = $state("name");
  let ascending = $state(true);
  let controller: AbortController | undefined;

  // Unsaved edits by claim assignment; a row without one shows its saved limit.
  let drafts = $state<Record<string, number | null>>({}),
    saving = $state(""),
    errors = $state<Record<string, string>>({}),
    saved = $state<Record<string, string>>({});

  async function load(admin: boolean) {
    controller?.abort();
    const request = new AbortController();
    controller = request;
    loadError = "";
    const options = { signal: request.signal, requestKey: null };
    try {
      // Everyone reads the limits from the route. The limit records and the
      // claim are admin-only, and only an admin edits.
      const [limits, props, claim] = await Promise.all([
        pb.send<{ items: Approver[] }>("/api/project_authorization/limits", {
          method: "GET",
          ...options,
        }),
        admin
          ? pb
              .collection("project_authorization_props")
              .getFullList<ProjectAuthorizationPropsResponse>(options)
          : Promise.resolve([]),
        admin
          ? pb.collection("claims").getFirstListItem('name="project_authorization"', options)
          : Promise.resolve(null),
      ]);
      if (request.signal.aborted) return;
      items = limits.items;
      propIds = Object.fromEntries(props.map((prop) => [prop.user_claim, prop.id]));
      claimId = claim?.id ?? "";
    } catch {
      if (!request.signal.aborted) loadError = "Could not load project approvers. Try again.";
    }
  }

  $effect(() => {
    const admin = isAdmin;
    untrack(() => void load(admin));
    return () => controller?.abort();
  });

  const name = (row: Approver) => `${row.given_name} ${row.surname}`.trim();
  const valid = (value: number | null | undefined): value is number =>
    typeof value === "number" && Number.isInteger(value) && value >= 1;
  const current = (row: Approver) => (row.has_limit ? row.max_value : null);
  const valueFor = (row: Approver) => (row.id in drafts ? drafts[row.id] : current(row));

  function edit(id: string, next: unknown) {
    drafts[id] = typeof next === "number" && !Number.isNaN(next) ? next : null;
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
    if (!valid(value) || value === current(row)) return;
    saving = id;
    saved[id] = "";
    errors[id] = "";
    try {
      const body = { user_claim: id, max_value: value };
      const collection = pb.collection("project_authorization_props");
      const record = propIds[id]
        ? await collection.update(propIds[id], body)
        : await collection.create(body);
      propIds[id] = record.id;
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

  // Admins edit the limit in its cell, so it is not a right-aligned amount.
  const columns = $derived<DSTableColumn<Approver>[]>([
    { id: "name", label: "Name", rowHeader: true },
    { id: "limit", label: "Limit", numeric: !isAdmin, firstSort: "descending" },
  ]);
</script>

<svelte:head><title>Project Approvers</title></svelte:head>

<main aria-label="Project Approvers">
  {#if loadError}
    <div role="alert">
      <DSCallout tone="danger">
        {loadError}
        {#snippet actions()}
          <DSActionButton action={() => load(isAdmin)} color="neutral">Retry</DSActionButton>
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
        {:else if isAdmin}
          {@const value = valueFor(row)}
          <div class="space-y-2">
            <!-- One line: the field, then the amount it holds with commas, as
                 readers see it, then Save and Cancel once it changes. -->
            <form class="flex items-center gap-2" onsubmit={(event) => save(row, event)}>
              <div class="w-32 shrink-0">
                <DSTextInput
                  type="number"
                  min={1}
                  step={1}
                  hideLabel
                  uiName={`Limit for ${name(row)}`}
                  placeholder="e.g. 250000"
                  errors={{}}
                  fieldName={`limit-${row.id}`}
                  bind:value={() => value ?? "", (next) => edit(row.id, next)}
                />
              </div>
              <span class="shrink-0" data-testid="limit-value">
                {#if value === null}
                  {#if !row.has_limit}<DsLabel tone="warning" size="sm">No limit set</DsLabel>{/if}
                {:else if valid(value)}
                  {wholeCAD(value)}
                {:else}
                  Enter whole dollars, $1 or more.
                {/if}
              </span>
              {#if changed(row)}
                <DSActionButton
                  type="submit"
                  color="green"
                  loading={saving === row.id}
                  disabled={(saving !== "" && saving !== row.id) || !valid(value)}
                  >Save</DSActionButton
                >
                <!-- The default chip: a neutral one is lost on the grey rows. -->
                <DSActionButton action={() => cancel(row.id)} disabled={saving === row.id}
                  >Cancel</DSActionButton
                >
              {/if}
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
    {#if isAdmin && claimId}
      <p class="p-4">
        <a class="link" href={resolve(`/claims/${claimId}/details`)}>Assign more approvers</a>
      </p>
    {/if}
  {/if}
</main>
