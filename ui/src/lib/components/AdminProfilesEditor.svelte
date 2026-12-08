<script lang="ts">
  import DsTextInput from "$lib/components/DSTextInput.svelte";
  import DsSelector from "$lib/components/DSSelector.svelte";
  import DsAutoComplete from "$lib/components/DSAutoComplete.svelte";
  import DsCheck from "$lib/components/DsCheck.svelte";
  import DsActionButton from "$lib/components/DSActionButton.svelte";
  import DsDateInput from "$lib/components/DSDateInput.svelte";
  import DsLabel from "$lib/components/DsLabel.svelte";
  import DSSection from "$lib/components/DSSection.svelte";
  import DSCard from "$lib/components/DSCard.svelte";
  import DSCallout from "$lib/components/DSCallout.svelte";
  import DSHelp from "$lib/components/DSHelp.svelte";
  import ProjectLimitInput from "$lib/components/jobs/ProjectLimitInput.svelte";
  import { validProjectLimit, wholeCAD } from "$lib/jobRequests";
  import {
    isLimitDrivenClaim,
    loadApproverLimits,
    removePOApprover,
    removeProjectApprover,
    savePOApproverLimits,
    saveProjectApproverLimit,
    type ApproverLimits,
    type POApproverLimitValues,
  } from "$lib/approverLimits";
  import {
    DATE_INPUT_MIN,
    currentYearStartMinusDays,
    dateInputMaxMonthsAhead,
    isValidPayrollOpeningDate,
    payrollOpeningDatesInRange,
    shortDate,
  } from "$lib/utilities";
  import { pb } from "$lib/pocketbase";
  import type {
    AdminProfilesAugmentedSkipMinTimeCheckOptions,
    ClaimsResponse,
    UserClaimsResponse,
    DivisionsResponse,
    SelectOption,
  } from "$lib/pocketbase-types";
  import type { AdminProfilesEditPageData } from "$lib/svelte-types";
  import { goto } from "$app/navigation";
  import { onMount, untrack } from "svelte";
  import type { SearchResult } from "minisearch";
  import { divisions as divisionsStore } from "$lib/stores/divisions";
  import { branchesAllowedFor, branches as branchesStore } from "$lib/stores/branches";
  import { globalStore } from "$lib/stores/global";
  import { resolve } from "$app/paths";

  const PO_APPROVER_CLAIM_NAME = "po_approver";
  const PROJECT_AUTHORIZATION_CLAIM_NAME = "project_authorization";
  // The field of the project approval limit; a refusal of max_value shows here.
  const PROJECT_LIMIT_FIELD = "project_authorization_max_value";
  // The limit columns of a PO approver. A refusal names the column, and the
  // field of each is po_approver_<column>.
  const PO_LIMIT_COLUMNS = [
    "max_amount",
    "project_max",
    "sponsorship_max",
    "staff_and_social_max",
    "media_and_event_max",
    "computer_max",
  ] as const;
  const HR_EDITABLE_FIELDS = [
    "active",
    "allow_personal_reimbursement",
    "default_branch",
    "default_charge_out_rate",
    "job_title",
    "mobile_phone",
    "off_rotation_permitted",
    "payroll_id",
    "personal_vehicle_insurance_expiry",
    "salary",
    "skip_min_time_check",
    "time_sheet_expected",
  ] as const;
  const TIME_OFF_MANAGER_EDITABLE_FIELDS = [
    "opening_date",
    "opening_op",
    "opening_ov",
    "payroll_id",
  ] as const;
  const OPENING_DATE_ERROR_MESSAGE = "Opening date must be a payroll Sunday.";
  const OPENING_DATE_REQUIRED_MESSAGE =
    "Opening date is required when opening OP or OV is non-zero.";

  type OpeningDateOption = SelectOption & { id: string; name: string; invalid?: boolean };
  type AuthorizedProvider = {
    id: string;
    provider: string;
    provider_id: string;
    created: string;
    updated: string;
  };
  type AdminProfileIdentityResponse = {
    id: string;
    uid: string;
    legacy_uid: string;
    email: string;
    name: string;
    given_name: string;
    surname: string;
    authorized_providers: AuthorizedProvider[];
  };

  let { data }: { data: AdminProfilesEditPageData & { divisions?: DivisionsResponse[] } } =
    $props();

  let errors = $state({} as Record<string, { message: string }>);
  let item = $state(untrack(() => ({ ...data.item })));
  const dateInputMax = dateInputMaxMonthsAhead(15);
  const openingDateMin = currentYearStartMinusDays(14);
  const validOpeningDates = payrollOpeningDatesInRange(openingDateMin, dateInputMax);
  const openingBalancesRequireDate = $derived.by(() => {
    const openingOP = Number(item.opening_op ?? 0);
    const openingOV = Number(item.opening_ov ?? 0);
    return openingOP !== 0 || openingOV !== 0;
  });
  const openingDateOptions = $derived.by<OpeningDateOption[]>(() => {
    const options: OpeningDateOption[] = [
      { id: "", name: "— None —" },
      ...validOpeningDates.map((date) => ({
        id: date,
        name: `${shortDate(date, true)} (${date})`,
      })),
    ];

    const currentOpeningDate = item.opening_date?.trim() ?? "";
    const hasCurrentOpeningDate = options.some((option) => option.id === currentOpeningDate);
    if (currentOpeningDate !== "" && !hasCurrentOpeningDate) {
      const currentOpeningDateIsValid = isValidPayrollOpeningDate(currentOpeningDate);
      options.splice(1, 0, {
        id: currentOpeningDate,
        name: currentOpeningDateIsValid
          ? `${shortDate(currentOpeningDate, true)} (${currentOpeningDate}) (existing value)`
          : `${currentOpeningDate} (invalid existing value)`,
        invalid: !currentOpeningDateIsValid,
      });
    }

    return options;
  });

  // Use shared divisions store for items and index
  const divisions = $derived.by(() => $divisionsStore.items as DivisionsResponse[]);
  const divisionsIndex = $derived.by(() => $divisionsStore.index);
  const isAdmin = $derived($globalStore.claims.includes("admin"));
  const hasHrClaim = $derived($globalStore.claims.includes("hr"));
  const hasTimeOffManagerClaim = $derived($globalStore.claims.includes("time_off_manager"));
  const hasItClaim = $derived($globalStore.claims.includes("it"));
  const canManageIdentity = $derived(isAdmin || hasItClaim);
  const canEditAdminProfile = $derived(isAdmin || hasHrClaim || hasTimeOffManagerClaim);
  const isLimitedEditor = $derived(!isAdmin && (hasHrClaim || hasTimeOffManagerClaim));
  const canEditHrFields = $derived(isAdmin || hasHrClaim);
  const canEditOpeningFields = $derived(isAdmin || hasHrClaim || hasTimeOffManagerClaim);
  const canEditPayrollId = $derived(isAdmin || hasHrClaim || hasTimeOffManagerClaim);
  const effectiveSubjectClaimIds = $derived.by(() =>
    isAdmin ? stagedClaimIds : originalUserClaims.map((uc) => uc.cid),
  );
  const availableBranches = $derived.by(() =>
    branchesAllowedFor($branchesStore.items, effectiveSubjectClaimIds, item.default_branch),
  );

  let allClaims = $state([] as ClaimsResponse[]);
  let originalUserClaims = $state([] as UserClaimsResponse[]);
  let stagedClaimIds = $state([] as string[]);
  let selectedClaimId = $state("");
  // Approval limits. HR sets them through /api/approver_limits, and the limit
  // drives the claim: limits on a person who has none make them an approver,
  // and turning an approver off removes the claim with the limits. An admin
  // without hr only reads them. A somewhat circuitous design; see
  // descriptions/approver_claims_and_limits.md.
  const canSetApproverLimits = $derived(hasHrClaim);
  const canViewApproverLimits = $derived(hasHrClaim || isAdmin);
  // The saved limits, from the server; null until they load.
  let approverLimits = $state<ApproverLimits | null>(null);
  let approverLimitsError = $state("");
  let poApproverOn = $state(false);
  let projectApproverOn = $state(false);
  let projectLimit = $state<number | null>(null);

  const initialPoApproverMaxAmount = untrack(() =>
    normalizeNumber(data.item.po_approver_max_amount),
  );
  const initialPoApproverProjectMax = untrack(() =>
    normalizeNumber(data.item.po_approver_project_max),
  );
  const initialPoApproverSponsorshipMax = untrack(() =>
    normalizeNumber(data.item.po_approver_sponsorship_max),
  );
  const initialPoApproverStaffAndSocialMax = untrack(() =>
    normalizeNumber(data.item.po_approver_staff_and_social_max),
  );
  const initialPoApproverMediaAndEventMax = untrack(() =>
    normalizeNumber(data.item.po_approver_media_and_event_max),
  );
  const initialPoApproverComputerMax = untrack(() =>
    normalizeNumber(data.item.po_approver_computer_max),
  );
  const initialPoApproverDivisions = untrack(() =>
    normalizeDivisions(data.item.po_approver_divisions),
  );
  let poApproverMaxAmount = $state(initialPoApproverMaxAmount);
  let poApproverProjectMax = $state(initialPoApproverProjectMax);
  let poApproverSponsorshipMax = $state(initialPoApproverSponsorshipMax);
  let poApproverStaffAndSocialMax = $state(initialPoApproverStaffAndSocialMax);
  let poApproverMediaAndEventMax = $state(initialPoApproverMediaAndEventMax);
  let poApproverComputerMax = $state(initialPoApproverComputerMax);
  let originalApproverMaxAmount = $state(initialPoApproverMaxAmount);
  let originalApproverProjectMax = $state(initialPoApproverProjectMax);
  let originalApproverSponsorshipMax = $state(initialPoApproverSponsorshipMax);
  let originalApproverStaffAndSocialMax = $state(initialPoApproverStaffAndSocialMax);
  let originalApproverMediaAndEventMax = $state(initialPoApproverMediaAndEventMax);
  let originalApproverComputerMax = $state(initialPoApproverComputerMax);
  let poApproverDivisions = $state(initialPoApproverDivisions);
  let originalApproverDivisions = $state([...initialPoApproverDivisions]);
  let poApproverDivisionsSearch = $state("");
  let identity = $state<AdminProfileIdentityResponse | null>(null);
  let identityLegacyUID = $state("");
  let identityErrors = $state({} as Record<string, { message: string }>);
  let identityMessage = $state("");
  let pendingClearProviderId = $state<string | null>(null);

  const poApproverDivisionsError = $derived.by(
    () => errors.divisions ?? errors.po_approver_divisions ?? null,
  );

  onMount(async () => {
    await branchesStore.init();
    if (canManageIdentity && data.id) {
      await reloadIdentity();
    }
    if (canViewApproverLimits && data.editing && item.uid) {
      await reloadApproverLimits();
    }
    if (isAdmin) {
      await Promise.all([reloadAllClaims(), reloadUserClaims()]);
      return;
    }
    if (canEditAdminProfile) {
      await reloadUserClaims();
    }
  });

  function normalizeNumber(value: unknown): number {
    if (typeof value === "number") {
      return Number.isFinite(value) ? value : 0;
    }
    if (typeof value === "string") {
      const parsed = Number(value);
      return Number.isFinite(parsed) ? parsed : 0;
    }
    return 0;
  }

  function normalizeDivisions(value: unknown): string[] {
    if (Array.isArray(value)) {
      return value.filter((id): id is string => typeof id === "string");
    }
    if (typeof value === "string" && value.trim().startsWith("[")) {
      try {
        const parsed = JSON.parse(value);
        if (Array.isArray(parsed)) {
          return parsed.filter((id): id is string => typeof id === "string");
        }
      } catch {
        // noop
      }
    }
    return [];
  }

  async function reloadAllClaims() {
    try {
      const list = await pb.collection("claims").getFullList<ClaimsResponse>({ sort: "name" });
      allClaims = list;
    } catch {
      // noop
    }
  }

  // divisions are loaded and indexed via the shared store

  function applyPoApproverValues(values: Partial<POApproverLimitValues> | null) {
    if (!values) {
      resetPoApproverPropsState();
      return;
    }
    poApproverMaxAmount = normalizeNumber(values.max_amount);
    originalApproverMaxAmount = poApproverMaxAmount;
    poApproverProjectMax = normalizeNumber(values.project_max);
    originalApproverProjectMax = poApproverProjectMax;
    poApproverSponsorshipMax = normalizeNumber(values.sponsorship_max);
    originalApproverSponsorshipMax = poApproverSponsorshipMax;
    poApproverStaffAndSocialMax = normalizeNumber(values.staff_and_social_max);
    originalApproverStaffAndSocialMax = poApproverStaffAndSocialMax;
    poApproverMediaAndEventMax = normalizeNumber(values.media_and_event_max);
    originalApproverMediaAndEventMax = poApproverMediaAndEventMax;
    poApproverComputerMax = normalizeNumber(values.computer_max);
    originalApproverComputerMax = poApproverComputerMax;
    poApproverDivisions = normalizeDivisions(values.divisions);
    originalApproverDivisions = [...poApproverDivisions];
  }

  // Shows the saved limits. Whether the person is an approver comes from the
  // limits, not from the claim list.
  function applyApproverLimits(limits: ApproverLimits) {
    approverLimits = limits;
    poApproverOn = limits.po_approver !== null;
    applyPoApproverValues(limits.po_approver?.has_limits ? limits.po_approver : null);
    projectApproverOn = limits.project_authorization !== null;
    projectLimit = limits.project_authorization?.has_limit
      ? limits.project_authorization.max_value
      : null;
  }

  async function reloadApproverLimits() {
    approverLimitsError = "";
    try {
      applyApproverLimits(await loadApproverLimits(item.uid));
    } catch {
      approverLimitsError = "Could not load the approval limits.";
    }
  }

  async function reloadUserClaims() {
    if (!item?.uid) {
      originalUserClaims = [];
      stagedClaimIds = [];
      return;
    }

    try {
      const list = await pb.collection("user_claims").getFullList<UserClaimsResponse>({
        filter: `uid='${item.uid}'`,
        expand: "cid",
      });
      originalUserClaims = list;
      stagedClaimIds = list.map((uc) => uc.cid);
    } catch {
      originalUserClaims = [];
      stagedClaimIds = [];
    }
  }

  // index building handled by the shared store

  function divisionDisplay(
    division: SearchResult | { id: string; code?: string | null; name?: string },
  ): string {
    const code = "code" in division ? division.code?.trim() : undefined;
    const name = "name" in division ? (division.name?.trim() ?? division.id) : division.id;
    return code && code.length > 0 ? `${code} — ${name}` : name;
  }

  function divisionLabel(divisionId: string): string {
    const division = divisions.find((d) => d.id === divisionId);
    if (!division) return divisionId;
    return divisionDisplay(division);
  }

  // po_approver and project_authorization follow the limits, so the picker
  // leaves them out and their chips have no remove button.
  function availableClaims(): ClaimsResponse[] {
    const assignedIds = new Set(stagedClaimIds);
    return allClaims.filter((c) => !assignedIds.has(c.id) && !isLimitDrivenClaim(c.name));
  }

  async function addClaimById(cid: string) {
    if (!cid) return;
    if (!stagedClaimIds.includes(cid)) {
      stagedClaimIds = [...stagedClaimIds, cid];
    }
    selectedClaimId = "";
  }

  async function removeUserClaim(cid: string) {
    if (isLimitDrivenClaim(claimNameFor(cid))) return;
    stagedClaimIds = stagedClaimIds.filter((id) => id !== cid);
  }

  $effect(() => {
    if (selectedClaimId !== "") {
      addClaimById(selectedClaimId);
    }
  });

  function claimNameFor(cid: string): string {
    const inAll = allClaims.find((c) => c.id === cid);
    if (inAll) return inAll.name;
    const inOriginal = originalUserClaims.find((uc) => uc.cid === cid)?.expand?.cid?.name;
    return inOriginal ?? cid;
  }

  function addDivisionById(id: string | number) {
    const divisionId = id.toString();
    if (poApproverDivisions.includes(divisionId)) {
      poApproverDivisionsSearch = "";
      return;
    }

    const division = divisions.find((d) => d.id === divisionId);
    if (!division) {
      setFieldError("po_approver_divisions", "Unable to add selected division.");
      return;
    }
    if (division.active === false) {
      setFieldError("po_approver_divisions", "Only active divisions can be selected.");
      return;
    }

    poApproverDivisions = [...poApproverDivisions, divisionId];
    poApproverDivisionsSearch = "";
    clearFieldError("po_approver_divisions");
  }

  function removeDivision(divisionId: string) {
    poApproverDivisions = poApproverDivisions.filter((id) => id !== divisionId);
    if (poApproverDivisions.length === 0) {
      clearFieldError("po_approver_divisions");
    }
  }

  function setFieldError(fieldName: string, message: string) {
    if (errors[fieldName]?.message === message) return;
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

  function syncOpeningDateError() {
    const openingDate = item.opening_date?.trim() ?? "";
    if (!openingDate) {
      if (openingBalancesRequireDate) {
        setFieldError("opening_date", OPENING_DATE_REQUIRED_MESSAGE);
        return;
      }
      if (
        errors.opening_date?.message === OPENING_DATE_ERROR_MESSAGE ||
        errors.opening_date?.message === OPENING_DATE_REQUIRED_MESSAGE
      ) {
        clearFieldError("opening_date");
      }
      return;
    }

    if (isValidPayrollOpeningDate(openingDate)) {
      if (
        errors.opening_date?.message === OPENING_DATE_ERROR_MESSAGE ||
        errors.opening_date?.message === OPENING_DATE_REQUIRED_MESSAGE
      ) {
        clearFieldError("opening_date");
      }
      return;
    }

    setFieldError("opening_date", OPENING_DATE_ERROR_MESSAGE);
  }

  function resetPoApproverPropsState() {
    poApproverMaxAmount = 0;
    originalApproverMaxAmount = 0;
    poApproverProjectMax = 0;
    originalApproverProjectMax = 0;
    poApproverSponsorshipMax = 0;
    originalApproverSponsorshipMax = 0;
    poApproverStaffAndSocialMax = 0;
    originalApproverStaffAndSocialMax = 0;
    poApproverMediaAndEventMax = 0;
    originalApproverMediaAndEventMax = 0;
    poApproverComputerMax = 0;
    originalApproverComputerMax = 0;
    poApproverDivisions = [];
    originalApproverDivisions = [];
    poApproverDivisionsSearch = "";
  }

  // The chip of a limit-driven claim sums up the saved limits.
  function poApproverClaimLabel(): string {
    const limits = approverLimits?.po_approver;
    if (!limits) return PO_APPROVER_CLAIM_NAME;
    if (limits.divisions.length === 0) {
      return `${PO_APPROVER_CLAIM_NAME} • All divisions`;
    }
    const count = limits.divisions.length;
    return `${PO_APPROVER_CLAIM_NAME} • ${count} division${count === 1 ? "" : "s"}`;
  }

  function projectAuthorizationClaimLabel(): string {
    const limits = approverLimits?.project_authorization;
    const limit = limits?.has_limit ? wholeCAD(limits.max_value) : "No limit set";
    return `${PROJECT_AUTHORIZATION_CLAIM_NAME} • ${limit}`;
  }

  function limitDrivenClaimLabel(cid: string): string {
    const name = claimNameFor(cid);
    if (name === PO_APPROVER_CLAIM_NAME) return poApproverClaimLabel();
    if (name === PROJECT_AUTHORIZATION_CLAIM_NAME) return projectAuthorizationClaimLabel();
    return name;
  }

  function poApproverValues(): POApproverLimitValues {
    return {
      max_amount: normalizeNumber(poApproverMaxAmount),
      project_max: normalizeNumber(poApproverProjectMax),
      sponsorship_max: normalizeNumber(poApproverSponsorshipMax),
      staff_and_social_max: normalizeNumber(poApproverStaffAndSocialMax),
      media_and_event_max: normalizeNumber(poApproverMediaAndEventMax),
      computer_max: normalizeNumber(poApproverComputerMax),
      divisions: poApproverDivisions,
    };
  }

  function poApproverChanged(): boolean {
    return (
      JSON.stringify([...poApproverDivisions].sort()) !==
        JSON.stringify([...originalApproverDivisions].sort()) ||
      poApproverMaxAmount !== originalApproverMaxAmount ||
      poApproverProjectMax !== originalApproverProjectMax ||
      poApproverSponsorshipMax !== originalApproverSponsorshipMax ||
      poApproverStaffAndSocialMax !== originalApproverStaffAndSocialMax ||
      poApproverMediaAndEventMax !== originalApproverMediaAndEventMax ||
      poApproverComputerMax !== originalApproverComputerMax
    );
  }

  // Saves the approval limits through the HR routes, after the profile. On
  // means "an approver with these limits"; off removes the approver, with
  // their claim and limits. Each call returns the saved limits, kept at once,
  // so a retry after a refusal sends only what is still different. The form
  // shows the saved values only when every call has gone through.
  async function persistApproverLimits() {
    if (!canSetApproverLimits || !approverLimits) return;
    const uid = item.uid;
    const poDirty = poApproverChanged();
    let latest = approverLimits;
    if (poApproverOn && (!latest.po_approver?.has_limits || poDirty)) {
      latest = approverLimits = await savePOApproverLimits(uid, poApproverValues());
    } else if (!poApproverOn && latest.po_approver) {
      latest = approverLimits = await removePOApprover(uid);
    }
    const project = latest.project_authorization;
    if (projectApproverOn && (!project?.has_limit || project.max_value !== projectLimit)) {
      latest = approverLimits = await saveProjectApproverLimit(uid, projectLimit);
    } else if (!projectApproverOn && project) {
      latest = approverLimits = await removeProjectApprover(uid);
    }
    applyApproverLimits(latest);
  }

  // The routes name a refused limit by its column; the fields here carry a
  // prefix (po_approver_max_amount) or another name (the project limit).
  function approverLimitErrors(data: Record<string, { message: string }>) {
    const mapped: Record<string, { message: string }> = {};
    for (const [key, value] of Object.entries(data)) {
      if ((PO_LIMIT_COLUMNS as readonly string[]).includes(key)) {
        mapped[`po_approver_${key}`] = value;
      } else if (key === "max_value") {
        mapped[PROJECT_LIMIT_FIELD] = value;
      } else {
        mapped[key] = value;
      }
    }
    return mapped;
  }

  function adminProfilePayload() {
    if (!isLimitedEditor) return item;
    const fieldNames = [
      ...(hasHrClaim ? HR_EDITABLE_FIELDS : []),
      ...(canEditOpeningFields ? TIME_OFF_MANAGER_EDITABLE_FIELDS : []),
    ];
    return [...new Set(fieldNames)].reduce<Record<string, unknown>>((payload, fieldName) => {
      payload[fieldName] = item[fieldName];
      return payload;
    }, {});
  }

  function errorData(error: unknown): Record<string, { message: string }> {
    if (
      typeof error === "object" &&
      error !== null &&
      "data" in error &&
      typeof error.data === "object" &&
      error.data !== null &&
      "data" in error.data &&
      typeof error.data.data === "object" &&
      error.data.data !== null
    ) {
      return error.data.data as Record<string, { message: string }>;
    }

    return {};
  }

  async function reloadIdentity() {
    if (!data.id) return;
    try {
      const response = (await pb.send(`/api/admin_profiles/${data.id}/identity`, {
        method: "GET",
      })) as AdminProfileIdentityResponse;
      identity = response;
      identityLegacyUID = response.legacy_uid ?? "";
      identityErrors = {};
    } catch (error: unknown) {
      identityErrors = errorData(error);
      if (!identityErrors.global) {
        identityErrors.global = { message: "Failed to load identity details." };
      }
    }
  }

  async function saveIdentity() {
    if (!data.id) return;
    try {
      const response = (await pb.send(`/api/admin_profiles/${data.id}/identity`, {
        method: "POST",
        body: {
          legacy_uid: identityLegacyUID,
        },
      })) as AdminProfileIdentityResponse;
      identity = response;
      identityLegacyUID = response.legacy_uid ?? "";
      identityErrors = {};
      identityMessage = "Identity saved.";
    } catch (error: unknown) {
      identityMessage = "";
      identityErrors = errorData(error);
      if (!identityErrors.global) {
        identityErrors.global = { message: "Failed to save identity details." };
      }
    }
  }

  async function clearAuthorizedProvider(provider: AuthorizedProvider) {
    if (!data.id) return;
    try {
      const response = (await pb.send(
        `/api/admin_profiles/${data.id}/authorized_providers/${provider.id}/clear`,
        {
          method: "POST",
        },
      )) as AdminProfileIdentityResponse;
      identity = response;
      identityLegacyUID = response.legacy_uid ?? "";
      identityErrors = {};
      identityMessage = `${providerName(provider.provider)} provider cleared.`;
      pendingClearProviderId = null;
    } catch (error: unknown) {
      identityMessage = "";
      identityErrors = errorData(error);
      if (!identityErrors.global) {
        identityErrors.global = { message: "Failed to clear authorized provider." };
      }
    }
  }

  function providerName(provider: string): string {
    if (provider.trim() === "") return "Unknown";
    return provider.charAt(0).toUpperCase() + provider.slice(1);
  }

  async function save(event: Event) {
    event.preventDefault();
    if (!canEditAdminProfile) {
      return;
    }
    try {
      if (isLimitedEditor && (!data.editing || !data.id)) {
        errors = {
          global: { message: "This role can only update existing admin profiles." },
        };
        return;
      }

      syncOpeningDateError();
      if (
        errors.opening_date?.message === OPENING_DATE_ERROR_MESSAGE ||
        errors.opening_date?.message === OPENING_DATE_REQUIRED_MESSAGE
      ) {
        return;
      }
      // A project approver needs a limit; ask before saving anything.
      if (canSetApproverLimits && projectApproverOn && !validProjectLimit(projectLimit)) {
        setFieldError(PROJECT_LIMIT_FIELD, "A project approver needs a project approval limit.");
        return;
      }

      const payload = adminProfilePayload();

      if (isLimitedEditor) {
        await pb.send(`/api/admin_profiles/${data.id}/save_limited`, {
          method: "POST",
          body: {
            admin_profile: payload,
          },
        });
        await persistApproverLimits();
        if (item.uid === (pb.authStore.model?.id ?? "")) {
          await globalStore.refresh();
        }
        errors = {};
        goto(resolve("/admin_profiles/list"));
        return;
      }

      const endpoint =
        data.editing && data.id
          ? `/api/admin_profiles/${data.id}/save_with_claims`
          : "/api/admin_profiles/save_with_claims";
      // The server keeps the person's po_approver and project_authorization
      // assignments, whether or not they are in claim_ids.
      await pb.send(endpoint, {
        method: "POST",
        body: {
          admin_profile: payload,
          claim_ids: stagedClaimIds,
        },
      });

      await persistApproverLimits();
      await reloadUserClaims();
      if (item.uid === (pb.authStore.model?.id ?? "")) {
        await globalStore.refresh();
      }

      errors = {};
      goto(resolve("/admin_profiles/list"));
    } catch (error: unknown) {
      errors = approverLimitErrors(errorData(error));
      if (!errors.global) {
        errors.global = { message: "Failed to save changes. Please try again." };
      }
    }
  }

  $effect(() => {
    if (!canEditOpeningFields) return;
    syncOpeningDateError();
  });
</script>

<svelte:head>
  <style>
    form {
      max-width: 900px;
    }
  </style>
</svelte:head>

<form
  class="flex w-full flex-col items-center gap-2 p-2 max-lg:[&_button]:text-base max-lg:[&_input]:text-base max-lg:[&_label]:text-base max-lg:[&_select]:text-base max-lg:[&_textarea]:text-base"
  onsubmit={save}
>
  <div class="w/full grid grid-cols-1 gap-2 md:grid-cols-2">
    {#if canEditHrFields}
      <DsCheck bind:value={item.active as boolean} {errors} fieldName="active" uiName="Active" />
    {/if}

    {#if isAdmin}
      <DsTextInput
        bind:value={item.work_week_hours as number}
        {errors}
        fieldName="work_week_hours"
        uiName="Work Week Hours"
        type="number"
        step={1}
        min={0}
      />
    {/if}

    {#if canEditHrFields}
      <DsCheck bind:value={item.salary as boolean} {errors} fieldName="salary" uiName="Salary" />
      <DsCheck
        bind:value={item.off_rotation_permitted as boolean}
        {errors}
        fieldName="off_rotation_permitted"
        uiName="Off Rotation Permitted"
      />
    {/if}
    {#if isAdmin}
      <DsCheck
        bind:value={item.untracked_time_off as boolean}
        {errors}
        fieldName="untracked_time_off"
        uiName="Untracked Time Off"
      />
    {/if}
    {#if canEditHrFields}
      <DsCheck
        bind:value={item.time_sheet_expected as boolean}
        {errors}
        fieldName="time_sheet_expected"
        uiName="Time Sheet Expected"
      />
      <DsCheck
        bind:value={item.allow_personal_reimbursement as boolean}
        {errors}
        fieldName="allow_personal_reimbursement"
        uiName="Allow Personal Reimbursement"
      />

      <DsTextInput
        bind:value={item.default_charge_out_rate as number}
        {errors}
        fieldName="default_charge_out_rate"
        uiName="Default Charge Out Rate"
        type="number"
        step={0.01}
        min={0}
      />

      <DsSelector
        bind:value={item.skip_min_time_check as AdminProfilesAugmentedSkipMinTimeCheckOptions}
        items={[
          { id: "no", name: "No" },
          { id: "on_next_bundle", name: "On Next Bundle" },
          { id: "yes", name: "Yes" },
        ]}
        {errors}
        fieldName="skip_min_time_check"
        uiName="Skip Min Time Check"
      >
        {#snippet optionTemplate(item)}{item.name}{/snippet}
      </DsSelector>
    {/if}

    {#if canEditOpeningFields}
      <DsSelector
        bind:value={item.opening_date}
        items={openingDateOptions}
        {errors}
        fieldName="opening_date"
        uiName="Opening Date"
      >
        {#snippet optionTemplate(option)}{option.name}{/snippet}
      </DsSelector>
      <span class="w-full text-sm text-neutral-600">
        Leave blank only when both opening balances are zero.
      </span>
      {#if item.opening_date && !isValidPayrollOpeningDate(item.opening_date)}
        <span class="w-full text-sm text-amber-700">
          This profile has an invalid existing opening date. Choose a payroll Sunday before saving.
        </span>
      {/if}
    {/if}

    {#if canEditHrFields}
      <span
        class="flex w-full gap-2 {errors.personal_vehicle_insurance_expiry !== undefined
          ? 'bg-red-200'
          : ''}"
      >
        <label for="personal_vehicle_insurance_expiry">Personal Vehicle Insurance Expiry</label>
        <DsDateInput
          class="flex-1 md:flex-none"
          name="personal_vehicle_insurance_expiry"
          min={DATE_INPUT_MIN}
          max={dateInputMax}
          bind:value={item.personal_vehicle_insurance_expiry}
        />
        {#if errors.personal_vehicle_insurance_expiry !== undefined}
          <span class="text-red-600">{errors.personal_vehicle_insurance_expiry.message}</span>
        {/if}
      </span>
    {/if}

    {#if canEditOpeningFields}
      <DsTextInput
        bind:value={item.opening_op as number}
        {errors}
        fieldName="opening_op"
        uiName="Opening OP"
        type="number"
        step={0.1}
        min={0}
      />
      <DsTextInput
        bind:value={item.opening_ov as number}
        {errors}
        fieldName="opening_ov"
        uiName="Opening OV"
        type="number"
        step={0.01}
        min={0}
      />
    {/if}

    {#if canEditPayrollId}
      <DsTextInput
        bind:value={item.payroll_id as string}
        {errors}
        fieldName="payroll_id"
        uiName="Payroll ID"
      />
    {/if}

    {#if canEditHrFields}
      <DsTextInput
        bind:value={item.mobile_phone as string}
        {errors}
        fieldName="mobile_phone"
        uiName="Mobile Phone"
      />
      <DsTextInput
        bind:value={item.job_title as string}
        {errors}
        fieldName="job_title"
        uiName="Job Title"
      />

      <DsSelector
        bind:value={item.default_branch as string}
        items={availableBranches}
        {errors}
        fieldName="default_branch"
        uiName="Default Branch"
      >
        {#snippet optionTemplate(item)}{item.name}{/snippet}
      </DsSelector>
    {/if}
  </div>

  {#if canManageIdentity}
    <section class="mt-4 w-full space-y-3 rounded-sm border border-neutral-200 bg-neutral-50 p-3">
      <h2 class="text-lg font-semibold">Identity</h2>

      <div class="grid grid-cols-1 gap-2 md:grid-cols-[1fr_auto]">
        <DsTextInput
          bind:value={identityLegacyUID}
          errors={identityErrors}
          fieldName="legacy_uid"
          uiName="Legacy UID"
        />
        <span class="flex items-start">
          <DsActionButton action={saveIdentity} color="green">Save Identity</DsActionButton>
        </span>
      </div>

      {#if identityMessage}
        <span class="text-sm text-green-700">{identityMessage}</span>
      {/if}
      {#if identityErrors.global !== undefined}
        <span class="text-sm text-red-600">{identityErrors.global.message}</span>
      {/if}

      <div class="space-y-2">
        <h3 class="text-base font-semibold">Authorized Providers</h3>
        {#if identity === null}
          <span class="text-sm text-neutral-500">Loading providers…</span>
        {:else if identity.authorized_providers.length === 0}
          <span class="text-sm text-neutral-500">No authorized providers.</span>
        {:else}
          <div class="flex flex-col gap-2">
            {#each identity.authorized_providers as provider (provider.id)}
              <div
                class="grid grid-cols-1 gap-2 rounded-sm border border-neutral-200 bg-white p-2 md:grid-cols-[1fr_auto]"
              >
                <span class="min-w-0">
                  <span class="font-semibold">{providerName(provider.provider)}</span>
                  <span class="text-sm break-all text-neutral-600">{provider.provider_id}</span>
                </span>
                <span class="flex items-center gap-2">
                  {#if pendingClearProviderId === provider.id}
                    <DsActionButton action={() => clearAuthorizedProvider(provider)} color="red"
                      >Confirm Clear</DsActionButton
                    >
                    <DsActionButton action={() => (pendingClearProviderId = null)} color="neutral"
                      >Cancel</DsActionButton
                    >
                  {:else}
                    <DsActionButton
                      action={() => (pendingClearProviderId = provider.id)}
                      icon="mdi:link-off"
                      title="Clear provider"
                      color="red"
                    />
                  {/if}
                </span>
              </div>
            {/each}
          </div>
        {/if}
      </div>
    </section>
  {/if}

  {#if isAdmin}
    <!-- Claims section -->
    <div class="mt-4 w-full space-y-4">
      <div class="space-y-2">
        <h2 class="text-lg font-semibold">Claims</h2>
        <div class="flex flex-row flex-wrap gap-2">
          {#each stagedClaimIds as cid (cid)}
            <!-- po_approver and project_authorization follow the limits that
                 HR sets, so their chips sum up the limits and cannot be removed
                 here (descriptions/approver_claims_and_limits.md). -->
            {@const limitDriven = isLimitDrivenClaim(claimNameFor(cid))}
            <span class="flex items-center gap-1">
              <DsLabel
                tone={claimNameFor(cid) === PROJECT_AUTHORIZATION_CLAIM_NAME &&
                !approverLimits?.project_authorization?.has_limit
                  ? "warning"
                  : undefined}
                color={limitDriven ? "purple" : "cyan"}
                >{limitDriven ? limitDrivenClaimLabel(cid) : claimNameFor(cid)}
                {#if !limitDriven}
                  <DsActionButton
                    transparentBackground={true}
                    title="Remove claim"
                    color="red"
                    action={() => removeUserClaim(cid)}>x</DsActionButton
                  >
                {/if}
              </DsLabel>
            </span>
          {/each}
          {#if stagedClaimIds.length === 0}
            <span class="text-sm text-neutral-500">No claims assigned.</span>
          {/if}
        </div>

        <DsSelector
          bind:value={selectedClaimId}
          items={[{ id: "", name: "-- add claim --" }, ...availableClaims()]}
          {errors}
          fieldName="claim_to_add"
          uiName="Add Claim"
          disabled={availableClaims().length === 0}
        >
          {#snippet optionTemplate(item)}{item.name}{/snippet}
        </DsSelector>
      </div>
    </div>
  {/if}

  {#if canViewApproverLimits && data.editing}
    <div class="mt-4 w-full">
      <DSSection title="Approval limits">
        {#snippet actions()}
          <DSHelp doc="admin-profiles#set-approval-limits" label="Help" />
        {/snippet}
        {#if approverLimitsError}
          <DSCallout tone="danger">{approverLimitsError}</DSCallout>
        {:else if approverLimits === null}
          <span class="text-sm text-neutral-500">Loading approval limits…</span>
        {:else if !canSetApproverLimits}
          <!-- An admin without hr reads the limits in the claim chips above. -->
          <DSCallout tone="info">HR sets PO approver and project approval limits.</DSCallout>
        {:else}
          <div class="space-y-3">
            <!-- On gives the limits below and makes the person an approver; off
                 removes the approver with their limits. -->
            <DsCheck
              bind:value={poApproverOn}
              {errors}
              fieldName="po_approver_on"
              uiName="PO Approver"
            />
            {#if poApproverOn}
              <DSCard title="PO approver limits">
                <DsTextInput
                  bind:value={poApproverMaxAmount as number}
                  {errors}
                  fieldName="po_approver_max_amount"
                  uiName="Capital Max"
                  type="number"
                  min={0}
                  step={0.01}
                />

                <DsTextInput
                  bind:value={poApproverProjectMax as number}
                  {errors}
                  fieldName="po_approver_project_max"
                  uiName="Project Max"
                  type="number"
                  min={0}
                  step={0.01}
                />

                <DsTextInput
                  bind:value={poApproverSponsorshipMax as number}
                  {errors}
                  fieldName="po_approver_sponsorship_max"
                  uiName="Sponsorship Max"
                  type="number"
                  min={0}
                  step={0.01}
                />

                <DsTextInput
                  bind:value={poApproverStaffAndSocialMax as number}
                  {errors}
                  fieldName="po_approver_staff_and_social_max"
                  uiName="Staff and Social Max"
                  type="number"
                  min={0}
                  step={0.01}
                />

                <DsTextInput
                  bind:value={poApproverMediaAndEventMax as number}
                  {errors}
                  fieldName="po_approver_media_and_event_max"
                  uiName="Media and Event Max"
                  type="number"
                  min={0}
                  step={0.01}
                />

                <DsTextInput
                  bind:value={poApproverComputerMax as number}
                  {errors}
                  fieldName="po_approver_computer_max"
                  uiName="Computer Max"
                  type="number"
                  min={0}
                  step={0.01}
                />

                <div class="space-y-2">
                  <p class="font-semibold">Divisions for PO approval</p>
                  <div class="flex flex-wrap gap-2">
                    {#each poApproverDivisions as divisionId (divisionId)}
                      <DsLabel color="purple">
                        {divisionLabel(divisionId)}
                        <DsActionButton
                          transparentBackground={true}
                          title="Remove division"
                          color="red"
                          action={() => removeDivision(divisionId)}
                        >
                          x
                        </DsActionButton>
                      </DsLabel>
                    {/each}
                    {#if poApproverDivisions.length === 0}
                      <span class="text-sm text-neutral-500">All divisions</span>
                    {/if}
                  </div>

                  {#if divisionsIndex}
                    <DsAutoComplete
                      bind:value={poApproverDivisionsSearch}
                      index={divisionsIndex}
                      {errors}
                      fieldName="po_approver_division"
                      uiName="Add Division"
                      multi={true}
                      choose={addDivisionById}
                    >
                      {#snippet resultTemplate(option)}
                        {divisionDisplay(option)}
                      {/snippet}
                    </DsAutoComplete>
                  {:else}
                    <span class="text-sm text-neutral-500">Loading divisions…</span>
                  {/if}

                  {#if poApproverDivisionsError}
                    <span class="text-sm text-red-600">{poApproverDivisionsError.message}</span>
                  {/if}
                </div>
              </DSCard>
            {/if}

            <DsCheck
              bind:value={projectApproverOn}
              {errors}
              fieldName="project_approver_on"
              uiName="Project Approver"
            />
            {#if projectApproverOn}
              <ProjectLimitInput
                bind:value={
                  () => projectLimit,
                  (next) => {
                    projectLimit = next;
                    clearFieldError(PROJECT_LIMIT_FIELD);
                  }
                }
                uiName="Project Approval Limit"
                fieldName={PROJECT_LIMIT_FIELD}
                {errors}
                required
                noLimit
              />
            {/if}
          </div>
        {/if}
      </DSSection>
    </div>
  {/if}

  <div class="flex w-full flex-col gap-2 {errors.global !== undefined ? 'bg-red-200' : ''}">
    <span class="flex w-full gap-2">
      {#if canEditAdminProfile}
        <DsActionButton type="submit">Save</DsActionButton>
        <DsActionButton action="/admin_profiles/list">Cancel</DsActionButton>
      {:else}
        <DsActionButton action="/admin_profiles/list">Back</DsActionButton>
      {/if}
    </span>
    {#if errors.global !== undefined}
      <span class="text-red-600">{errors.global.message}</span>
    {/if}
  </div>
</form>
