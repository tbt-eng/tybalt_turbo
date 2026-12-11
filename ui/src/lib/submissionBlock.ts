// The submission block (issue 143): a manager who is away turns on Do Not
// Accept Submissions, and their staff's time sheets and expenses go to the
// person who covers for them. The server decides everything; these helpers
// read and save the block (app/routes/submission_block.go) and tell a
// submitter where their item went.
import { pb } from "$lib/pocketbase";
import { globalStore } from "$lib/stores/global";

export type SubmissionBlockPerson = { id: string; name: string };

export type SubmissionBlockCandidate = { id: string; given_name: string; surname: string };

export type SubmissionBlockState = {
  uid: string;
  name: string;
  is_approver: boolean;
  do_not_accept_submissions: boolean;
  alternate_manager: SubmissionBlockPerson | null;
  cover: SubmissionBlockPerson | null;
  // Why cover can no longer approve; empty when they can.
  cover_problem: string;
  cover_problem_text: string;
  block_set_by: SubmissionBlockPerson | null;
  block_set: string;
  cover_set_by: SubmissionBlockPerson | null;
  cover_set: string;
  // The people who may cover: active approvers who aren't blocked.
  candidates: SubmissionBlockCandidate[];
  // Blocked managers that this person covers for while blocked too. Their
  // staff can't submit until someone chooses another cover for them.
  covering_for: SubmissionBlockPerson[];
};

export type SubmissionBlockCounts = { time_sheets: number; expenses: number };

export type SubmissionBlockSaveResult = {
  state: SubmissionBlockState;
  moved: SubmissionBlockCounts;
  kept: SubmissionBlockCounts;
};

export function loadSubmissionBlock(uid: string): Promise<SubmissionBlockState> {
  return pb.send(`/api/submission_block/${uid}`, { method: "GET" });
}

export function saveSubmissionBlock(
  uid: string,
  blocked: boolean,
  cover: string,
): Promise<SubmissionBlockSaveResult> {
  return pb.send(`/api/submission_block/${uid}`, {
    method: "POST",
    body: { do_not_accept_submissions: blocked, cover: blocked ? cover : "" },
  });
}

function itemCount(counts: SubmissionBlockCounts): string {
  const parts: string[] = [];
  if (counts.time_sheets > 0) {
    parts.push(`${counts.time_sheets} time sheet${counts.time_sheets === 1 ? "" : "s"}`);
  }
  if (counts.expenses > 0) {
    parts.push(`${counts.expenses} expense${counts.expenses === 1 ? "" : "s"}`);
  }
  return parts.join(" and ");
}

// The result of a save in words: what moved to the covering person, and what
// stayed because it is that person's own.
export function submissionBlockSaveSummary(result: SubmissionBlockSaveResult): string {
  const cover = result.state.cover?.name ?? "";
  const lines: string[] = [];
  const moved = itemCount(result.moved);
  if (moved) lines.push(`Moved ${moved} to ${cover}.`);
  const kept = itemCount(result.kept);
  if (kept) {
    lines.push(
      `${kept} from ${cover} stayed with ${result.state.name}, because nobody approves their own.`,
    );
  }
  if (!result.state.do_not_accept_submissions) lines.push("Submissions are accepted again.");
  else if (lines.length === 0) lines.push(`Submissions go to ${cover}.`);
  return lines.join(" ");
}

// What the time sheet bundle and expense submit routes return.
export type SubmissionRoute = {
  approver: string;
  approver_name: string;
  redirected: boolean;
  manager?: string;
  manager_name?: string;
};

// Tells the submitter, with an app notice, that their item went to the
// person who covers for their manager. Says nothing when it went to the
// manager.
export function noticeSubmissionRoute(route: SubmissionRoute | null | undefined, item: string) {
  if (!route?.redirected) return;
  globalStore.addNotice(
    `${route.manager_name} isn't accepting submissions. Your ${item} was sent to ${route.approver_name}.`,
  );
}
