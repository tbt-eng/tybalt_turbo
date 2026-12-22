import assert from "node:assert/strict";
import { runBrowserHarness } from "./browserHarness.mjs";

// The signed-in person searches their own time entries. The fake server
// answers time_entries with the entries that the filter asks for, one page at
// a time, and records each request.
const record = {
  id: "staff1",
  collectionName: "users",
  collectionId: "_pb_users_auth_",
  verified: true,
};
const token = [
  "eyJhbGciOiJIUzI1NiJ9",
  Buffer.from(JSON.stringify({ id: record.id, exp: 4102444800 })).toString("base64url"),
  "test-signature",
].join(".");

const regular = { id: "ttr", code: "R", name: "Hours Worked" };
const division = { id: "div1", code: "ENV", name: "Environmental" };
const job = {
  id: "job1",
  number: "24-321",
  description: "Culvert replacement",
  client: "cli1",
  expand: { client: { id: "cli1", name: "City of Guelph" } },
};
const sheet = (id, extra) => ({
  id,
  uid: "staff1",
  week_ending: "2026-11-07",
  submitted: true,
  approved: "",
  rejected: "",
  committed: "",
  ...extra,
});
const entry = (id, date, extra = {}) => ({
  id,
  uid: "staff1",
  date,
  week_ending: "2026-11-07",
  hours: 2,
  meals_hours: 0,
  description: "",
  job: "",
  tsid: "",
  time_type: "ttr",
  division: "div1",
  expand: { time_type: regular, division },
  ...extra,
});

