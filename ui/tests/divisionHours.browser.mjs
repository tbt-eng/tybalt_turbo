// Division hours are hidden (issue #219). The request form, the job editor and
// the job summary show the divisions on a job, never their hours, even when
// the stored hours are not zero. Set SCREENSHOT_DIR to save a picture of each.
import assert from "node:assert/strict";
import path from "node:path";
import { runBrowserHarness } from "./browserHarness.mjs";

const divisions = [
  { id: "div1", code: "ENG", name: "Engineering", active: true },
  { id: "div2", code: "ENV", name: "Environmental", active: true },
  { id: "fy4i9poneukvq9u", code: "MD", name: "Drilling Services", active: true },
];

await runBrowserHarness(async (page, origin) => {
  const errors = [];
  const saves = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.route("**/api/**", async (route) => {
    const request = route.request();
    const pathname = new URL(request.url()).pathname;
    if (request.method() !== "GET") {
      saves.push({ pathname, body: request.postDataJSON() });
      return route.fulfill({ contentType: "application/json", body: "{}" });
    }
    const items = pathname.includes("job_time_allocations")
      ? [{ id: "allocation", division: "fy4i9poneukvq9u", hours: 10 }]
      : pathname.includes("/divisions/")
        ? divisions
        : [];
    await route.fulfill({
      contentType: "application/json",
      body: JSON.stringify({
        page: 1,
        perPage: 500,
        totalPages: 1,
        totalItems: items.length,
        items,
      }),
    });
  });

  // No input for hours, and no hours text such as "40 h" or "Hours".
  const assertNoHours = async (view) => {
    assert.equal(await page.getByLabel(/hours/i).count(), 0, `${view}: hours input`);
    assert.equal(await page.getByText(/\bhours?\b/i).count(), 0, `${view}: hours text`);
    assert.equal(await page.getByText(/\b\d+(\.\d+)? h\b/).count(), 0, `${view}: hours value`);
  };
  const screenshot = async (name) => {
    if (process.env.SCREENSHOT_DIR) {
      // Icons load from the network; give them a moment to show in the picture.
      await page.waitForTimeout(1500);
      await page.screenshot({
        path: path.join(process.env.SCREENSHOT_DIR, `division-hours-${name}.png`),
        fullPage: true,
      });
    }
  };
  await page.setViewportSize({ width: 1000, height: 900 });

  await page.goto(`${origin}/tests/fixtures/divisionHours.html?view=request`);
  await page.getByRole("button", { name: "Save request", exact: true }).waitFor();
  await page.getByText("Divisions", { exact: true }).waitFor();
  assert.equal(await page.getByRole("button", { name: "Remove", exact: true }).count(), 2);
  await assertNoHours("request form");
  await screenshot("request-form");
  await page.getByRole("button", { name: "Save request", exact: true }).click();
  await page.waitForFunction(
    () => document.querySelector("button[type=submit]")?.textContent.trim() === "Save request",
  );
  const requestSave = saves.find((save) => save.pathname.startsWith("/api/job_requests/"));
  assert.deepEqual(requestSave?.body.allocations, [{ division: "div1" }, { division: "div2" }]);

  await page.goto(`${origin}/tests/fixtures/divisionHours.html?view=editor`);
  await page.getByRole("heading", { name: "Editing 86-9001" }).waitFor();
  await page.getByRole("button", { name: "Remove", exact: true }).waitFor();
  await page.getByText("Divisions", { exact: true }).waitFor();
  await assertNoHours("job editor");
  await screenshot("job-editor");

  await page.goto(`${origin}/tests/fixtures/divisionHours.html?view=summary`);
  await page.getByText("Engineering", { exact: true }).waitFor();
  await page.getByText("Environmental", { exact: true }).waitFor();
  await assertNoHours("job summary");
  await screenshot("job-summary");

  assert.deepEqual(errors, []);
});
console.log(
  "Division hours browser checks passed: no hours on the request form, job editor or summary.",
);
