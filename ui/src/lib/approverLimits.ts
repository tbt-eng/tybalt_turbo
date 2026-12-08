import { pb } from "$lib/pocketbase";

// The two claims that a limit drives. A person holds po_approver or
// project_authorization only while HR has set their limits: the server gives
// the claim with the first limit and takes it with "remove approver"
// (/api/approver_limits). Nobody adds or removes them as claims, so the claim
// pickers leave them out. This is a somewhat circuitous way to handle a claim
// that the approval decision does not need; see
// descriptions/approver_claims_and_limits.md.
export const LIMIT_DRIVEN_CLAIM_NAMES = ["po_approver", "project_authorization"] as const;

export function isLimitDrivenClaim(name: string | null | undefined): boolean {
  return (LIMIT_DRIVEN_CLAIM_NAMES as readonly string[]).includes(name ?? "");
}

// The limit columns of a PO approver, as the routes take and return them.
export type POApproverLimitValues = {
  max_amount: number;
  project_max: number;
  sponsorship_max: number;
  staff_and_social_max: number;
  media_and_event_max: number;
  computer_max: number;
  divisions: string[];
};

// A section is null when the person is not that kind of approver. A holder
// with no limits record (has_limits or has_limit false) is left from old data.
export type ApproverLimits = {
  uid: string;
  po_approver: (POApproverLimitValues & { has_limits: boolean }) | null;
  project_authorization: { has_limit: boolean; max_value: number } | null;
};

const path = (uid: string, section = "") =>
  `/api/approver_limits/${encodeURIComponent(uid)}${section ? `/${section}` : ""}`;

// HR or admin.
export function loadApproverLimits(uid: string): Promise<ApproverLimits> {
  return pb.send<ApproverLimits>(path(uid), { method: "GET", requestKey: null });
}

// HR only. Saving limits for a person who has none makes them an approver.
export function savePOApproverLimits(
  uid: string,
  values: POApproverLimitValues,
): Promise<ApproverLimits> {
  return pb.send<ApproverLimits>(path(uid, "po_approver"), { method: "POST", body: values });
}

export function saveProjectApproverLimit(uid: string, maxValue: number | null) {
  return pb.send<ApproverLimits>(path(uid, "project_authorization"), {
    method: "POST",
    body: { max_value: maxValue },
  });
}

// HR only. Removes the approver, their claim and their limits together.
export function removePOApprover(uid: string): Promise<ApproverLimits> {
  return pb.send<ApproverLimits>(path(uid, "po_approver"), { method: "DELETE" });
}

export function removeProjectApprover(uid: string): Promise<ApproverLimits> {
  return pb.send<ApproverLimits>(path(uid, "project_authorization"), { method: "DELETE" });
}
