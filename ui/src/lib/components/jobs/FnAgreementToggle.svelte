<script lang="ts">
  import DSRequiredMark from "$lib/components/DSRequiredMark.svelte";
  import DSToggle from "$lib/components/DSToggle.svelte";

  // The First Nations agreement question, answered Yes or No. The approver
  // answers it at approval, with nothing selected at first; the job creator
  // sees the approver's answer and may change it. The requester is not asked
  // (issue 220).
  let { value = $bindable(""), id }: { value: string; id: string } = $props();

  const options = [
    { id: "Yes", label: "Yes" },
    { id: "No", label: "No" },
  ];
</script>

<div class="flex w-full items-center gap-2">
  <span {id}>First Nations agreement<DSRequiredMark /></span>
  <DSToggle bind:value {options} ariaLabelledBy={id} required />
</div>
