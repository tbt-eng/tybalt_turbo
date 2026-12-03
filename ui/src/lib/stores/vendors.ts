import { createCollectionStore } from "./collectionStore";
import { pb } from "$lib/pocketbase";

export interface VendorApiResponse {
  id: string;
  name: string;
  alias: string;
  // The vendor's default currency id, blank when not known, and who last
  // changed it and when (blank for a backfilled default).
  default_currency: string;
  default_currency_set_by: string;
  default_currency_set_by_name: string;
  default_currency_set: string;
  expenses_count: number;
  purchase_orders_count: number;
  // true when any purchase order or expense uses the vendor, so the server
  // refuses to delete it
  referenced: boolean;
}

const fetchAllVendors = async (): Promise<VendorApiResponse[]> =>
  pb.send("/api/vendors", { method: "GET" });

// eslint-disable-next-line @typescript-eslint/no-explicit-any
export const vendors = createCollectionStore<any>(
  "vendors",
  {
    filter: "status = 'Active'",
    requestKey: "vendors",
  },
  {
    fields: ["name", "alias"],
    storeFields: [
      "id",
      "name",
      "alias",
      "default_currency",
      "default_currency_set_by",
      "default_currency_set_by_name",
      "default_currency_set",
      "expenses_count",
      "purchase_orders_count",
      "referenced",
    ],
  },

  async (item) => {
    const record: VendorApiResponse = await pb.send(`/api/vendors/${item.id}`, { method: "GET" });
    vendors.update((s) => ({
      ...s,
      items: [...s.items, record],
      index: s.index?.add(record) || s.index,
    }));
  },

  async (item) => {
    const fullRecord: VendorApiResponse = await pb.send(`/api/vendors/${item.id}`, {
      method: "GET",
    });
    vendors.update((state) => ({
      ...state,
      items: state.items.map((i) => (i.id === item.id ? fullRecord : i)),
      index: state.index?.replace(fullRecord) || state.index,
    }));
  },
  "vendors",
  fetchAllVendors,
  true,
);

// Pin a currency as the vendor's default from the PO or expense editor. The
// server route lets anyone who may create a PO or an expense do this, and
// records who did it. The store takes the vendor's new row at once rather than
// waiting for the realtime update.
export async function pinVendorDefaultCurrency(vendorId: string, currencyId: string) {
  await pb.send(`/api/vendors/${vendorId}/default_currency`, {
    method: "POST",
    body: { currency: currencyId },
    requestKey: null,
  });
  // The pin is saved; a failed reload only delays the pin's colour until the
  // realtime update arrives, so it must not report the pin as failed.
  await vendors.refresh(vendorId).catch(() => {});
}
