// A job created from a request shows who last set its First Nations answer
// and when, beside who requested and created it (issue 220).
import assert from "node:assert/strict";
import { runBrowserHarness } from "./browserHarness.mjs";

await runBrowserHarness(async (page, origin) => {
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.route("**/api/**", (route) =>
    route.fulfill({ contentType: "application/json", body: JSON.stringify({ items: [] }) }),
  );
  await page.goto(`${origin}/tests/fixtures/divisionHours.html?view=summary&fn=1`);
  await page.getByText("Engineering", { exact: true }).waitFor();
  const text = await page.locator("#app").innerText();
  assert.match(text, /FN agreement\s+No/);
  assert.match(
    text,
    /created by Pat Procurement on 2026-12-03; First Nations answer set by Pat Procurement on 2026-12-03/,
  );
  if (process.env.SCREENSHOT_DIR) {
    await page.waitForTimeout(1500);
    await page.screenshot({
      path: `${process.env.SCREENSHOT_DIR}/job-summary.png`,
      fullPage: true,
    });
  }

  // A job without the record shows no empty text.
  await page.goto(`${origin}/tests/fixtures/divisionHours.html?view=summary`);
  await page.getByText("Engineering", { exact: true }).waitFor();
  assert.doesNotMatch(await page.locator("#app").innerText(), /First Nations answer/);
  assert.deepEqual(errors, []);
});
console.log("Job summary First Nations answer browser checks passed.");
