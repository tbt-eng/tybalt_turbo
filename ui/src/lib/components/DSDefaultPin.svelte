<script lang="ts">
  import DsActionButton from "./DSActionButton.svelte";

  // The pin beside a field that makes its value a default: a filled green pin
  // when the value is already the default, an outlined yellow pin when it is
  // not. Selecting it saves the value as the default. Put it in the field's
  // `trailing` snippet (DSSelector, DSCurrencyInput).
  let {
    pinned,
    pinnedTitle,
    unpinnedTitle,
    action,
  }: {
    pinned: boolean;
    // The tooltip and accessible name when the value is the default.
    pinnedTitle: string;
    // The tooltip and accessible name when it is not.
    unpinnedTitle: string;
    action: () => void;
  } = $props();
</script>

<DsActionButton
  {action}
  icon={pinned ? "mdi:pin" : "mdi:pin-outline"}
  title={pinned ? pinnedTitle : unpinnedTitle}
  color={pinned ? "green" : "yellow"}
/>
