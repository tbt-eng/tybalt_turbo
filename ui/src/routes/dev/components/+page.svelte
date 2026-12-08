<script lang="ts">
  // Every DS component in each variant, with sample data. Point people and
  // models here (or at this file) to see what exists before writing markup.
  import { resolve } from "$app/paths";
  import { globalStore } from "$lib/stores/global";
  import { formatCurrency } from "$lib/utilities";
  import DSActionButton from "$lib/components/DSActionButton.svelte";
  import DSDoc from "$lib/components/DSDoc.svelte";
  import DSSideNav from "$lib/components/DSSideNav.svelte";
  import DSInstantSearch from "$lib/components/DSInstantSearch.svelte";
  import DSChat from "$lib/components/DSChat.svelte";
  import DSLargeInput from "$lib/components/DSLargeInput.svelte";
  import DSFlow from "$lib/components/DSFlow.svelte";
  import DSHelp from "$lib/components/DSHelp.svelte";
  import DSNotifyDot from "$lib/components/DSNotifyDot.svelte";
  import DSCallout from "$lib/components/DSCallout.svelte";
  import DSChipPicker from "$lib/components/DSChipPicker.svelte";
  import DSCard from "$lib/components/DSCard.svelte";
  import DSCardGrid from "$lib/components/DSCardGrid.svelte";
  import DSCollapsible from "$lib/components/DSCollapsible.svelte";
  import DSFilterChips from "$lib/components/DSFilterChips.svelte";
  import DSCurrencyInput from "$lib/components/DSCurrencyInput.svelte";
  import DSDateInput from "$lib/components/DSDateInput.svelte";
  import DSDefaultPin from "$lib/components/DSDefaultPin.svelte";
  import DSField from "$lib/components/DSField.svelte";
  import DSFieldList from "$lib/components/DSFieldList.svelte";
  import DSFlyout from "$lib/components/DSFlyout.svelte";
  import DSList from "$lib/components/DSList.svelte";
  import DSMenuItem from "$lib/components/DSMenuItem.svelte";
  import DSModal from "$lib/components/DSModal.svelte";
  import DSPageHeader from "$lib/components/DSPageHeader.svelte";
  import DSPicker, { pickerDropdownLimit } from "$lib/components/DSPicker.svelte";
  import DSPopover from "$lib/components/DSPopover.svelte";
  import DSRequiredLegend from "$lib/components/DSRequiredLegend.svelte";
  import DSRequiredMark from "$lib/components/DSRequiredMark.svelte";
  import DSRecordLabel from "$lib/components/DSRecordLabel.svelte";
  import DSCopyButton from "$lib/components/DSCopyButton.svelte";
  import DSCodeBlock from "$lib/components/DSCodeBlock.svelte";
  import DSSection from "$lib/components/DSSection.svelte";
  import DSMergeGroup from "$lib/components/DSMergeGroup.svelte";
  import DSSelector from "$lib/components/DSSelector.svelte";
  import DSStatusLabel from "$lib/components/DSStatusLabel.svelte";
  import DSTabBar from "$lib/components/DSTabBar.svelte";
  import DSTable, { type DSTableColumn } from "$lib/components/DSTable.svelte";
  import DSTextInput from "$lib/components/DSTextInput.svelte";
  import DSToggle from "$lib/components/DSToggle.svelte";
  import DSTokenInput from "$lib/components/DSTokenInput.svelte";
  import DsCheck from "$lib/components/DsCheck.svelte";
  import DsEditingDisabledBanner from "$lib/components/DsEditingDisabledBanner.svelte";
  import DsFileLink from "$lib/components/DsFileLink.svelte";
  import DsLabel, { type LabelShade } from "$lib/components/DsLabel.svelte";
  import MiniSearch from "minisearch";

  const isAdmin = $derived($globalStore.claims.includes("admin"));

  const chipColors = ["yellow", "green", "blue", "red", "orange", "purple", "cyan", "neutral"];
  const labelColors = [
    "neutral",
    "blue",
    "cyan",
    "teal",
    "green",
    "yellow",
    "amber",
    "orange",
    "red",
    "purple",
  ];
  const tones = ["neutral", "info", "success", "warning", "danger"] as const;
  const calloutTones = ["info", "success", "warning", "danger"] as const;
  const statuses = {
    job: ["Active", "Awarded", "Submitted", "In Progress", "Not Awarded", "Closed", "Cancelled"],
    po: ["Active", "Unapproved", "Rejected", "Closed", "Cancelled"],
    expense: ["Approved", "Committed", "Submitted", "Rejected"],
    request: ["Draft", "Awaiting approval", "Awaiting creation", "Rejected", "Recalled"],
    uncommit: ["Pending", "Approved", "Declined", "Cancelled"],
  } as const;

  // Sample form state. Nothing here is saved.
  const errors = { sample_error: { message: "This field shows its error here." } };
  let text = $state("Sample text");
  // Lined up with spaces, for DSField preformatted.
  const typedText = "1. Survey      2 days\n2. Report      1 day";
  let errorText = $state("");
  let selected = $state("b");
  const selectorItems = [
    { id: "a", name: "Option A" },
    { id: "b", name: "Option B" },
  ];
  // DSPicker: a short list is a dropdown, a long one is a search.
  let picked = $state("");
  let searched = $state("");
  const shortPickerItems = [
    { id: "s1", name: "Standard Rates" },
    { id: "s2", name: "Municipal Rates" },
    { id: "s3", name: "Contract Schedule B" },
  ];
  const longPickerItems = Array.from({ length: pickerDropdownLimit + 5 }, (_, i) => ({
    id: `l${i + 1}`,
    name: `Rate Sheet ${i + 1}`,
  }));
  const longPickerIndex = new MiniSearch<{ id: string; name: string }>({
    fields: ["name"],
    storeFields: ["id", "name"],
  });
  longPickerIndex.addAll(longPickerItems);
  let date = $state("2026-10-15");
  let checked = $state(true);
  let toggle = $state("week");
  let rateChoice = $state("choose");
  let tokens = $state(["civil", "survey"]);
  let pickedIds = $state(["1"]);
  // DSFilterChips: Fuel Card has no items, so hideEmpty hides it until selected.
  const filterChipOptions = [
    { id: "expense", label: "Expense", count: 14 },
    { id: "mileage", label: "Mileage", count: 3 },
    { id: "fuel", label: "Fuel Card", count: 0 },
  ];
  let filterChipsSelected = $state<string[]>(["mileage"]);
  let amount = $state<number | string>(1250);
  let currency = $state("");
  let pinned = $state(false);

  const listItems = [
    { id: "1", name: "First record", detail: "Byline for the first record" },
    { id: "2", name: "Second record", detail: "Byline for the second record" },
  ];

  // DSTable: the page sorts the rows; the table changes the sort.
  type TableRow = { id: string; name: string; limit: number };
  const tableColumns: DSTableColumn<TableRow>[] = [
    { id: "name", label: "Name", rowHeader: true },
    {
      id: "limit",
      label: "Limit",
      numeric: true,
      firstSort: "descending",
      muted: (row) => row.limit === 0,
    },
  ];
  const tableItems: TableRow[] = [
    { id: "t1", name: "Avery Able", limit: 250000 },
    { id: "t2", name: "Bailey Baker", limit: 0 },
    { id: "t3", name: "Casey Carter", limit: 1000000 },
  ];
  let tableSort = $state("name");
  let tableAscending = $state(true);
  const tableRows = $derived(
    [...tableItems].sort((a, b) => {
      const comparison = tableSort === "name" ? a.name.localeCompare(b.name) : a.limit - b.limit;
      return tableAscending ? comparison : -comparison;
    }),
  );

  const mergeRows = [
    { id: "m1", label: "Acme Paving", count: 12, href: "/clients/list" },
    { id: "m2", label: "Acme Paving Ltd", detail: "(Acme)", count: 3 },
    { id: "m3", label: "ACME Paving Inc.", count: 0, locked: "In a proposal" },
  ];
  let mergeKeep = $state("m1");
  let mergePicked = $state<string[]>([]);

  let modalSize = $state<"sm" | "md" | "lg">("md");
  let showModal = $state(false);
  let showLockedModal = $state(false);
  let showPopover = $state(false);
  let showDangerPopover = $state(false);
  let popoverError = $state<string | null>(null);
  let flyoutOpen = $state(false);
  let lastAction = $state("none yet");

  function openModal(size: "sm" | "md" | "lg") {
    modalSize = size;
    showModal = true;
  }

  function wait(ms: number) {
    return new Promise((resolve) => setTimeout(resolve, ms));
  }
