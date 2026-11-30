import assert from "node:assert/strict";
import { runBrowserHarness } from "./browserHarness.mjs";

const items = [
  { id: "uc_able", given_name: "Avery", surname: "Able", has_limit: true, max_value: 250000 },
  { id: "uc_baker", given_name: "Bailey", surname: "Baker", has_limit: false, max_value: 0 },
  { id: "uc_carter", given_name: "Casey", surname: "Carter", has_limit: true, max_value: 1000000 },
];
const props = [
  { id: "prop_able", user_claim: "uc_able", max_value: 250000 },
  { id: "prop_carter", user_claim: "uc_carter", max_value: 1000000 },
];
const list = (rows) => ({ page: 1, perPage: 1000, totalItems: -1, totalPages: -1, items: rows });

await runBrowserHarness(async (page, origin) => {
  const errors = [];
  const writes = [];
  let collectionReads = 0;
  let limitsMode = "normal";
  let saveMode = "normal";
  page.on("pageerror", (error) => errors.push(error.message));
  await page.route("**/api/project_authorization/limits", (route) =>
    limitsMode === "error"
      ? route.fulfill({ status: 500, contentType: "application/json", body: "{}" })
      : route.fulfill({ contentType: "application/json", body: JSON.stringify({ items }) }),
  );
  await page.route("**/api/collections/claims/records**", (route) => {
    collectionReads++;
    return route.fulfill({
      contentType: "application/json",
      body: JSON.stringify(list([{ id: "projectauth0001", name: "project_authorization" }])),
    });
  });
  await page.route("**/api/collections/project_authorization_props/records**", (route) => {
    const request = route.request();
    if (request.method() === "GET") {
      collectionReads++;
      return route.fulfill({ contentType: "application/json", body: JSON.stringify(list(props)) });
    }
    const body = request.postDataJSON();
    writes.push({ method: request.method(), url: request.url(), body });
    if (saveMode === "error") {
      return route.fulfill({
        status: 400,
        contentType: "application/json",
        body: JSON.stringify({ message: "Test refusal.", data: {} }),
      });
    }
    const id = request.method() === "POST" ? "prop_new" : request.url().split("/").pop();
    return route.fulfill({
      contentType: "application/json",
      body: JSON.stringify({ id, ...body }),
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
  assert.equal(await page.getByRole("button", { name: /save|cancel/i }).count(), 0);
  assert.equal(await page.getByRole("link", { name: "Assign more approvers" }).count(), 0);
  // Each row is one line tall.
  const rowHeights = () =>
    table.locator("tbody tr").evaluateAll((rows) => rows.map((r) => r.offsetHeight));
  const readOnlyHeights = await rowHeights();
  assert.ok(Math.max(...readOnlyHeights) <= 48, `read-only rows ${readOnlyHeights}`);
  assert.equal(collectionReads, 0, "a non-admin must not read the admin-only collections");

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

  // Admins edit each limit in its row.
  await page.getByLabel("Test access").selectOption("admin");
  await page.getByRole("spinbutton").nth(2).waitFor();
  assert.equal(collectionReads, 2);
  assert.equal(
    await page.getByRole("link", { name: "Assign more approvers" }).getAttribute("href"),
    "/claims/projectauth0001/details",
  );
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
  const adminHeights = await rowHeights();
  assert.ok(Math.max(...adminHeights) <= 48, `admin rows ${adminHeights}`);

  // Save and Cancel show only on a changed row.
  const baker = row("Bailey Baker");
  const bakerSave = baker.getByRole("button", { name: "Save" });
  assert.match(await baker.innerText(), /No limit set/);
  assert.equal(await page.getByRole("button", { name: /save|cancel/i }).count(), 0);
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
    url: writes.at(-1).url,
    body: { user_claim: "uc_baker", max_value: 250000 },
  });
  assert.equal(await bakerSave.count(), 0, "a saved value needs no second save");

  // Cancel puts back the saved limit and saves nothing.
  const writeCount = writes.length;
  await able.getByRole("spinbutton").fill("7");
  await able.getByRole("button", { name: "Cancel" }).click();
  assert.equal(await able.getByRole("spinbutton").inputValue(), "250000");
  assert.equal(await able.getByTestId("limit-value").innerText(), "$250,000");
  assert.equal(await able.getByRole("button").count(), 0);
  assert.equal(writes.length, writeCount);

  // A holder with a limit updates its record.
  await able.getByRole("spinbutton").fill("300000");
  await able.getByRole("button", { name: "Save" }).click();
  await able.getByRole("status").waitFor();
  assert.equal(writes.at(-1).method, "PATCH");
  assert.match(writes.at(-1).url, /\/records\/prop_able$/);
  assert.deepEqual(writes.at(-1).body, { user_claim: "uc_able", max_value: 300000 });
  // The new record from the first save is updated, not created again.
  await baker.getByRole("spinbutton").fill("260000");
  await bakerSave.click();
  await baker.getByText(/up to \$260,000/).waitFor();
  assert.match(writes.at(-1).url, /\/records\/prop_new$/);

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
  assert.equal(await carter.getByRole("button", { name: "Save" }).isDisabled(), false);
  saveMode = "normal";

  // Only the table scrolls on a phone.
  await page.setViewportSize({ width: 390, height: 844 });
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
  await page.screenshot({
    path: "/private/tmp/tybalt-project-approvers-mobile.png",
    fullPage: true,
  });
  await page.setViewportSize({ width: 1000, height: 900 });
  await page.screenshot({
    path: "/private/tmp/tybalt-project-approvers-admin.png",
    fullPage: true,
  });

  // A failed load offers a retry.
  limitsMode = "error";
  await page.getByLabel("Test access").selectOption("time");
  await page.getByRole("alert").getByText("Could not load project approvers. Try again.").waitFor();
  limitsMode = "normal";
  await page.getByRole("button", { name: "Retry" }).click();
  await table.waitFor();
  assert.equal(await page.getByRole("spinbutton").count(), 0);
  assert.deepEqual(errors, []);
});
console.log("Project approvers browser checks passed.");
