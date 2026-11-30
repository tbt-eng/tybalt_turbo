import assert from "node:assert/strict";
import { runBrowserHarness } from "./browserHarness.mjs";

// After a commit, the expense details page and the commit queue offer to close
// the expense's PO when it is an Active Cumulative or Recurring PO that the
// viewer may close (its owner or payables staff). While other expenses block
// closing there is no offer. Keep open is the default for Enter and Escape. A failed or slow
// lookup shows nothing, and the page goes on as before.
const screenshotPath = process.env.PO_CLOSE_OFFER_SCREENSHOT ?? "/private/tmp/po-close-offer.png";

const basePO = {
  status: "Active",
  type: "Cumulative",
  uid: "owner1",
  po_number: "2611-0042",
  vendor_name: "Acme Supply",
  vendor_alias: "",
  description: "Office cleaning for the Clarke St office",
  total: 5000,
  currency_code: "CAD",
  print_max_amount: 3800,
  committed_expenses_count: 3,
  recurring_expected_occurrences: 0,
  recurring_remaining_occurrences: 0,
};
// Each expense exp_<name> is on the PO po_<name>.
const pos = {
  cum: {},
  cumclose: { po_number: "2611-0043" },
  rec: {
    type: "Recurring",
    po_number: "2611-0044",
    description: "Monthly plant rental",
    total: 150,
    print_max_amount: 150,
    committed_expenses_count: 8,
    recurring_expected_occurrences: 12,
    recurring_remaining_occurrences: 4,
  },
  one: { type: "One-Time" },
  auto: { status: "Closed", closed_by_system: true },
  block: { po_number: "2611-0045" },
  own: { uid: "committer" },
  blockfail: {},
};
const blockers =
  "This PO has one or more expenses awaiting approval by Horace Silver. This PO has one or more approved expenses awaiting commitment.";
const closeRefusal = "This PO has one or more expenses awaiting approval by Fatty Maclean.";

