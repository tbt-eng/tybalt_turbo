import { pb } from "$lib/pocketbase";
import type { PageLoad } from "./$types";
import { error } from "@sveltejs/kit";
import type { ClientNote } from "$lib/types/notes";
import type { JobDetails } from "$lib/components/jobs/types";
import { fetchJobDivisionProposals } from "$lib/divisionProposals";

export const load: PageLoad = async ({ params }) => {
  try {
    const job = (await pb.send(`/api/jobs/${params.jid}/details`, {
      method: "GET",
    })) as JobDetails;
    const notes = (await pb.send(`/api/jobs/${params.jid}/notes`, {
      method: "GET",
    })) as ClientNote[];
    // The job page still shows when its division proposals fail to load.
    const divisionProposals = await fetchJobDivisionProposals(params.jid).catch(() => null);

    return { job, notes, divisionProposals };
  } catch (err) {
    console.error(`loading job details: ${err}`);
    throw error(404, `Failed to load job details: ${err}`);
  }
};
