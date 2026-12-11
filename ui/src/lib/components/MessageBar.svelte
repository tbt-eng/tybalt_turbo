<script lang="ts">
  import { page } from "$app/state";
  import { replaceState } from "$app/navigation";
  import { globalStore } from "$lib/stores/global";
  import { authStore } from "$lib/stores/auth";
  import DSMessageBar from "./DSMessageBar.svelte";

  // The app's message area, rendered once by the root layout above every page.
  // It shows errors from the global store, then its notices, then the flash
  // message the previous page left in page state (see $lib/flash), each with
  // a way to dismiss it.
  //
  // Above those it shows one banner that can't be dismissed: a person who
  // approves time sheets (tapr), blocks submissions and has a cover sees who
  // receives their staff's submissions, for as long as the block is on. When
  // the cover can't approve, it warns that their staff can't submit.
  //
  // This decides what to show; DSMessageBar decides how it looks. The two are
  // separate because DS components own all colour and styling and hold no app
  // state, while this one reads the store and page state and has no styling
  // of its own; see ui/CLAUDE.md.
  const flash = $derived(page.state.flash);

  const block = $derived($globalStore.submissionBlock);
  const showBlock = $derived(
    block.blocked && block.cover !== "" && $globalStore.claims.includes("tapr"),
  );

  function dismissFlash() {
    replaceState("", { ...page.state, flash: undefined });
  }
</script>

{#if showBlock}
  {#if block.coverProblem}
    <DSMessageBar tone="danger">
      You aren't accepting submissions, and {block.coverName || "your cover"} can't approve now:
      {block.coverProblem}. Your staff can't submit time sheets or expenses.
      <!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- same link as the layout's profile link -->
      <a class="link" href={`/profile/${$authStore?.model?.id}`}>Choose another cover</a>
    </DSMessageBar>
  {:else}
    <DSMessageBar tone="info">
      You aren't accepting submissions. Your staff's time sheets and expenses go to
      {block.coverName || "your cover"}.
      <!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- same link as the layout's profile link -->
      <a class="link" href={`/profile/${$authStore?.model?.id}`}>Change</a>
    </DSMessageBar>
  {/if}
{/if}

{#each $globalStore.errorMessages as error (error.id)}
  <DSMessageBar tone="danger" onDismiss={() => globalStore.dismissError(error.id)}>
    {error.message}
  </DSMessageBar>
{/each}

{#each $globalStore.noticeMessages as notice (notice.id)}
  <DSMessageBar tone="info" onDismiss={() => globalStore.dismissNotice(notice.id)}>
    {notice.message}
  </DSMessageBar>
{/each}

{#if flash}
  <DSMessageBar tone={flash.tone} onDismiss={dismissFlash}>
    {flash.message}
    {#if flash.link}
      <!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- the sender resolves it -->
      · <a class="link" href={flash.link.href}>{flash.link.label}</a>
    {/if}
  </DSMessageBar>
{/if}