// 60 entries for the professional association, newest first: a full page and a
// part page. The first is on a committed sheet; the second has a job.
const association = Array.from({ length: 60 }, (_, i) => {
  const day = String(28 - (i % 28)).padStart(2, "0");
  const month = String(10 - Math.floor(i / 28)).padStart(2, "0");
  return entry(`ospe${i}`, `2026-${month}-${day}`, {
    description: `OSPE board meeting ${i}`,
  });
});
association[0] = {
  ...association[0],
  tsid: "ts1",
  expand: { ...association[0].expand, tsid: sheet("ts1", { committed: "2026-11-12" }) },
};
association[1] = {
  ...association[1],
  job: "job1",
  description: "OSPE review of culvert drawings",
  expand: { ...association[1].expand, job },
};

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

    const requests = [];
    await page.route("**/api/**", async (route) => {
      const request = route.request();
      const url = new URL(request.url());
      const json = (body, status = 200) =>
        route.fulfill({
          status,
          contentType: "application/json",
          headers: { "access-control-allow-origin": "*" },
          body: JSON.stringify(body),
        });
      if (url.pathname.endsWith("/auth-refresh")) return json({ token, record });
      if (url.pathname === "/api/collections/time_entries/records") {
        const query = Object.fromEntries(url.searchParams);
        requests.push(query);
        const pageNumber = Number(query.page);
        const perPage = Number(query.perPage);
        const matches = query.filter.includes("OSPE") ? association : [];
        return json({
          page: pageNumber,
          perPage,
          totalItems: -1,
          totalPages: -1,
          items: matches.slice((pageNumber - 1) * perPage, pageNumber * perPage),
        });
      }
      if (url.pathname === "/api/time_sheets/tallies") return json([]);
      if (url.pathname === "/api/time_sheets/ts1/details") {
        return json({
          timeSheet: sheet("ts1", { committed: "2026-11-12" }),
          items: [],
          approverInfo: {},
          sharedReviewerCount: 0,
        });
      }
      if (url.pathname.endsWith("/records")) {
        return json({ page: 1, perPage: 500, totalItems: 0, totalPages: 1, items: [] });
      }
      return json({});
    });

    // Sheets links to the search, beside the download button.
    await page.goto(`${origin}/time/sheets/list`);
    await page.getByRole("button", { name: "Search my time entries", exact: true }).click();
    await page.waitForURL(/\/time\/entries\/search/);
    await page.getByRole("heading", { name: "Search Time Entries" }).waitFor();

    // The page opens on the last 12 months, newest first, for the person only.
    await page.getByText("No time entries match.").waitFor();
    const first = requests.at(-1);
    assert.match(first.filter, /^uid = "staff1" && date >= "\d{4}-\d{2}-\d{2}" && date <= "/);
    assert.equal(first.sort, "-date,id");
    assert.equal(first.skipTotal, "true");
    assert.equal(first.expand, "job,job.client,time_type,division,tsid");

    // Both dates are required, in order.
    const from = page.locator('input[name="from"]');
    const to = page.locator('input[name="to"]');
    await from.fill("2026-12-01");
    await to.fill("2026-01-01");
    await page.getByText("The start date must be on or before the end date.").waitFor();
    assert.ok(await page.getByRole("button", { name: "Search", exact: true }).isDisabled());
    await from.fill("2026-01-01");
    await to.fill("2026-11-30");

    // Search for the words. Each word must match one of the fields.
    const requestsBefore = requests.length;
    await page.getByLabel("Words").fill("OSPE board");
    await page.getByRole("button", { name: "Search", exact: true }).click();
    await page.waitForURL(/q=OSPE\+board&from=2026-01-01&to=2026-11-30/);
    await page.getByText("OSPE board meeting 0", { exact: true }).waitFor();
    assert.equal(requests.length, requestsBefore + 1);
    const search = requests.at(-1);
    assert.equal(
      search.filter,
      'uid = "staff1" && date >= "2026-01-01" && date <= "2026-11-30"' +
        ' && (description ~ "OSPE" || job.number ~ "OSPE" || job.description ~ "OSPE" || job.client.name ~ "OSPE")' +
        ' && (description ~ "board" || job.number ~ "board" || job.description ~ "board" || job.client.name ~ "board")',
    );
    assert.equal(search.page, "1");
    assert.equal(search.perPage, "50");

    // A row shows its job, its sheet status, and a link to the sheet.
    await page.getByText("24-321 - City of Guelph: Culvert replacement").waitFor();
    await page.getByText("Committed", { exact: true }).waitFor();
    assert.ok((await page.getByText("Not submitted", { exact: true }).count()) > 0);
    assert.equal(
      await page.getByRole("button", { name: "Open the time sheet", exact: true }).count(),
      1,
    );

    // A full page offers more; the last page doesn't.
    assert.equal(await page.getByText(/^OSPE board meeting \d+$/).count(), 49);
    await page.getByRole("button", { name: "Show more", exact: true }).click();
    await page.getByText("OSPE board meeting 59", { exact: true }).waitFor();
    assert.equal(requests.at(-1).page, "2");
    assert.equal(await page.getByText(/^OSPE board meeting \d+$/).count(), 59);
    assert.equal(await page.getByRole("button", { name: "Show more", exact: true }).count(), 0);

    // No job keeps to regular and training hours with no job.
    await page.getByLabel("No job").check();
    await page.getByRole("button", { name: "Search", exact: true }).click();
    await page.waitForURL(/nojob=1/);
    await page.getByText("OSPE board meeting 0", { exact: true }).waitFor();
    assert.match(
      requests.at(-1).filter,
      / && job = '' && \(time_type\.code = "R" \|\| time_type\.code = "RT"\) && /,
    );

    // Back from the time sheet returns to the same search.
    await page.getByLabel("No job").uncheck();
    await page.getByRole("button", { name: "Search", exact: true }).click();
    await page.waitForURL((url) => !url.search.includes("nojob"));
    await page.getByRole("button", { name: "Open the time sheet", exact: true }).click();
    await page.waitForURL(/\/time\/sheets\/ts1\/details/);
    await page.goBack();
    await page.waitForURL(/\/time\/entries\/search\?q=OSPE\+board/);
    await page.getByText("OSPE board meeting 0", { exact: true }).waitFor();
    assert.equal(await page.getByLabel("Words").inputValue(), "OSPE board");
    assert.equal(await from.inputValue(), "2026-01-01");
    assert.equal(await to.inputValue(), "2026-11-30");

    // Help opens the docs section.
    await page.getByRole("button", { name: /^Help/ }).click();
    await page.getByRole("dialog", { name: "Search your time entries", exact: true }).waitFor();
    await page.keyboard.press("Escape");

    if (process.env.SCREENSHOT_DIR) {
      await page.screenshot({
        path: `${process.env.SCREENSHOT_DIR}/time-entry-search.png`,
        fullPage: true,
      });
    }

    assert.deepEqual(errors, []);
    console.log(
      "Time entry search checks passed: link from Sheets; default range; date checks; words, paging, No job; status and sheet link; Back keeps the search; Help.",
    );
  },
  { app: true },
);
