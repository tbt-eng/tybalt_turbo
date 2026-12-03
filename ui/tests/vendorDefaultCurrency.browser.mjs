import assert from "node:assert/strict";
import { mkdir } from "node:fs/promises";
import path from "node:path";
import { runBrowserHarness } from "./browserHarness.mjs";

// A vendor's default currency (issue 223) in the PO and expense editors and in
// the vendor editor: the prefill, the warning and the pin. The user holds no
// claims, so the vendors update rule would refuse them; the pin uses its own
// route. Set SCREENSHOT_DIR to save screenshots.
const record = {
  id: "plainuser",
  collectionName: "users",
  collectionId: "_pb_users_auth_",
  email: "plain@example.test",
  verified: true,
};
const token = [
  "eyJhbGciOiJIUzI1NiJ9",
  Buffer.from(JSON.stringify({ id: record.id, exp: 4102444800 })).toString("base64url"),
  "test-signature",
].join(".");

const currencies = [
  { id: "curcad", code: "CAD", symbol: "$", icon: "", rate: 1, rate_date: "", ui_sort: 0 },
  {
    id: "curusd",
    code: "USD",
    symbol: "US$",
    icon: "",
    rate: 1.37,
    rate_date: "2026-11-30",
    ui_sort: 1,
  },
  {
    id: "curjpy",
    code: "JPY",
    symbol: "¥",
    icon: "",
    rate: 0.0091,
    rate_date: "2026-11-30",
    ui_sort: 2,
  },
];
const vendor = (id, name, fields = {}) => ({
  id,
  name,
  alias: "",
  default_currency: "",
  default_currency_set_by: "",
  default_currency_set_by_name: "",
  default_currency_set: "",
  expenses_count: 0,
  purchase_orders_count: 0,
  referenced: false,
  ...fields,
});
const list = (items) => ({ page: 1, perPage: 500, totalItems: items.length, totalPages: 1, items });
const screenshotDir = process.env.SCREENSHOT_DIR ?? "";

