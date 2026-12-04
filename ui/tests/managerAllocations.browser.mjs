import assert from "node:assert/strict";
import { runBrowserHarness } from "./browserHarness.mjs";

await runBrowserHarness(async (page, origin) => {
  const errors = [];
  const saves = [];
  let failSave = false;
  let failLoad = false;
  // The divisions stored on the job, and whether the next save is refused
  // because they changed after the form read them.
  let stored = ["fy4i9poneukvq9u"];
  let conflict = false;
  page.on("pageerror", (error) => errors.push(error.message));
  await page.route("**/jobs/*/details", (route) =>
    route.fulfill({
      contentType: "text/html",
      body: "<p>Job details</p>",
    }),
  );
  await page.route("**/api/**", async (route) => {
    const request = route.request();
    if (request.method() === "PUT") {
      assert.match(new URL(request.url()).pathname, /^\/api\/jobs\/[^/]+$/);
      saves.push(request.postDataJSON());
      if (conflict) {
        conflict = false;
        const message = "The divisions on this job changed after you opened it.";
        return route.fulfill({
          status: 409,
          contentType: "application/json",
          body: JSON.stringify({
            status: 409,
            message,
            data: { allocations: { code: "divisions_changed", message } },
          }),
        });
      }
      return route.fulfill({
        status: failSave ? 403 : 200,
        contentType: "application/json",
        body: JSON.stringify(
          failSave ? { message: "Your division editing permission has changed." } : { id: "job" },
        ),
      });
    }
    assert.equal(request.method(), "GET", "allocation saves must not change categories");
    const pathname = new URL(request.url()).pathname;
    if (failLoad && pathname.includes("job_time_allocations")) {
      return route.fulfill({ status: 500, contentType: "application/json", body: "{}" });
    }
    const items = pathname.includes("job_time_allocations")
      ? stored.map((division) => ({ id: `allocation-${division}`, division, hours: 10 }))
      : pathname.includes("/divisions/")
        ? [
            { id: "fy4i9poneukvq9u", code: "MD", name: "Drilling Services", active: true },
            { id: "vccd5fo56ctbigh", code: "CI", name: "Information Technology", active: true },
            { id: "2n7htnnf4bokbnh", code: "E", name: "Environmental", active: true },
          ]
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

  for (const role of ["manager", "alternate_manager"]) {
    await page.goto(`${origin}/tests/fixtures/managerAllocations.html?role=${role}`);
    await page.getByRole("heading", { name: /Edit divisions for/ }).waitFor();
    await page.getByRole("button", { name: "Remove", exact: true }).waitFor();
    // Division hours are hidden (issue #219): no hours input or hours text.
    assert.equal(await page.getByRole("spinbutton").count(), 0);
    assert.equal(await page.getByText(/hours/i).count(), 0);
    for (const name of ["description", "project_value", "status", "manager", "branch"]) {
      assert.equal(
        await page.locator(`[name="${name}"]`).count(),
        0,
        `${name} must not be editable`,
      );
    }
    assert.equal(await page.getByText("Categories", { exact: true }).count(), 0);
    await page.getByLabel("Add division", { exact: true }).fill("Information");
    await page.getByText("CI - Information Technology", { exact: true }).click();
    await page.getByRole("button", { name: "Remove", exact: true }).first().click();
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await page.waitForURL("**/jobs/*/details");
    // The save sends divisions only, with the divisions the form loaded; the
    // server keeps stored hours.
    assert.deepEqual(saves.at(-1), {
      allocations: [{ division: "vccd5fo56ctbigh" }],
      loaded_divisions: ["fy4i9poneukvq9u"],
    });
  }

  // Someone adds division E after the form loads. The stale save is refused;
  // the form reads the divisions again, keeps E and this user's own changes
  // (CI added, MD removed), and the second save goes through.
  await page.goto(`${origin}/tests/fixtures/managerAllocations.html`);
  await page.getByRole("button", { name: "Remove", exact: true }).waitFor();
  await page.getByLabel("Add division", { exact: true }).fill("Information");
  await page.getByText("CI - Information Technology", { exact: true }).click();
  await page.getByRole("button", { name: "Remove", exact: true }).first().click();
  stored = ["fy4i9poneukvq9u", "2n7htnnf4bokbnh"];
  conflict = true;
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page
    .getByText(
      "Division E was added to this job after you opened it. It is now in the list. Save again.",
      { exact: true },
    )
    .waitFor();
  assert.match(page.url(), /managerAllocations.html/);
  assert.equal(await page.getByRole("button", { name: "Remove", exact: true }).count(), 2);
  if (process.env.SHOTS_DIR) {
    await page.screenshot({ path: `${process.env.SHOTS_DIR}/stale-save.png`, fullPage: true });
  }
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.waitForURL("**/jobs/*/details");
  assert.deepEqual(saves.at(-1), {
    allocations: [{ division: "2n7htnnf4bokbnh" }, { division: "vccd5fo56ctbigh" }],
    loaded_divisions: ["fy4i9poneukvq9u", "2n7htnnf4bokbnh"],
  });
  stored = ["fy4i9poneukvq9u"];

  await page.goto(`${origin}/tests/fixtures/managerAllocations.html`);
  await page.getByRole("button", { name: "Remove", exact: true }).waitFor();
  await page.getByRole("button", { name: "Remove", exact: true }).click();
  const savedCount = saves.length;
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.getByText("At least one division is required.", { exact: true }).waitFor();
  assert.equal(saves.length, savedCount);

  failSave = true;
  await page.goto(`${origin}/tests/fixtures/managerAllocations.html`);
  await page.getByRole("button", { name: "Remove", exact: true }).waitFor();
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.getByText("Your division editing permission has changed.", { exact: true }).waitFor();
  assert.match(page.url(), /managerAllocations.html/);
  assert.deepEqual(saves.at(-1), {
    allocations: [{ division: "fy4i9poneukvq9u" }],
    loaded_divisions: ["fy4i9poneukvq9u"],
  });

  failLoad = true;
  await page.goto(`${origin}/tests/fixtures/managerAllocations.html`);
  await page.getByLabel("Add division", { exact: true }).fill("Information");
  await page.getByText("CI - Information Technology", { exact: true }).click();
  const savesBeforeLoadFailure = saves.length;
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page
    .getByText("Divisions have not loaded. Reload the page before saving.", { exact: true })
    .waitFor();
  assert.equal(saves.length, savesBeforeLoadFailure);

  await page.goto(`${origin}/tests/fixtures/managerAllocations.html?role=unrelated`);
  await page
    .getByText("The job permission is required to edit or create a job.", { exact: true })
    .waitFor();
  assert.equal(await page.getByRole("button", { name: "Save", exact: true }).count(), 0);
  assert.deepEqual(errors, []);
});
console.log("Manager allocation browser checks passed.");
