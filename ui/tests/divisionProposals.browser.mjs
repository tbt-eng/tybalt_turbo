import assert from "node:assert/strict";
import { mkdir } from "node:fs/promises";
import { runBrowserHarness } from "./browserHarness.mjs";

// Division proposals (issue 226). In the time amendment editor, the error
// "Division X is not on this job" gets Propose this division, or Add this
// division for a user who can decide, or, when someone already proposed it,
// who asked and who can decide in place of the button.
// In the time entry editor, the division search offers every division, marks
// one that is not on the job, and shows the same action once it is chosen,
// before any save. The Division Proposals
// list has Open and Declined tabs, sorts by job or division, and gives Accept
// and Decline only to a user who can decide. The job page shows open
// proposals beside its divisions and proposes a chosen division.
// SHOTS_DIR, when set, saves screenshots there.
const shots = process.env.SHOTS_DIR;
if (shots) await mkdir(shots, { recursive: true });

const openProposal = {
  id: "proposal0000001",
  message:
    "Pat Lee has asked for division CI to be added to job 26-9911. It is waiting for Avery Chan, Sam Roy or someone in procurement.",
};

await runBrowserHarness(async (page, origin) => {
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  const sent = [];
  let check = { can_decide: false, open: null, on_job: false };
  let propose = { status: 200, body: { result: "proposed" } };
  const lists = {
    time_types: [{ id: "ttregular000001", code: "R", name: "Regular" }],
    divisions: [
      { id: "divci", code: "CI", name: "Information Technology" },
      { id: "divmd", code: "MD", name: "Drilling" },
    ],
    branches: [{ id: "branch1", code: "TBY", name: "Thunder Bay" }],
    profiles: [
      { id: "profile1", uid: "user1", given_name: "Tess", surname: "Ter", default_division: "" },
    ],
  };
  await page.route("**/api/**", (route) => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname;
    const send = (body, status = 200) =>
      route.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });
    if (path === "/api/realtime") return route.abort();
    if (request.method() === "POST") {
      if (path === "/api/collections/time_amendments/records") {
        return send(
          {
            status: 400,
            message: "Failed to create record.",
            data: {
              division: { code: "division_not_allowed", message: "Division CI is not on this job" },
            },
          },
          400,
        );
      }
      sent.push({ path, body: request.postDataJSON() });
      if (path === "/api/division_proposals") return send(propose.body, propose.status);
      return send({ result: "ok" });
    }
    if (path === "/api/division_proposals/check") {
      assert.equal(url.searchParams.get("job"), "job1");
      assert.equal(url.searchParams.get("division"), "divci");
      return send(check);
    }
    if (path === "/api/jobs/job1/details") {
      return send({ id: "job1", allocations: [{ division: { id: "divmd" } }] });
    }
    if (path === "/api/jobs") {
      return send([
        { id: "job1", number: "26-9911", description: "Bridge inspection", status: "Active" },
      ]);
    }
    const collection = path.match(/^\/api\/collections\/([^/]+)\/records$/);
    if (collection) {
      const items = lists[collection[1]] ?? [];
      return send({ page: 1, perPage: 500, totalItems: items.length, totalPages: 1, items });
    }
    return send({});
  });

  const saveWithError = async () => {
    await page.goto(`${origin}/tests/fixtures/divisionProposals.html?view=editor`);
    await page.getByText("Information Technology", { exact: false }).first().waitFor();
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await page.getByText("Division CI is not on this job", { exact: true }).waitFor();
  };

  // A user who cannot decide proposes with one click.
  await saveWithError();
  const proposeButton = page.getByRole("button", { name: "Propose this division", exact: true });
  await proposeButton.waitFor();
  if (shots) await page.screenshot({ path: `${shots}/editor-propose.png`, fullPage: true });
  await proposeButton.click();
  await page.getByText("Proposal sent. Save again after the division is added.").waitFor();
  assert.deepEqual(sent, [
    { path: "/api/division_proposals", body: { job: "job1", division: "divci" } },
  ]);
  if (shots) await page.screenshot({ path: `${shots}/editor-sent.png`, fullPage: true });

  // An open proposal: who asked and who can decide, with no button.
  check = { can_decide: false, open: openProposal, on_job: false };
  await saveWithError();
  await page.getByText(openProposal.message, { exact: true }).waitFor();
  assert.equal(await page.getByRole("button", { name: /this division/ }).count(), 0);
  if (shots) await page.screenshot({ path: `${shots}/editor-existing.png`, fullPage: true });

  // Someone proposed it at the same moment: the refusal carries their proposal.
  check = { can_decide: false, open: null, on_job: false };
  propose = {
    status: 409,
    body: {
      status: 409,
      message: openProposal.message,
      data: {
        proposal: { code: "proposal_open", message: openProposal.message, data: openProposal },
      },
    },
  };
  await saveWithError();
  await page.getByRole("button", { name: "Propose this division", exact: true }).click();
  await page.getByText(openProposal.message, { exact: true }).waitFor();
  assert.equal(await page.getByRole("button", { name: /this division/ }).count(), 0);

  // A user who can decide adds the division at once, even with a proposal.
  check = { can_decide: true, open: openProposal, on_job: false };
  propose = { status: 200, body: { result: "added" } };
  await saveWithError();
  await page.getByRole("button", { name: "Add this division", exact: true }).click();
  await page.getByText("Division added. Save again.", { exact: true }).waitFor();

  // The time entry editor: the search finds a division that is not on the
  // job, marks it, and offers to propose it as soon as it is chosen.
  sent.length = 0;
  check = { can_decide: false, open: null, on_job: false };
  propose = { status: 200, body: { result: "proposed" } };
  await page.goto(`${origin}/tests/fixtures/divisionProposals.html?view=timeentry`);
  await page.getByText("Associated divisions: MD", { exact: true }).waitFor();
  assert.equal(await page.getByRole("button", { name: /this division/ }).count(), 0);
  const divisionSearch = page.getByPlaceholder("Division", { exact: true });
  await divisionSearch.fill("Drill");
  await page.getByText("MD - Drilling", { exact: true }).waitFor();
  await divisionSearch.fill("Info");
  await page.getByText("CI - Information Technology (not on this job)").first().click();
  await page.getByText("Division CI is not on this job.", { exact: true }).waitFor();
  if (shots) await page.screenshot({ path: `${shots}/timeentry-propose.png`, fullPage: true });
  await page.getByRole("button", { name: "Propose this division", exact: true }).click();
  await page.getByText("Proposal sent. Save again after the division is added.").waitFor();
  assert.deepEqual(sent, [
    { path: "/api/division_proposals", body: { job: "job1", division: "divci" } },
  ]);

  // The list for a user who cannot decide: no actions; sorted by job.
  sent.length = 0;
  await page.goto(`${origin}/tests/fixtures/divisionProposals.html?view=open`);
  await page.getByRole("heading", { name: "Open Division Proposals" }).waitFor();
  const firstJob = () => page.getByRole("rowheader").first().innerText();
  assert.match(await firstJob(), /^25-0100/);
  await page.getByText("Avery Chan, Sam Roy or procurement", { exact: true }).waitFor();
  assert.equal(await page.getByText("procurement", { exact: true }).count(), 1);
  assert.equal(await page.getByRole("button", { name: "Accept" }).count(), 0);
  assert.equal(await page.getByRole("button", { name: "Decline" }).count(), 0);
  await page.getByRole("button", { name: /^Job/ }).click();
  assert.match(await firstJob(), /^26-9911/);
  await page.getByRole("button", { name: /^Division/ }).click();
  assert.match(await firstJob(), /^25-0100/);
  assert.equal(await page.getByRole("button", { name: /^Proposed by/ }).count(), 0);
  if (shots) await page.screenshot({ path: `${shots}/list-open.png`, fullPage: true });

  // A user who can decide accepts, or declines with a reason.
  await page.goto(`${origin}/tests/fixtures/divisionProposals.html?view=open&decide=1`);
  await page.getByRole("heading", { name: "Open Division Proposals" }).waitFor();
  assert.equal(await page.getByRole("button", { name: "Accept", exact: true }).count(), 2);
  if (shots) await page.screenshot({ path: `${shots}/list-open-decider.png`, fullPage: true });
  await page.getByRole("button", { name: "Accept", exact: true }).last().click();
  await page.waitForFunction(() => window.reloads === 1);
  await page.getByRole("button", { name: "Decline", exact: true }).first().click();
  const dialog = page.getByRole("dialog");
  const submit = dialog.getByRole("button", { name: "Decline", exact: true });
  assert.equal(await submit.isDisabled(), true);
  await dialog.getByLabel("Why").fill("Use MD for this work");
  await submit.click();
  await page.waitForFunction(() => window.reloads === 2);
  assert.deepEqual(sent, [
    { path: "/api/division_proposals/proposal0000001/accept", body: null },
    {
      path: "/api/division_proposals/proposal0000002/decline",
      body: { reason: "Use MD for this work" },
    },
  ]);

  // The Declined tab keeps who declined, when and why.
  await page.goto(`${origin}/tests/fixtures/divisionProposals.html?view=declined`);
  await page.getByRole("heading", { name: "Declined Division Proposals" }).waitFor();
  await page.getByText("Use MD for this work", { exact: true }).waitFor();
  await page.getByText("Avery Chan on Dec 2, 2026", { exact: true }).waitFor();
  assert.equal(await page.getByRole("button", { name: "Accept" }).count(), 0);
  if (shots) await page.screenshot({ path: `${shots}/list-declined.png`, fullPage: true });

  // The job page: open proposals beside the divisions; propose a division.
  sent.length = 0;
  propose = { status: 200, body: { result: "proposed" } };
  await page.goto(`${origin}/tests/fixtures/divisionProposals.html?view=job`);
  await page.getByText("E proposed", { exact: true }).waitFor();
  await page.getByText("by Pat Lee", { exact: true }).waitFor();
  assert.equal(await page.getByRole("button", { name: "Accept" }).count(), 0);
  await page.getByRole("button", { name: "Propose a division", exact: true }).click();
  const proposeDialog = page.getByRole("dialog");
  const proposeSubmit = proposeDialog.getByRole("button", { name: "Propose", exact: true });
  assert.equal(await proposeSubmit.isDisabled(), true);
  await proposeDialog.getByLabel("Division").selectOption("divci");
  if (shots) await page.screenshot({ path: `${shots}/job-propose.png`, fullPage: true });
  await proposeSubmit.click();
  await page.waitForFunction(() => window.reloads === 1);
  await page.getByText("Proposal sent.", { exact: true }).waitFor();
  assert.deepEqual(sent, [
    { path: "/api/division_proposals", body: { job: "job1", division: "divci" } },
  ]);

  // A decider on the job page: Accept and Decline, and Add a division.
  await page.goto(`${origin}/tests/fixtures/divisionProposals.html?view=job&decide=1`);
  await page.getByText("E proposed", { exact: true }).waitFor();
  await page.getByRole("button", { name: "Accept", exact: true }).waitFor();
  await page.getByRole("button", { name: "Add a division", exact: true }).waitFor();
  if (shots) await page.screenshot({ path: `${shots}/job-decider.png`, fullPage: true });

  assert.deepEqual(errors, []);
});
console.log("Division proposal browser checks passed.");
