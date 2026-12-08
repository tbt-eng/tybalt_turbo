import assert from "node:assert/strict";
import { runBrowserHarness } from "./browserHarness.mjs";

// HR sets approval limits in the admin profile editor, and the limit drives
// the claim: limits on a person make them an approver, and turning the
// approver off removes them. An admin cannot add or remove the two approver
// claims and only reads the limits. See
// descriptions/approver_claims_and_limits.md.
const screenshotPath =
  process.env.ADMIN_PROFILES_SCREENSHOT ?? "/private/tmp/tybalt-admin-profiles-approval-limits.png";
const claims = [
  { id: "c_admin", name: "admin" },
  { id: "c_po", name: "po_approver" },
  { id: "projectauth0001", name: "project_authorization" },
  { id: "c_time", name: "time" },
];
const claim = (id) => claims.find((c) => c.id === id);
const userClaims = {
  u_new: [{ id: "uc_new_time", uid: "u_new", cid: "c_time", expand: { cid: claim("c_time") } }],
  u_holder: [
    { id: "uc_holder_time", uid: "u_holder", cid: "c_time", expand: { cid: claim("c_time") } },
    {
      id: "uc_holder_pa",
      uid: "u_holder",
      cid: "projectauth0001",
      expand: { cid: claim("projectauth0001") },
    },
  ],
};
const noLimits = (uid) => ({ uid, po_approver: null, project_authorization: null });
const poLimits = {
  has_limits: true,
  max_amount: 2500,
  project_max: 1000,
  sponsorship_max: 0,
  staff_and_social_max: 0,
  media_and_event_max: 0,
  computer_max: 0,
  divisions: [],
};

