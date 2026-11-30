import assert from "node:assert/strict";
import { runBrowserHarness } from "./browserHarness.mjs";

// An admin who gives a person project_authorization in the admin profile
// editor sets the limit there too, and the save sends both in one request.
const screenshotPath =
  process.env.ADMIN_PROFILES_SCREENSHOT ?? "/private/tmp/tybalt-admin-profiles-project-limit.png";
const LIMIT = "project_authorization_max_value";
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
const props = [{ id: "prop_holder", user_claim: "uc_holder_pa", max_value: 1000000 }];

await runBrowserHarness(async (page, origin) => {
  const errors = [];
  const saves = [];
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
    if (path === "/api/collections/admin_profiles_augmented/records") return list([]);
    if (path === "/api/collections/user_claims/records")
      return list(filter.includes("u_holder") ? userClaims.u_holder : userClaims.u_new);
    if (path === "/api/collections/project_authorization_props/records")
      return list(props.filter((p) => filter.includes(p.user_claim)));
    if (/\/api\/admin_profiles\/\w+\/identity$/.test(path))
      return send({ id: "x", uid: "x", legacy_uid: "", email: "", authorized_providers: [] });
    const save = path.match(/^\/api\/admin_profiles\/(\w+)\/save_with_claims$/);
    if (save) {
      // The server rule: a holder after the save needs a limit, sent or stored.
      const body = request.postDataJSON();
      saves.push(body);
      const holds = body.claim_ids.includes("projectauth0001");
      const stored = save[1] === "ap_holder";
      const value = body[LIMIT];
      const refuse = (code, message) =>
        send(
          {
            status: 400,
            message: "admin profile validation error",
            data: { [LIMIT]: { code, message } },
          },
          400,
        );
      if (holds && (value === null || (!(LIMIT in body) && !stored)))
        return refuse("required", "A project approver needs a project approval limit.");
      if (holds && LIMIT in body && !(Number.isInteger(value) && value >= 1))
        return refuse("invalid", "approval limit must be positive whole dollars");
      return send({ id: save[1], ...body.admin_profile });
    }
    return send({ message: `Unrouted ${path}` }, 404);
  });

  // A person without the claim.
  await page.goto(`${origin}/tests/fixtures/adminProfilesEditor.html`);
  const addClaim = page.getByLabel("Add Claim");
  await addClaim
    .locator("option", { hasText: "project_authorization" })
    .waitFor({ state: "attached" });
  const field = page.getByRole("spinbutton", { name: /Project Approval Limit/ });
  const amount = page.getByTestId("limit-value");
  const chip = page.getByText(/^project_authorization •/);
  assert.equal(await field.count(), 0, "no field without the claim");

  await addClaim.selectOption({ label: "project_authorization" });
  await field.waitFor();
  assert.equal(await field.getAttribute("aria-required"), "true");
  assert.match(await chip.innerText(), /^project_authorization • No limit set/);
  assert.equal(await amount.innerText(), "No limit set");

  // Saving without a limit is refused, and the reason shows at the field.
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.getByText("A project approver needs a project approval limit.").waitFor();
  assert.equal(saves.length, 1);
  assert.ok(saves[0].claim_ids.includes("projectauth0001"));
  assert.ok(LIMIT in saves[0] && saves[0][LIMIT] === null, "an empty limit is sent as null");
  assert.match(page.url(), /adminProfilesEditor\.html/);
  await page.screenshot({ path: screenshotPath.replace(/\.png$/, "-refused.png"), fullPage: true });

  await field.fill("1.5");
  assert.equal(
    await page.getByText("A project approver needs a project approval limit.").count(),
    0,
    "an edit clears the refusal",
  );
  assert.equal(await amount.innerText(), "Enter whole dollars, $1 or more.");
  assert.match(await chip.innerText(), /^project_authorization • No limit set/);
  await field.fill("250000");
  assert.equal(await amount.innerText(), "$250,000");
  assert.match(await chip.innerText(), /^project_authorization • \$250,000/);
  // The amount sits right of the field, on its line.
  const fieldBox = await field.boundingBox();
  const amountBox = await amount.boundingBox();
  assert.ok(amountBox.x >= fieldBox.x + fieldBox.width, "the amount sits right of the field");
  assert.ok(Math.abs(amountBox.y + amountBox.height / 2 - (fieldBox.y + fieldBox.height / 2)) < 2);
  await page.screenshot({ path: screenshotPath, fullPage: true });

  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.waitForURL(/\/admin_profiles\/list$/);
  assert.equal(saves.at(-1)[LIMIT], 250000);
  assert.ok(saves.at(-1).claim_ids.includes("projectauth0001"));

  // A holder opens with the stored limit. Removing the claim sends no limit.
  await page.goto(`${origin}/tests/fixtures/adminProfilesEditor.html?person=holder`);
  await field.waitFor();
  assert.equal(await field.inputValue(), "1000000");
  assert.match(await chip.innerText(), /^project_authorization • \$1,000,000/);
  assert.equal(await amount.innerText(), "$1,000,000");
  await page
    .locator("span", { hasText: /^project_authorization •/ })
    .getByTitle("Remove claim")
    .first()
    .click();
  assert.equal(await field.count(), 0);
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.waitForURL(/\/admin_profiles\/list$/);
  assert.ok(!saves.at(-1).claim_ids.includes("projectauth0001"));
  assert.ok(!(LIMIT in saves.at(-1)), "no limit is sent without the claim");

  assert.deepEqual(errors, []);
});
console.log("Admin profiles editor browser checks passed.");
