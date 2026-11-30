import { pb } from "$lib/pocketbase";
import { poMayBeClosedBy, type VisiblePurchaseOrderResponse } from "$lib/poVisibility";

// After a commit, Turbo offers to close the expense's purchase order when the
// person may close it by hand: a Cumulative or Recurring PO that is still
// Active (the commit can close it automatically), and a viewer who owns it or
// holds payables_admin, as the close route requires. It offers only when the
// close would go through: while another expense on the PO awaits approval or
// commitment there is no offer, so a person is never shown a dialog that
// can't close anything.
//
// The commit is done before this runs, and nothing here may stop or slow the
// flow after it. Any failure, or a lookup slower than the limit, means no
// offer, and the page carries on as it did before.

export type POCloseOffer = { po: VisiblePurchaseOrderResponse };

type Viewer = { claims: string[]; userId: string };
type Lookup = { method: "GET"; signal: AbortSignal; requestKey: null };

export const PO_CLOSE_OFFER_TIMEOUT_MS = 3000;

async function withLimit(
  find: (options: Lookup) => Promise<POCloseOffer | null>,
  timeoutMs: number,
): Promise<POCloseOffer | null> {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  try {
    // requestKey null: a lookup must not cancel another one for the same PO.
    return await find({ method: "GET", signal: controller.signal, requestKey: null });
  } catch (error) {
    console.warn("No offer to close the purchase order:", error);
    return null;
  } finally {
    clearTimeout(timer);
  }
}

async function findOffer(
  poId: string,
  viewer: Viewer,
  options: Lookup,
): Promise<POCloseOffer | null> {
  if (!poId) return null;
  // Any signed-in user can read an Active PO here. A closed PO may be hidden,
  // and a hidden PO is not offered either.
  const po = (await pb.send(
    `/api/purchase_orders/visible/${poId}`,
    options,
  )) as VisiblePurchaseOrderResponse;
  if (po.type !== "Cumulative" && po.type !== "Recurring") return null;
  if (!poMayBeClosedBy(po, viewer.claims, viewer.userId)) return null;
  const { message } = (await pb.send(`/api/purchase_orders/close_blockers/${poId}`, options)) as {
    message?: string;
  };
  // The close route's message for expenses that still await approval or
  // commitment. Closing is refused while there is one, so nothing is offered.
  return message ? null : { po };
}

// For a page that knows the expense's purchase order.
export function loadPOCloseOffer(
  poId: string,
  viewer: Viewer,
  timeoutMs = PO_CLOSE_OFFER_TIMEOUT_MS,
): Promise<POCloseOffer | null> {
  if (!poId) return Promise.resolve(null);
  return withLimit((options) => findOffer(poId, viewer, options), timeoutMs);
}

// For a page that knows only the expense: its details give the PO.
export function loadPOCloseOfferForExpense(
  expenseId: string,
  viewer: Viewer,
  timeoutMs = PO_CLOSE_OFFER_TIMEOUT_MS,
): Promise<POCloseOffer | null> {
  return withLimit(async (options) => {
    const expense = (await pb.send(`/api/expenses/details/${expenseId}`, options)) as {
      purchase_order?: string;
    };
    return findOffer(expense.purchase_order ?? "", viewer, options);
  }, timeoutMs);
}
