<script lang="ts">
  import { pb } from "$lib/pocketbase";
  import DSHelp from "$lib/components/DSHelp.svelte";
  import DsList from "$lib/components/DSList.svelte";
  import DsActionButton from "$lib/components/DSActionButton.svelte";
  import { timesheets } from "$lib/stores/timesheets";
  import { globalStore } from "$lib/stores/global";
  import { goto } from "$app/navigation";
  import ShareModal from "$lib/components/ShareModal.svelte";
  import RejectModal from "$lib/components/RejectModal.svelte";
  import TimesheetSharedBadge from "$lib/components/TimesheetSharedBadge.svelte";
  import { shortDate, downloadCSV } from "$lib/utilities";
  import type { TimeSheetTallyQueryRow } from "$lib/utilities";
  import type { SvelteComponent } from "svelte";
  import { onMount } from "svelte";
  import DsEditingDisabledBanner from "$lib/components/DsEditingDisabledBanner.svelte";
  import { timeEditingDisabledMessage, timeEditingEnabled } from "$lib/stores/appConfig";
  import {
    canApproveTimesheet,
    canRecallTimesheet,
    canRejectTimesheet,
    canShareTimesheet,
  } from "$lib/timesheets/actions";
  import { getApiErrorMessage } from "$lib/errors";

  let shareModal: SvelteComponent;
  let rejectModal: SvelteComponent;
  const viewerId = pb.authStore.record?.id ?? "";
  const hasCommitAccess = () => $globalStore.showAllUi || $globalStore.claims.includes("commit");

  // Initialize the time sheets store when component mounts
  onMount(async () => {
    try {
      // TODO: This runs every time the page is loaded which defeats the purpose
      // of a store. We need to find a way to only run this once when the app is
      // loaded.
      await timesheets.init();
    } catch (error) {
      console.error("Failed to initialize timesheets:", error);
      globalStore.addError("Failed to load time sheets");
    }
  });

  async function unbundle(id: string) {
    try {
      await pb.send(`/api/time_sheets/${id}/unbundle`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
      });
      await globalStore.refreshAttentionCounts();

      // navigate to the time entries list to show the recalled time entries
      goto(`/time/entries/list`);
    } catch (error: any) {
      globalStore.addError(getApiErrorMessage(error, "Recall failed"));
    }
  }

  async function approve(id: string) {
    try {
      await pb.send(`/api/time_sheets/${id}/approve`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
      });
      await globalStore.refreshAttentionCounts();
    } catch (error: any) {
      globalStore.addError(getApiErrorMessage(error, "Approve failed"));
    }
  }

  function openRejectModal(id: string) {
    rejectModal?.openModal(id);
  }

  async function downloadMyTimeEntries() {
    try {
      await downloadCSV(`${pb.baseUrl}/api/time_entries/mine/csv`, "my_time_entries.csv", {
        throwOnError: true,
      });
    } catch {
      globalStore.addError("Failed to download your time entries");
    }
  }
</script>

{#snippet searchBarExtra()}
  <DsActionButton
    action="/time/entries/search"
    icon="mdi:text-search"
    title="Search my time entries"
    color="neutral"
  />
  <DsActionButton
    action={downloadMyTimeEntries}
    icon="mdi:download"
    title="Download my time entries (CSV)"
    color="neutral"
  />
  <DSHelp doc="time#change-a-time-sheet" label="Help" />
{/snippet}
{#snippet anchor({ id, week_ending }: TimeSheetTallyQueryRow)}
  <a class="font-bold hover:underline" href="/time/sheets/{id}/details">{shortDate(week_ending)}</a>
{/snippet}
{#snippet headline(tally: TimeSheetTallyQueryRow)}
  {#if tally.work_total_hours > 0}
    <span>{tally.work_total_hours} hours worked</span>
  {:else}
    <span>no work</span>
  {/if}
{/snippet}
{#snippet byline(tally: TimeSheetTallyQueryRow)}
  {#if tally.off_week_dates.length > 0}
    <span>/ off rotation week</span>
  {:else}
    <span>/ {tally.non_work_total_hours} hours off</span>
    {#if tally.off_rotation_dates.length > 0}
      <span>/ {tally.off_rotation_dates.length} day(s) off rotation</span>
    {/if}
    {#if tally.bank_entry_dates.length > 0}
      <span>/ {tally.rb_hours} hours banked</span>
    {/if}
  {/if}
{/snippet}
{#snippet line2(tally: TimeSheetTallyQueryRow)}
  <span>{tally.divisions.join(", ")}</span>
{/snippet}
{#snippet line1(tally: TimeSheetTallyQueryRow)}
  <span>{tally.job_numbers.join(", ")}</span>
{/snippet}
{#snippet line3(tally: TimeSheetTallyQueryRow)}
  <span class="flex flex-wrap items-center gap-1">
    {#if tally.rejected}
      <span class="text-red-600">Rejected: {tally.rejection_reason}</span>
    {/if}
    <TimesheetSharedBadge count={tally.shared_reviewer_count} />
    {#if tally.payout_request_dates.length > 0}
      <span>$${tally.payout_request_amount.toFixed(2)} in payout requests</span>
    {:else}
      <span>no payout requests</span>
    {/if}
  </span>
{/snippet}
{#snippet actions({
  id,
  uid,
  submitted,
  approved,
  approver,
  rejected,
  committed,
}: TimeSheetTallyQueryRow)}
  {#if canRecallTimesheet({ uid, submitted, approved, rejected, committed }, viewerId)}
    <DsActionButton action={() => unbundle(id)} icon="mdi:rewind" title="Recall" color="orange" />
  {/if}
  {#if canApproveTimesheet({ approver, submitted, approved, rejected, committed }, viewerId)}
    <DsActionButton action={() => approve(id)} icon="mdi:approve" title="Approve" color="green" />
  {/if}
  {#if canRejectTimesheet({ approver, submitted, approved, rejected, committed }, viewerId, hasCommitAccess())}
    <DsActionButton
      action={() => openRejectModal(id)}
      icon="mdi:cancel"
      title="Reject"
      color="orange"
    />
  {/if}
  <!-- This list holds your own time sheets, so only a person who approves their own can share. -->
  {#if canShareTimesheet({ approver, submitted }, viewerId)}
    <DsActionButton
      action={() => shareModal?.openModal(id)}
      icon="mdi:ios-share"
      title="Share with another manager"
      color="purple"
    />
  {/if}
{/snippet}

<ShareModal bind:this={shareModal} onchange={() => timesheets.refresh()} />
<RejectModal collectionName="time_sheets" bind:this={rejectModal} />

{#if !$timeEditingEnabled}
  <DsEditingDisabledBanner message={timeEditingDisabledMessage} />
{/if}

<!-- Show the list of items here -->
<DsList
  items={$timesheets.tallies}
  inListHeader="Time Sheets"
  search={true}
  {searchBarExtra}
  {anchor}
  {headline}
  {byline}
  {line1}
  {line2}
  {line3}
  {actions}
/>

<!--

    <template #line3="item">
      <span v-if="Object.keys(unreviewed(item)).length > 0">
        Viewers:
        <span
          class="label"
          v-for="(value, uid) in unreviewed(item)"
          v-bind:key="uid"
        >
          {{ value.displayName }}
        </span>
      </span>
      <span v-if="Object.keys(reviewed(item)).length > 0">
        Reviewed:
        <span
          class="label"
          v-for="(value, uid) in reviewed(item)"
          v-bind:key="uid"
        >
          {{ value.displayName }}
        </span>
      </span>
    </template>
-->
