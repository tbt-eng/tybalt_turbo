<script lang="ts">
  import {
    dateInputMaxMonthsAhead,
    fetchClientContacts,
    formatJobLabel,
    formatContactName,
    invoicingProfileLabel,
  } from "$lib/utilities";
  import { globalStore } from "$lib/stores/global";
  import InvoicingProfileEmptyState from "./clients/InvoicingProfileEmptyState.svelte";
  import {
    clearClientWorkflowDraft,
    keepClientWorkflowDraft,
    readClientWorkflowDraft,
    type ClientWorkflowTarget,
  } from "$lib/clientWorkflowNavigation";
  import { pb } from "$lib/pocketbase";
  import DsTextInput from "$lib/components/DSTextInput.svelte";
  import DsDateInput from "$lib/components/DSDateInput.svelte";
  import DsSelector from "$lib/components/DSSelector.svelte";
  import DsAutoComplete from "$lib/components/DSAutoComplete.svelte";
  import { goto, replaceState } from "$app/navigation";
  import type { JobsPageData } from "$lib/svelte-types";
  import DsActionButton from "./DSActionButton.svelte";
  import DSChipPicker from "./DSChipPicker.svelte";
  import ChangeClientPopover from "./jobs/ChangeClientPopover.svelte";
  import DSLocationPicker from "./DSLocationPicker.svelte";
  import DSHelp from "./DSHelp.svelte";
  import DSPicker from "./DSPicker.svelte";
  import DSPopover from "./DSPopover.svelte";
  import ClientCreatePopover from "./clients/ClientCreatePopover.svelte";
  import DSCallout from "./DSCallout.svelte";
  import DsLabel from "./DsLabel.svelte";
  import DSRequiredLegend from "./DSRequiredLegend.svelte";
  import DSRequiredMark from "./DSRequiredMark.svelte";
  import Icon from "@iconify/svelte";
  import { profiles } from "$lib/stores/profiles";
  import { clients } from "$lib/stores/clients";
  import { jobs } from "$lib/stores/jobs";
  import { branches as branchesStore } from "$lib/stores/branches";
  import { divisions } from "$lib/stores/divisions";
  import { rateSheets } from "$lib/stores/rateSheets";
  import { rateSheetSearchPlaceholder } from "$lib/rateSheetLabel";
  import RateSheetOption from "./rateSheets/RateSheetOption.svelte";
  import { jobsEditingEnabled, jobRequestsEnabled } from "$lib/stores/appConfig";
  import DsEditingDisabledBanner from "./DsEditingDisabledBanner.svelte";
  import DsCheck from "$lib/components/DsCheck.svelte";
  import { onMount, untrack } from "svelte";
  import type {
    ClientContactsResponse,
    ClientInvoicingInformationResponse,
    JobsRecord,
  } from "$lib/pocketbase-types";
  import type { JobApiResponse } from "$lib/stores/jobs";
  import { JobsStatusOptions } from "$lib/pocketbase-types";
  import { clientLabel } from "$lib/clientWorkspace";
  let { data }: { data: JobsPageData } = $props();

  // initialize the stores, noop if already initialized
  clients.init();
  profiles.init();
  jobs.init();
  branchesStore.init();
  divisions.init();
  rateSheets.init();

  type BackendFieldError = { message: string; code?: string; data?: Record<string, string> };
  type BackendErrorPayload = {
    error?: string;
    message?: string;
    data?: Record<string, BackendFieldError>;
  };

  const hasJobClaim = $derived($globalStore.claims.includes("job"));
  // Managers and alternate managers without the job claim can change divisions only.
  const managerAllocationsOnly = $derived(
    !hasJobClaim &&
      data.editing &&
      data.id !== null &&
      !!pb.authStore.record?.id &&
      (data.item.manager === pb.authStore.record.id ||
        data.item.alternate_manager === pb.authStore.record.id),
  );

  let errors = $state({} as Record<string, { message: string }>);
  const restored = untrack(() =>
    readClientWorkflowDraft<{
      item: JobsRecord;
      categories: JobsPageData["categories"];
      newCategories: string[];
      categoriesToDelete: string[];
      allocations: { division: string }[];
      newCategory: string;
      allocationsLoaded: boolean;
      loadedDivisions?: string[];
      loadedJob: string;
      selectedProfile?: string;
    }>(`job:${data.id || "new"}`, pb.authStore.record?.id || ""),
  );
  // Allow extra field `location` introduced by migration to be present on item
  let item = $state(
    untrack(() => restored?.item || data.item) as
      JobsRecord | (JobsRecord & Record<string, unknown>),
  );
  let categories = $state(untrack(() => restored?.categories || data.categories));
  const dateInputMax = dateInputMaxMonthsAhead(15);
  let client_contacts = $state([] as ClientContactsResponse[]);
  let clientContactsRequestId = 0;

  let invoicingProfiles = $state<ClientInvoicingInformationResponse[]>([]);
  let invoicingProfilesLoading = $state(false);
  let invoicingProfilesError = $state(false);
  let invoicingProfilesRequestId = 0;
  let profileClient = untrack(() => item.client);

  function loadInvoicingProfiles(client: string) {
    const requestId = ++invoicingProfilesRequestId;
    invoicingProfiles = [];
    invoicingProfilesLoading = !!client;
    invoicingProfilesError = false;
    if (!client) return;
    pb.collection("client_invoicing_information")
      .getFullList({ filter: pb.filter("client={:client}", { client }), requestKey: null })
      .then((rows) => {
        if (requestId !== invoicingProfilesRequestId) return;
        invoicingProfiles = rows;
        invoicingProfilesLoading = false;
        if (
          item.invoicing_information &&
          !rows.some((row) => row.id === item.invoicing_information)
        )
          item.invoicing_information = "";
      })
      .catch(() => {
        if (requestId !== invoicingProfilesRequestId) return;
        invoicingProfilesLoading = false;
        invoicingProfilesError = true;
      });
  }

  // A profile belongs to one client, so changing the client clears the selection.
  $effect(() => {
    const client = item.client;
    untrack(() => {
      if (client !== profileClient) item.invoicing_information = "";
      profileClient = client;
      loadInvoicingProfiles(client);
    });
  });

  // Default status will be set reactively based on job type
  // For now, initialize to empty and let the $effect handle it
  const initialStatus = item.status;
  if (item.fn_agreement === undefined) {
    item.fn_agreement = false;
  }
  item.description = item.description ?? "";
  item.client = item.client ?? "";
  item.contact = item.contact ?? "";
  item.invoicing_information = item.invoicing_information ?? "";
  item.alternate_manager = item.alternate_manager ?? "";
  item.proposal = item.proposal ?? "";
  item.job_owner = item.job_owner ?? "";
  item.branch = item.branch ?? "";
  item.outstanding_balance = item.outstanding_balance ?? 0;
  item.outstanding_balance_date = item.outstanding_balance_date ?? "";
  item.authorizing_document = item.authorizing_document ?? "";
  item.client_po = item.client_po ?? "";
  item.client_reference_number = item.client_reference_number ?? "";
  item.proposal_value = item.proposal_value ?? 0;
  item.time_and_materials = item.time_and_materials ?? false;
  (item as Record<string, unknown>).rate_sheet = (item as Record<string, unknown>).rate_sheet ?? "";
  // Once set, a project's rate sheet changes only through its rate sheet
  // history on the job's details page. A project with none can be given one here.
  const rateSheetLocked = untrack(
    () => data.editing && !!(item as Record<string, unknown>).rate_sheet,
  );
  // The job fields as loaded, after the defaults above. A save that leaves them
  // unchanged sends only allocations, which an older project can save without a
  // profile. A draft kept during client maintenance carries the original value.
  let loadedJob = untrack(() => restored?.loadedJob ?? JSON.stringify($state.snapshot(item)));
  // A profile created, copied, or reused during client maintenance is selected in
  // the restored draft but not yet saved with the job.
  const returnedProfile = restored?.selectedProfile ?? "";

  let newCategory = $state(untrack(() => restored?.newCategory || ""));

  // Comment modal state for No Bid / Cancelled status changes
  let showStatusCommentModal = $state(false);
  let pendingStatus = $state<JobsStatusOptions | null>(null);
  let statusComment = $state("");
  let statusCommentError = $state<string | null>(null);
  let statusCommentSubmitting = $state(false);
  let statusCommentConfirming = $state(false);
  let previousStatus = $state<JobsStatusOptions | undefined>(item.status);
  let newCategories = $state(untrack(() => restored?.newCategories || ([] as string[])));
  let categoriesToDelete = $state(untrack(() => restored?.categoriesToDelete || ([] as string[])));

  // Divisions editor state. Turbo no longer shows or sends division hours
  // (issue #219); the server keeps the stored hours of a division that stays.
  type AllocationRow = { division: string };
  let allocationsLoaded = $state(restored?.allocationsLoaded ?? false);
  let allocations = $state(untrack(() => restored?.allocations || ([] as AllocationRow[])));
  // The divisions the job had when this form last read them. A save sends them,
  // and the server refuses to replace a list that has changed since.
  let loadedDivisions = $state<string[] | null>(
    untrack(() => (restored?.allocationsLoaded ? (restored.loadedDivisions ?? null) : null)),
  );

  // Add Client popover state
  let showAddClientPopover = $state(false);
  // The field that takes the new client: the client or the job owner.
  let newClientField = $state<"client" | "job_owner">("client");

  const alternateManagerErrorMessage = "Alternate manager must be different from manager.";

  // Determine if this is a proposal based on number prefix or proposal dates
  const isProposal = $derived.by(() => {
    // If number starts with P, it's a proposal
    if (item.number?.startsWith("P")) return true;
    // For new jobs, check if proposal dates are set but no project award date
    const projectAwardDate = item.project_award_date ?? "";
    const proposalOpeningDate = item.proposal_opening_date ?? "";
    const proposalSubmissionDueDate = item.proposal_submission_due_date ?? "";
    if (
      projectAwardDate === "" &&
      (proposalOpeningDate !== "" || proposalSubmissionDueDate !== "")
    ) {
      return true;
    }
    return false;
  });

  // A saved project keeps its client. Change Client moves a top-level project,
  // with its subjobs, and saves at once; the rest of the form is unaffected.
  let showChangeClient = $state(false);
  const canChangeClient = $derived(
    data.editing &&
      Boolean(data.id) &&
      !isProposal &&
      !(item as any).parent &&
      Boolean(item.client) &&
      hasJobClaim,
  );
  const changeClientJob = $derived({
    id: data.id ?? "",
    number: item.number ?? "",
    client: $clients.items.find((row) => row.id === item.client) ?? { id: item.client },
  });

  // Take the saved selections into the form, and into the copy of the job as
  // loaded, so they do not count as unsaved edits. The profile client is set
  // first so the client change does not clear the new profile.
  function clientChanged(selection: {
    client: string;
    contact: string;
    invoicing_information: string;
  }) {
    profileClient = selection.client;
    item.client = selection.client;
    item.contact = selection.contact;
    item.invoicing_information = selection.invoicing_information;
    const loaded = JSON.parse(loadedJob);
    Object.assign(loaded, selection);
    loadedJob = JSON.stringify(loaded);
    for (const field of ["client", "contact", "invoicing_information"]) clearFieldError(field);
  }

  // Check if this is a cancelled proposal (terminal state - no edits allowed)
  const isCancelledProposal = $derived(isProposal && item.status === JobsStatusOptions.Cancelled);

  // Status options filtered by job type
  // New proposals can only be "In Progress" or "Submitted" (no ID yet for comment-requiring statuses)
  const newProposalStatuses = [JobsStatusOptions["In Progress"], JobsStatusOptions.Submitted];
  const existingProposalStatuses = [
    JobsStatusOptions["In Progress"],
    JobsStatusOptions.Submitted,
    JobsStatusOptions.Awarded,
    JobsStatusOptions["Not Awarded"],
    JobsStatusOptions.Cancelled,
    JobsStatusOptions["No Bid"],
  ];
  const projectStatuses = [
    JobsStatusOptions.Active,
    JobsStatusOptions.Closed,
    JobsStatusOptions.Cancelled,
  ];

  const isNewJob = $derived(data.id === null);
  // The server wants a value, or time and materials, for these proposal
  // statuses.
  const proposalValueRequired = $derived(
    !item.time_and_materials &&
      (item.status === JobsStatusOptions.Submitted ||
        item.status === JobsStatusOptions.Awarded ||
        item.status === JobsStatusOptions["Not Awarded"]),
  );
  // An Active or Closed project needs a value. The field is locked on an
  // existing project, whose value changes only from job details.
  const projectValueRequired = $derived.by(
    () =>
      !data.editing &&
      isProject &&
      (item.status === JobsStatusOptions.Active || item.status === JobsStatusOptions.Closed),
  );

  // While project requests are on, a new project starts as a request. The
  // nav's one plus button lands here, so this page offers each person what
  // they may start: a proposal (job claim), a request from an existing
  // proposal, or a request without one (time claim).
  const canRequestProject = $derived($globalStore.claims.includes("time"));
  const canCreateProposal = $derived(hasJobClaim && $jobsEditingEnabled);
  const projectRequestHref = $derived(
    (item as any).parent
      ? `/job-requests/new?parent=${(item as any).parent}`
      : item.proposal
        ? `/job-requests/new?proposal=${item.proposal}`
        : "/job-requests/new",
  );
  function startProposal() {
    item.project_award_date = "";
    item.proposal_opening_date = new Date().toLocaleDateString("en-CA");
  }

  const statusOptionsList = $derived.by(() => {
    let statuses: JobsStatusOptions[];
    if (isProposal) {
      statuses = isNewJob ? newProposalStatuses : existingProposalStatuses;
    } else {
      statuses = projectStatuses;
    }
    return statuses.map((status) => ({ id: status, name: status }));
  });

  // Filter functions for autocomplete - applied to search results, not indices.
  // The rate sheet filter picks the sheets that the rate sheet picker offers.
  const proposalFilter = (job: JobApiResponse) => job.number?.startsWith("P") ?? false;
  const activeRateSheetFilter = (sheet: { active: boolean }) => sheet.active;

  // Hide proposal dates when:
  // 1. Creating a project from the dedicated route (loader sets _prefilled_from_proposal)
  // 2. Project award date has a value (job is a project)
  const hideProposalDates = $derived.by(
    () =>
      Boolean((item as unknown as Record<string, unknown>)._prefilled_from_proposal) ||
      Boolean(item.project_award_date),
  );

  // A new job with no date yet can still become a project or a proposal, so
  // the fields that only a project needs are marked once it is a project.
  const isProject = $derived(!isProposal && (data.editing || hideProposalDates));

  // Hide project award date when either proposal date has a value (job is a proposal)
  const hideProjectDate = $derived.by(
    () => Boolean(item.proposal_opening_date) || Boolean(item.proposal_submission_due_date),
  );

  function setFieldError(fieldName: string, message: string) {
    if (errors[fieldName]?.message === message) {
      return;
    }
    errors = {
      ...errors,
      [fieldName]: { message },
    };
  }

  function clearFieldError(fieldName: string) {
    if (errors[fieldName] === undefined) return;
    const nextErrors = { ...errors };
    delete nextErrors[fieldName];
    errors = nextErrors;
  }

  function backendErrorPayload(error: unknown): BackendErrorPayload | undefined {
    const candidate = error as { data?: BackendErrorPayload; response?: BackendErrorPayload };
    return candidate?.response ?? candidate?.data;
  }

  function fieldErrorsWithGlobal(payload?: BackendErrorPayload) {
    const backendErrors = payload?.data;
    if (backendErrors && Object.keys(backendErrors).length > 0) {
      if (backendErrors.global) return backendErrors;
      return {
        ...backendErrors,
        global: {
          message:
            payload?.message ?? payload?.error ?? "Save failed. Please fix the highlighted fields.",
        },
      };
    }
    const backendMessage = payload?.message ?? payload?.error;
    return backendMessage ? { global: { message: backendMessage } } : {};
  }

  function jobPayloadForSave(job: JobsRecord | (JobsRecord & Record<string, unknown>)) {
    const payload = { ...(job as Record<string, unknown>) };
    // Changes to an existing project's value require approval from job details.
    if (data.editing && !isProposal) delete payload.project_value;
    return payload;
  }

  function addDivision(id: string) {
    if (allocations.some((row) => row.division === id)) return;
    // A draft from an older page may hold a blank row; drop it.
    allocations = [...allocations.filter((row) => row.division !== ""), { division: id }];
    clearFieldError("allocations");
  }
  function removeDivision(id: string) {
    allocations = allocations.filter((row) => row.division !== id);
  }

  // Reads the job's divisions from the server. The first read fills the form.
  // A later read, or a read into a restored draft, keeps the user's own
  // additions and removals and takes everything else from the server, so a
  // division that someone else added in the meantime stays on the job. A
  // draft that does not say what it loaded takes the server's list. It returns
  // what others changed since the last read, as a sentence for the user, or ""
  // on a first read.
  async function loadDivisions(): Promise<string> {
    const list = await pb
      .collection("job_time_allocations")
      .getFullList<{ id: string; job: string; division: string }>({
        filter: `job="${(data as JobsPageData).id}"`,
        requestKey: null,
      });
    const stored = list.map((r) => r.division);
    let changes = "";
    if (loadedDivisions === null) {
      allocations = stored.map((division) => ({ division }));
    } else {
      const base = loadedDivisions;
      changes = [
        divisionChange(
          stored.filter((id) => !base.includes(id)),
          "added to",
          true,
        ),
        divisionChange(
          base.filter((id) => !stored.includes(id)),
          "removed from",
          false,
        ),
      ]
        .filter((sentence) => sentence !== "")
        .join(" ");
      const chosen = allocations.map((row) => row.division).filter((id) => id !== "");
      const removed = base.filter((id) => !chosen.includes(id));
      const added = chosen.filter((id) => !base.includes(id) && !stored.includes(id));
      allocations = [...stored.filter((id) => !removed.includes(id)), ...added].map((division) => ({
        division,
      }));
    }
    loadedDivisions = stored;
    allocationsLoaded = true;
    return changes;
  }

  // "Division E was added to this job after you opened it. It is now in the list."
  function divisionChange(ids: string[], verb: string, nowListed: boolean): string {
    if (ids.length === 0) return "";
    const codes = ids
      .map((id) => $divisions.items.find((d) => d.id === id)?.code ?? "")
      .filter((code) => code !== "")
      .sort((a, b) => a.localeCompare(b));
    const one = codes.length <= 1;
    const names =
      codes.length === 0
        ? "A division"
        : one
          ? `Division ${codes[0]}`
          : `Divisions ${codes.slice(0, -1).join(", ")} and ${codes.at(-1)}`;
    const sentence = `${names} ${one ? "was" : "were"} ${verb} this job after you opened it.`;
    if (!nowListed) return sentence;
    return `${sentence} ${one ? "It is" : "They are"} now in the list.`;
  }

  onMount(async () => {
    try {
      // Load allocations when editing
      if ((data as JobsPageData).editing && (data as JobsPageData).id) {
        await loadDivisions();

        // Check for stored validation errors from "Create referencing project" flow
        if (typeof sessionStorage !== "undefined") {
          const storageKey = `proposal_validation_errors_${(data as JobsPageData).id}`;
          const storedErrors = sessionStorage.getItem(storageKey);
          if (storedErrors) {
            try {
              const parsedErrors = JSON.parse(storedErrors);
              // Convert from { field: { code, message } } to { field: { message } }
              const formattedErrors: Record<string, { message: string }> = {};
              for (const [field, error] of Object.entries(parsedErrors)) {
                if (error && typeof error === "object" && "message" in error) {
                  formattedErrors[field] = { message: (error as { message: string }).message };
                }
              }
              errors = formattedErrors;
            } catch (e) {
              console.error("Failed to parse stored validation errors", e);
            }
            // Clear the stored errors after reading
            sessionStorage.removeItem(storageKey);
          }
        }
      }
    } catch (error) {
      console.error("Failed to load job form data", error);
    }
  });

  // After returning from client maintenance, show the newly selected profile.
  onMount(() => {
    if (returnedProfile)
      document.getElementById("invoicing-profile-field")?.scrollIntoView({ block: "center" });
  });

  // Watch for changes to the client and fetch contacts accordingly
  // When the client changes, fetch its contacts. The requestId guard ensures that
  // only the latest fetch updates the state, so rapid client switches don't apply
  // stale contact lists.
  $effect(() => {
    const clientId = item.client;
    const requestId = ++clientContactsRequestId;

    if (!clientId) {
      client_contacts = [];
      if (item.contact) {
        item.contact = "";
      }
      return;
    }

    fetchClientContacts(clientId)
      .then((contacts) => {
        if (requestId !== clientContactsRequestId) return;
        client_contacts = contacts;
        const hasSelectedContact = contacts.some((contact) => contact.id === item.contact);
        if (!hasSelectedContact) {
          item.contact = "";
        }
      })
      .catch((error) => {
        console.error("Failed to load client contacts", error);
        if (requestId !== clientContactsRequestId) return;
        client_contacts = [];
        if (item.contact) {
          item.contact = "";
        }
      });
  });

  $effect(() => {
    if (!item.manager || !item.alternate_manager) {
      if (errors.alternate_manager?.message === alternateManagerErrorMessage) {
        clearFieldError("alternate_manager");
      }
      return;
    }
    if (item.manager === item.alternate_manager) {
      setFieldError("alternate_manager", alternateManagerErrorMessage);
    } else if (errors.alternate_manager?.message === alternateManagerErrorMessage) {
      clearFieldError("alternate_manager");
    }
  });

  // Set default status based on job type, and correct status if it becomes invalid
  // when job type changes (e.g., entering proposal dates changes project to proposal)
  $effect(() => {
    const validStatuses = isProposal
      ? isNewJob
        ? newProposalStatuses
        : existingProposalStatuses
      : projectStatuses;
    const currentStatusIsValid =
      item.status && validStatuses.includes(item.status as JobsStatusOptions);

    if (!currentStatusIsValid) {
      // Status is missing or invalid for current job type - set appropriate default
      item.status = isProposal ? JobsStatusOptions["In Progress"] : JobsStatusOptions.Active;
    }
  });

  // Watch for status changes to No Bid or Cancelled for proposals - require comment first
  $effect(() => {
    const currentStatus = item.status;
    if (!isProposal) {
      previousStatus = currentStatus;
      return;
    }

    const requiresComment =
      currentStatus === JobsStatusOptions["No Bid"] ||
      currentStatus === JobsStatusOptions.Cancelled;

    // If status changed to one that requires a comment, show modal and revert
    if (requiresComment && currentStatus !== previousStatus && !showStatusCommentModal) {
      pendingStatus = currentStatus;
      // Revert to previous status until comment is added
      if (previousStatus !== undefined) {
        item.status = previousStatus;
      }
      showStatusCommentModal = true;
      statusComment = "";
      statusCommentError = null;
    } else if (!requiresComment) {
      previousStatus = currentStatus;
    }
  });

  function submitStatusComment() {
    if (!statusComment.trim()) {
      statusCommentError = "A comment is required";
      return;
    }
    if (!pendingStatus || !data.id) {
      statusCommentError = "Unable to set status - missing job data";
      return;
    }

    // Move to the confirmation step
    statusCommentError = null;
    statusCommentConfirming = true;
  }

  async function confirmStatusChange() {
    if (!pendingStatus || !data.id) return;

    statusCommentSubmitting = true;
    statusCommentError = null;

    try {
      // Atomically create the client note and update the status in one
      // backend transaction. This avoids orphaned notes and ensures the
      // status change is persisted immediately.
      await pb.send(`/api/jobs/${data.id}/set-status`, {
        method: "POST",
        body: { status: pendingStatus, comment: statusComment },
      });

      // Success - navigate to the job details page.
      goto(`/jobs/${data.id}/details`);
    } catch (error: any) {
      statusCommentError = error?.data?.message ?? "Failed to set status";
      statusCommentConfirming = false;
    } finally {
      statusCommentSubmitting = false;
    }
  }

  function cancelStatusChange() {
    showStatusCommentModal = false;
    statusCommentConfirming = false;
    pendingStatus = null;
    statusComment = "";
    statusCommentError = null;
  }

  async function save(event: Event) {
    event.preventDefault();

    errors = {};
    if (managerAllocationsOnly && !allocationsLoaded) {
      setFieldError("global", "Divisions have not loaded. Reload the page before saving.");
      return;
    }
    const allocationsOnly =
      managerAllocationsOnly ||
      (data.editing && JSON.stringify($state.snapshot(item)) === loadedJob);
    // The invoicing profile is optional. A chosen one must still be one of the
    // client's profiles, so wait for the list before saving it.
    if (
      !isProposal &&
      !allocationsOnly &&
      item.invoicing_information &&
      (invoicingProfilesLoading || invoicingProfilesError)
    ) {
      setFieldError(
        "invoicing_information",
        invoicingProfilesError
          ? "Could not load invoicing profiles. Try again."
          : "Invoicing profiles are still loading. Try again in a moment.",
      );
      return;
    }
    if (
      !allocationsOnly &&
      item.manager &&
      item.alternate_manager &&
      item.manager === item.alternate_manager
    ) {
      setFieldError("alternate_manager", alternateManagerErrorMessage);
      return;
    }
    if (allocations.length === 0) {
      setFieldError("allocations", "At least one division is required.");
      return;
    }

    try {
      let jobId = data.id;

      if (data.editing && jobId !== null) {
        await pb.send(`/api/jobs/${jobId}`, {
          method: "PUT",
          body: allocationsOnly
            ? { allocations, loaded_divisions: loadedDivisions }
            : { job: jobPayloadForSave(item), allocations, loaded_divisions: loadedDivisions },
        });
      } else {
        const resp = (await pb.send(`/api/jobs`, {
          method: "POST",
          body: { job: jobPayloadForSave(item), allocations },
        })) as { id: string };
        jobId = resp.id;
      }

      // Managers without the job claim open the editor from job details.
      if (managerAllocationsOnly) {
        clearClientWorkflowDraft();
        await goto(`/jobs/${jobId}/details`);
        return;
      }

      // Add new categories
      for (const categoryName of newCategories) {
        await pb.collection("categories").create(
          {
            job: jobId,
            name: categoryName.trim(),
          },
          { returnRecord: true },
        );
      }

      // Remove deleted categories
      for (const categoryId of categoriesToDelete) {
        await pb.collection("categories").delete(categoryId);
      }

      errors = {};
      clearClientWorkflowDraft();
      // Check if we should redirect to create project page after fixing proposal errors
      if (data.editing && data.id !== null) {
        const redirectKey = `redirect_to_create_project_${data.id}`;
        const shouldRedirectToCreateProject =
          typeof sessionStorage !== "undefined" && sessionStorage.getItem(redirectKey) === "true";

        if (shouldRedirectToCreateProject) {
          sessionStorage.removeItem(redirectKey);
          // Also remove any stored validation errors
          sessionStorage.removeItem(`proposal_validation_errors_${data.id}`);
          goto(`/jobs/add/from/${data.id}?setAwardToday=true`);
        } else {
          goto("/jobs/list");
        }
      } else {
        goto(`/jobs/${jobId}/details`);
      }
    } catch (error: unknown) {
      // Handle special case where backend requires setting proposal to Awarded first
      const pocket = backendErrorPayload(error);
      const hookErrors = pocket?.data;
      // Someone changed the job's divisions after this form read them. Read
      // them again, keeping this user's own changes, and ask for a second save.
      if (hookErrors?.allocations?.code === "divisions_changed") {
        try {
          const changes = await loadDivisions();
          setFieldError(
            "allocations",
            `${changes || "The divisions on this job changed after you opened it."} Save again.`,
          );
        } catch {
          setFieldError(
            "allocations",
            "The divisions on this job changed after you opened it. Reload the page before saving.",
          );
        }
        return;
      }
      const proposalErr = hookErrors?.proposal;
      const proposalId = proposalErr?.data?.proposal_id;
      if (proposalErr?.code === "proposal_not_awarded" && typeof proposalId === "string") {
        const proceed =
          typeof window !== "undefined" &&
          window.confirm(
            "The referenced proposal is not marked as Awarded. Set it to Awarded and continue?",
          );
        if (proceed) {
          // First, try to update the proposal to Awarded status
          try {
            await pb.collection("jobs").update(proposalId, { status: JobsStatusOptions.Awarded });
          } catch (proposalUpdateErr) {
            // Handle proposal update failure - show the actual error with link to edit proposal
            const proposalErrData = backendErrorPayload(proposalUpdateErr)?.data;

            // Build error message with details from backend
            let errorDetails = "";
            if (proposalErrData) {
              errorDetails = Object.values(proposalErrData)
                .map((v) => v.message)
                .join("; ");
            }

            // Set a special error on the proposal field that includes a link
            errors = {
              proposal: {
                message: `Cannot set proposal to Awarded: ${errorDetails || "validation failed"}. Please edit the proposal to fix these issues.`,
                // Store the proposal ID for the link
                proposalId: proposalId,
              } as { message: string; proposalId?: string },
            };
            return;
          }

          // Proposal was successfully updated to Awarded, now retry the job creation
          try {
            let retryJobId = (data as JobsPageData).id;
            if ((data as JobsPageData).editing && retryJobId !== null) {
              await pb.send(`/api/jobs/${retryJobId}`, {
                method: "PUT",
                body: {
                  job: jobPayloadForSave(item),
                  allocations,
                  loaded_divisions: loadedDivisions,
                },
              });
            } else {
              const resp = (await pb.send(`/api/jobs`, {
                method: "POST",
                body: { job: jobPayloadForSave(item), allocations },
              })) as { id: string };
              retryJobId = resp.id;
            }
            // continue categories changes as usual
            for (const categoryName of newCategories) {
              await pb
                .collection("categories")
                .create({ job: retryJobId!, name: categoryName.trim() }, { returnRecord: true });
            }
            for (const categoryId of categoriesToDelete) {
              await pb.collection("categories").delete(categoryId);
            }
            errors = {};
            clearClientWorkflowDraft();
            // Redirect to job details for new jobs, jobs list for edits
            if ((data as JobsPageData).editing && (data as JobsPageData).id !== null) {
              goto("/jobs/list");
            } else {
              goto(`/jobs/${retryJobId}/details`);
            }
            return;
          } catch (retryErr) {
            // fall through to display errors from retry
            errors = fieldErrorsWithGlobal(backendErrorPayload(retryErr));
            return;
          }
        }
      }
      errors = fieldErrorsWithGlobal(pocket);
    }
  }

  async function addCategory() {
    if (newCategory.trim() === "") return;

    newCategories.push(newCategory.trim());
    newCategory = "";
  }

  async function removeCategory(categoryId: string) {
    categoriesToDelete.push(categoryId);
    categories = categories.filter((category) => category.id !== categoryId);
  }

  function preventDefault(fn: (event: Event) => void) {
    return (event: Event) => {
      event.preventDefault();
      fn(event);
    };
  }

  function cancel() {
    // Clean up any redirect flags if user cancels
    if (data.editing && data.id !== null && typeof sessionStorage !== "undefined") {
      sessionStorage.removeItem(`redirect_to_create_project_${data.id}`);
      sessionStorage.removeItem(`proposal_validation_errors_${data.id}`);
    }
    if (data.editing && data.id !== null) {
      goto(`/jobs/${data.id}/details`);
    } else {
      goto("/jobs/list");
    }
  }

  function openAddClientPopover(field: "client" | "job_owner") {
    newClientField = field;
    showAddClientPopover = true;
  }

  async function manageClient(target: ClientWorkflowTarget = "workspace") {
    try {
      const href = keepClientWorkflowDraft(
        `job:${data.id || "new"}`,
        pb.authStore.record?.id || "",
        $state.snapshot({
          item,
          categories,
          newCategories,
          categoriesToDelete,
          allocations,
          allocationsLoaded,
          loadedDivisions,
          newCategory,
          loadedJob,
        }),
        item.client || "",
        item.contact || "",
        target,
        (url) => replaceState(url, {}),
      );
      await goto(href);
    } catch (error) {
      setFieldError(
        "global",
        error instanceof Error ? error.message : "Could not keep the project draft.",
      );
    }
  }
