<script lang="ts">
  import { resolve } from "$app/paths";
  import DSHelp from "$lib/components/DSHelp.svelte";
  import DSTabBar from "$lib/components/DSTabBar.svelte";
  import DSTable, { type DSTableColumn } from "$lib/components/DSTable.svelte";
  import DivisionProposalDecision from "$lib/components/jobs/DivisionProposalDecision.svelte";
  import { deciderNames, type DivisionProposal } from "$lib/divisionProposals";
  import { shortDate } from "$lib/utilities";

  // The Division Proposals list. Every signed-in user sees every proposal, so
  // they know what is coming and do not ask again. A user who can decide a
  // proposal gets Accept and Decline on it. It sorts by job or by division and
  // has no filter: proposals are meant to be handled quickly.
  let {
    status,
    items,
    onchange,
  }: {
    status: "open" | "declined";
    items: DivisionProposal[];
    // Reloads the items after a decision.
    onchange: () => void | Promise<void>;
  } = $props();

  const open = $derived(status === "open");
  let sortColumn = $state("job");
  let ascending = $state(true);

  const columns = $derived<DSTableColumn<DivisionProposal>[]>(
    open
      ? [
          { id: "job", label: "Job", rowHeader: true },
          { id: "division", label: "Division" },
          { id: "proposer", label: "Proposed by", sortable: false },
          { id: "deciders", label: "Who can decide", sortable: false, wide: true },
          { id: "actions", label: "Actions", sortable: false },
        ]
      : [
          { id: "job", label: "Job", rowHeader: true },
          { id: "division", label: "Division" },
          { id: "proposer", label: "Proposed by", sortable: false },
          { id: "decider", label: "Declined by", sortable: false },
          { id: "reason", label: "Reason", sortable: false, wide: true },
        ],
  );

  // Sorted by the chosen column, then by the other one.
  const rows = $derived(
    [...items].sort((a, b) => {
      const job = a.job_number.localeCompare(b.job_number);
      const division = a.division_code.localeCompare(b.division_code);
      const order = sortColumn === "division" ? division || job : job || division;
      return ascending ? order : -order;
    }),
  );

  const date = (value: string) => (value ? shortDate(value.slice(0, 10), true) : "");
</script>

{#snippet help()}
  <DSHelp doc="division-proposals#decide-a-proposal" label="Help" />
{/snippet}

<div class="space-y-2">
  <DSTabBar
    tabs={[
      { label: "Open", href: resolve("/division-proposals"), active: open },
      {
        label: "Declined",
        href: `${resolve("/division-proposals")}?status=declined`,
        active: !open,
      },
    ]}
    rightContent={help}
  />
  <DSTable
    title={open ? "Open Division Proposals" : "Declined Division Proposals"}
    label="Division proposals"
    caption={open
      ? "Open proposals to add a division to a job"
      : "Declined proposals to add a division to a job"}
    {columns}
    {rows}
    key={(row) => row.id}
    bind:sortColumn
    bind:ascending
    emptyMessage={open ? "No division proposals are open." : "No division proposals are declined."}
  >
    {#snippet cell(row, column)}
      {#if column.id === "job"}
        <a class="link" href={resolve("/jobs/[jid]/details", { jid: row.job })}>{row.job_number}</a>
        {row.job_description}
      {:else if column.id === "division"}
        {row.division_code} · {row.division_name}
      {:else if column.id === "proposer"}
        {row.proposer_name} on {date(row.created)}
      {:else if column.id === "deciders"}
        {deciderNames(row)}
      {:else if column.id === "actions"}
        {#if row.can_decide}
          <DivisionProposalDecision proposal={row} {onchange} />
        {/if}
      {:else if column.id === "decider"}
        {row.decider_name} on {date(row.decided)}
      {:else if column.id === "reason"}
        {row.decline_reason}
      {/if}
    {/snippet}
  </DSTable>
</div>
