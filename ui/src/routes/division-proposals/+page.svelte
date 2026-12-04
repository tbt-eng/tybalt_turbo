<script lang="ts">
  import { invalidateAll } from "$app/navigation";
  import DivisionProposalList from "$lib/components/jobs/DivisionProposalList.svelte";
  import type { PageData } from "./$types";

  let { data }: { data: PageData } = $props();
</script>

<svelte:head>
  <title>Division Proposals</title>
</svelte:head>

<DivisionProposalList status={data.status} items={data.items} onchange={invalidateAll} />