await runBrowserHarness(async (page, origin) => {
  const errors = [];
  const saves = [];
  const limitCalls = [];
  let limits;
  const resetLimits = () => {
    limits = {
      u_new: noLimits("u_new"),
      u_holder: {
        ...noLimits("u_holder"),
        project_authorization: { has_limit: true, max_value: 1000000 },
      },
    };
  };
  resetLimits();
  page.on("pageerror", (error) => errors.push(error.message));
  await page.route("**/api/**", async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname;
    const filter = url.searchParams.get("filter") ?? "";
    const send = (body, status = 200) =>
      route.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });
    const list = (items) =>
      send({ page: 1, perPage: 500, totalItems: items.length, totalPages: 1, items });
    if (path === "/api/realtime") return route.abort();
    if (path === "/api/collections/branches/records")
      return list([{ id: "b_main", name: "Main", code: "MN", allowed_claims: [] }]);
    if (path === "/api/collections/divisions/records") return list([]);
    if (path === "/api/collections/claims/records") return list(claims);
    if (path === "/api/collections/user_claims/records")
      return list(filter.includes("u_holder") ? userClaims.u_holder : userClaims.u_new);
    if (/\/api\/admin_profiles\/\w+\/identity$/.test(path))
      return send({ id: "x", uid: "x", legacy_uid: "", email: "", authorized_providers: [] });
    const approver = path.match(/^\/api\/approver_limits\/(\w+)(?:\/(\w+))?$/);
    if (approver) {
      const [, uid, section] = approver;
      if (request.method() !== "GET") {
        limitCalls.push({ method: request.method(), section, body: request.postDataJSON() });
        const next = { ...limits[uid] };
        if (request.method() === "DELETE") next[section] = null;
        else if (section === "project_authorization")
          next[section] = { has_limit: true, max_value: request.postDataJSON().max_value };
        else next[section] = { has_limits: true, ...request.postDataJSON() };
        limits[uid] = next;
      }
      return send(limits[uid]);
    }
    const save = path.match(/^\/api\/admin_profiles\/(\w+)\/(save_with_claims|save_limited)$/);
    if (save) {
      const body = request.postDataJSON();
      saves.push({ route: save[2], body });
      return send({ id: save[1], ...body.admin_profile });
    }
    return send({ message: `Unrouted ${path}` }, 404);
  });

  // An admin: the two approver claims are not in the picker, the holder's
  // chip cannot be removed, and the limits are HR's.
  await page.goto(`${origin}/tests/fixtures/adminProfilesEditor.html?person=holder`);
  const addClaim = page.getByLabel("Add Claim");
  await addClaim.locator("option", { hasText: "admin" }).waitFor({ state: "attached" });
  const options = await addClaim.locator("option").allTextContents();
  assert.ok(!options.some((o) => /po_approver|project_authorization/.test(o)), `${options}`);
  const chip = page.getByText(/^project_authorization •/);
  await chip.waitFor();
  assert.match(await chip.innerText(), /^project_authorization • \$1,000,000/);
  assert.equal(
    await page
      .locator("span", { hasText: /^project_authorization •/ })
      .getByTitle("Remove claim")
      .count(),
    0,
    "the approver claim has no remove button",
  );
  assert.equal(await page.getByTitle("Remove claim").count(), 1, "other claims can be removed");
  await page.getByText("HR sets PO approver and project approval limits.").waitFor();
  assert.equal(await page.getByRole("checkbox", { name: "Project Approver" }).count(), 0);
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.waitForURL(/\/admin_profiles\/list$/);
  assert.equal(saves.at(-1).route, "save_with_claims");
  assert.ok(!("project_authorization_max_value" in saves.at(-1).body), "no limit is sent");
  assert.deepEqual(limitCalls, [], "an admin changes no limits");

  // HR makes a person a project approver: a limit is required first.
  await page.goto(`${origin}/tests/fixtures/adminProfilesEditor.html?as=hr`);
  const projectApprover = page.getByRole("checkbox", { name: "Project Approver" });
  await projectApprover.waitFor();
  assert.equal(await page.getByLabel("Add Claim").count(), 0, "HR sees no claim picker");
  const field = page.getByRole("spinbutton", { name: /Project Approval Limit/ });
  assert.equal(await field.count(), 0, "no field until the box is ticked");
  await projectApprover.check();
  await field.waitFor();
  assert.equal(await field.getAttribute("aria-required"), "true");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.getByText("A project approver needs a project approval limit.").waitFor();
  assert.equal(saves.length, 1, "nothing is saved without a limit");
  await page.screenshot({ path: screenshotPath.replace(/\.png$/, "-refused.png"), fullPage: true });

  await field.fill("250000");
  assert.equal(await page.getByTestId("limit-value").innerText(), "$250,000");
  await page.screenshot({ path: screenshotPath, fullPage: true });
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.waitForURL(/\/admin_profiles\/list$/);
  assert.equal(saves.at(-1).route, "save_limited");
  assert.deepEqual(limitCalls.at(-1), {
    method: "POST",
    section: "project_authorization",
    body: { max_value: 250000 },
  });

  // HR makes a person a PO approver with limits.
  resetLimits();
  limitCalls.length = 0;
  await page.goto(`${origin}/tests/fixtures/adminProfilesEditor.html?as=hr`);
  const poApprover = page.getByRole("checkbox", { name: "PO Approver" });
  await poApprover.waitFor();
  await poApprover.check();
  await page.getByRole("spinbutton", { name: "Capital Max" }).fill("2500");
  await page.getByRole("spinbutton", { name: "Project Max", exact: true }).fill("1000");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.waitForURL(/\/admin_profiles\/list$/);
  assert.equal(limitCalls.length, 1, "only the PO limits are saved");
  assert.equal(limitCalls[0].section, "po_approver");
  assert.equal(limitCalls[0].body.max_amount, 2500);
  assert.equal(limitCalls[0].body.project_max, 1000);
  assert.deepEqual(limitCalls[0].body.divisions, []);

  // HR removes a project approver by clearing the box. A holder who is admin
  // and HR edits the limits too.
  resetLimits();
  limitCalls.length = 0;
  limits.u_holder.po_approver = poLimits;
  await page.goto(`${origin}/tests/fixtures/adminProfilesEditor.html?as=admin,hr&person=holder`);
  await projectApprover.waitFor();
  assert.equal(await projectApprover.isChecked(), true);
  assert.equal(await poApprover.isChecked(), true);
  assert.equal(await field.inputValue(), "1000000");
  await projectApprover.uncheck();
  assert.equal(await field.count(), 0);
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.waitForURL(/\/admin_profiles\/list$/);
  assert.equal(saves.at(-1).route, "save_with_claims");
  assert.deepEqual(
    limitCalls.map((call) => `${call.method} ${call.section}`),
    ["DELETE project_authorization"],
    "unchanged PO limits are not saved again",
  );

  assert.deepEqual(errors, []);
});
console.log("Admin profiles editor browser checks passed.");
