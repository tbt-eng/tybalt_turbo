import assert from "node:assert/strict";
import { runBrowserHarness } from "./browserHarness.mjs";

// Everyone reads the project approvers. HR edits, adds and removes them
// through /api/approver_limits, which gives or takes the claim with the
// limit; admin only reads. See descriptions/approver_claims_and_limits.md.
const startItems = () => [
  {
    id: "uc_able",
    uid: "u_able",
    given_name: "Avery",
    surname: "Able",
    has_limit: true,
    max_value: 250000,
  },
  {
    id: "uc_baker",
    uid: "u_baker",
    given_name: "Bailey",
    surname: "Baker",
    has_limit: false,
    max_value: 0,
  },
  {
    id: "uc_carter",
    uid: "u_carter",
    given_name: "Casey",
    surname: "Carter",
    has_limit: true,
    max_value: 1000000,
  },
];
const profiles = [
  { id: "p_able", uid: "u_able", given_name: "Avery", surname: "Able" },
  { id: "p_dana", uid: "u_dana", given_name: "Dana", surname: "Dunn" },
];
const list = (rows) => ({ page: 1, perPage: 1000, totalItems: -1, totalPages: -1, items: rows });

await runBrowserHarness(async (page, origin) => {
  const errors = [];
  const writes = [];
  let items = startItems();
  let collectionReads = 0;
  let limitsMode = "normal";
  let saveMode = "normal";
  page.on("pageerror", (error) => errors.push(error.message));
  await page.route("**/api/realtime**", (route) => route.abort());
  await page.route("**/api/project_authorization/limits", (route) =>
    limitsMode === "error"
      ? route.fulfill({ status: 500, contentType: "application/json", body: "{}" })
      : route.fulfill({ contentType: "application/json", body: JSON.stringify({ items }) }),
  );
  await page.route("**/api/collections/profiles/records**", (route) =>
    route.fulfill({ contentType: "application/json", body: JSON.stringify(list(profiles)) }),
  );
  await page.route(/\/api\/collections\/(claims|project_authorization_props)\/records/, (route) => {
    collectionReads++;
    return route.fulfill({ contentType: "application/json", body: JSON.stringify(list([])) });
  });
  await page.route("**/api/approver_limits/**", (route) => {
    const request = route.request();
    const [, uid, section] = new URL(request.url()).pathname.match(
      /^\/api\/approver_limits\/(\w+)\/(\w+)$/,
    );
    const body = request.method() === "POST" ? request.postDataJSON() : null;
    writes.push({ method: request.method(), uid, section, body });
    if (saveMode === "error") {
      return route.fulfill({
        status: 400,
        contentType: "application/json",
        body: JSON.stringify({ message: "Test refusal.", data: {} }),
      });
    }
    if (request.method() === "DELETE") {
      items = items.filter((item) => item.uid !== uid);
    } else if (items.some((item) => item.uid === uid)) {
      items = items.map((item) =>
        item.uid === uid ? { ...item, has_limit: true, max_value: body.max_value } : item,
      );
    } else {
      const person = profiles.find((p) => p.uid === uid);
      items = [
        ...items,
        { id: `uc_${uid}`, uid, ...person, has_limit: true, max_value: body.max_value },
      ];
    }
    return route.fulfill({
      contentType: "application/json",
      body: JSON.stringify({
        uid,
        po_approver: null,
        project_authorization:
          request.method() === "DELETE" ? null : { has_limit: true, max_value: body.max_value },
      }),
    });
  });

  await page.goto(`${origin}/tests/fixtures/projectApprovers.html`);
  const table = page.getByRole("table");
  await table.waitFor();
  const rowNames = async () =>
    (await table.locator("tbody th").allTextContents()).map((name) => name.trim());
  const row = (name) => table.getByRole("row", { name: new RegExp(name) });

  // Everyone reads the limits; only the route is called.
  assert.equal(await table.locator("tbody tr").count(), 3);
  assert.match(await row("Avery Able").innerText(), /\$250,000/);
  assert.match(await row("Casey Carter").innerText(), /\$1,000,000/);
  assert.match(await row("Bailey Baker").innerText(), /No limit set/);
  assert.equal(await page.getByRole("spinbutton").count(), 0);
  assert.equal(await page.getByRole("button", { name: /save|cancel|remove/i }).count(), 0);
  assert.equal(await page.getByRole("link", { name: "Assign more approvers" }).count(), 0);
  assert.equal(await page.getByText("Add a project approver").count(), 0);
  // Each row is one line tall.
  const rowHeights = () =>
    table.locator("tbody tr").evaluateAll((rows) => rows.map((r) => r.offsetHeight));
  const readOnlyHeights = await rowHeights();
  assert.ok(Math.max(...readOnlyHeights) <= 48, `read-only rows ${readOnlyHeights}`);

  // The limit sorts largest first; people without a limit stay last.
  const limitHeader = table.locator("thead th").nth(1);
  await limitHeader.getByRole("button").click();
  assert.equal(await limitHeader.getAttribute("aria-sort"), "descending");
  assert.deepEqual(await rowNames(), ["Casey Carter", "Avery Able", "Bailey Baker"]);
  await limitHeader.getByRole("button").click();
  assert.equal(await limitHeader.getAttribute("aria-sort"), "ascending");
  assert.deepEqual(await rowNames(), ["Avery Able", "Casey Carter", "Bailey Baker"]);
  await table.getByRole("button", { name: "Name", exact: true }).click();
  assert.equal(await table.locator("thead th").first().getAttribute("aria-sort"), "ascending");
  assert.deepEqual(await rowNames(), ["Avery Able", "Bailey Baker", "Casey Carter"]);
  await table.getByRole("button", { name: "Name ↑", exact: true }).click();
  assert.deepEqual(await rowNames(), ["Casey Carter", "Bailey Baker", "Avery Able"]);
  await table.getByRole("button", { name: "Name ↓", exact: true }).click();

  // The help explains the limit from the user docs.
  await page.getByRole("button", { name: /Help/ }).click();
  const help = page.getByRole("dialog", { name: "Approval limits" });
  await help.waitFor();
  assert.match(await help.innerText(), /No limit set/);
  await page.keyboard.press("Escape");
  assert.equal(await page.getByRole("dialog").count(), 0);

  // The link shows to everyone, beside PO Approvers, while project requests are on.
  assert.deepEqual(JSON.parse(await page.getByTestId("nav-access").textContent()), [true, false]);
  const business = JSON.parse(await page.getByTestId("nav-config").textContent()).find(
    (section) => section.title === "Business",
  ).items;
  const index = business.findIndex((item) => item.label === "Project Approvers");
  assert.equal(business[index].href, "/job-requests/approvers");
  assert.equal(business[index - 1].label, "PO Approvers");
  assert.equal(business[index + 1].label, "Admin Profiles");

  // An admin only reads.
  await page.getByLabel("Test access").selectOption("admin");
  await page.waitForTimeout(100);
  assert.equal(await page.getByRole("spinbutton").count(), 0, "an admin does not edit");
  assert.equal(await page.getByText("Add a project approver").count(), 0);

  // HR edits each limit in its row.
  await page.getByLabel("Test access").selectOption("hr");
  await page.getByRole("spinbutton").nth(2).waitFor();
  // The field and the amount it holds sit on one line, as tall as a read-only row.
  const able = row("Avery Able");
  const field = await able.getByRole("spinbutton").boundingBox();
  const amount = await able.getByTestId("limit-value").boundingBox();
  assert.equal(await able.getByTestId("limit-value").innerText(), "$250,000");
  assert.ok(amount.x >= field.x + field.width, "the amount sits right of the field");
  assert.ok(
    Math.abs(amount.y + amount.height / 2 - (field.y + field.height / 2)) < 2,
    "the amount and the field share a line",
  );
  const hrHeights = await rowHeights();
  assert.ok(Math.max(...hrHeights) <= 48, `HR rows ${hrHeights}`);

  // Save and Cancel show only on a changed row; Remove shows otherwise.
  const baker = row("Bailey Baker");
  const bakerSave = baker.getByRole("button", { name: "Save" });
  assert.match(await baker.innerText(), /No limit set/);
  assert.equal(await page.getByRole("button", { name: /^(save|cancel)$/i }).count(), 0);
  assert.equal(await page.getByTitle(/^Remove /).count(), 3);
  await baker.getByRole("spinbutton", { name: "Limit for Bailey Baker" }).fill("0");
  await baker.getByText("Enter whole dollars, $1 or more.").waitFor();
  assert.equal(await bakerSave.isDisabled(), true);
  await baker.getByRole("spinbutton").fill("1.5");
  assert.equal(await bakerSave.isDisabled(), true);
  await baker.getByRole("spinbutton").fill("250000");
  assert.equal(await baker.getByTestId("limit-value").innerText(), "$250,000");
  assert.equal(await bakerSave.isDisabled(), false);
  const editingHeights = await rowHeights();
  assert.ok(Math.max(...editingHeights) <= 48, `a row with buttons ${editingHeights}`);
  await bakerSave.click();
  await baker
    .getByRole("status")
    .getByText("Saved. Bailey Baker can now approve projects up to $250,000.")
    .waitFor();
  assert.doesNotMatch(await baker.innerText(), /No limit set/);
  assert.deepEqual(writes.at(-1), {
    method: "POST",
    uid: "u_baker",
    section: "project_authorization",
    body: { max_value: 250000 },
  });
  assert.equal(await bakerSave.count(), 0, "a saved value needs no second save");

  // Cancel puts back the saved limit and saves nothing.
  const writeCount = writes.length;
  await able.getByRole("spinbutton").fill("7");
  await able.getByRole("button", { name: "Cancel" }).click();
  assert.equal(await able.getByRole("spinbutton").inputValue(), "250000");
  assert.equal(await able.getByTestId("limit-value").innerText(), "$250,000");
  assert.equal(writes.length, writeCount);

  // A refused save shows the server's reason in its row.
  saveMode = "error";
  const carter = row("Casey Carter");
  await carter.getByRole("spinbutton").fill("5");
  await carter.getByRole("button", { name: "Save" }).click();
  await carter.getByRole("alert").getByText("Test refusal.").waitFor();
  assert.equal(
    await carter.getByTestId("limit-value").innerText(),
    "$5",
    "the draft stays after a refusal",
  );
  saveMode = "normal";
  await carter.getByRole("button", { name: "Cancel" }).click();

  // Remove asks first, then removes the approver.
  await able.getByTitle("Remove Avery Able").click();
  const confirm = page.getByRole("dialog", { name: "Remove project approver" });
  await confirm.waitFor();
  await confirm.getByRole("button", { name: "Remove" }).click();
  await page.getByText("Avery Able is no longer a project approver.").waitFor();
  assert.deepEqual(writes.at(-1), {
    method: "DELETE",
    uid: "u_able",
    section: "project_authorization",
    body: null,
  });
  assert.equal(await table.locator("tbody tr").count(), 2);

  // Add a person who is not an approver, with a limit.
  const person = page.getByLabel("Person");
  await person.locator("option", { hasText: "Dana Dunn" }).waitFor({ state: "attached" });
  await page.getByRole("button", { name: "Add" }).click();
  await page.getByText("Choose a person.").waitFor();
  await person.selectOption({ label: "Dana Dunn" });
  await page.getByRole("spinbutton", { name: /Project Approval Limit/ }).fill("400000");
  await page.getByRole("button", { name: "Add" }).click();
  await page.getByText("Added. Dana Dunn can now approve projects up to $400,000.").waitFor();
  assert.deepEqual(writes.at(-1), {
    method: "POST",
    uid: "u_dana",
    section: "project_authorization",
    body: { max_value: 400000 },
  });
  await row("Dana Dunn").waitFor();
  assert.equal(collectionReads, 0, "no page reads the claims or the props collection");

  // Only the table scrolls on a phone.
  await page.setViewportSize({ width: 390, height: 844 });
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
  await page.screenshot({
    path: "/private/tmp/tybalt-project-approvers-mobile.png",
    fullPage: true,
  });
  await page.setViewportSize({ width: 1000, height: 900 });
  await page.screenshot({
    path: "/private/tmp/tybalt-project-approvers-hr.png",
    fullPage: true,
  });

  // A failed load offers a retry.
  limitsMode = "error";
  items = startItems();
  await page.goto(`${origin}/tests/fixtures/projectApprovers.html`);
  await page.getByRole("alert").getByText("Could not load project approvers. Try again.").waitFor();
  limitsMode = "normal";
  await page.getByRole("button", { name: "Retry" }).click();
  await table.waitFor();
  assert.equal(await page.getByRole("spinbutton").count(), 0);
  assert.deepEqual(errors, []);
});
console.log("Project approvers browser checks passed.");
