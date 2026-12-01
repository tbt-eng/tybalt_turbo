import assert from "node:assert/strict";
import { runBrowserHarness } from "./browserHarness.mjs";

// The three print pages share $lib/print.css and print as one family: the same
// named paper (letter, 0.5in margins), font and title. A page that loses the
// paper, or a shared rule that stops reaching a page, fails here.
const record = {
  id: "printuser",
  collectionName: "users",
  collectionId: "_pb_users_auth_",
  email: "print@example.test",
  verified: true,
};
const token = [
  "eyJhbGciOiJIUzI1NiJ9",
  Buffer.from(JSON.stringify({ id: record.id, exp: 4102444800 })).toString("base64url"),
  "test-signature",
].join(".");

const po = {
  id: "printpo",
  status: "Active",
  type: "One-Time",
  total: 10000,
  approval_total: 10000,
  print_max_amount: 10000,
  currency_code: "CAD",
  po_number: "PO-PRINT-001",
  date: "2026-09-30",
  description: "Quoted equipment",
  vendor_name: "Example Supplier",
  uid_name: "PO Owner",
  division_name: "Engineering",
  payment_type: "OnAccount",
};
const entries = (sheet, count) =>
  Array.from({ length: count }, (_, i) => ({
    id: `${sheet}e${i}`,
    rate_sheet: sheet,
    role: `role${i}`,
    role_name: `Role ${i + 1}`,
    rate: 200 - i,
    overtime_rate: 260 - i,
    expand: { role: { id: `role${i}`, name: `Role ${i + 1}` } },
  }));
// A draft is the inactive sheet a project request proposes (request is set).
const sheets = {
  rsprint: {
    sheet: { id: "rsprint", code: "2026-11-00012", name: "Client Rates", revision: 3 },
    entries: entries("rsprint", 60),
  },
  rsdraftsheet001: {
    sheet: {
      id: "rsdraftsheet001",
      code: "2026-11-00025",
      name: "Proposed Fixture Rates",
      revision: 0,
      active: false,
      request: "rsdraftreq00001",
    },
    entries: entries("rsdraftsheet001", 4),
  },
};
for (const value of Object.values(sheets))
  Object.assign(value.sheet, { collectionName: "rate_sheets", effective_date: "2026-11-01" });
const contact = { given_name: "Casey", surname: "Contact", email: "casey@example.test" };
const request = {
  request: {
    id: "jrprint0000001",
    version: 2,
    description: "Bridge investigation",
    location: "86QXJJ8V+2X",
    project_value: 125000,
    time_and_materials_set: true,
    time_and_materials: true,
  },
  allocations: [],
  related: {
    client: { id: "cl1", name: "Example Client Ltd." },
    contact,
    manager: { name: "Morgan Manager" },
    branch: { name: "Thunder Bay" },
    rate_sheet: { id: "rsprint", code: "2026-11-00012", revision: 3, active: true },
    rate_sheet_entries: entries("rsprint", 30),
    bill_to_name: "Example Client Ltd.",
    billing_contact: contact,
  },
  review_token: "",
  checklist: { version: 1, questions: [] },
  permissions: {},
};