await runBrowserHarness(async (page, origin) => {
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  let requests = [];
  let committed = new Set();
  await page.route("**/api/**", async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname;
    const send = (body, status = 200) =>
      route.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });
    if (path === "/api/realtime") return route.abort();
    requests.push(`${request.method()} ${path}`);
    let match;
    if ((match = path.match(/^\/api\/expenses\/(exp_\w+)\/commit$/))) {
      committed.add(match[1]);
      return send({ message: "Record committed successfully" });
    }
    if (path === "/api/expenses/commit_queue") {
      const rows = new URL(page.url()).searchParams.get("rows").split(",");
      return send(
        rows
          .filter((id) => !committed.has(id))
          .map((id) => ({
            id,
            given_name: "Avery",
            surname: id,
            approved: "2026-11-20 12:00:00.000Z",
            rejected: "",
            approver_name: "Casey Carter",
            date: "2026-11-18",
            description: `Expense ${id}`,
            attachment: "",
            allowance_str: "",
            job_number: "",
            total: 100,
            settled_total: 0,
            currency_code: "CAD",
            po_number: id === "exp_nopo" ? "" : `PO-${id}`,
          })),
      );
    }
    if ((match = path.match(/^\/api\/expenses\/details\/exp_(\w+)$/))) {
      return send({
        id: `exp_${match[1]}`,
        purchase_order: match[1] === "nopo" ? "" : `po_${match[1]}`,
      });
    }
    if ((match = path.match(/^\/api\/purchase_orders\/visible\/po_(\w+)$/))) {
      const name = match[1];
      if (name === "hidden") {
        return send({ code: "po_not_found_or_not_visible", message: "not visible" }, 404);
      }
      if (name === "fail") return send({ message: "boom" }, 500);
      if (name === "slow") await new Promise((done) => setTimeout(done, 3500));
      return send({ ...basePO, ...(pos[name] ?? {}), id: `po_${name}` });
    }
    if ((match = path.match(/^\/api\/purchase_orders\/close_blockers\/po_(\w+)$/))) {
      if (match[1] === "blockfail") return send({ message: "boom" }, 500);
      return send({ message: match[1] === "block" ? blockers : "" });
    }
    if ((match = path.match(/^\/api\/purchase_orders\/po_(\w+)\/close$/))) {
      return match[1] === "rec"
        ? send({ code: "pending_expenses", message: closeRefusal }, 400)
        : send({ id: `po_${match[1]}`, status: "Closed" });
    }
    return send({});
  });

  const dialog = () => page.getByRole("dialog");
  const dialogOpen = () => page.evaluate(() => Boolean(document.querySelector("dialog[open]")));
  const closeRequests = () => requests.filter((r) => r.startsWith("POST") && r.endsWith("/close"));
  const field = (label) => dialog().locator(`dt:text-is("${label}")`).locator("..");

  async function openQueue(rows, query = "") {
    requests = [];
    committed = new Set();
    await page.goto(`${origin}/tests/fixtures/poCloseOffer.html?rows=${rows.join(",")}${query}`);
    await page.getByText(`Expense ${rows[0]}`).waitFor();
  }
  const commitButton = (id) =>
    page
      .locator("li")
      .filter({ hasText: `Expense ${id}` })
      .getByRole("button", { name: "Commit", exact: true });
  // Commits from the queue and waits until the rows refresh and every lookup
  // for that expense has ended.
  async function commitFromQueue(id, settleMs = 300) {
    await commitButton(id).click();
    await page.waitForFunction((text) => !document.body.innerText.includes(text), `Expense ${id}`);
    await page.waitForTimeout(settleMs);
  }

  // --- Commit queue ---

  // An Active Cumulative PO: the offer shows the PO, and Enter keeps it open.
  await openQueue(["exp_cum", "exp_rec"]);
  await commitButton("exp_cum").click();
  await dialog().getByText("Close PO 2611-0042?").waitFor();
  assert.ok(!(await page.getByText("Expense exp_cum").isVisible()), "rows refresh first");
  assert.match(await field("Type").innerText(), /Cumulative/);
  assert.match(await field("Vendor").innerText(), /Acme Supply/);
  assert.match(await field("Committed").innerText(), /\$1,200\.00 of \$5,000\.00/);
  assert.match(await field("Description").innerText(), /Office cleaning/);
  await dialog().getByText("Closing is permanent.", { exact: false }).waitFor();
  assert.equal(
    await page.evaluate(() => document.activeElement?.textContent?.trim()),
    "Keep open",
    "Keep open has the focus, so Enter keeps the PO open",
  );
  await page.screenshot({ path: screenshotPath });
  await page.keyboard.press("Enter");
  await page.waitForFunction(() => !document.querySelector("dialog[open]"));
  assert.deepEqual(closeRequests(), []);
  // The lookup comes after the commit: details for the PO id, the PO, the blockers.
  assert.deepEqual(
    requests.filter((r) => !r.includes("commit_queue")),
    [
      "POST /api/expenses/exp_cum/commit",
      "GET /api/expenses/details/exp_cum",
      "GET /api/purchase_orders/visible/po_cum",
      "GET /api/purchase_orders/close_blockers/po_cum",
    ],
  );

  // An Active Recurring PO: usage counts expenses. A refused close shows the
  // server's message and keeps the dialog open; Escape keeps the PO open.
  await commitButton("exp_rec").click();
  await dialog().getByText("Close PO 2611-0044?").waitFor();
  assert.match(await field("Expenses used").innerText(), /8 of 12\s*4 left/);
  assert.equal(await field("Committed").count(), 0);
  await dialog().getByRole("button", { name: "Close PO", exact: true }).click();
  await dialog().getByText(closeRefusal).waitFor();
  assert.ok(await dialogOpen());
  assert.deepEqual(closeRequests(), ["POST /api/purchase_orders/po_rec/close"]);
  await page.keyboard.press("Escape");
  await page.waitForFunction(() => !document.querySelector("dialog[open]"));
  assert.equal(closeRequests().length, 1);

  // Close PO closes it and the queue stays as refreshed.
  await openQueue(["exp_cumclose", "exp_other"]);
  await commitButton("exp_cumclose").click();
  await dialog().getByText("Close PO 2611-0043?").waitFor();
  await dialog().getByRole("button", { name: "Close PO", exact: true }).click();
  await page.waitForFunction(() => !document.querySelector("dialog[open]"));
  assert.deepEqual(closeRequests(), ["POST /api/purchase_orders/po_cumclose/close"]);
  await page.getByText("Expense exp_other").waitFor();

  // No offer: another type, a PO the commit closed, a PO the viewer can't see,
  // a PO with other expenses that block closing, failed lookups, and an
  // expense without a PO (which is not looked up).
  // exp_blockfail goes before exp_block: a row is found by text that starts the same.
  const noOffer = ["exp_one", "exp_auto", "exp_hidden", "exp_fail", "exp_blockfail", "exp_block"];
  await openQueue([...noOffer, "exp_nopo"]);
  for (const id of [...noOffer, "exp_nopo"]) {
    await commitFromQueue(id);
    assert.equal(await dialogOpen(), false, `${id} offers nothing`);
  }
  assert.ok(requests.includes("GET /api/purchase_orders/close_blockers/po_block"));
  assert.deepEqual(closeRequests(), []);
  assert.ok(!requests.includes("GET /api/expenses/details/exp_nopo"));
  assert.ok(!requests.some((r) => r.includes("close_blockers/po_one")));
  assert.ok(!requests.some((r) => r.includes("close_blockers/po_auto")));
  assert.ok(requests.includes("GET /api/purchase_orders/close_blockers/po_blockfail"));

  // A slow lookup doesn't hold up the queue and is dropped after its limit.
  await openQueue(["exp_slow", "exp_after"]);
  const started = Date.now();
  await commitFromQueue("exp_slow", 0);
  assert.ok(Date.now() - started < 2000, "the rows refresh without waiting for the lookup");
  await page.waitForTimeout(4000);
  assert.equal(await dialogOpen(), false, "a slow lookup offers nothing");

  // Without payables_admin, a commit holder who doesn't own the PO gets no
  // offer and the blockers are not read. Show all UI doesn't change that.
  for (const query of ["&claims=commit", "&claims=commit&showall"]) {
    await openQueue(["exp_cum"], query);
    await commitFromQueue("exp_cum");
    assert.equal(await dialogOpen(), false, `no offer with ${query}`);
    assert.ok(!requests.some((r) => r.includes("close_blockers")));
  }
  // The PO's owner may close it without payables_admin.
  await openQueue(["exp_own"], "&claims=commit");
  await commitButton("exp_own").click();
  await dialog().getByText("Close PO 2611-0042?").waitFor();

  // --- Expense details page ---
  const openDetails = async (id) => {
    requests = [];
    committed = new Set();
    await page.goto(`${origin}/tests/fixtures/poCloseOffer.html?page=details&expense=${id}`);
    await page.locator('button[title="Commit"]').click();
  };
  const toQueue = () => page.waitForURL((url) => url.pathname === "/reports/expense/queue");

  // Escape keeps the PO open, then the page goes to the queue as before.
  await openDetails("exp_cum");
  await dialog().getByText("Close PO 2611-0042?").waitFor();
  assert.ok(!requests.includes("GET /api/expenses/details/exp_cum"), "the page knows the PO");
  await page.keyboard.press("Escape");
  await toQueue();
  assert.deepEqual(closeRequests(), []);

  // Close PO closes it, then the page goes to the queue.
  await openDetails("exp_cumclose");
  await dialog().getByRole("button", { name: "Close PO", exact: true }).click();
  await toQueue();
  assert.deepEqual(closeRequests(), ["POST /api/purchase_orders/po_cumclose/close"]);

  // No offer goes straight to the queue.
  for (const id of ["exp_one", "exp_fail", "exp_nopo"]) {
    await openDetails(id);
    await toQueue();
  }

  assert.deepEqual(errors, []);
});
console.log("Close PO after commit browser checks passed.");
