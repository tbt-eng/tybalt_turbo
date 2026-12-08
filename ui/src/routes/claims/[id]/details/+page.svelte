<script lang="ts">
  import { resolve } from "$app/paths";
  import DsList from "$lib/components/DSList.svelte";
  import DSCallout from "$lib/components/DSCallout.svelte";
  import { isLimitDrivenClaim } from "$lib/approverLimits";
  import type { ClaimHolder } from "$lib/svelte-types";
  import Icon from "@iconify/svelte";

  let { data } = $props();

  // po_approver and project_authorization come and go with the limits that
  // HR sets, so they have no Bulk Assign; the note says where to set them.
  // A somewhat circuitous design; see descriptions/approver_claims_and_limits.md.
  const limitDriven = $derived(isLimitDrivenClaim(data.item?.name));
</script>

{#if data.error}
  <div class="p-4 text-red-600">{data.error}</div>
{:else if data.item}
  <div class="bg-neutral-100 px-3 py-2 text-sm text-neutral-600">
    {data.item.description}
  </div>
  {#if limitDriven}
    <div class="p-4">
      <DSCallout tone="info">
        HR gives and removes this claim by setting approval limits, on
        {#if data.item.name === "project_authorization"}
          <a class="link" href={resolve("/job-requests/approvers")}>Project Approvers</a>
        {:else}
          <a class="link" href={resolve("/admin_profiles/po_approvers")}>PO Approvers</a>
        {/if}
        or in a person's admin profile.
      </DSCallout>
    </div>
  {/if}
  {#if data.item.holders.length > 0}
    <DsList items={data.item.holders} search={true} inListHeader="{data.item.name} holders">
      {#snippet searchBarExtra()}
        {#if !limitDriven}
          <a
            href={resolve(`/claims/${data.item.id}/bulk_assign`)}
            class="flex items-center gap-1 rounded-sm bg-neutral-200 px-3 py-1 text-sm text-gray-700 hover:bg-neutral-300"
          >
            <Icon icon="mdi:edit-outline" class="text-base" /> Bulk Assign
          </a>
        {/if}
      {/snippet}
      {#snippet headline(holder: ClaimHolder)}
        <a href={resolve(`/admin_profiles/${holder.admin_profile_id}/details`)} class="link">
          {holder.given_name}
          {holder.surname}
        </a>
      {/snippet}
    </DsList>
  {:else}
    <div class="flex items-center justify-between gap-3 p-4">
      <p class="text-sm text-neutral-500">No users hold this claim.</p>
      {#if !limitDriven}
        <a
          href={resolve(`/claims/${data.item.id}/bulk_assign`)}
          class="flex items-center gap-1 rounded-sm bg-neutral-200 px-3 py-1 text-sm text-gray-700 hover:bg-neutral-300"
        >
          <Icon icon="mdi:edit-outline" class="text-base" /> Bulk Assign
        </a>
      {/if}
    </div>
  {/if}
{:else}
  <div class="p-4">Claim not found.</div>
{/if}
