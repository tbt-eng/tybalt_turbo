// The first approver of a purchase order in the editor.
//
// GET /api/purchase_orders/approvers lists the requester when they may approve
// the PO: they are in the pool, they can give final approval of a
// dual-required PO, or the owner self-approval rule of a small Capital or
// Project PO applies. In each case the editor hides the Approver field and
// saves the requester as the approver. Saving never approves.

export type FirstApproverChoice = {
  // The requester is on the list, so the editor hides the Approver field.
  requesterQualifies: boolean;
  // The approver to keep in the form.
  approver: string;
};

// firstApproverChoice decides the Approver from the latest list. A requester
// on the list replaces any earlier selection. Otherwise the field shows and
// keeps a selection only while it is still on the list, so a requester who no
// longer qualifies (for example after the total goes up) is never left
// assigned.
export function firstApproverChoice(
  approvers: readonly { id: string }[],
  requesterID: string,
  selected: string,
): FirstApproverChoice {
  const listed = (id: string) => id !== "" && approvers.some((approver) => approver.id === id);
  if (listed(requesterID)) {
    return { requesterQualifies: true, approver: requesterID };
  }
  return { requesterQualifies: false, approver: listed(selected) ? selected : "" };
}
