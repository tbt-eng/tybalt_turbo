<script lang="ts">
  import { resolve } from "$app/paths";
  import DSCallout from "$lib/components/DSCallout.svelte";
  import DSStatusLabel from "$lib/components/DSStatusLabel.svelte";
  import type { RateSheetWaitingRequest } from "$lib/rateSheetWaitingRequests";

  // Why a rate sheet was not deactivated: the project requests that use it
  // and wait for approval or job creation, each linked to its page.
  let {
    message,
    requests,
  }: {
    message: string;
    requests: RateSheetWaitingRequest[];
  } = $props();
</script>

<DSCallout tone="danger" title="Not deactivated">
  <p>{message}</p>
  <ul class="list-disc space-y-1 pl-5">
    {#each requests as request (request.id)}
      <li>
        <a class="link" href={resolve("/job-requests/[id]", { id: request.id })}>
          {request.description || request.id}
        </a>
        <DSStatusLabel status={request.status} kind="request" size="sm" />
      </li>
    {/each}
  </ul>
</DSCallout>
