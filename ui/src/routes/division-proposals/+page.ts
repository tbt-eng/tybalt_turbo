import type { PageLoad } from "./$types";
import { fetchDivisionProposals } from "$lib/divisionProposals";

export const load: PageLoad = async ({ url }) => {
  const status = url.searchParams.get("status") === "declined" ? "declined" : "open";
  const { items } = await fetchDivisionProposals(status);
  return { status, items } as const;
};