await runBrowserHarness(
  async (page, origin) => {
    page.setDefaultTimeout(15000);
    const errors = [];
    page.on("pageerror", (error) => errors.push(error.message));
    await page.addInitScript(
      ({ token, record }) =>
        localStorage.setItem("pocketbase_auth", JSON.stringify({ token, record })),
      { token, record },
    );

    // The server's vendors, reset before each editor.
    let vendors = {};
    const resetVendors = () => {
      vendors = {
        vyankee: vendor("vyankee", "Yankee Supply Co", {
          default_currency: "curusd",
          default_currency_set_by: "u1",
          default_currency_set_by_name: "Avery Able",
          default_currency_set: "2026-11-20 15:00:00.000Z",
        }),
        vplain: vendor("vplain", "Unpinned Supplies"),
      };
    };
    const pins = [];
    await page.route("**/api/**", (route) => {
      const request = route.request();
      const url = new URL(request.url());
      const reply = (body, status = 200) =>
        route.fulfill({
          status,
          contentType: "application/json",
          headers: { "access-control-allow-origin": "*" },
          body: JSON.stringify(body),
        });
      const pin = url.pathname.match(/^\/api\/vendors\/(\w+)\/default_currency$/);
      if (pin && request.method() === "POST") {
        const { currency } = JSON.parse(request.postData() ?? "{}");
        pins.push({ vendor: pin[1], currency });
        vendors[pin[1]] = {
          ...vendors[pin[1]],
          default_currency: currency,
          default_currency_set_by: record.id,
          default_currency_set_by_name: "Plain User",
          default_currency_set: "2026-12-03 15:00:00.000Z",
        };
        return reply({ id: pin[1], default_currency: currency });
      }
      if (url.pathname === "/api/vendors") return reply(Object.values(vendors));
      const one = url.pathname.match(/^\/api\/vendors\/(\w+)$/);
      if (one) return reply(vendors[one[1]]);
      const vendorRecord = url.pathname.match(/^\/api\/collections\/vendors\/records\/(\w+)$/);
      if (vendorRecord) {
        // The collection record has no name of who set the default; the page
        // gets it from /api/vendors/{id}.
        const fields = { ...vendors[vendorRecord[1]] };
        delete fields.default_currency_set_by_name;
        return reply({ ...fields, status: "Active", collectionName: "vendors" });
      }
      if (url.pathname === "/api/collections/currencies/records") return reply(list(currencies));
      if (url.pathname.endsWith("/auth-refresh")) return reply({ token, record });
      if (url.pathname.endsWith("/records")) return reply(list([]));
      return reply({});
    });

    if (screenshotDir) await mkdir(screenshotDir, { recursive: true });
    const shot = async (name) => {
      if (!screenshotDir) return;
      // Iconify loads the pin icons from the network.
      await page.waitForTimeout(1500);
      await page.screenshot({ path: path.join(screenshotDir, name), fullPage: true });
    };

    const currencySelect = () => page.locator('select[name="currency"]');
    const pinned = () => page.getByTitle("This is the vendor's default currency");
    const unpinned = () => page.getByTitle("Make this the vendor's default currency");
    const warning = () => page.getByRole("note");
    const pickVendor = async (query) => {
      // A chosen vendor shows as text with a Clear button instead of the input.
      const clear = page
        .locator("span", { has: page.locator("label", { hasText: /^Vendor/ }) })
        .getByRole("button", { name: "Clear" });
      if ((await clear.count()) > 0) await clear.click();
      const input = page.getByPlaceholder("Vendor", { exact: true });
      await input.fill(query);
      await input.press("ArrowDown");
      await input.press("Enter");
    };
    const waitForCurrency = (id) =>
      page.waitForFunction(
        (want) => document.querySelector('select[name="currency"]')?.value === want,
        id,
      );

    // Expense editor.
    resetVendors();
    await page.goto(`${origin}/expenses/add`);
    // The first page waits for Vite to prepare the app.
    await page.getByText("Create Expense").waitFor({ timeout: 60000 });
    await waitForCurrency("curcad");
    assert.equal(await unpinned().count(), 0, "no pin before a vendor is chosen");

    await pickVendor("Yankee");
    await waitForCurrency("curusd");
    await pinned().waitFor();
    assert.equal(await warning().count(), 0);
    await shot("expense-prefilled-pinned.png");

    await currencySelect().selectOption("curjpy");
    await warning().waitFor();
    assert.match(await warning().innerText(), /default currency is USD/);
    await unpinned().waitFor();
    await shot("expense-warning-unpinned.png");

    // A currency picked by hand stays when the vendor changes.
    await pickVendor("Unpinned");
    await page.getByText("Unpinned Supplies").waitFor();
    assert.equal(await currencySelect().inputValue(), "curjpy");
    assert.equal(await warning().count(), 0, "no warning when the vendor has no default");
    await unpinned().click();
    await pinned().waitFor();
    assert.deepEqual(pins, [{ vendor: "vplain", currency: "curjpy" }]);

    // The CAD-only payment types have no pin and no warning.
    await page.getByLabel("Payment Type").selectOption("FuelCard");
    await page.waitForFunction(
      () => !document.querySelector('[title="This is the vendor\'s default currency"]'),
    );
    assert.equal(await warning().count(), 0);

    // PO editor.
    resetVendors();
    pins.length = 0;
    await page.goto(`${origin}/pos/add`);
    await page.getByText("Create Purchase Order").waitFor();
    await waitForCurrency("curcad");
    await pickVendor("Yankee");
    await waitForCurrency("curusd");
    await pinned().waitFor();
    await shot("po-prefilled-pinned.png");

    await currencySelect().selectOption("curcad");
    await warning().waitFor();
    assert.match(await warning().innerText(), /default currency is USD/);
    await unpinned().waitFor();
    await shot("po-warning-unpinned.png");

    await unpinned().click();
    await pinned().waitFor();
    assert.equal(await warning().count(), 0);
    assert.deepEqual(pins, [{ vendor: "vyankee", currency: "curcad" }]);
    await shot("po-after-pin.png");

    // Vendor editor.
    resetVendors();
    await page.goto(`${origin}/vendors/vyankee/edit`);
    await page.getByText("Editing Yankee Supply Co").waitFor();
    await page.waitForFunction(
      () => document.querySelector('select[name="default_currency"]')?.value === "curusd",
    );
    await page.getByText("Last changed by Avery Able on Nov 20, 2026.").waitFor();
    await shot("vendor-editor.png");

    await page.goto(`${origin}/vendors/vplain/edit`);
    await page.getByText("Editing Unpinned Supplies").waitFor();
    assert.equal(await page.getByText("Last changed").count(), 0, "hidden when no one changed it");

    assert.deepEqual(errors, []);
    console.log(
      "Vendor default currency: prefill, warning and pin in the expense and PO editors, and the vendor editor",
    );
  },
  { app: true },
);
