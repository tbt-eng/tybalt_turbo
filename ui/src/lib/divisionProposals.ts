import { pb } from "$lib/pocketbase";
import { getApiErrorMessage } from "$lib/errors";

// Division proposals (issue 226). Any signed-in user proposes that a division
// be added to a job when an entry is refused because the division is not on
// the job. The job's manager, alternate manager or procurement accepts or
// declines; for them the same action adds the division at once. The server
// routes are in app/routes/job_division_proposals.go.

export interface DivisionProposal {
  id: string;
  job: string;
  job_number: string;
  job_description: string;
  job_status: string;
  division: string;
  division_code: string;
  division_name: string;
  proposer: string;
  proposer_name: string;
  status: "Open" | "Declined";
  decider: string;
  decider_name: string;
  decided: string;
  decline_reason: string;
  created: string;
  // The names of the job's manager and alternate manager. Procurement can
  // decide too.
  deciders: string[];
  can_decide: boolean;
  // For an open proposal: who asked, and who it is waiting for.
  message: string;
}

export interface DivisionProposalCheck {
  can_decide: boolean;
  open: DivisionProposal | null;
  on_job: boolean;
}

export interface JobDivisionProposals {
  items: DivisionProposal[];
  can_decide: boolean;
  // False when the job is closed or cancelled.
  can_add: boolean;
  // Active divisions that are not on the job and have no open proposal.
  divisions: { id: string; code: string; name: string }[];
}

export interface ProposeResult {
  result: "added" | "proposed";
  proposal?: DivisionProposal;
}

// The editors' errors that a proposal answers: the division is not on the job,
// or the job has no divisions.
export const divisionErrorCodes = { division: "division_not_allowed", job: "job_no_allocations" };

// Who can decide a proposal, for the list: "Pat Lee, Sam Roy or procurement".
export function deciderNames(row: DivisionProposal): string {
  const names = [...row.deciders, "procurement"];
  return names.length === 1
    ? names[0]
    : `${names.slice(0, -1).join(", ")} or ${names[names.length - 1]}`;
}

// The refusal of a request, as the server words it.
export function proposalError(error: unknown, fallback: string): string {
  return getApiErrorMessage(error, fallback);
}

// The open proposal that refused a second one, if that was the refusal.
export function openProposalFromError(error: unknown): DivisionProposal | null {
  const data = (error as { response?: { data?: { proposal?: { code?: string; data?: unknown } } } })
    ?.response?.data?.proposal;
  return data?.code === "proposal_open" ? (data.data as DivisionProposal) : null;
}

export function checkDivisionProposal(job: string, division: string) {
  return pb.send<DivisionProposalCheck>(
    `/api/division_proposals/check?job=${encodeURIComponent(job)}&division=${encodeURIComponent(division)}`,
    { method: "GET", requestKey: null },
  );
}

export function fetchDivisionProposals(status: "open" | "declined") {
  return pb.send<{ items: DivisionProposal[] }>(`/api/division_proposals?status=${status}`, {
    method: "GET",
    requestKey: null,
  });
}

export function fetchJobDivisionProposals(job: string) {
  return pb.send<JobDivisionProposals>(
    `/api/division_proposals/for_job?job=${encodeURIComponent(job)}`,
    { method: "GET", requestKey: null },
  );
}

export function proposeDivision(job: string, division: string) {
  return pb.send<ProposeResult>("/api/division_proposals", {
    method: "POST",
    body: { job, division },
    requestKey: null,
  });
}

export function acceptDivisionProposal(id: string) {
  return pb.send(`/api/division_proposals/${id}/accept`, { method: "POST", requestKey: null });
}

export function declineDivisionProposal(id: string, reason: string) {
  return pb.send(`/api/division_proposals/${id}/decline`, {
    method: "POST",
    body: { reason },
    requestKey: null,
  });
}
