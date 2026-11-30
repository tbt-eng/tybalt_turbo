import { error } from "@sveltejs/kit";
import { ClientResponseError } from "pocketbase";
import { pb } from "$lib/pocketbase";
import type { JobsRecord } from "$lib/pocketbase-types";
import type { ClientNote } from "$lib/types/notes";
import { globalStore } from "$lib/stores/global";
import {
  parseClientWorkspaceQuery,
  type WorkspaceClient,
  type WorkspaceRateSheet,
  type WorkspaceTimeDivision,
  type ClientWorkspaceTab,
} from "$lib/clientWorkspace";

export async function loadClientWorkspace(
  { params, url }: { params: { cid: string }; url: URL },
  tab: ClientWorkspaceTab,
) {
  const clientId = params.cid;
  const { view } = parseClientWorkspaceQuery(url.searchParams);
  await globalStore.ensureClaims();
  // Only the details tab shows divisions and rate sheets. Start their requests
  // with the client's so the tab waits for the slowest, not each in turn.
  const timeDivisions =
    tab === "details"
      ? pb.send<WorkspaceTimeDivision[]>(`/api/clients/${clientId}/time_divisions`, {
          method: "GET",
          requestKey: null,
        })
      : Promise.resolve([] as WorkspaceTimeDivision[]);
  const rateSheets =
    tab === "details"
      ? pb.send<WorkspaceRateSheet[]>(`/api/clients/${clientId}/rate_sheets`, {
          method: "GET",
          requestKey: null,
        })
      : Promise.resolve([] as WorkspaceRateSheet[]);
  // Route loads and hover preloads can read the same endpoint at once.
  // SvelteKit discards stale results; SDK cancellation must not cancel another load.
  let client: WorkspaceClient;
  try {
    client = await pb.send<WorkspaceClient>(`/api/clients/${clientId}`, {
      method: "GET",
      requestKey: null,
    });
  } catch (failure) {
    // The client error is the one to report; drop the other requests.
    timeDivisions.catch(() => {});
    rateSheets.catch(() => {});
    if (failure instanceof ClientResponseError && failure.status === 404)
      error(404, "Client not found.");
    throw failure;
  }
  const [divisions, sheets] = await Promise.all([timeDivisions, rateSheets]);
  const base = { client, tab, view, timeDivisions: divisions, rateSheets: sheets };
  // Load only what the open tab shows, so switching tabs stays quick.
  if (tab === "jobs") return { ...base, ...(await loadJobLists(clientId, view)), ...noNotes };
  if (tab === "notes") return { ...base, ...noJobs, ...(await loadNotes(clientId)) };
  return { ...base, ...noJobs, ...noNotes };
}

// A job on the Jobs tab: what its row shows and what its filter searches.
export type WorkspaceJob = Pick<JobsRecord, "id" | "number" | "description" | "location"> & {
  created?: string;
  expand?: { client?: { name?: string; alias?: string } };
};
const noJobs = {
  jobs: [] as WorkspaceJob[],
  counts: { projects: 0, proposals: 0, owner: 0 },
};
const noNotes = { notes: [] as ClientNote[], noteJobs: [] as JobsRecord[] };

async function loadNotes(clientId: string) {
  const [notes, noteJobs] = await Promise.all([
    pb.send<ClientNote[]>(`/api/clients/${clientId}/notes`, { method: "GET", requestKey: null }),
    pb.collection("jobs").getFullList<JobsRecord>({
      filter: pb.filter("client={:client} || job_owner={:client}", { client: clientId }),
      sort: "-created",
      fields: "id,number,description",
      requestKey: null,
    }),
  ]);
  return { notes, noteJobs };
}

// The open view loads all its jobs, with only the fields its rows show and its
// filter searches, and the page filters and pages them. The other views load one job each, only for the
// count on their tab.
async function loadJobLists(clientId: string, view: "projects" | "proposals" | "owner") {
  const filters = {
    proposals: pb.filter("client={:client} && number ~ 'P%'", { client: clientId }),
    projects: pb.filter("client={:client} && number !~ 'P%'", { client: clientId }),
    owner: pb.filter("job_owner={:client}", { client: clientId }),
  };
  const count = (key: keyof typeof filters) =>
    key === view
      ? Promise.resolve(0)
      : pb
          .collection("jobs")
          .getList(1, 1, { filter: filters[key], fields: "id", requestKey: null })
          .then((list) => list.totalItems);
  const [jobs, projects, proposals, owner] = await Promise.all([
    pb.collection("jobs").getFullList<WorkspaceJob>({
      filter: filters[view],
      sort: "-number",
      expand: "client",
      fields: "id,number,description,created,location,expand.client.name,expand.client.alias",
      requestKey: null,
    }),
    count("projects"),
    count("proposals"),
    count("owner"),
  ]);
  const counts = { projects, proposals, owner };
  counts[view] = jobs.length;
  return { jobs, counts };
}

export type ClientWorkspaceData = Awaited<ReturnType<typeof loadClientWorkspace>>;
