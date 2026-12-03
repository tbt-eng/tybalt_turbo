import type { VendorsResponse } from "$lib/pocketbase-types";
import type { PageLoad } from "./$types";
import type { VendorsPageData } from "$lib/svelte-types";
import { pb } from "$lib/pocketbase";

export const load: PageLoad<VendorsPageData> = async ({ params }) => {
  const defaultItem = {
    name: "",
    alias: "",
    status: "Active",
    default_currency: "",
  } as VendorsResponse;

  try {
    const item = await pb.collection("vendors").getOne<VendorsResponse>(params.vid);
    // The vendors API joins the name of whoever last changed the default
    // currency, which the users rules may not let the caller read.
    const summary: { default_currency_set_by_name?: string } = await pb
      .send(`/api/vendors/${params.vid}`, { method: "GET" })
      .catch(() => ({}));
    return {
      item,
      editing: true,
      id: params.vid,
      default_currency_set_by_name: summary.default_currency_set_by_name ?? "",
    };
  } catch (error) {
    console.error(`error loading data, returning default item: ${error}`);
    return {
      item: defaultItem,
      editing: false,
      id: null,
    };
  }
};