</script>

<!-- Requests don't depend on job editing, so a time holder can still start
     one while job editing is off; a proposal needs job editing. -->
{#if isNewJob && !isProposal && $jobRequestsEnabled && (canRequestProject || $jobsEditingEnabled)}
  <div class="p-4">
    <DSCallout tone="info" title="New project or proposal">
      {#if canCreateProposal}
        <p>A project normally follows from a proposal.</p>
      {:else if canRequestProject && !hasJobClaim}
        <p>No proposal yet? Ask procurement to create one.</p>
      {/if}
      {#if canRequestProject}
        <p>
          To request the project, find its proposal and select the yellow briefcase
          <DsLabel color="yellow" size="sm"><Icon icon="mdi:briefcase-plus" width="16px" /></DsLabel
          >
          on its row. You can submit the request before procurement awards the proposal.
        </p>
        <p>
          Only for work that has no proposal:
          <DsActionButton variant="plain" action={projectRequestHref}>
            Request a project without a proposal
          </DsActionButton>
        </p>
      {:else if !canCreateProposal}
        <p>
          You need the time permission to request a project. Only procurement creates proposals.
        </p>
      {:else}
        <p>You need the time permission to request a project.</p>
      {/if}
      {#snippet actions()}
        {#if canCreateProposal}
          <DsActionButton variant="primary" action={startProposal}>
            Create a proposal
          </DsActionButton>
        {/if}
        {#if canRequestProject}
          <DsActionButton
            variant={canCreateProposal ? "secondary" : "primary"}
            action="/jobs/list?type=proposals"
          >
            Find the proposal
          </DsActionButton>
        {/if}
      {/snippet}
    </DSCallout>
  </div>
{:else if !$jobsEditingEnabled}
  <DsEditingDisabledBanner>
    <p>Job creation and editing is temporarily disabled during a system transition.</p>
    <p>Please check back later or contact an administrator if you need immediate assistance.</p>
  </DsEditingDisabledBanner>
{:else if !hasJobClaim && !managerAllocationsOnly}
  <p class="p-4">The job permission is required to edit or create a job.</p>
{:else if isCancelledProposal}
  <DsEditingDisabledBanner>
    <p>This proposal has been cancelled and cannot be modified.</p>
    <p>Cancelled proposals are in a terminal state. No further changes are allowed.</p>
    <div class="mt-4">
      <a href="/jobs/{data.id}/details" class="text-blue-600 hover:underline"
        >← Back to job details</a
      >
    </div>
  </DsEditingDisabledBanner>
{:else}
  <form
    class="flex w-full flex-col items-center gap-2 p-2 max-lg:[&_button]:text-base max-lg:[&_input]:text-base max-lg:[&_label]:text-base max-lg:[&_select]:text-base max-lg:[&_textarea]:text-base"
    enctype="multipart/form-data"
    onsubmit={save}
  >
    <div class="flex w-full items-center gap-2">
      <h1 class="min-w-0 flex-1 text-xl font-bold text-neutral-800">
        {#if data.editing && item.number}
          {managerAllocationsOnly ? "Edit divisions for" : "Editing"} {item.number}
        {:else}
          {isProposal ? "Create Proposal" : "Create Job"}
        {/if}
      </h1>
      {#if isProposal && !managerAllocationsOnly}
        {#if isNewJob}
          <DSHelp doc="proposals#create-a-proposal" label="Help" />
        {:else}
          <DSHelp doc="proposals#change-a-proposal" label="Help" />
        {/if}
      {/if}
    </div>

    <div class="w-full">
      <DSRequiredLegend />
    </div>

    {#if managerAllocationsOnly}
      <p class="w-full">{item.description}</p>
    {:else}
      {#if (data as JobsPageData).existingReferencingProjects && (data as JobsPageData).existingReferencingProjects!.length > 0}
        <div class="w-full rounded-sm border border-yellow-400 bg-yellow-50 p-3 text-yellow-800">
          <p class="font-semibold">This proposal is already referenced by existing project(s):</p>
          <ul class="mt-1 list-inside list-disc">
            {#each (data as JobsPageData).existingReferencingProjects! as project}
              <li>
                <a
                  href="/jobs/{project.id}/details"
                  class="text-blue-600 underline hover:text-blue-800"
                >
                  {project.number}
                </a>
              </li>
            {/each}
          </ul>
          <p class="mt-2 text-sm">
            Creating another project will result in multiple projects referencing the same proposal.
          </p>
        </div>
      {/if}

      {#if !hideProjectDate}
        <span
          class="flex w-full items-center gap-2 {errors.project_award_date !== undefined
            ? 'bg-red-200'
            : ''}"
        >
          <label for="project_award_date"
            >Project Award Date{#if isProject}<DSRequiredMark />{/if}</label
          >
          <DsDateInput
            class="flex-1 md:flex-none"
            name="project_award_date"
            required={isProject}
            max={dateInputMax}
            bind:value={item.project_award_date}
          />
          {#if item.project_award_date}
            <DsActionButton
              icon="mdi:close"
              title="Clear date"
              color="red"
              action={() => (item.project_award_date = "")}
            />
          {/if}
          {#if errors.project_award_date !== undefined}
            <span class="text-red-600">{errors.project_award_date.message}</span>
          {/if}
        </span>
      {/if}

      {#if !isProposal}
        <span
          class="flex w-full items-center gap-2 {errors.project_completion_date !== undefined
            ? 'bg-red-200'
            : ''}"
        >
          <label
            for="project_completion_date"
            title="Required for Active projects. An estimate is acceptable. Update this date when the expected completion date changes."
            >Project Completion Date{#if isProject && item.status === JobsStatusOptions.Active}<DSRequiredMark
              />{/if}</label
          >
          <DsDateInput
            class="flex-1 md:flex-none"
            name="project_completion_date"
            min={item.project_award_date || undefined}
            required={isProject && item.status === JobsStatusOptions.Active}
            bind:value={item.project_completion_date}
          />
          {#if item.project_completion_date}
            <DsActionButton
              icon="mdi:close"
              title="Clear completion date"
              color="red"
              action={() => (item.project_completion_date = "")}
            />
          {/if}
          {#if errors.project_completion_date !== undefined}
            <span class="text-red-600">{errors.project_completion_date.message}</span>
          {/if}
        </span>
      {/if}

      {#if !hideProposalDates}
        <span
          class="flex w-full items-center gap-2 {errors.proposal_opening_date !== undefined
            ? 'bg-red-200'
            : ''}"
        >
          <label for="proposal_opening_date"
            >Proposal Opening Date{#if isProposal}<DSRequiredMark />{/if}</label
          >
          <DsDateInput
            class="flex-1 md:flex-none"
            name="proposal_opening_date"
            max={dateInputMax}
            bind:value={item.proposal_opening_date}
          />
          {#if item.proposal_opening_date}
            <DsActionButton
              icon="mdi:close"
              title="Clear date"
              color="red"
              action={() => (item.proposal_opening_date = "")}
            />
          {/if}
          {#if errors.proposal_opening_date !== undefined}
            <span class="text-red-600">{errors.proposal_opening_date.message}</span>
          {/if}
        </span>

        <span
          class="flex w-full items-center gap-2 {errors.proposal_submission_due_date !== undefined
            ? 'bg-red-200'
            : ''}"
        >
          <label for="proposal_submission_due_date"
            >Proposal Submission Due Date{#if isProposal}<DSRequiredMark />{/if}</label
          >
          <DsDateInput
            class="flex-1 md:flex-none"
            name="proposal_submission_due_date"
            max={dateInputMax}
            bind:value={item.proposal_submission_due_date}
          />
          {#if item.proposal_submission_due_date}
            <DsActionButton
              icon="mdi:close"
              title="Clear date"
              color="red"
              action={() => (item.proposal_submission_due_date = "")}
            />
          {/if}
          {#if errors.proposal_submission_due_date !== undefined}
            <span class="text-red-600">{errors.proposal_submission_due_date.message}</span>
          {/if}
        </span>
      {/if}

      <div class="flex w-full flex-col gap-1 {errors.location !== undefined ? 'bg-red-200' : ''}">
        <label for="location">Location<DSRequiredMark /></label>
        <DSLocationPicker bind:value={item.location as string} {errors} fieldName="location" />
      </div>

      <!---
  <DsTextInput
    bind:value={item.number as string}
    {errors}
    fieldName="number"
    uiName="Number"
    disabled={true}
  />
  <p class="self-start text-xs text-neutral-600">Number is auto-assigned on creation.</p>
-->
      <DsTextInput
        bind:value={item.description as string}
        {errors}
        fieldName="description"
        uiName="Description"
        required
      />

      {#if $clients.index !== null}
        <div class="flex w-full items-end gap-1">
          <div class="flex-1">
            <DsAutoComplete
              bind:value={item.client as string}
              index={$clients.index}
              {errors}
              fieldName="client"
              uiName="Client"
              required
              disabled={(data.editing && !isProposal) || Boolean((item as any).parent)}
            >
              {#snippet resultTemplate(client)}{clientLabel({
                  name: client.name,
                  alias: client.alias,
                })}{/snippet}
            </DsAutoComplete>
          </div>
          {#if canChangeClient}
            <DsActionButton action={() => (showChangeClient = true)} color="yellow"
              >Change Client</DsActionButton
            >
          {/if}
          {#if !item.client && hasJobClaim}
            <DsActionButton
              action={() => openAddClientPopover("client")}
              icon="feather:plus-circle"
              color="green"
              title="Add new client"
            />
          {/if}
        </div>
      {/if}
      {#if showChangeClient}
        <ChangeClientPopover
          bind:show={showChangeClient}
          job={changeClientJob}
          onchanged={clientChanged}
        />
      {/if}

      <div class="flex w-full flex-col gap-1 {errors.contact !== undefined ? 'bg-red-200' : ''}">
        <div class="flex w-full items-end gap-1">
          <span class="flex flex-1 gap-2">
            <label for="contact">Client Contact<DSRequiredMark /></label>
            <select
              id="contact"
              name="contact"
              aria-required="true"
              bind:value={item.contact}
              class="flex-1 rounded-sm border border-neutral-300 px-1"
              disabled={item.client === "" || client_contacts.length === 0}
            >
              <option value=""
                >{item.client === "" ? "Select a client first" : "Select a contact"}</option
              >
              {#each client_contacts as contact}
                <option value={contact.id}>{formatContactName(contact)}</option>
              {/each}
            </select>
          </span>
          {#if item.client && !item.contact && hasJobClaim}
            <DsActionButton
              action={() => manageClient("contact")}
              icon="feather:plus-circle"
              color="green"
              title="Add new contact"
            />
          {/if}
        </div>
        {#if errors.contact !== undefined}
          <span class="text-red-600">{errors.contact.message}</span>
        {/if}
      </div>

      {#if isProposal && item.client && hasJobClaim}
        <button
          type="button"
          class="self-start text-sm text-blue-700 underline"
          onclick={() => manageClient()}>Manage client contacts and invoicing</button
        >
      {/if}
      {#if !isProposal}
        <div
          id="invoicing-profile-field"
          class="flex w-full flex-col gap-1 {errors.invoicing_information !== undefined
            ? 'bg-red-200'
            : ''}"
        >
          <div class="flex w-full flex-wrap items-center gap-x-2 gap-y-1">
            {#if item.client && !invoicingProfilesLoading && !invoicingProfilesError && invoicingProfiles.length}
              <label for="invoicing_information">Invoicing profile</label>
              <select
                id="invoicing_information"
                name="invoicing_information"
                class="min-w-0 flex-1 rounded-sm border border-neutral-300 px-1"
                bind:value={item.invoicing_information}
                ><option value="">No invoicing profile</option
                >{#each invoicingProfiles as profile}<option value={profile.id}
                    >{invoicingProfileLabel(profile, invoicingProfiles, client_contacts)}</option
                  >{/each}</select
              >
              {#if hasJobClaim}<button
                  type="button"
                  class="text-sm text-blue-700 underline"
                  onclick={() => manageClient()}>Manage client contacts and invoicing</button
                >{/if}
            {:else}
              <span>Invoicing profile</span>
              {#if !item.client}
                <span class="text-neutral-600">Select a client first.</span>
              {:else if invoicingProfilesLoading}
                <span role="status" class="text-neutral-600">Loading invoicing profiles…</span>
              {:else if invoicingProfilesError}
                <span role="alert" class="text-red-700">
                  Could not load invoicing profiles.
                  <button
                    type="button"
                    class="ml-1 text-blue-700 underline"
                    onclick={() => loadInvoicingProfiles(item.client)}>Try again</button
                  >
                </span>
              {:else}
                <InvoicingProfileEmptyState
                  canCreate={hasJobClaim}
                  canManageContacts={hasJobClaim}
                  hasContacts={client_contacts.length > 0}
                  oncreate={() => manageClient("invoicing")}
                  onaddcontact={() => manageClient("contact")}
                />
              {/if}
            {/if}
          </div>
          {#if returnedProfile && item.invoicing_information === returnedProfile}
            <p role="status" class="text-sm text-green-800">
              Invoicing profile selected. Save the job to keep it.
            </p>
          {/if}
          {#if errors.invoicing_information !== undefined}
            <span class="text-red-600">{errors.invoicing_information.message}</span>
          {/if}
        </div>
      {/if}

      {#if $profiles.index !== null}
        <DsAutoComplete
          bind:value={item.manager as string}
          index={$profiles.index}
          idField="uid"
          {errors}
          fieldName="manager"
          uiName="Manager"
          required
        >
          {#snippet resultTemplate(item)}
            {item.surname}, {item.given_name}
          {/snippet}
        </DsAutoComplete>
      {/if}
      {#if $profiles.index !== null}
        <DsAutoComplete
          bind:value={item.alternate_manager as string}
          index={$profiles.index}
          idField="uid"
          {errors}
          fieldName="alternate_manager"
          uiName="Alternate Manager"
          excludeIds={item.manager ? [item.manager] : []}
        >
          {#snippet resultTemplate(item)}
            {item.surname}, {item.given_name}
          {/snippet}
        </DsAutoComplete>
      {/if}

      <DsCheck
        bind:value={item.fn_agreement as boolean}
        {errors}
        fieldName="fn_agreement"
        uiName="Has First Nation's agreement"
      />

      <DsSelector
        bind:value={item.status as string}
        items={statusOptionsList}
        {errors}
        fieldName="status"
        uiName="Status"
      >
        {#snippet optionTemplate(item)}{item.name}{/snippet}
      </DsSelector>
      {#if !isProposal}
        <p
          class="cursor-help self-start text-sm text-neutral-600"
          title="Use the status Closed if the purpose of this job is to act as a reporting container for many sub jobs. These “Parent” jobs can be billed to if their status is set to “Active”, however they are created as “Closed” by default. For example MTO retainers are usually created as Closed."
        >
          Creating a parent job? Use Closed.
        </p>
      {/if}

      {#if isProposal}
        <div
          class="flex w-full flex-col gap-1"
          class:bg-red-200={errors.proposal_value !== undefined}
        >
          <label class="text-sm font-semibold" for="proposal_value"
            >Proposal Value ($){#if proposalValueRequired}<DSRequiredMark />{/if}</label
          >
          <input
            id="proposal_value"
            name="proposal_value"
            aria-required={proposalValueRequired || undefined}
            type="number"
            class="rounded-sm border border-neutral-300 px-2 py-1"
            bind:value={item.proposal_value as number}
            min={0}
            step={1}
            disabled={isCancelledProposal}
          />
          {#if errors.proposal_value !== undefined}
            <span class="text-sm text-red-600">{errors.proposal_value.message}</span>
          {/if}
        </div>
      {:else}
        <div
          class="flex w-full flex-col gap-1"
          class:bg-red-200={errors.project_value !== undefined}
        >
          <label class="text-sm font-semibold" for="project_value"
            >Project Value ($){#if projectValueRequired}<DSRequiredMark />{/if}</label
          >
          <input
            id="project_value"
            name="project_value"
            disabled={data.editing}
            type="number"
            class="rounded-sm border border-neutral-300 px-2 py-1"
            bind:value={item.project_value as number}
            aria-required={projectValueRequired || undefined}
            min={0}
            step={1}
          />
          {#if data.editing}<a
              href={`/jobs/${data.id}/details`}
              class="text-sm text-blue-700 underline">Propose a value change from job details.</a
            >{/if}
          {#if errors.project_value !== undefined}
            <span class="text-sm text-red-600">{errors.project_value.message}</span>
          {/if}
        </div>
      {/if}

      <DsCheck
        bind:value={item.time_and_materials as boolean}
        {errors}
        fieldName="time_and_materials"
        uiName="Time and Materials"
        disabled={isCancelledProposal && isProposal}
      />
      <p class="self-start text-xs text-neutral-600">
        {#if isProposal}
          Proposals with status Submitted, Awarded, or Not Awarded must have a proposal value or be
          marked as Time and Materials. If both, interpret proposal value as a maximum.
        {:else}
          Project value is the full amount charged to the client, in CAD before tax. Both fixed-fee
          and time and materials work require a positive whole-dollar value. Changes to an existing
          job value require a PDF and approval.
        {/if}
      </p>

      <DsTextInput bind:value={item.client_po} {errors} fieldName="client_po" uiName="Client PO" />
      <DsTextInput
        bind:value={item.client_reference_number}
        {errors}
        fieldName="client_reference_number"
        uiName="Client Reference Number"
      />

      {#if !isProposal}
        <div
          class="flex w-full flex-col gap-1"
          class:bg-red-200={errors.outstanding_balance !== undefined}
        >
          <label class="text-sm font-semibold" for="outstanding_balance">Outstanding Balance</label>
          <input
            id="outstanding_balance"
            name="outstanding_balance"
            type="number"
            class="rounded-sm border border-neutral-300 px-2 py-1"
            bind:value={item.outstanding_balance as number}
            min={0}
            step={0.01}
          />
          {#if errors.outstanding_balance !== undefined}
            <span class="text-sm text-red-600">{errors.outstanding_balance.message}</span>
          {/if}
        </div>
        {#if item.outstanding_balance_date}
          <p class="self-start text-sm text-neutral-600">
            Last updated: {item.outstanding_balance_date}
          </p>
        {/if}

        {#if $rateSheets.index !== null}
          <DSPicker
            bind:value={(item as Record<string, unknown>).rate_sheet as string}
            items={$rateSheets.items.filter(activeRateSheetFilter)}
            index={$rateSheets.index}
            {errors}
            fieldName="rate_sheet"
            uiName="Rate Sheet"
            required={isNewJob && isProject}
            placeholder={rateSheetSearchPlaceholder}
            disabled={rateSheetLocked}
            empty
          >
            {#snippet option(sheet, result)}
              <RateSheetOption {sheet} {result} />
            {/snippet}
            {#snippet help()}
              <DSHelp doc="rate-sheets#choose-a-rate-sheet-for-a-project" iconOnly />
            {/snippet}
          </DSPicker>
          {#if rateSheetLocked}
            <p class="self-start text-sm text-neutral-600">
              Change the rate sheet from the Rate sheets section of this job's details page.
            </p>
          {/if}
        {/if}
      {/if}

      {#if $jobs.index !== null}
        {@const proposalHasCustomError =
          errors.proposal !== undefined &&
          (errors.proposal as { message: string; proposalId?: string }).proposalId}
        {@const proposalErrors = proposalHasCustomError ? {} : errors}
        <DsAutoComplete
          bind:value={item.proposal as string}
          index={$jobs.index}
          filter={proposalFilter}
          errors={proposalErrors}
          fieldName="proposal"
          uiName="Proposal"
        >
          {#snippet resultTemplate(job)}{formatJobLabel(job)}{/snippet}
        </DsAutoComplete>
      {/if}
      {#if errors.proposal !== undefined && (errors.proposal as { message: string; proposalId?: string }).proposalId}
        <div class="w-full rounded-sm border border-red-300 bg-red-50 p-3 text-red-800">
          <p class="font-semibold">Cannot create project from proposal</p>
          <p class="mt-1">{errors.proposal.message}</p>
          <p class="mt-2">
            <a
              href="/jobs/{(errors.proposal as { message: string; proposalId?: string })
                .proposalId}/edit"
              target="_blank"
              rel="noopener noreferrer"
              class="text-blue-600 underline hover:text-blue-800"
            >
              Edit the proposal in a new tab →
            </a>
          </p>
        </div>
      {/if}
    {/if}

    {#if $divisions.index !== null}
      <div class="flex w-full flex-col gap-2" class:bg-red-200={errors.allocations !== undefined}>
        <span class="font-semibold">Divisions<DSRequiredMark /></span>
        {#if errors.allocations !== undefined}
          <span class="text-sm text-red-600">{errors.allocations.message}</span>
        {/if}
        <DSChipPicker
          ids={allocations.map((row) => row.division)}
          index={$divisions.index}
          {errors}
          fieldName="allocation_division"
          uiName="Add division"
          add={addDivision}
          remove={removeDivision}
        >
          {#snippet label(item)}{item.code} - {item.name}{/snippet}
        </DSChipPicker>
      </div>
    {/if}

    {#if !managerAllocationsOnly}
      {#if $clients.index !== null}
        <div class="flex w-full items-end gap-1">
          <div class="flex-1">
            <DsAutoComplete
              bind:value={item.job_owner as string}
              index={$clients.index}
              {errors}
              fieldName="job_owner"
              uiName="Job Owner"
            >
              {#snippet resultTemplate(item)}{clientLabel({
                  name: item.name,
                  alias: item.alias,
                })}{/snippet}
            </DsAutoComplete>
          </div>
          {#if !item.job_owner && hasJobClaim}
            <DsActionButton
              action={() => openAddClientPopover("job_owner")}
              icon="feather:plus-circle"
              color="green"
              title="Add new client as job owner"
            />
          {/if}
        </div>
      {/if}

      <div class="flex w-full gap-2 {errors.branch !== undefined ? 'bg-red-200' : ''}">
        <span class="flex w-full gap-2">
          <label for="branch">Branch<DSRequiredMark /></label>
          <select
            id="branch"
            name="branch"
            aria-required="true"
            bind:value={item.branch}
            class="flex-1 rounded-sm border border-neutral-300 px-1"
          >
            <option value="">Select a branch</option>
            {#each $branchesStore.items as branch}
              <option value={branch.id}>{branch.code ?? branch.name}</option>
            {/each}
          </select>
        </span>
        {#if errors.branch !== undefined}
          <span class="text-red-600">{errors.branch.message}</span>
        {/if}
      </div>

      <div class="flex w-full flex-col gap-2 {errors.categories !== undefined ? 'bg-red-200' : ''}">
        <label for="categories">Categories</label>
        <div class="flex flex-wrap gap-1">
          {#each categories as category}
            <span class="flex items-center rounded-full bg-neutral-200 px-2">
              <span>{category.name}</span>
              <button
                class="text-neutral-500"
                onclick={preventDefault(() => removeCategory(category.id))}
              >
                &times;
              </button>
            </span>
          {/each}
          {#each newCategories as categoryName}
            <span class="flex items-center rounded-full bg-neutral-200 px-2">
              <span>{categoryName}</span>
              <button
                class="text-neutral-500"
                onclick={preventDefault(
                  () => (newCategories = newCategories.filter((name) => name !== categoryName)),
                )}
              >
                &times;
              </button>
            </span>
          {/each}
        </div>
        <div class="flex items-center gap-1">
          <DsTextInput
            bind:value={newCategory as string}
            {errors}
            fieldName="newCategory"
            uiName="Add Category"
          />
          <DsActionButton
            action={addCategory}
            icon="feather:plus-circle"
            color="green"
            title="Add Category"
          />
        </div>
        {#if errors.categories !== undefined}
          <span class="text-red-600">{errors.categories.message}</span>
        {/if}
      </div>
    {/if}

    <div class="flex w-full flex-col gap-2 {errors.global !== undefined ? 'bg-red-200' : ''}">
      <span class="flex w-full gap-2">
        <DsActionButton type="submit">Save</DsActionButton>
        <DsActionButton action={cancel}>Cancel</DsActionButton>
      </span>
      {#if errors.global !== undefined}
        <span class="text-red-600">{errors.global.message}</span>
      {/if}
    </div>
  </form>
{/if}

<!-- Status Comment Modal for No Bid / Cancelled -->
{#if statusCommentConfirming}
  <DSPopover
    bind:show={showStatusCommentModal}
    title="Confirm: Set status to &quot;{pendingStatus}&quot;"
    subtitle=""
    error={statusCommentError}
    submitting={statusCommentSubmitting}
    submitLabel={pendingStatus === "No Bid" ? "Confirm No Bid" : "Confirm Cancellation"}
    onSubmit={confirmStatusChange}
    onCancel={() => (statusCommentConfirming = false)}
  >
    <div class="rounded-sm border border-amber-300 bg-amber-50 p-3 text-amber-900">
      {#if pendingStatus === "Cancelled"}
        <p class="font-semibold">This action is permanent.</p>
        <p class="mt-1">This proposal will be cancelled and can no longer be modified.</p>
      {:else}
        <p>
          This proposal will be marked as No Bid. You can still edit it and change its status later.
        </p>
      {/if}
    </div>
    <div>
      <p class="text-sm font-semibold text-neutral-600">Your comment:</p>
      <p class="mt-1 text-sm text-neutral-800">{statusComment}</p>
    </div>
  </DSPopover>
{:else}
  <DSPopover
    bind:show={showStatusCommentModal}
    title="{pendingStatus === 'No Bid' ? 'No Bid' : 'Cancel Proposal'} - Comment Required"
    subtitle="A comment is required to set the status to &quot;{pendingStatus}&quot;. Please provide a reason."
    error={statusCommentError}
    submitting={statusCommentSubmitting}
    submitLabel="Continue"
    onSubmit={submitStatusComment}
    onCancel={cancelStatusChange}
  >
    <textarea
      class="w-full rounded-sm border border-neutral-300 p-2"
      rows="4"
      placeholder="Enter your comment..."
      bind:value={statusComment}
      disabled={statusCommentSubmitting}></textarea>
  </DSPopover>
{/if}

<ClientCreatePopover
  bind:show={showAddClientPopover}
  onCreated={(client) => (item[newClientField] = client.id)}
/>
