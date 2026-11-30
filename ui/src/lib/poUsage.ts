// How much of a purchase order is used. The PO details page and the offer to
// close a PO after a commit both show it. The server works out the counts and
// amounts (app/routes/po_visibility_base.sql); these only read them.

// A Recurring PO allows a fixed number of committed expenses. Null for other
// types, and for a Recurring PO that has no number recorded.
export function poOccurrenceUsage(po: {
  type: string;
  recurring_expected_occurrences: number;
  recurring_remaining_occurrences: number;
}): { used: number; expected: number; remaining: number } | null {
  if (po.type !== "Recurring" || !(po.recurring_expected_occurrences > 0)) return null;
  const expected = po.recurring_expected_occurrences;
  const remaining = po.recurring_remaining_occurrences;
  return { used: expected - remaining, expected, remaining };
}

// The committed part of a Cumulative PO's total, in the PO currency. For a
// Cumulative PO the server sends print_max_amount as the total less its
// committed expenses. Null for other types.
export function poCommittedAmount(po: {
  type: string;
  total: number;
  print_max_amount: number;
}): number | null {
  if (po.type !== "Cumulative" || !Number.isFinite(po.print_max_amount)) return null;
  return Math.round((po.total - po.print_max_amount) * 100) / 100;
}
