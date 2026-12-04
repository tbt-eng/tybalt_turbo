<script lang="ts">
  import TimeAmendmentsEditor from "$lib/components/TimeAmendmentsEditor.svelte";
  import TimeEntriesEditor from "$lib/components/TimeEntriesEditor.svelte";
  import DivisionProposalList from "$lib/components/jobs/DivisionProposalList.svelte";
  import JobSummary from "$lib/components/jobs/JobSummary.svelte";
  import type { DivisionProposal } from "$lib/divisionProposals";
  import type { TimeAmendmentsPageData, TimeEntriesPageData } from "$lib/svelte-types";
  import type { JobDetails } from "$lib/components/jobs/types";
  import { pb } from "$lib/pocketbase";
  import { globalStore } from "$lib/stores/global";

  // ?view=editor, timeentry, open, declined or job (with &decide=1 for a user who can
  // decide). Every action reloads by counting window.reloads.
  const params = new URLSearchParams(location.search);
  const view = params.get("view") ?? "editor";
  const decide = params.get("decide") === "1";
  pb.authStore.save("test-token", {
    id: "user1",
    collectionId: "_pb_users_auth_",
    collectionName: "users",
  });
  const w = window as unknown as { reloads: number };
  w.reloads = 0;
  const reload = () => {
    w.reloads += 1;
  };

  const proposal = (over: Partial<DivisionProposal>): DivisionProposal => ({
    id: "proposal0000001",
    job: "job1",
    job_number: "26-9911",
    job_description: "Bridge inspection",
    job_status: "Active",
    division: "divenv",
    division_code: "E",
    division_name: "Environmental",
    proposer: "user2",
    proposer_name: "Pat Lee",
    status: "Open",
    decider: "",
    decider_name: "",
    decided: "",
    decline_reason: "",
    created: "2026-12-01 10:00:00.000Z",
    deciders: ["Avery Chan", "Sam Roy"],
    can_decide: decide,
    message:
      "Pat Lee has asked for division E to be added to job 26-9911. It is waiting for Avery Chan, Sam Roy or someone in procurement.",
    ...over,
  });
  const open = [
    proposal({}),
    proposal({
      id: "proposal0000002",
      job: "job2",
      job_number: "25-0100",
      job_description: "Road survey",
      division: "divci",
      division_code: "CI",
      division_name: "Information Technology",
      proposer_name: "Robin Ray",
      deciders: [],
    }),
  ];
  const declined = [
    proposal({
      id: "proposal0000003",
      status: "Declined",
      decider_name: "Avery Chan",
      decided: "2026-12-02 09:00:00.000Z",
      decline_reason: "Use MD for this work",
      message: "",
      can_decide: false,
    }),
  ];

  const editorData = {
    item: {
      uid: "user1",
      date: "2026-12-01",
      time_type: "ttregular000001",
      division: "divci",
      job: "job1",
      hours: 8,
      description: "Field work",
      creator: "",
      week_ending: "",
      category: "",
      work_record: "",
    },
    editing: false,
    id: null,
  } as unknown as TimeAmendmentsPageData;

  // The browser harness swaps the global store for a plain writable; the time
  // entry editor reads the profile from it.
  (globalStore as unknown as { set: (value: unknown) => void }).set({
    claims: [],
    profile: { default_division: "", default_role: "role1", default_branch: "" },
  });

  // A new time entry with no division chosen yet.
  const timeEntryData = {
    item: {
      uid: "user1",
      date: "2026-12-01",
      time_type: "ttregular000001",
      division: "",
      job: "job1",
      hours: 8,
      description: "Field work",
    },
    editing: false,
    id: null,
  } as unknown as TimeEntriesPageData;

  const job = {
    id: "job1",
    number: "26-9911",
    description: "Bridge inspection",
    status: "Active",
    client: { id: "client1", name: "Example Client", alias: "" },
    manager: { id: "m1", given_name: "Avery", surname: "Chan" },
    allocations: [{ id: "a1", division: { id: "divmd", code: "MD", name: "Drilling" }, hours: 0 }],
    children: [],
    projects: [],
    categories: [],
  } as unknown as JobDetails;
  const jobProposals = {
    items: [proposal({})],
    can_decide: decide,
    can_add: true,
    divisions: [{ id: "divci", code: "CI", name: "Information Technology" }],
  };
</script>

{#if view === "editor"}
  <TimeAmendmentsEditor data={editorData} />
{:else if view === "timeentry"}
  <TimeEntriesEditor data={timeEntryData} />
{:else if view === "open" || view === "declined"}
  <DivisionProposalList status={view} items={view === "open" ? open : declined} onchange={reload} />
{:else}
  <JobSummary {job} jobValue={null} divisionProposals={jobProposals} ondivisionschange={reload} />
{/if}
