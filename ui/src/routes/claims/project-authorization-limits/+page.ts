import { redirect } from "@sveltejs/kit";
import type { PageLoad } from "./$types";

// The limits moved to Project Approvers, which every signed-in user can read.
// Keep this URL working for old links and bookmarks.
export const load: PageLoad = () => {
  redirect(308, "/job-requests/approvers");
};
