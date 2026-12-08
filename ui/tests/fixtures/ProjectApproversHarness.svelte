<script lang="ts">
  import Page from "../../src/routes/job-requests/approvers/+page.svelte";
  import { navSections } from "$lib/navConfig";
  import { globalStore } from "$lib/stores/global";
  import { pb } from "$lib/pocketbase";
  import type { Writable } from "svelte/store";

  // The people store loads only for a signed-in user; HR picks a new
  // approver from it.
  pb.authStore.save("test-token", {
    id: "u_hr",
    collectionId: "_pb_users_auth_",
    collectionName: "users",
  });

  // The browser harness replaces the application store with a writable stub.
  const testStore = globalStore as unknown as Writable<{ claims: string[] }>;

  let access = $state("time");
  $effect(() => {
    testStore.update((state) => ({ ...state, claims: access === "none" ? [] : access.split(",") }));
  });
  const entry = navSections
    .flatMap((section) => section.items)
    .find((item) => item.href === "/job-requests/approvers");
  // Whether the link shows with no claims, with project requests on and off.
  const navAccess = [true, false].map((jobRequestsEnabled) =>
    entry?.canView?.({
      claims: [],
      isBranchManager: false,
      jobRequestsEnabled,
      attentionCounts: {},
    }),
  );
</script>

<label
  >Test access
  <select aria-label="Test access" bind:value={access}>
    <option value="time">Time</option>
    <option value="admin">Admin</option>
    <option value="hr">HR</option>
    <option value="none">None</option>
  </select>
</label>
<Page />

<output hidden data-testid="nav-config">{JSON.stringify(navSections)}</output>
<output hidden data-testid="nav-access">{JSON.stringify(navAccess)}</output>