</script>

<div class="mx-auto space-y-8 p-4">
  <DSPageHeader title="Components" subtitle="Every shared DS component in each variant">
    {#snippet context()}
      APIs and rules: descriptions/ui_design_system.md and ui/CLAUDE.md
    {/snippet}
  </DSPageHeader>

  {#if !isAdmin}
    <DSCallout tone="danger" title="Admins only">
      This page is visible to people with the admin claim.
    </DSCallout>
  {:else}
    <DSSection title="DSPageHeader">
      <DSCardGrid>
        <DSCard title="All parts" span="full">
          <DSPageHeader title="25-123" subtitle="Highway 7 bridge rehabilitation">
            {#snippet badges()}
              <DSStatusLabel status="Active" kind="job" />
              <DsLabel color="cyan">Civil</DsLabel>
            {/snippet}
            {#snippet context()}
              Subjob of <a class="link" href={resolve("/dev/components")}>25-100</a> · from proposal P25-033
            {/snippet}
            {#snippet actions()}
              <DSActionButton icon="mdi:edit-outline" title="Edit" color="blue" action={() => {}} />
              <DSActionButton
                icon="mdi:content-copy"
                title="Copy"
                color="green"
                action={() => {}}
              />
            {/snippet}
            {#snippet menu()}
              <DSMenuItem label="Change client" icon="mdi:swap-horizontal" action={() => {}} />
              <DSMenuItem label="Close project" icon="mdi:archive-check" action={() => {}} />
              <DSMenuItem
                label="Delete"
                icon="mdi:delete-outline"
                tone="danger"
                action={() => {}}
              />
            {/snippet}
          </DSPageHeader>
        </DSCard>
        <DSCard title="Title only">
          <DSPageHeader title="Jane Doe" />
        </DSCard>
        <DSCard title="Menu that renders no items (no ⋯ button)" span={2}>
          <DSPageHeader title="PO 2410-0042">
            {#snippet actions()}
              <DSActionButton icon="mdi:printer" title="Print" color="yellow" action={() => {}} />
            {/snippet}
            {#snippet menu()}
              {#if false}
                <DSMenuItem label="Never shown" action={() => {}} />
              {/if}
            {/snippet}
          </DSPageHeader>
        </DSCard>
      </DSCardGrid>
    </DSSection>

    <DSSection title="DSCardGrid and DSCard">
      <DSCardGrid>
        <DSCard title="With title and actions">
          {#snippet actions()}<a class="link" href={resolve("/dev/components")}>Open profile</a
            >{/snippet}
          Card content.
        </DSCard>
        <DSCard>No title row.</DSCard>
        <DSCard title="span: 1">One column.</DSCard>
        <DSCard title="span: 2" span={2}>Two columns from md up.</DSCard>
        <DSCard title="span: full" span="full">Every column.</DSCard>
      </DSCardGrid>
    </DSSection>

    <DSSection title="DSSection">
      {#snippet actions()}
        <DSActionButton icon="mdi:plus" title="Add" color="green" action={() => {}} />
      {/snippet}
      A page-level section with an h2 and optional actions, and no box. This block is one.
    </DSSection>

    <DSSection title="DSFieldList and DSField">
      <DSCardGrid>
        <DSCard title="columns: 1">
          <DSFieldList>
            <DSField label="Plain value" value="Acme Construction" />
            <DSField label="Number" value={42} />
            <DSField label="Link" value="P25-033" href="/dev/components" />
            <DSField label="With hint" value="$125,000.00" hint="as of Oct 1, 2026" />
            <DSField label="Empty, hidden" value="" />
            <DSField label="Empty with showEmpty" value={null} showEmpty />
            <DSField label="Preformatted" value={typedText} preformatted />
          </DSFieldList>
        </DSCard>
        <DSCard title="columns: 2" span={2}>
          <DSFieldList columns={2}>
            <DSField label="Manager" value="Jane Doe" />
            <DSField label="Branch" value="Toronto" />
            <DSField label="Custom value (children)">
              <DsLabel color="cyan">Civil</DsLabel>
              <DsLabel color="teal">Survey</DsLabel>
            </DSField>
            <DSField label="Fixed price" value="Yes" />
          </DSFieldList>
        </DSCard>
      </DSCardGrid>
    </DSSection>

    <DSSection title="DSRecordLabel">
      <DSFieldList>
        <DSField label="Code with a description">
          <DSRecordLabel label="2026-11-00004 (rev. 2)" description="Client Negotiated Rates" />
        </DSField>
        <DSField label="Linked, no description">
          <DSRecordLabel label="2026-11-00005 (rev. 0)" href="/dev/components" />
        </DSField>
        <DSField label="In a sentence">
          Priced by <DSRecordLabel
            label="2026-11-00004 (rev. 2)"
            description="Client Negotiated Rates"
            href="/dev/components"
          />.
        </DSField>
        <DSField label="With a trailing control">
          <DSRecordLabel
            label="2026-11-00004 (rev. 2)"
            description="Client Negotiated Rates"
            href="/dev/components"
          >
            {#snippet trailing()}
              <DSCopyButton text="2026-11-00004" label="Copy code 2026-11-00004" />
            {/snippet}
          </DSRecordLabel>
        </DSField>
      </DSFieldList>
    </DSSection>

    <DSSection title="DSCopyButton">
      <DSFieldList>
        <DSField label="In a sentence">
          Code 2026-11-00004 <DSCopyButton text="2026-11-00004" label="Copy code 2026-11-00004" />
          prices this job.
        </DSField>
      </DSFieldList>
    </DSSection>

    <DSSection title="DSCodeBlock">
      <DSCodeBlock
        text={JSON.stringify({ computerName: "PC-0001", note: "<b>shown as text</b>" }, null, 2)}
        label="Copy the sample"
      />
    </DSSection>

    <DSSection title="DSCallout">
      <div class="space-y-2">
        {#each calloutTones as tone (tone)}
          <DSCallout {tone} title={`tone="${tone}"`}>Body text explaining the notice.</DSCallout>
        {/each}
        <DSCallout tone="warning" title="With actions">
          A value change is waiting for review.
          {#snippet actions()}
            <DSActionButton variant="primary" action={() => {}}>Review</DSActionButton>
          {/snippet}
        </DSCallout>
        <DSCallout tone="info" icon={false}>No title and no icon.</DSCallout>
      </div>
    </DSSection>

    <DSSection title="DsEditingDisabledBanner">
      <DsEditingDisabledBanner message="Editing is disabled while the import runs." />
    </DSSection>

    <DSSection title="DSActionButton">
      <DSCardGrid>
        <DSCard title="variant: chip (default), text">
          <div class="flex flex-wrap gap-2">
            <DSActionButton action={() => {}}>Default</DSActionButton>
            {#each chipColors as color (color)}
              <DSActionButton {color} action={() => {}}>{color}</DSActionButton>
            {/each}
          </div>
        </DSCard>
        <DSCard title="variant: chip, icon (needs icon, title, color)">
          <div class="flex flex-wrap gap-2">
            {#each chipColors as color (color)}
              <DSActionButton icon="mdi:edit-outline" title={color} {color} action={() => {}} />
            {/each}
          </div>
        </DSCard>
        <DSCard title="chip: transparentBackground, loading, disabled">
          <div class="flex flex-wrap gap-2">
            <DSActionButton
              icon="mdi:delete"
              title="Transparent"
              color="red"
              transparentBackground
              action={() => {}}
            />
            <DSActionButton loading action={() => {}}>Loading</DSActionButton>
            <DSActionButton disabled action={() => {}}>Disabled</DSActionButton>
            <DSActionButton action={() => wait(1500)}>Click: auto-loading</DSActionButton>
          </div>
        </DSCard>
        <DSCard title="primary, danger, secondary, plain">
          <div class="flex flex-wrap items-center gap-2">
            <DSActionButton variant="primary" action={() => {}}>Primary</DSActionButton>
            <DSActionButton variant="danger" action={() => {}}>Danger</DSActionButton>
            <DSActionButton variant="secondary" action={() => {}}>Secondary</DSActionButton>
            <DSActionButton variant="plain" action={() => {}}>Plain</DSActionButton>
          </div>
        </DSCard>
        <DSCard title="Filled variants: icon, loading, disabled">
          <div class="flex flex-wrap items-center gap-2">
            <DSActionButton variant="primary" icon="mdi:check" action={() => {}}>
              Approve
            </DSActionButton>
            <DSActionButton variant="primary" action={() => wait(1500)}>
              Click: auto-loading
            </DSActionButton>
            <DSActionButton variant="danger" disabled action={() => {}}>Disabled</DSActionButton>
            <DSActionButton variant="plain" icon="mdi:download" action={() => {}}>
              Download
            </DSActionButton>
          </div>
        </DSCard>
      </DSCardGrid>
    </DSSection>

    <DSSection title="DsLabel">
      <DSCardGrid>
        <DSCard title="tone (when colour means something)">
          <div class="flex flex-wrap gap-2">
            {#each tones as tone (tone)}
              <DsLabel {tone}>{tone}</DsLabel>
            {/each}
          </div>
        </DSCard>
        <DSCard title="size: sm">
          <div class="flex flex-wrap gap-2">
            {#each tones as tone (tone)}
              <DsLabel {tone} size="sm">{tone}</DsLabel>
            {/each}
          </div>
        </DSCard>
        <DSCard title="style: inverted">
          <div class="flex flex-wrap gap-2">
            {#each tones as tone (tone)}
              <DsLabel {tone} style="inverted">{tone}</DsLabel>
            {/each}
          </div>
        </DSCard>
        <DSCard title="color (categorical, no meaning)" span="full">
          <div class="flex flex-wrap gap-2">
            {#each labelColors as color (color)}
              <DsLabel {color}>{color}</DsLabel>
            {/each}
          </div>
        </DSCard>
        <DSCard title="shade (how much, 1 lightest to 7 darkest)" span="full">
          <div class="flex flex-wrap gap-2">
            {#each [1, 2, 3, 4, 5, 6, 7] as LabelShade[] as shade (shade)}
              <DsLabel {shade}>{shade}</DsLabel>
            {/each}
          </div>
        </DSCard>
      </DSCardGrid>
    </DSSection>

    <DSSection title="DSStatusLabel">
      <DSFieldList columns={2}>
        {#each Object.entries(statuses) as [kind, list] (kind)}
          <DSField label={`kind="${kind}"`}>
            <div class="flex flex-wrap gap-2">
              {#each list as status (status)}
                <DSStatusLabel {status} kind={kind as "job" | "po" | "expense" | "request"} />
              {/each}
            </div>
          </DSField>
        {/each}
        <DSField label="Unknown status">
          <DSStatusLabel status="Something else" />
        </DSField>
        <DSField label="Small, for compact list rows">
          <DSStatusLabel status="Active" kind="job" size="sm" />
        </DSField>
      </DSFieldList>
    </DSSection>

    <DSSection title="DSModal and DSPopover">
      <div class="flex flex-wrap gap-2">
        <DSActionButton action={() => openModal("sm")}>Modal sm</DSActionButton>
        <DSActionButton action={() => openModal("md")}>Modal md</DSActionButton>
        <DSActionButton action={() => openModal("lg")}>Modal lg</DSActionButton>
        <DSActionButton action={() => (showLockedModal = true)}>Not dismissible</DSActionButton>
        <DSActionButton action={() => (showPopover = true)}>DSPopover</DSActionButton>
        <DSActionButton action={() => (showDangerPopover = true)}>DSPopover danger</DSActionButton>
      </div>
    </DSSection>

    <DSSection title="DSFlyout and DSMenuItem">
      <div class="flex flex-wrap items-start gap-4">
        <DSFlyout label="Sample menu" bind:open={flyoutOpen}>
          {#snippet trigger({ toggle })}
            <DSActionButton action={toggle}>Menu (align start)</DSActionButton>
          {/snippet}
          <DSMenuItem label="Run an action" icon="mdi:play" action={() => (lastAction = "run")} />
          <DSMenuItem label="Go to a link" icon="mdi:link" action="/dev/components" />
          <DSMenuItem
            label="Destructive action"
            icon="mdi:delete-outline"
            tone="danger"
            action={() => (lastAction = "delete")}
          />
        </DSFlyout>
        <DSFlyout label="Sample panel" align="end">
          {#snippet trigger({ toggle, open })}
            <DSActionButton action={toggle}
              >{open ? "Close" : "Open"} panel (align end)</DSActionButton
            >
          {/snippet}
          <div class="w-64 p-3">
            <DSFieldList>
              <DSField label="Any content" value="A flyout can hold fields, lists or history." />
            </DSFieldList>
          </div>
        </DSFlyout>
      </div>
      <DSFieldList>
        <DSField label="Last menu action" value={lastAction} />
      </DSFieldList>
    </DSSection>

    <DSSection title="DSTabBar">
      <DSTabBar
        tabs={[
          { label: "Active tab", href: "/dev/components", active: true },
          { label: "Other tab", href: "/dev/components" },
          { label: "Third tab", href: "/dev/components" },
        ]}
      />
    </DSSection>

    <DSSection title="DSHelp">
      <div class="flex gap-4">
        <DSHelp doc="project-requests#approve-a-request" label="From the docs" />
        <DSHelp title="Inline text" label="With its own text">A short explanation.</DSHelp>
      </div>
    </DSSection>

    <DSSection title="DSNotifyDot">
      <span class="inline-flex items-center gap-1">Help <DSNotifyDot label="New in Help" /></span>
    </DSSection>

    <DSSection title="DSFlow">
      <DSFlow
        steps={[
          { actor: "You", step: "Create it", detail: "One line of detail." },
          { actor: "Approver", step: "Approve it", detail: "One line of detail." },
          { actor: "Procurement", step: "Finish it", detail: "One line of detail." },
        ]}
        notes={["Rejected? Edit it and submit it again."]}
      />
    </DSSection>

    <DSSection title="DSDoc">
      <DSDoc
        blocks={[
          {
            kind: "html",
            html: "<p>Text from a docs section.</p><ol><li>First step.</li><li>Second step.</li></ol><ul><li>One point.</li></ul><table><thead><tr><th>Status</th><th>What happens next</th></tr></thead><tbody><tr><td>Draft</td><td>You edit it.</td></tr></tbody></table>",
          },
          {
            kind: "flow",
            steps: [
              { actor: "You", step: "Create it", detail: "One line of detail." },
              { actor: "Approver", step: "Approve it", detail: "One line of detail." },
            ],
            notes: [],
          },
        ]}
      />
    </DSSection>

    <DSSection title="DSSideNav">
      <DSSideNav
        title="Help"
        items={[
          { label: "Selected page", href: "#selected-page", active: true },
          { label: "Child page", href: "#child-page", indent: true },
          { label: "Other page", href: "#other-page", dotLabel: "New on this page" },
        ]}
      />
    </DSSection>

    <DSSection title="DSInstantSearch">
      <div class="flex h-64 flex-col">
        <DSInstantSearch
          label="Search the sample"
          actionLabel="Ask Help"
          onaction={() => {}}
          search={(query) =>
            query.toLowerCase().includes("time")
              ? [
                  {
                    id: "sample",
                    href: "#sample-hit",
                    title: "Submit a week",
                    context: "Time",
                    excerpt: [
                      { text: "Turbo moves the entries to a ", match: false },
                      { text: "time", match: true },
                      { text: " sheet.", match: false },
                    ],
                  },
                ]
              : []}
        >
          <p class="p-4">The content shows here. Type "time" for a hit, or other text for none.</p>
        </DSInstantSearch>
      </div>
    </DSSection>

    <DSSection title="DSLargeInput">
      <DSLargeInput label="Search or ask" />
      <DSLargeInput label="Ask a question" suggestion="How do I submit a time sheet?" />
    </DSSection>

    <DSSection title="DSChat">
      <div class="flex h-[32rem] flex-col">
        <DSChat
          notice="A line about the answers, such as what the app records."
          closeLabel="End chat"
          onask={() => {}}
          onstop={() => {}}
          onclose={() => {}}
          oncopy={() => {}}
          onrate={() => {}}
          turns={[
            {
              key: 1,
              question: "How do I submit my week?",
              html: "<p>Open <strong>Entries</strong> and select <strong>Submit</strong> on the week <sup>1</sup>.</p>",
              running: false,
              sources: [
                {
                  number: 1,
                  key: "/docs/time",
                  label: "Time",
                  href: "#sample-doc",
                  external: false,
                },
                {
                  number: 2,
                  key: "S1",
                  label: "Code: app/hooks/time_entries.go",
                  href: "#sample-code",
                  external: true,
                },
              ],
              rating: "down",
              noteSent: false,
              canRate: true,
            },
            {
              key: 2,
              question: "A question with no answer",
              html: "",
              running: false,
              message: "Help can't answer now. Try again in a minute.",
              tone: "danger",
              sources: [],
              rating: "",
              noteSent: false,
              canRate: false,
            },
            {
              key: 3,
              question: "A question that is running",
              html: "",
              running: true,
              activity: "Searching Turbo…",
              sources: [],
              rating: "",
              noteSent: false,
              canRate: false,
            },
          ]}
        />
      </div>
    </DSSection>

    <DSSection title="DSMergeGroup">
      <DSMergeGroup
        id="gallery-merge"
        title="3 clients"
        subtitle="96% match"
        rows={mergeRows}
        bind:keepId={mergeKeep}
        bind:picked={mergePicked}
        suggestedId="m1"
        countLabel="Jobs"
      >
        {#snippet actions()}
          <DSActionButton variant="primary" disabled={mergePicked.length === 0}
            >Absorb</DSActionButton
          >
        {/snippet}
      </DSMergeGroup>
    </DSSection>

    <DSSection title="DSCollapsible">
      <DSCollapsible title="Closed by default">Hidden content.</DSCollapsible>
      <DSCollapsible title="Open" collapsed={false}>Visible content.</DSCollapsible>
    </DSSection>

    <DSSection title="Inputs">
      <DSCardGrid>
        <DSCard title="DSTextInput" span={2}>
          <DSTextInput bind:value={text} {errors} fieldName="sample" uiName="Name" />
          <DSTextInput
            bind:value={errorText}
            {errors}
            fieldName="sample_error"
            uiName="With error"
          />
          <DSTextInput
            bind:value={text}
            {errors}
            fieldName="sample_lines"
            uiName="Several lines"
            rows={2}
            helperText="A line under the field that explains it."
          />
          <DSTextInput
            bind:value={text}
            {errors}
            fieldName="sample_stacked"
            uiName="Stacked"
            stacked
          />
          <DSTextInput
            bind:value={text}
            {errors}
            fieldName="sample_required"
            uiName="Required"
            required
          />
          <DSTextInput bind:value={text} {errors} fieldName="sample_help" uiName="With help">
            {#snippet help()}
              <DSHelp doc="project-requests#approve-a-request" iconOnly />
            {/snippet}
          </DSTextInput>
        </DSCard>
        <DSCard title="DSRequiredMark and DSRequiredLegend">
          <DSRequiredLegend />
          <!-- A hand-written label, such as one beside a DSDateInput. -->
          <span class="flex gap-2">
            <label for="sample-required-date">Date<DSRequiredMark /></label>
            <DSDateInput id="sample-required-date" bind:value={date} required />
          </span>
        </DSCard>
        <DSCard title="DSSelector">
          <DSSelector
            bind:value={selected}
            items={selectorItems}
            {errors}
            fieldName="sample"
            uiName="Choice"
            clear
          >
            {#snippet optionTemplate(item)}{item.name}{/snippet}
          </DSSelector>
          <DSSelector
            bind:value={selected}
            items={selectorItems}
            {errors}
            fieldName="sample_fill"
            uiName="Fill"
            fill
          >
            {#snippet optionTemplate(item)}{item.name}{/snippet}
          </DSSelector>
        </DSCard>
        <DSCard title="DSPicker" span={2}>
          <DSPicker
            bind:value={picked}
            items={shortPickerItems}
            {errors}
            fieldName="sample_picker"
            uiName="Short list"
            empty
          >
            {#snippet option(item)}{item.name}{/snippet}
          </DSPicker>
          <DSPicker
            bind:value={searched}
            items={longPickerItems}
            index={longPickerIndex}
            {errors}
            fieldName="sample_picker"
            uiName="Long list"
          >
            {#snippet option(item)}{item.name}{/snippet}
          </DSPicker>
        </DSCard>
        <DSCard title="DSDateInput">
          <DSDateInput bind:value={date} />
        </DSCard>
        <DSCard title="DsCheck">
          <DsCheck bind:value={checked} {errors} fieldName="sample" uiName="Checked" />
        </DSCard>
        <DSCard title="DSToggle">
          <DSToggle
            bind:value={toggle}
            label="Period"
            options={[
              { id: "week", label: "Week" },
              { id: "month", label: "Month" },
              { id: "year", label: "Year" },
            ]}
          />
          <!-- narrowGrid: below lg, a two-column grid; the last of an odd count spans both. -->
          <DSToggle
            bind:value={rateChoice}
            ariaLabel="Rates, narrowGrid"
            narrowGrid
            options={[
              { id: "choose", label: "Choose a sheet" },
              { id: "find", label: "Find by rates" },
              { id: "propose", label: "Propose new rates" },
            ]}
          />
        </DSCard>
        <DSCard title="DSTokenInput">
          <DSTokenInput bind:value={tokens} {errors} fieldName="sample" uiName="Tags" />
        </DSCard>
        <DSCard title="DSChipPicker">
          <DSChipPicker
            ids={pickedIds}
            index={longPickerIndex}
            {errors}
            fieldName="sample_pick"
            uiName="Add division"
            add={(id) => (pickedIds = [...pickedIds, id])}
            remove={(id) => (pickedIds = pickedIds.filter((picked) => picked !== id))}
          >
            {#snippet label(item)}{item.name}{/snippet}
          </DSChipPicker>
        </DSCard>
        <DSCard title="DSFilterChips (hideEmpty)">
          <DSFilterChips
            options={filterChipOptions}
            bind:selected={filterChipsSelected}
            label="Sample type filter"
            hideEmpty
          />
        </DSCard>
        <DSCard title="DSCurrencyInput" span={2}>
          <DSCurrencyInput bind:amount bind:currency {errors} />
          <DSCurrencyInput
            bind:amount
            bind:currency
            {errors}
            uiName="With warning and trailing pin"
            warning="This vendor's default currency is USD. Check the currency on the quote or invoice."
          >
            {#snippet trailing()}
              <DSDefaultPin
                {pinned}
                pinnedTitle="This is the default"
                unpinnedTitle="Make this the default"
                action={() => (pinned = !pinned)}
              />
            {/snippet}
          </DSCurrencyInput>
        </DSCard>
        <DSCard title="DSDefaultPin (pinned, not pinned)">
          <div class="flex gap-2">
            <DSDefaultPin
              pinned={true}
              pinnedTitle="This is the default"
              unpinnedTitle="Make this the default"
              action={() => {}}
            />
            <DSDefaultPin
              pinned={false}
              pinnedTitle="This is the default"
              unpinnedTitle="Make this the default"
              action={() => {}}
            />
          </div>
        </DSCard>
        <DSCard title="DsFileLink">
          <div class="flex gap-2">
            <DsFileLink filename="report.pdf" />
            <DsFileLink filename="photo.jpg" />
            <DsFileLink filename="scan.png" />
          </div>
        </DSCard>
      </DSCardGrid>
    </DSSection>

    <DSSection title="DSList">
      <DSList items={listItems} inListHeader="Sample list, with help in inListHeaderExtra">
        {#snippet inListHeaderExtra()}
          <DSHelp doc="project-requests#approve-a-request" label="Help" />
        {/snippet}
        {#snippet headline(item)}{item.name}{/snippet}
        {#snippet byline(item)}{item.detail}{/snippet}
        {#snippet actions()}
          <DSActionButton icon="mdi:edit-outline" title="Edit" color="blue" action={() => {}} />
        {/snippet}
      </DSList>
    </DSSection>

    <DSSection title="DSTable">
      <DSTable
        title="Sample approvers"
        label="Sample approval limits"
        caption="Sample approval limits by person"
        columns={tableColumns}
        rows={tableRows}
        key={(row) => row.id}
        bind:sortColumn={tableSort}
        bind:ascending={tableAscending}
        emptyMessage="No approvers."
      >
        {#snippet titleExtra()}
          <span>Limit · CAD</span>
          <DSHelp doc="project-approvers#approval-limits" label="Help" />
        {/snippet}
        {#snippet cell(row, column)}
          {#if column.id === "name"}{row.name}{:else}{formatCurrency(row.limit)}{/if}
        {/snippet}
      </DSTable>
      <DSTable
        title="Empty"
        label="Empty sample"
        caption="An empty sample"
        columns={tableColumns}
        rows={[]}
        key={(row) => row.id}
        sortColumn="name"
        emptyMessage="emptyMessage shows in place of the table."
      >
        {#snippet cell(row)}{row.name}{/snippet}
      </DSTable>
    </DSSection>

    <DSCallout tone="info" title="Not shown here">
      DSAutoComplete and DSSearchList need a search index, DsFileSelect needs a record, and
      DSLocationPicker, DSItemsMap and DSJobsMap load a map. See their call sites.
    </DSCallout>
  {/if}
</div>

<DSModal bind:show={showModal} title={`DSModal size="${modalSize}"`} size={modalSize}>
  {#snippet help()}
    <DSHelp doc="project-requests#approve-a-request" label="Help" />
  {/snippet}
  <p>
    Native dialog: Escape or a backdrop click closes it, focus stays inside, and the page behind is
    inert.
  </p>
  {#snippet footer()}
    <DSActionButton variant="secondary" action={() => (showModal = false)}>Cancel</DSActionButton>
    <DSActionButton variant="primary" action={() => (showModal = false)}>Done</DSActionButton>
  {/snippet}
</DSModal>

<DSModal
  bind:show={showLockedModal}
  title="Not dismissible"
  subtitle="dismissible is false, as while submitting"
  dismissible={false}
>
  <p>Escape and backdrop clicks do nothing. Use the button.</p>
  {#snippet footer()}
    <DSActionButton variant="primary" action={() => (showLockedModal = false)}>Close</DSActionButton
    >
  {/snippet}
</DSModal>

<DSPopover
  bind:show={showPopover}
  title="DSPopover"
  subtitle="A confirm or small form dialog on DSModal"
  error={popoverError}
  submitLabel="Submit with error"
  onSubmit={() => (popoverError = "Submitting shows errors here.")}
  onCancel={() => {
    popoverError = null;
    showPopover = false;
  }}
>
  <DSTextInput bind:value={text} {errors} fieldName="sample" uiName="Name" />
</DSPopover>

<DSPopover
  bind:show={showDangerPopover}
  title="Delete this sample?"
  subtitle="danger shows a red confirm button."
  submitLabel="Delete"
  danger
  onSubmit={async () => {
    await wait(1000);
    showDangerPopover = false;
  }}
>
  <p>Nothing is deleted.</p>
</DSPopover>
