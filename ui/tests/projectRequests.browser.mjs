import assert from "node:assert/strict";
import { runBrowserHarness } from "./browserHarness.mjs";
await runBrowserHarness(
  async (page, origin) => {
    const saves = [];
    const clientCreates = [];
    const valueActions = [];
    const profileSaves = [];
    const valueSaves = [];
    // A refusal the value change save returns instead of saving.
    let valueSaveError = null;
    // The approvals whose PDF was fetched, and whether the fetch fails.
    const pdfRequests = [];
    let pdfFails = false;
    let attachmentItems = [
      {
        id: "initial",
        job: "job1",
        status: "Approved",
        project_value: 120000,
        previous_project_value: 0,
        approval_max_value: 200000,
        approval_sequence: 1,
        current: true,
        initial_approval: true,
        approver: "reviewer",
        approver_name: "Tier Two",
        approved: "2026-09-01 10:00:00.000Z",
      },
      {
        id: "pending",
        job: "job1",
        status: "Pending",
        project_value: 150000,
        assigned_approver: "reviewer",
        assigned_approver_name: "Tier Two",
        effective_project_value: 120000,
        version: 4,
        document_hash: "hash123",
        uploaded: "2026-10-14 10:00:00.000Z",
      },
    ];
    const errors = [];
    page.on("pageerror", (error) => errors.push(error.message));
    await page.addInitScript(() => {
      window.print = () => {
        window.printCalled = true;
      };
    });
    // Find by rates and Propose new rates: two roles, one active sheet. Only
    // Principal 4321 finds the sheet.
    const findSearches = [];
    let proposalDetails = 0;
    const roles = [
      { id: "admin", name: "Administration Staff" },
      { id: "principal", name: "Principal" },
    ];
    const sheetEntries = [
      { role: "admin", rate: 90, overtime_rate: 117 },
      { role: "principal", rate: 250, overtime_rate: 325 },
    ].map((entry) => ({
      ...entry,
      expand: { role: roles.find((role) => role.id === entry.role) },
    }));
    const activeSheet = {
      id: "rate1",
      code: "RS-0001",
      name: "Standard",
      revision: 1,
      effective_date: "2026-01-01",
      active: true,
      job_count: 0,
    };
    await page.route("**/api/**", (route) => {
      const path = new URL(route.request().url()).pathname;
      const list = (items) =>
        route.fulfill({
          contentType: "application/json",
          body: JSON.stringify({ page: 1, perPage: 1000, totalPages: 1, items }),
        });
      if (path === "/api/collections/rate_roles/records") return list(roles);
      if (path === "/api/collections/rate_sheets_augmented/records") return list([activeSheet]);
      if (path === "/api/collections/rate_sheet_entries/records") return list(sheetEntries);
      if (path === "/api/job_requests/compare_rates")
        return route.fulfill({
          contentType: "application/json",
          body: JSON.stringify({ exact: [], near: [] }),
        });
      if (path === "/api/job_requests/find_rates") {
        const body = route.request().postDataJSON();
        findSearches.push(body);
        const found = body.entries.some(
          (entry) => entry.role === "principal" && entry.rate === 4321,
        );
        return route.fulfill({
          contentType: "application/json",
          body: JSON.stringify({ matches: found ? [activeSheet] : [] }),
        });
      }
      const legacyJob = {
        id: "job1",
        updated: "2026-09-30 12:00:00.000Z",
        client: "client1",
        number: "24-001",
        description: "Legacy project",
        contact: "contact1",
        invoicing_information: "",
        manager: "reviewer",
        branch: "branch1",
        rate_sheet: "rate1",
        project_value: 0,
        status: "Active",
        location: "86VHQPRM+5C",
        project_award_date: "2026-09-01",
        project_completion_date: "2026-12-01",
        fn_agreement: false,
        time_and_materials: true,
      };
      if (path.includes("/collections/jobs/records/job1"))
        return route.fulfill({ contentType: "application/json", body: JSON.stringify(legacyJob) });
      if (path.includes("/collections/job_time_allocations/records"))
        return route.fulfill({
          contentType: "application/json",
          body: JSON.stringify({
            page: 1,
            totalPages: 1,
            items: [{ id: "allocation1", division: "division1", hours: 20 }],
          }),
        });
      if (path === "/api/job_requests/options")
        return route.fulfill({
          contentType: "application/json",
          body: JSON.stringify({
            clients: [{ id: "client1", name: "Example Client" }],
            contacts: [
              { id: "contact1", client: "client1", name: "Alex Client", email: "alex@example.com" },
            ],
            invoicing_profiles: [{ id: "profile1", client: "client1", contact: "contact1" }],
            users: [{ id: "reviewer", name: "Reviewer" }],
            branches: [{ id: "branch1", name: "Thunder Bay" }],
            rate_sheets: [{ id: "rate1", name: "Standard", revision: 1, active: true }],
            divisions: [{ id: "division1", name: "Engineering", code: "ENG", active: true }],
          }),
        });
      if (path === "/api/collections/clients/records" && route.request().method() === "POST") {
        const body = route.request().postDataJSON();
        clientCreates.push(body);
        return route.fulfill({
          contentType: "application/json",
          body: JSON.stringify({ id: `created${clientCreates.length}`, name: body.name }),
        });
      }
      if (path === "/api/clients")
        return route.fulfill({
          contentType: "application/json",
          body: JSON.stringify([
            { id: "client1", name: "Example Client", alias: "" },
            { id: "client2", name: "Other Client", alias: "" },
          ]),
        });
      if (path === "/api/collections/divisions/records")
        return list([
          { id: "div1", code: "ENG", name: "Engineering", active: true },
          { id: "div2", code: "OLD", name: "Retired", active: false },
        ]);
      // The proposal's allocations, one of them in an inactive division.
      if (path === "/api/jobs/prop1/details") {
        proposalDetails += 1;
        return route.fulfill({
          contentType: "application/json",
          body: JSON.stringify({
            id: "prop1",
            allocations: [
              { id: "pa1", division: { id: "div1", code: "ENG", name: "Engineering" }, hours: 40 },
              { id: "pa2", division: { id: "div2", code: "OLD", name: "Retired" }, hours: 8 },
            ],
          }),
        });
      }
      if (path === "/api/jobs")
        return route.fulfill({
          contentType: "application/json",
          body: JSON.stringify([
            { id: "prop1", number: "P26-0001", description: "Bridge proposal", status: "Awarded" },
          ]),
        });
      if (path === "/api/project_authorization/approvers")
        return route.fulfill({
          contentType: "application/json",
          body: JSON.stringify({
            items: [{ id: "reviewer", name: "Reviewer", max_value: 200000 }],
          }),
        });
      if (
        valueSaveError &&
        (path === "/api/job_attachments" || path === "/api/job_attachments/rejected")
      )
        return route.fulfill({
          status: 400,
          contentType: "application/json",
          body: JSON.stringify(valueSaveError),
        });
      // Saving a rejected change without a correction returns it still rejected.
      if (path === "/api/job_attachments/rejected" && route.request().method() === "PATCH")
        return route.fulfill({
          contentType: "application/json",
          body: JSON.stringify(attachmentItems[0]),
        });
      if (path === "/api/job_attachments" && route.request().method() === "POST") {
        valueSaves.push(route.request().postData());
        attachmentItems = [
          {
            id: "newpending",
            job: "job1",
            status: "Pending",
            project_value: 500,
            assigned_approver: "reviewer",
            version: 1,
            document_hash: "hash456",
          },
        ];
        return route.fulfill({
          contentType: "application/json",
          body: JSON.stringify(attachmentItems[0]),
        });
      }
      if (
        route.request().url().includes("client_invoicing_information") &&
        route.request().method() === "POST"
      ) {
        profileSaves.push(route.request().postDataJSON());
        return route.fulfill({
          contentType: "application/json",
          body: JSON.stringify({ id: "profile1" }),
        });
      }
      const pdfPath = path.match(/^\/api\/job_attachments\/([^/]+)\/document$/);
      if (pdfPath) {
        pdfRequests.push(pdfPath[1]);
        return pdfFails
          ? route.fulfill({
              status: 404,
              contentType: "application/json",
              body: JSON.stringify({ message: "Not found." }),
            })
          : route.fulfill({ contentType: "application/pdf", body: "%PDF-1.4\n%%EOF" });
      }
      if (route.request().url().includes("/api/job_attachments")) {
        if (route.request().method() === "POST") {
          valueActions.push(route.request().postDataJSON());
          attachmentItems = [
            { ...attachmentItems[0], current: false },
            {
              ...attachmentItems[1],
              status: "Approved",
              approval_sequence: 2,
              current: true,
              previous_project_value: 120000,
              approval_max_value: 200000,
              approver: "reviewer",
              approver_name: "Tier Two",
              approved: "2026-10-14 12:00:00.000Z",
            },
          ];
        }
        return route.fulfill({
          contentType: "application/json",
          body: JSON.stringify({ items: attachmentItems }),
        });
      }
      if (route.request().method() === "PATCH") {
        const body = route.request().postDataJSON();
        saves.push(body);
        if (body.request.project_value === 130000)
          return route.fulfill({
            status: 400,
            contentType: "application/json",
            body: JSON.stringify({ message: "Selected approver limit is insufficient." }),
          });
      }
      return route.fulfill({
        contentType: "application/json",
        body: JSON.stringify({ items: [] }),
      });
    });
    await page.goto(`${origin}/tests/fixtures/projectRequests.html`);
    await page.getByText("For the client: Example Client", { exact: true }).waitFor();
    assert.equal(await page.locator(".print-signature-line").count(), 8);
    assert.equal(await page.getByText("DRAFT - NOT FOR SIGNATURE", { exact: true }).count(), 0);
    assert.match(
      await page.locator("article").innerText(),
      /Project value \(CAD, before tax\): \$120,000/,
    );
    assert.equal(await page.getByText("Client billing rate sheet — CAD").count(), 0);
    assert.match(await page.title(), /Project Authorization - request12345678/);
    assert.equal(await page.evaluate(() => window.printCalled), true);
    const text = await page.locator("article").innerText();
    for (const internal of ["approval limit", "allocations", "Draft ->", "labour cost"])
      assert.equal(text.includes(internal), false);
    // Request notes are internal and never print. A blank scope prints nothing.
    for (const hidden of ["Additional details", "Lot 12, Concession 3", "Scope of Services"])
      assert.equal(text.includes(hidden), false);
    // Payment methods print on every PA, between Invoicing and the agreement.
    const paymentMethods =
      "Payment methods\n" +
      "Cheque — Make it payable to TBT Engineering Limited and include the invoice number on the memo line.\n" +
      "Interac e-Transfer — Send to accounting@tbte.ca.\n" +
      "Direct deposit — Contact accounting@tbte.ca for banking information.\n" +
      "We do not accept credit cards or cash.";
    const paymentSection = () =>
      page.locator("section").filter({
        has: page.getByRole("heading", { name: "Payment methods", exact: true }),
      });
    const sectionOrder = () =>
      page.locator("article h2").evaluateAll((headings) => headings.map((h) => h.textContent));
    const assertPaymentMethods = async () => {
      assert.equal((await paymentSection().innerText()).replace(/\n+/g, "\n"), paymentMethods);
      const order = await sectionOrder();
      assert.equal(order.indexOf("Payment methods"), order.indexOf("Invoicing") + 1);
      if (order.includes("Agreement and signatures"))
        assert.equal(
          order.indexOf("Agreement and signatures"),
          order.indexOf("Payment methods") + 1,
        );
      // The heading and its text move to a new page together.
      assert.equal(
        await paymentSection().evaluate((s) => getComputedStyle(s).breakInside),
        "avoid",
      );
    };
    await assertPaymentMethods();
    await page.screenshot({ path: "/tmp/project-request-complete.png", fullPage: true });
    await page.emulateMedia({ media: "print" });
    await page.pdf({ path: "/tmp/project-request-complete.pdf", preferCSSPageSize: true });
    // The scope prints under the description, in a fixed-width font, with its
    // spaces and line breaks as typed. The notes still do not print.
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?scope`);
    await page.getByText("Scope of Services", { exact: true }).waitFor();
    assert.match(
      await page.locator("section").filter({ hasText: "Project / scope of work" }).innerText(),
      /Prepare the final report\.\n+Scope of Services\n+ {2}1\. Survey {6}2 days\n {2}2\. Report {6}1 day/,
    );
    const scopeStyle = await page
      .getByText("1. Survey", { exact: false })
      .evaluate((p) => [getComputedStyle(p).whiteSpace, getComputedStyle(p).fontFamily]);
    assert.equal(scopeStyle[0], "pre-wrap");
    assert.match(scopeStyle[1], /monospace/);
    assert.equal(
      (await page.locator("article").innerText()).includes("Lot 12, Concession 3"),
      false,
    );
    await assertPaymentMethods();
    // No invoicing profile: no instructions, and payment methods still print.
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?no-profile`);
    await page.getByText("For the client: Example Client", { exact: true }).waitFor();
    assert.equal(
      (await page.locator("article").innerText()).includes("Send invoices to Accounts."),
      false,
    );
    await assertPaymentMethods();
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?tm`);
    await page.getByText("Client billing rate sheet — CAD", { exact: true }).waitFor();
    await assertPaymentMethods();
    assert.match(await page.locator(".rates").innerText(), /Engineer/);
    assert.match(await page.locator(".rates").innerText(), /\$180.00/);
    assert.match(
      await page.locator("article").innerText(),
      /For time and materials work, the attached rate sheet applies\./,
    );
    await page.pdf({ path: "/tmp/project-request-tm.pdf", preferCSSPageSize: true });
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?draft`);
    await page.getByText("DRAFT - NOT FOR SIGNATURE", { exact: true }).waitFor();
    assert.equal(await page.locator(".print-signature-line").count(), 0);
    assert.equal(
      await page.locator(".value").innerText(),
      "Project value (CAD, before tax): Not provided",
    );
    await assertPaymentMethods();
    await page.screenshot({ path: "/tmp/project-request-draft.png", fullPage: true });
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?long&tm&scope`);
    await page.getByText("END OF SCOPE", { exact: false }).waitFor();
    // A long scope may break across pages.
    assert.equal(
      await page
        .getByText("END OF SERVICES", { exact: false })
        .evaluate((p) => getComputedStyle(p).breakInside),
      "auto",
    );
    assert.equal(await page.locator(".print-signature-line").count(), 8);
    await assertPaymentMethods();
    await page.pdf({ path: "/tmp/project-request-long.pdf", preferCSSPageSize: true });
    await page.emulateMedia({ media: "screen" });
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?editor&no-contacts`);
    await page
      .getByText("A job maintainer must add a client contact before you can create a profile.", {
        exact: false,
      })
      .waitFor();
    assert.equal(
      await page.getByRole("combobox", { name: "Invoicing profile", exact: true }).count(),
      0,
    );
    assert.equal(
      await page
        .getByRole("link", { name: "Manage client contacts and invoicing", exact: true })
        .count(),
      0,
    );
    assert.equal(await page.getByRole("button", { name: /Create one/ }).count(), 0);
    assert.equal(await page.getByRole("button", { name: /Add a contact/ }).count(), 0);
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?editor&viewer`);
    await page
      .getByText("Ask a job maintainer to create an invoicing profile for this client.", {
        exact: false,
      })
      .waitFor();
    assert.equal(await page.getByRole("button", { name: /Create one/ }).count(), 0);
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?editor`);
    await page.getByRole("heading", { name: "Invoicing profile", exact: true }).waitFor();
    await page
      .getByLabel("Description", { exact: true })
      .fill("Keep this draft while creating invoices.");
    assert.equal(
      await page.getByRole("combobox", { name: "Invoicing profile", exact: true }).count(),
      0,
    );
    assert.equal(
      await page
        .getByRole("link", { name: "Manage client contacts and invoicing", exact: true })
        .count(),
      0,
    );
    await page.evaluate(() => history.replaceState({}, "", "/job-requests/request12345678/edit"));
    await page.getByRole("button", { name: /Create one/ }).click();
    await page.waitForFunction(() => !!window.lastNavigation);
    const createProfileUrl = new URL(await page.evaluate(() => window.lastNavigation), origin);
    assert.equal(createProfileUrl.pathname, "/clients/client1/invoicing/add");
    const createWorkspace = new URL(createProfileUrl.searchParams.get("return_to"), origin);
    const requestReturn = new URL(createWorkspace.searchParams.get("workflow_return"), origin);
    assert.equal(requestReturn.pathname, "/job-requests/request12345678/edit");
    const requestDraft = await page.evaluate(
      (token) => JSON.parse(sessionStorage.getItem(`client-workspace-draft:${token}`)),
      requestReturn.searchParams.get("client_draft"),
    );
    assert.equal(requestDraft.payload.item.description, "Keep this draft while creating invoices.");
    assert.equal(requestDraft.payload.item.contact, "contact1");
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?editor&job&no-contacts`);
    await page.evaluate(() => history.replaceState({}, "", "/job-requests/request12345678/edit"));
    await page.getByRole("button", { name: /Add a contact/ }).click();
    await page.waitForFunction(() => !!window.lastNavigation);
    assert.equal(
      new URL(await page.evaluate(() => window.lastNavigation), origin).pathname,
      "/clients/client1/contacts/add",
    );
    // Only a job holder can create a client, so only a job holder gets the
    // add buttons beside Client, Client Contact and Job Owner.
    const addClient = page.getByRole("button", { name: "Add new client", exact: true });
    const addContact = page.getByRole("button", { name: "Add new contact", exact: true });
    const addOwner = page.getByRole("button", { name: "Add new client as job owner", exact: true });
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?editor&no-client`);
    await page.getByRole("button", { name: "Save request", exact: true }).waitFor();
    assert.equal(await addClient.count(), 0);
    assert.equal(await addOwner.count(), 0);
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?editor&job&no-client`);
    await page.evaluate(() => history.replaceState({}, "", "/job-requests/request12345678/edit"));
    await addClient.waitFor();
    assert.equal(await addContact.count(), 0);
    // A new client goes into the Client field; then a contact can be added.
    await addClient.click();
    await page.getByLabel("Name", { exact: true }).fill("  Brand New Client ");
    await page.getByRole("button", { name: "Create Client", exact: true }).click();
    await addContact.waitFor();
    assert.equal(await addClient.count(), 0);
    assert.deepEqual(clientCreates, [{ name: "Brand New Client" }]);
    // A new client from the Job Owner button goes into Job Owner only.
    await addOwner.click();
    await page.getByLabel("Name", { exact: true }).fill("New Owner");
    await page.getByRole("button", { name: "Create Client", exact: true }).click();
    await addOwner.waitFor({ state: "detached" });
    assert.deepEqual(clientCreates[1], { name: "New Owner" });
    await addContact.click();
    await page.waitForFunction(() => !!window.lastNavigation);
    assert.equal(
      new URL(await page.evaluate(() => window.lastNavigation), origin).pathname,
      "/clients/created1/contacts/add",
    );
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?editor&profiles`);
    await page.getByRole("button", { name: "Save request", exact: true }).waitFor();
    assert.equal(
      await page.getByRole("combobox", { name: "Invoicing profile", exact: true }).count(),
      1,
    );
    assert.match(
      await page
        .getByRole("link", { name: "Manage client contacts and invoicing" })
        .getAttribute("href"),
      /project_contact=contact1/,
    );
    await page.getByLabel(/^Internal notes/).fill("Client prefers calls after 3 pm");
    const scope = page.getByLabel("Scope of Services", { exact: true });
    assert.match(await scope.evaluate((box) => getComputedStyle(box).fontFamily), /monospace/);
    await scope.fill("  1. Survey      2 days\n  2. Report      1 day");
    const value = page.getByLabel("Project value (CAD, before tax)");
    await value.fill("1.25");
    assert.equal(await value.evaluate((input) => input.validity.stepMismatch), true);
    // The approver list is empty until the value is a whole dollar amount, and
    // the form says so.
    const approverHint = page.getByText(
      "Enter the project value in whole dollars to list approvers.",
    );
    await approverHint.waitFor();
    // So does the approver dropdown, which stays off until then.
    const approver = page.getByLabel("Selected approver", { exact: true });
    assert.equal(await approver.isDisabled(), true);
    assert.equal(
      await approver.evaluate((select) => select.selectedOptions[0].textContent.trim()),
      "Enter the project value first",
    );
    await value.fill("120000");
    assert.equal(await value.evaluate((input) => input.checkValidity()), true);
    await approverHint.waitFor({ state: "detached" });
    assert.equal(await approver.isDisabled(), false);
    // Long lists are searched, not scrolled: nothing lists until a person types.
    await page.getByRole("button", { name: "Clear", exact: true }).first().click();
    assert.equal(await page.getByText("Other Client", { exact: true }).count(), 0);
    await page.getByLabel("Client", { exact: true }).fill("Other");
    await page.getByText("Other Client", { exact: true }).click();
    assert.equal(await page.getByLabel("Client Contact", { exact: true }).inputValue(), "");
    await page.getByRole("button", { name: "Clear", exact: true }).first().click();
    await page.getByLabel("Client", { exact: true }).fill("Example");
    await page.getByText("Example Client", { exact: true }).click();
    await page.getByLabel("Client Contact", { exact: true }).selectOption("contact1");
    await page.getByLabel("Invoicing profile", { exact: true }).selectOption("profile1");
    // A requester without the job claim can't list other profiles, so managers
    // come from the request options. No profiles request is answered here.
    await page.getByLabel("Manager", { exact: true }).fill("Tier");
    await page.getByText("Two, Tier", { exact: true }).click();
    // Two-way choices are toggles.
    for (const group of ["Status", "Fee basis"])
      assert.equal(await page.getByRole("radiogroup", { name: group, exact: true }).count(), 1);
    // The approver answers the First Nations question, not the requester
    // (issue 220), so the form doesn't ask it.
    assert.equal(await page.getByText("First Nations", { exact: false }).count(), 0);
    if (process.env.SCREENSHOT_DIR) {
      await page.waitForTimeout(1500);
      await page.screenshot({
        path: `${process.env.SCREENSHOT_DIR}/request-form.png`,
        fullPage: true,
      });
    }
    await page.getByRole("button", { name: "Save request", exact: true }).click();
    await page.waitForFunction(
      () => document.querySelector("button[type=submit]")?.textContent.trim() === "Save request",
    );
    assert.equal(saves.length, 1);
    assert.equal(saves[0].request.time_and_materials, false);
    assert.equal(saves[0].request.client, "client1");
    assert.equal(saves[0].request.contact, "contact1");
    assert.equal(saves[0].request.manager, "reviewer");
    assert.equal(Object.hasOwn(saves[0].request, "fn_agreement_answer"), false);
    assert.equal(Object.hasOwn(saves[0].request, "time_and_materials_set"), false);
    assert.equal(saves[0].request.rate_sheet, "rate1");
    assert.equal(saves[0].request.notes, "Client prefers calls after 3 pm");
    assert.equal(
      saves[0].request.scope_of_services,
      "  1. Survey      2 days\n  2. Report      1 day",
    );
    assert.equal(saves[0].version, 3);
    await page
      .getByRole("radiogroup", { name: "Fee basis", exact: true })
      .getByRole("radio", { name: "Time and materials", exact: true })
      .click();
    await value.fill("130000");
    await page.getByRole("button", { name: "Save request", exact: true }).click();
    await page
      .getByRole("alert")
      .filter({ hasText: "Selected approver limit is insufficient." })
      .waitFor();
    assert.equal(await value.inputValue(), "130000", "failed edits preserve form input");
    assert.equal(saves.at(-1).request.time_and_materials, true);
    await page.setViewportSize({ width: 390, height: 844 });
    await page.screenshot({ path: "/tmp/project-request-form-mobile.png", fullPage: true });
    await page.setViewportSize({ width: 1000, height: 900 });
    // A chosen proposal fills the divisions while none is chosen, and the
    // inactive division is left out. With a division
    // chosen, a new choice of proposal changes nothing.
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?editor&profiles&proposal`);
    await page.getByRole("button", { name: "Save request", exact: true }).waitFor();
    await page.getByLabel("Proposal", { exact: true }).fill("P26");
    await page.getByText("P26-0001 - Bridge proposal", { exact: true }).click();
    await page.getByText("ENG - Engineering", { exact: true }).waitFor();
    // Division hours are hidden (issue #219): no hours input, and the copy
    // takes the division only.
    assert.equal(await page.getByLabel("Hours", { exact: true }).count(), 0);
    assert.equal(await page.getByText("OLD - Retired", { exact: true }).count(), 0);
    const proposalRow = page
      .locator("span")
      .filter({ has: page.locator("label", { hasText: /^Proposal$/ }) });
    await proposalRow.getByRole("button", { name: "Clear", exact: true }).click();
    await page.getByText("ENG - Engineering", { exact: true }).waitFor();
    await page.getByLabel("Proposal", { exact: true }).fill("P26");
    await page.getByText("P26-0001 - Bridge proposal", { exact: true }).click();
    assert.equal(proposalDetails, 1);
    await page.getByRole("button", { name: "Save request", exact: true }).click();
    await page.waitForFunction(
      () => document.querySelector("button[type=submit]")?.textContent.trim() === "Save request",
    );
    assert.equal(saves.at(-1).request.proposal, "prop1");
    assert.deepEqual(saves.at(-1).allocations, [{ division: "div1" }]);
    // Help shares a row, at its far right: the tabs, or the search bar with no tabs.
    await page.setViewportSize({ width: 1000, height: 900 });
    const sameRow = async (first, second) => {
      const [a, b] = [await first.boundingBox(), await second.boundingBox()];
      assert.ok(a.y < b.y + b.height && b.y < a.y + a.height, "help has its own row");
      assert.ok(a.x > b.x, "help is not to the right");
    };
    const listHelp = page.getByRole("button", { name: /^Help/ });
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?list`);
    await listHelp.waitFor();
    await sameRow(listHelp, page.getByRole("link", { name: "All", exact: true }));
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?list&solo`);
    await listHelp.waitFor();
    await sameRow(listHelp, page.getByRole("searchbox"));
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?values`);
    const review = page.getByRole("button", { name: "Approve", exact: true });
    const historyButton = page.getByRole("button", { name: "Value history", exact: true });
    const deleteLatest = page.getByRole("button", { name: "Delete latest approval", exact: true });
    const currentPdf = page.getByRole("button", {
      name: "Open the authorization PDF for this value",
      exact: true,
    });
    // A PDF opens in a new tab, which then loads the fetched file. Chrome shows
    // it there; the headless shell, which has no PDF viewer, saves it instead.
    // The file stays loadable, so a reload of the tab works.
    const opensPdf = async (button) => {
      const [tab, request] = await Promise.all([
        page.waitForEvent("popup"),
        page.context().waitForEvent("request", (request) => request.url().startsWith("blob:")),
        button.click(),
      ]);
      assert.equal(request.frame().page(), tab);
      assert.equal(
        await page.evaluate((url) => fetch(url).then((response) => response.text()), request.url()),
        "%PDF-1.4\n%%EOF",
      );
      await tab.close();
    };
    await review.waitFor();
    assert.equal(await currentPdf.count(), 1);
    // A PDF that cannot load closes its tab, and the error shows on the job page.
    pdfFails = true;
    const [failedTab] = await Promise.all([page.waitForEvent("popup"), currentPdf.click()]);
    await failedTab.waitForEvent("close");
    const pdfError = page.getByRole("alert").filter({ hasText: "Cannot load this PDF." });
    // The pending change's status line shows the same error.
    await pdfError.first().waitFor();
    pdfFails = false;
    await opensPdf(currentPdf);
    assert.equal(await pdfError.count(), 0);
    assert.deepEqual(pdfRequests, ["initial", "initial"]);
    assert.match(await page.locator("#app").innerText(), /Project Value:\s*\$120,000/);
    assert.match(
      await page.locator("#app").innerText(),
      /Value change to \$150,000 pending\s*Awaiting/,
    );
    assert.equal(
      await page.getByRole("button", { name: "Delete pending change", exact: true }).count(),
      1,
    );
    // While a change is pending, history offers no approval to undo.
    await historyButton.click();
    await page.getByRole("dialog", { name: "Value history" }).waitFor();
    assert.equal(await deleteLatest.count(), 0);
    await page.keyboard.press("Escape");
    await review.click();
    const approve = page.getByRole("button", { name: "Approve value", exact: true });
    assert.equal(await approve.isDisabled(), true);
    await page.getByLabel("I reviewed this PDF and its full proposed value.").check();
    await approve.click();
    await approve.waitFor({ state: "hidden" });
    assert.equal(valueActions.length, 1);
    assert.equal(valueActions[0].version, 4);
    assert.equal(valueActions[0].document_hash, "hash123");
    // Only the newest approval can be undone; the initial approval has no delete action.
    await historyButton.click();
    const historyRows = page.getByRole("dialog", { name: "Value history" }).locator("li");
    assert.deepEqual(
      (await historyRows.allInnerTexts()).map((text) => text.replace(/\s+/g, " ").trim()),
      ["$150,000 Tier Two · 2026-10-14", "$120,000 Tier Two · 2026-09-01"],
    );
    // Each history row opens its own approval's PDF.
    pdfRequests.length = 0;
    await opensPdf(historyRows.nth(1).getByRole("button", { name: "$120,000", exact: true }));
    await opensPdf(historyRows.nth(0).getByRole("button", { name: "$150,000", exact: true }));
    assert.deepEqual(pdfRequests, ["initial", "pending"]);
    assert.equal(await deleteLatest.count(), 1);
    await deleteLatest.click();
    await page.getByRole("heading", { name: "Delete latest approval?", exact: true }).waitFor();
    assert.match(
      await page.getByRole("dialog", { name: "Delete latest approval?", exact: true }).innerText(),
      /The project value returns to \$120,000\. This cannot be undone\./,
    );
    await page.getByRole("button", { name: "Cancel", exact: true }).click();
    // A viewer who sees only an earlier approval gets its history, but not as
    // the PDF for the current value.
    attachmentItems = [{ ...attachmentItems[0], current: false }];
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?values`);
    await historyButton.waitFor();
    assert.equal(await currentPdf.count(), 0);
    attachmentItems = [];
    // The form takes only the value, approver, and PDF. Project details missing
    // for approval are named, with a link to the job editor, before saving.
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?values&legacy&incomplete`);
    await page.getByRole("button", { name: "Propose new value", exact: true }).click();
    await page
      .getByRole("alert")
      .filter({ hasText: "Approval needs a location on this project." })
      .waitFor();
    assert.equal(
      await page.getByRole("link", { name: "Edit the project", exact: true }).getAttribute("href"),
      "/jobs/job1/edit",
    );
    assert.equal(
      await page.getByRole("button", { name: "Save proposed value", exact: true }).isDisabled(),
      true,
    );
    assert.equal(await page.getByText("Project and billing details").count(), 0);
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?values&legacy`);
    await page.getByRole("button", { name: "Propose new value", exact: true }).click();
    await page.getByLabel("Proposed project value (CAD, before tax)").fill("500");
    await page.getByLabel("Selected approver", { exact: true }).selectOption("reviewer");
    await page.getByLabel("Authorization PDF", { exact: true }).setInputFiles({
      name: "authorization.pdf",
      mimeType: "application/pdf",
      buffer: Buffer.from("%PDF-1.4\nTest document\n%%EOF"),
    });
    await page.getByRole("button", { name: "Save proposed value", exact: true }).click();
    await page
      .getByRole("button", { name: "Save proposed value", exact: true })
      .waitFor({ state: "hidden" });
    assert.equal(valueSaves.length, 1);
    const part = (name) =>
      valueSaves[0].match(new RegExp(`name="${name}"\\r\\n\\r\\n([^\\r]+)`))?.[1];
    assert.equal(part("job"), "job1");
    assert.equal(part("project_value"), "500");
    assert.equal(part("assigned_approver"), "reviewer");
    for (const removed of ["job_updates", "job_updated", "job_review_token", "allocations"])
      assert.equal(part(removed), undefined, `${removed} is no longer sent`);
    assert.match(await page.locator("#app").innerText(), /Project Value:\s*\$0/);
    // Only a refusal that names project fields links to the job editor.
    attachmentItems = [];
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?values&legacy`);
    await page.getByRole("button", { name: "Propose new value", exact: true }).click();
    await page.getByLabel("Proposed project value (CAD, before tax)").fill("500");
    await page.getByLabel("Selected approver", { exact: true }).selectOption("reviewer");
    await page.getByLabel("Authorization PDF", { exact: true }).setInputFiles({
      name: "authorization.pdf",
      mimeType: "application/pdf",
      buffer: Buffer.from("%PDF-1.4\nTest document\n%%EOF"),
    });
    valueSaveError = { message: "This PDF already belongs to a project request or job approval." };
    await page.getByRole("button", { name: "Save proposed value", exact: true }).click();
    await page.getByRole("alert").filter({ hasText: "This PDF already belongs" }).waitFor();
    assert.equal(
      await page.getByRole("link", { name: "Edit the project", exact: true }).count(),
      0,
    );
    valueSaveError = {
      message: "branch is required",
      data: { branch: { code: "required", message: "branch is required" } },
    };
    await page.getByRole("button", { name: "Save proposed value", exact: true }).click();
    await page.getByRole("alert").filter({ hasText: "branch: branch is required" }).waitFor();
    assert.equal(
      await page.getByRole("link", { name: "Edit the project", exact: true }).count(),
      1,
    );
    valueSaveError = null;
    // A rejected change saved again without a correction says why it stays rejected.
    attachmentItems = [
      {
        id: "rejected",
        job: "job1",
        status: "Rejected",
        project_value: 500,
        assigned_approver: "reviewer",
        rejection_reason: "Wrong scope.",
        version: 2,
        document_hash: "hash789",
      },
    ];
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?values&legacy`);
    await page.getByRole("button", { name: "Correct value change", exact: true }).click();
    await page.getByLabel("Selected approver", { exact: true }).selectOption("reviewer");
    await page.getByRole("button", { name: "Save proposed value", exact: true }).click();
    await page
      .getByRole("alert")
      .filter({ hasText: "Nothing has changed since this value change was rejected" })
      .waitFor();
    assert.equal(
      await page.getByRole("link", { name: "Edit the project", exact: true }).count(),
      1,
    );
    // Find by rates has no button to propose. The choice of Propose new rates
    // carries the rates entered, and the line under the results says so.
    const carryHint =
      "Need new rates? Choose Propose new rates above. The rates you entered come with you.";
    const rateChoice = (name) =>
      page
        .getByRole("radiogroup", { name: "Rates", exact: true })
        .getByRole("radio", { name, exact: true });
    const roleRow = (name) => page.locator("tbody tr").filter({ hasText: name });
    const proposeButton = page.getByRole("button", { name: /with these rates/ });
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?editor&profiles`);
    await page.getByRole("button", { name: "Save request", exact: true }).waitFor();
    // Nothing entered: the switch changes nothing, and no sheet is chosen yet.
    await rateChoice("Find by rates").click();
    await page.getByLabel("Rate for Principal", { exact: true }).waitFor();
    await rateChoice("Propose new rates").click();
    await page.getByLabel("Start from", { exact: true }).waitFor();
    assert.equal(await page.getByLabel("Start from", { exact: true }).inputValue(), "");
    assert.equal(await page.locator("tbody tr").count(), 0);
    // No match: the callout says it in the same words, with no button.
    await rateChoice("Find by rates").click();
    await page.getByLabel("Rate for Principal", { exact: true }).fill("9999");
    const noMatch = page.getByText("No active sheet has these rates.").last();
    await noMatch.waitFor();
    assert.equal(await page.getByText(carryHint, { exact: true }).count(), 1);
    assert.equal(await proposeButton.count(), 0);
    // A match: the same line under the list, with no button.
    await page.getByLabel("Rate for Principal", { exact: true }).fill("4321");
    await page.getByRole("button", { name: "Use", exact: true }).waitFor();
    assert.equal(await page.getByText(carryHint, { exact: true }).count(), 1);
    assert.equal(await proposeButton.count(), 0);
    // A save while Find by rates is open is refused, and says what to do.
    await page.getByRole("button", { name: "Save request", exact: true }).click();
    await page
      .getByRole("alert")
      .filter({
        hasText:
          "Not saved. Find by rates only searches. Select Use on a sheet, or choose Propose new rates.",
      })
      .waitFor();
    // A rate with an error stays behind; the good one is carried.
    await page.getByLabel("Rate for Administration Staff", { exact: true }).fill("111.5");
    await page.getByText("Rate must be a whole number.").waitFor();
    await rateChoice("Propose new rates").click();
    await page.getByLabel("Start from", { exact: true }).selectOption("rate1");
    await page.getByLabel("Rate for Principal", { exact: true }).waitFor();
    assert.equal(await page.getByLabel("Rate for Principal", { exact: true }).inputValue(), "4321");
    // No overtime rate was entered, so the starting sheet's stays.
    assert.equal(
      await page.getByLabel("Overtime rate for Principal", { exact: true }).inputValue(),
      "325",
    );
    assert.equal(await roleRow("Principal").getByText("Changed", { exact: true }).count(), 1);
    assert.equal(
      await page.getByLabel("Rate for Administration Staff", { exact: true }).inputValue(),
      "90",
    );
    assert.equal(
      await roleRow("Administration Staff").getByText("Changed", { exact: true }).count(),
      0,
    );
    // An edit in the proposal survives a visit to Find by rates that changes
    // no rate, also by way of Choose a sheet.
    await page.getByLabel("Rate for Principal", { exact: true }).fill("4400");
    await rateChoice("Find by rates").click();
    await page.getByLabel("Rate for Principal", { exact: true }).waitFor();
    assert.equal(await page.getByLabel("Rate for Principal", { exact: true }).inputValue(), "4321");
    await rateChoice("Choose a sheet").click();
    await rateChoice("Propose new rates").click();
    await page.getByLabel("Start from", { exact: true }).waitFor();
    assert.equal(await page.getByLabel("Rate for Principal", { exact: true }).inputValue(), "4400");
    // A rate corrected in Find by rates is carried into the proposal at once.
    await rateChoice("Find by rates").click();
    await page.getByLabel("Rate for Administration Staff", { exact: true }).fill("111");
    await rateChoice("Propose new rates").click();
    await page.getByLabel("Start from", { exact: true }).waitFor();
    assert.equal(
      await page.getByLabel("Rate for Administration Staff", { exact: true }).inputValue(),
      "111",
    );
    assert.equal(
      await roleRow("Administration Staff").getByText("Changed", { exact: true }).count(),
      1,
    );
    assert.equal(await page.getByLabel("Rate for Principal", { exact: true }).inputValue(), "4400");
    assert.ok(findSearches.length > 0);
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?billing`);
    await page.getByRole("button", { name: "Same as project contact", exact: true }).click();
    assert.equal(
      await page.getByLabel("Send invoices to", { exact: true }).inputValue(),
      "contact1",
    );
    await page.getByRole("button", { name: "Save invoicing profile", exact: true }).click();
    await page
      .getByRole("button", { name: "Save invoicing profile", exact: true })
      .waitFor({ state: "hidden" });
    assert.deepEqual(profileSaves[0], {
      name: "",
      billing_name: "",
      client: "client1",
      contact: "contact1",
      fax: "",
      invoicing_instructions: "",
    });
    // The edit page: Cancel and a save both go back to the request's page. Only
    // Cancel with unsaved changes asks first; a save never does.
    const dialogs = [];
    page.on("dialog", (dialog) => {
      dialogs.push(dialog.message());
      dialog.dismiss();
    });
    await page.goto(`${origin}/tests/fixtures/projectRequests.html?edit-page&profiles`);
    await page.getByRole("heading", { name: "Edit Project Request", exact: true }).waitFor();
    await page.evaluate(() => {
      history.replaceState({}, "", "/job-requests/request12345678/edit");
      window.navigationGuards = true;
    });
    const cancel = page.getByRole("button", { name: "Cancel", exact: true });
    await cancel.click();
    await page.waitForFunction(() => !!window.lastNavigation || !!window.cancelledNavigation);
    assert.equal(await page.evaluate(() => window.lastNavigation), "/job-requests/request12345678");
    assert.deepEqual(dialogs, []);
    await page.evaluate(() => (window.lastNavigation = undefined));
    await page.getByLabel("Description", { exact: true }).fill("Inspect the bridge again.");
    await cancel.click();
    await page.waitForFunction(() => !!window.cancelledNavigation);
    assert.deepEqual(dialogs, ["Discard unsaved request changes?"]);
    assert.equal(await page.evaluate(() => window.lastNavigation), undefined);
    const savesBefore = saves.length;
    await page.getByRole("button", { name: "Save request", exact: true }).click();
    await page.waitForFunction(() => !!window.lastNavigation);
    assert.equal(saves.length, savesBefore + 1);
    assert.equal(saves.at(-1).request.description, "Inspect the bridge again.");
    assert.equal(saves.at(-1).version, 3);
    assert.equal(await page.evaluate(() => window.lastNavigation), "/job-requests/request12345678");
    assert.equal(dialogs.length, 1, "a save does not ask to discard changes");
    assert.deepEqual(errors, []);
  },
  {
    services: {
      // With window.navigationGuards set, goto runs the beforeNavigate callbacks
      // first and stops when one cancels, as SvelteKit does.
      "$app/navigation":
        "const guards = []; export const goto = async (url) => { if (window.navigationGuards) { let cancelled = false; for (const guard of guards) guard({ cancel: () => { cancelled = true; } }); if (cancelled) { window.cancelledNavigation = url; return; } } window.lastNavigation = url; }; export const beforeNavigate = (guard) => { guards.push(guard); }; export const invalidateAll = async () => {}; export const replaceState = (url, state) => history.replaceState(state, '', url);",
    },
  },
);
console.log("Project request browser checks passed.");
