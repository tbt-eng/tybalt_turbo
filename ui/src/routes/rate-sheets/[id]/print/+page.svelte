<script lang="ts">
  import { formatCurrency, shortDate } from "$lib/utilities";
  import { onMount } from "svelte";
  import { printWhenReady } from "$lib/printWhenReady";
  import "$lib/print.css";
  import { untrack } from "svelte";
  import type { PageData } from "./$types";

  let { data }: { data: PageData } = $props();

  let rateSheet = $state(untrack(() => data.rateSheet));
  let entries = $state(untrack(() => data.entries));
  let formerNames = $state(untrack(() => data.formerNames));
  const formerCodes = $derived(data.formerCodes);

  // Sort entries by rate descending
  const sortedEntries = $derived([...entries].sort((a, b) => b.rate - a.rate));

  onMount(printWhenReady);
</script>

<!-- A saved PDF takes its file name from the title. -->
<svelte:head><title>Rate Sheet {rateSheet.code} rev. {rateSheet.revision}</title></svelte:head>

<div class="print-page print-black">
  <!-- A table, so that its thead repeats the reference line at the top of each printed page. -->
  <table class="print-document">
    <thead>
      <tr>
        <td>
          <div class="print-reference">
            Rate sheet: {rateSheet.code} · Rev. {rateSheet.revision}
          </div>
        </td>
      </tr>
    </thead>
    <tbody>
      <tr>
        <td>
          <!-- Header -->
          <div class="mb-3 border-b-2 border-black pb-2">
            <!-- The code identifies the sheet on paper; the name only describes it. -->
            <h1 class="print-title">
              {rateSheet.code}
              <span class="text-lg font-normal">— Rev. {rateSheet.revision}</span>
            </h1>
            {#if rateSheet.name}
              <p class="mt-1 text-black">{rateSheet.name}</p>
            {/if}
            <p class="mt-1 text-sm text-black">
              Effective: {shortDate(rateSheet.effective_date, true)}
            </p>
            {#if formerNames.length > 0}
              <p class="mt-1 text-sm text-black">Formerly {formerNames.join(", ")}</p>
            {/if}
            {#if formerCodes.length > 0}
              <p class="mt-1 text-sm text-black">Former codes {formerCodes.join(", ")}</p>
            {/if}
          </div>

          <!-- Rate Entries Table -->
          <table class="print-table">
            <thead>
              <tr>
                <th>Role</th>
                <th class="print-number">Rate</th>
                <th class="print-number">Overtime Rate</th>
              </tr>
            </thead>
            <tbody>
              {#each sortedEntries as entry (entry.id)}
                <tr>
                  <td>{entry.expand?.role?.name ?? "Unknown"}</td>
                  <td class="print-number">{formatCurrency(entry.rate)}</td>
                  <td class="print-number">{formatCurrency(entry.overtime_rate)}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </td>
      </tr>
    </tbody>
  </table>
</div>