await runBrowserHarness(
  async (page, origin) => {
    page.setDefaultTimeout(15000);
    const errors = [];
    page.on("pageerror", (error) => errors.push(error.message));
    await page.addInitScript(
      ({ token, record }) => {
        localStorage.setItem("pocketbase_auth", JSON.stringify({ token, record }));
        window.printCalls = 0;
        window.print = () => window.printCalls++;
      },
      { token, record },
    );
    const list = (items) => ({
      page: 1,
      perPage: 500,
      totalItems: items.length,
      totalPages: 1,
      items,
    });
    let sheet;
    await page.route("**/api/**", (route) => {
      const path = new URL(route.request().url()).pathname;
      const reply = (body) =>
        route.fulfill({ contentType: "application/json", body: JSON.stringify(body) });
      if (path === "/api/purchase_orders/visible/printpo") return reply(po);
      if (path === "/api/job_requests/jrprint0000001/print") return reply(request);
      if (path === `/api/collections/rate_sheets/records/${sheet?.sheet.id}`)
        return reply(sheet.sheet);
      if (path === "/api/collections/rate_sheet_entries/records") return reply(list(sheet.entries));
      if (path === `/api/rate_sheets/${sheet?.sheet.id}/former_names`)
        return reply({ former_names: [], former_codes: [] });
      if (path.endsWith("/auth-refresh")) return reply({ token, record });
      if (path.endsWith("/records")) return reply(list([]));
      return reply({});
    });

    // Every page prints on the one paper print.css names.
    const pages = [
      { url: "/pos/printpo/print" },
      { url: "/rate-sheets/rsprint/print", sheet: "rsprint" },
      { url: "/rate-sheets/rsdraftsheet001/print", sheet: "rsdraftsheet001" },
      { url: "/job-requests/jrprint0000001/print" },
    ];
    let first = true;
    for (const expected of pages) {
      sheet = sheets[expected.sheet];
      await page.emulateMedia({ media: "screen" });
      await page.goto(`${origin}${expected.url}`);
      // The first page waits for Vite to prepare the app.
      await page.waitForFunction(() => window.printCalls === 1, null, {
        timeout: first ? 60000 : 15000,
      });
      first = false;
      await page.emulateMedia({ media: "print" });
      const result = await page.evaluate(() => {
        const root = document.querySelector(".print-page");
        const style = getComputedStyle(root);
        const rules = [...document.styleSheets].flatMap((sheet) => [...sheet.cssRules]);
        const named = rules.filter((rule) => rule instanceof CSSPageRule);
        const reference = document.querySelector(".print-reference");
        return {
          page: style.page,
          padding: style.paddingTop,
          margin: style.marginTop,
          // Only named pages: an unnamed @page would reach every page the app prints.
          unnamed: named.filter((rule) => !rule.selectorText).length,
          rules: named.map((rule) => ({
            name: rule.selectorText,
            margin: rule.style.margin,
            size: rule.style.size,
          })),
          hidden: [...document.querySelectorAll("[data-print-hide]")].map(
            (el) => getComputedStyle(el).display,
          ),
          header: reference
            ? getComputedStyle(reference.closest("thead")).display
            : "no reference line",
          heading: getComputedStyle(root.querySelector("h1")).breakAfter,
          title: root.querySelector("h1").classList.contains("print-title"),
          font: style.fontFamily,
          text: root.innerText,
          // The purchase order keeps its greys; the others print in black.
          ink: root.classList.contains("print-black")
            ? [root, ...root.querySelectorAll("*")].every(
                (el) => getComputedStyle(el).color === "rgb(0, 0, 0)",
              )
            : "greys",
        };
      });
      assert.equal(result.page, "print-document", expected.url);
      assert.equal(result.unnamed, 0, expected.url);
      assert.deepEqual(
        result.rules.filter((rule) => rule.name === "print-document"),
        [{ name: "print-document", margin: "0.5in", size: "letter portrait" }],
        expected.url,
      );
      assert.equal(result.margin, "0px", expected.url);
      assert.equal(result.padding, "0px", expected.url);
      assert.equal(result.heading, "avoid", expected.url);
      assert.ok(result.title, expected.url);
      assert.match(result.font, /^Arial/, expected.url);
      // Dates and money are formatted, and stored values become labels.
      assert.doesNotMatch(result.text, /\d{4}-\d{2}-\d{2}(?!\d)/, expected.url);
      if (expected.url.startsWith("/pos/")) {
        assert.match(result.text, /On Account/);
        assert.doesNotMatch(result.text, /OnAccount/);
      }
      assert.ok(
        result.hidden.every((display) => display === "none"),
        expected.url,
      );
      assert.equal(result.ink, expected.url.startsWith("/pos/") ? "greys" : true, expected.url);
      if (!expected.url.startsWith("/pos/"))
        assert.equal(result.header, "table-header-group", expected.url);
      // Letter paper.
      const pdf = await page.pdf({ preferCSSPageSize: true });
      assert.match(pdf.toString("latin1"), /\/MediaBox \[0 0 612 792\]/, expected.url);
    }
    // The draft prints like any sheet: its code and every rate.
    sheet = sheets.rsdraftsheet001;
    await page.goto(`${origin}/rate-sheets/rsdraftsheet001/print`);
    await page.waitForFunction(() => window.printCalls === 1);
    const draft = await page.locator(".print-page").innerText();
    assert.match(draft, /2026-11-00025/);
    assert.match(draft, /Role 4/);
    assert.deepEqual(errors, []);
    console.log("Print pages: named paper, margins and shared print rules on all three pages");
  },
  { app: true },
);
