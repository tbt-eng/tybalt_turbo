<script lang="ts">
  import {
    DATE_INPUT_MIN,
    applyDefaultDivisionOnce,
    createJobCategoriesSync,
    dateInputMaxMonthsAhead,
    expenseAttachmentHref,
    formatJobLabel,
    formatCurrencyAmount,
    indicativeCadAmount,
    openExpenseAttachment,
    settlementToleranceBounds,
  } from "$lib/utilities";
  import { expenditureKinds as expenditureKindsStore } from "$lib/stores/expenditureKinds";
  import { currencies } from "$lib/stores/currencies";
  import { pb } from "$lib/pocketbase";
  import DSCurrencyInput from "$lib/components/DSCurrencyInput.svelte";
  import DsTextInput from "$lib/components/DSTextInput.svelte";
  import DsDateInput from "$lib/components/DSDateInput.svelte";
  import DsLabel from "$lib/components/DsLabel.svelte";
  import DsSelector from "$lib/components/DSSelector.svelte";
  import DsFileSelect from "$lib/components/DsFileSelect.svelte";
  import DSCallout from "$lib/components/DSCallout.svelte";
  import DSHelp from "$lib/components/DSHelp.svelte";
  import VendorInvoiceParts from "$lib/components/expenses/VendorInvoiceParts.svelte";
  import {
    invoiceIsBlank,
    loadVendorInvoice,
    loadVendorInvoiceByFile,
    partLocksDetails,
    type VendorInvoiceView,
  } from "$lib/components/expenses/vendorInvoice";
  import DsAutoComplete from "$lib/components/DSAutoComplete.svelte";
  import DivisionProposalAction from "$lib/components/jobs/DivisionProposalAction.svelte";
  import { divisionErrorCodes } from "$lib/divisionProposals";
  import { authStore } from "$lib/stores/auth";
  import { divisions } from "$lib/stores/divisions";
  import { goto } from "$app/navigation";
  import { resolve } from "$app/paths";
  import type { ExpensesPageData } from "$lib/svelte-types";
  import type {
    CategoriesResponse,
    ExpensesAllowanceTypesOptions,
    ExpensesRecord,
    ProfilesResponse,
  } from "$lib/pocketbase-types";
  import { ExpensesPaymentTypeOptions, isExpensesResponse } from "$lib/pocketbase-types";
  import DsActionButton from "./DSActionButton.svelte";
  import DSDefaultPin from "./DSDefaultPin.svelte";
  import CumulativePOOverflowModal from "./CumulativePOOverflowModal.svelte";
  import VendorSelector from "./VendorSelector.svelte";
  import DSRequiredLegend from "./DSRequiredLegend.svelte";
  import DSRequiredMark from "./DSRequiredMark.svelte";
  import { jobs } from "$lib/stores/jobs";
  import { untrack, type Snippet } from "svelte";
  import { expensesEditingEnabled } from "$lib/stores/appConfig";
  import { pinVendorDefaultCurrency, vendors } from "$lib/stores/vendors";
  import {
    VendorCurrencyPrefill,
    differsFromVendorDefault,
    vendorCurrencyPinTitles,
    vendorDefaultCurrencyWarning,
  } from "$lib/vendorDefaultCurrency";
  import { globalStore } from "$lib/stores/global";
  import DsEditingDisabledBanner from "./DsEditingDisabledBanner.svelte";
  import {
    defaultTaxCents,
    defaultTaxRegime,
    followingSubtotalCents,
    fromCents,
    paymentTypeHasTaxes,
    regimeFields,
    taxFieldLabels,
    taxProblems,
    taxRegimeOptions,
    toCents,
    type TaxCents,
    type TaxField,
    type TaxRegime,
  } from "$lib/expenseTaxes";
  import {
    defaultableExpensePaymentTypeOptions,
    isExpensePaymentType,
    selectableExpensePaymentTypeOptions,
  } from "$lib/expensePaymentTypes";

  // initialize the stores, noop if already initialized
  jobs.init();
  divisions.init();
  currencies.init();
  vendors.init();
  expenditureKindsStore.init();
  let { data, help }: { data: ExpensesPageData; help?: Snippet } = $props();

  type EditableExpenseFields = Pick<
    ExpensesRecord,
    | "uid"
    | "date"
    | "division"
    | "description"
    | "total"
    | "payment_type"
    | "job"
    | "category"
    | "kind"
    | "allowance_types"
    | "distance"
    | "cc_last_4_digits"
    | "currency"
    | "settled_total"
    | "purchase_order"
    | "vendor"
    | "tax_regime"
    | "subtotal"
    | "hst"
    | "gst"
    | "pst"
  > & {
    attachment?: string | File;
  };
  type ExpenseSavePayload = Partial<Omit<EditableExpenseFields, "attachment" | "tax_regime">> & {
    tax_regime?: TaxRegime;
    attachment?: string | File;
    source_expense?: string;
    vendor_invoice_number?: string;
    vendor_invoice_date?: string;
    vendor_invoice_total?: number;
  };
  // Vendor invoice details belong to the attached document, not the expense.
  // The edit loader copies them from the expense details endpoint.
  type VendorInvoiceFields = {
    vendor_invoice_number?: string;
    vendor_invoice_date?: string;
    vendor_invoice_total?: number;
  };

  let errors = $state({} as Record<string, { message: string; code?: string }>);
  let item = $state(untrack(() => data.item as EditableExpenseFields & typeof data.item));
  const loadedInvoice = untrack(() => data.item as VendorInvoiceFields);
  let vendorInvoice = $state({
    number: loadedInvoice.vendor_invoice_number ?? "",
    date: loadedInvoice.vendor_invoice_date ?? "",
    // Blank until entered: a 0 would read as an entered total.
    total: (loadedInvoice.vendor_invoice_total || "") as number | string,
  });

  // The invoice behind this expense, or behind the expense whose attachment a
  // bookkeeper is reusing, and every expense that shares it.
  let invoiceView = $state<VendorInvoiceView | null>(null);
  const invoiceSourceId = untrack(() =>
    data.editing ? (data.id ?? "") : (data.source_expense ?? ""),
  );
  if (invoiceSourceId) {
    loadVendorInvoice(invoiceSourceId)
      .then((view) => {
        invoiceView = view;
        // A reused invoice carries its details; show them instead of blanks.
        if (!data.editing) prefillVendorInvoice(view);
      })
      .catch(() => (invoiceView = null));
  }
  function prefillVendorInvoice(view: VendorInvoiceView) {
    if (vendorInvoice.number === "" && view.vendor_invoice_number !== "") {
      vendorInvoice = {
        number: view.vendor_invoice_number,
        date: view.vendor_invoice_date,
        total: view.vendor_invoice_total,
      };
    }
  }
  // A bookkeeper can also reuse an invoice by uploading its file again. Look the
  // file up when it is chosen, so the form shows the invoice it will be reused
  // for rather than blank fields.
  let lookedUpFile: File | null = null;
  $effect(() => {
    const attachment = item.attachment as unknown;
    if (!(attachment instanceof File) || attachment === lookedUpFile) return;
    if (!isBookKeeper || !invoiceFieldsShown) return;
    lookedUpFile = attachment;
    loadVendorInvoiceByFile(attachment)
      .then((view) => {
        if (lookedUpFile !== attachment) return;
        if (view.document) {
          invoiceView = view;
          prefillVendorInvoice(view);
        } else if (!data.editing) {
          invoiceView = null;
        }
      })
      .catch(() => {});
  });
  // Other expenses on the invoice. A submitted one locks the details, except
  // that a bookkeeper may fill in an invoice that has none yet.
  const invoiceOthers = $derived(
    invoiceView?.parts.filter((part) => part.id !== (data.editing ? data.id : "")) ?? [],
  );
  const invoiceLockingOthers = $derived(invoiceOthers.filter(partLocksDetails));
  const invoiceBlank = $derived(invoiceView !== null && invoiceIsBlank(invoiceView));
  const isBookKeeper = $derived($globalStore.claims.includes("book_keeper"));
  // The invoice fields show on every payment type that takes an attachment.
  // The details are required on OnAccount and optional on the rest.
  const invoiceFieldsShown = $derived(
    !["Allowance", "Mileage", "PersonalReimbursement"].includes(item.payment_type),
  );
  const invoiceRequired = $derived(item.payment_type === "OnAccount");
  const invoiceLocked = $derived(
    invoiceLockingOthers.length > 0 && !(invoiceBlank && isBookKeeper),
  );
  const dateInputMax = dateInputMaxMonthsAhead(15);

  // Taxes (issue 153, section 7). Amounts are edited in the expense's currency
  // and checked in whole cents by $lib/expenseTaxes, as the server checks them.
  // A regime the user hasn't picked follows the currency; a saved one stays.
  const loadedTaxes = untrack(() => data.item as Partial<ExpensesRecord>);
  let taxRegime = $state<TaxRegime | "">((loadedTaxes.tax_regime ?? "") as TaxRegime | "");
  let taxAmounts = $state<Record<TaxField, number | string>>({
    subtotal: loadedTaxes.subtotal ?? 0,
    hst: loadedTaxes.hst ?? 0,
    gst: loadedTaxes.gst ?? 0,
    pst: loadedTaxes.pst ?? 0,
  });
  // Plain, not state: only the handlers and the effect below read it.
  let taxRegimeChosen = untrack(() => taxRegime !== "");
  const hasTaxes = $derived(paymentTypeHasTaxes(item.payment_type));
  const shownTaxFields = $derived(taxRegime === "" ? [] : regimeFields(taxRegime));
  // The fields the regime hides count as 0, and are sent as 0.
  const taxCents = $derived.by<TaxCents>(() => {
    const cents = { subtotal: 0, hst: 0, gst: 0, pst: 0 };
    for (const field of shownTaxFields) cents[field] = toCents(taxAmounts[field]);
    return cents;
  });
  const taxErrors = $derived.by(() => {
    if (!hasTaxes) return {};
    const problems = taxProblems(taxRegime, toCents(item.total), taxCents);
    return Object.fromEntries(
      Object.entries(problems).map(([field, message]) => [field, { message: message as string }]),
    ) as Record<string, { message: string }>;
  });
  const taxHelp = $derived.by(() => {
    switch (taxRegime) {
      case "HST":
        return "HST is 13/113 of the total. For a tip or another rate, correct the HST and the subtotal follows. For PST only, such as insurance in Ontario, select GST and PST.";
      case "GST_PST":
        return "Enter the PST. GST/TPS is 5/105 of the total less PST. For a tip, lower GST/TPS. For PST only, such as insurance in Ontario, set GST/TPS to 0.";
      case "NO_CAD_TAX":
        return "No Canadian tax: the subtotal is the total. If the receipt shows Canadian tax, select HST or GST and PST.";
      default:
        return "";
    }
  });

  function setTaxCents(cents: TaxCents) {
    taxAmounts = {
      subtotal: fromCents(cents.subtotal),
      hst: fromCents(cents.hst),
      gst: fromCents(cents.gst),
      pst: fromCents(cents.pst),
    };
  }
  // The default amounts for the total. Under GST and PST the entered PST stays.
  function fillTaxDefaults() {
    if (taxRegime === "") return;
    const pst = taxRegime === "GST_PST" ? toCents(taxAmounts.pst) : 0;
    setTaxCents(defaultTaxCents(taxRegime, toCents(item.total), pst));
  }
  function setTotal(value: number | string) {
    item.total = value as number;
    fillTaxDefaults();
  }
  function setTaxRegime(value: string | number) {
    taxRegime = value as TaxRegime;
    taxRegimeChosen = true;
    setTaxCents(defaultTaxCents(taxRegime, toCents(item.total)));
  }
  // A changed tax amount moves the subtotal, so the amounts still add up. A
  // changed PST also refills GST from what remains. The field being typed in
  // keeps the value typed.
  function setTaxAmount(field: TaxField, value: number | string) {
    taxAmounts[field] = value;
    if (field === "subtotal" || taxRegime === "") return;
    const total = toCents(item.total);
    if (field === "pst") {
      const next = defaultTaxCents("GST_PST", total, toCents(value));
      taxAmounts.gst = fromCents(next.gst);
      taxAmounts.subtotal = fromCents(next.subtotal);
      return;
    }
    taxAmounts.subtotal = fromCents(followingSubtotalCents(taxRegime, total, taxCents));
  }
  // An expense without a chosen regime, new or saved before taxes existed,
  // takes the default of its currency and the default amounts of its total.
  $effect(() => {
    if (!hasTaxes || taxRegimeChosen) return;
    const regime = defaultTaxRegime(selectedCurrencyCode);
    if (untrack(() => taxRegime) === regime) return;
    untrack(() => {
      taxRegime = regime;
      fillTaxDefaults();
    });
  });
  let overflowModal: CumulativePOOverflowModal;

  let categories = $state([] as CategoriesResponse[]);
  let defaultPaymentTypeApplied = $state(false);
  const syncCategoriesForJob = createJobCategoriesSync((rows) => {
    categories = rows;
  });

  const selectedKindLabel = $derived.by(() => {
    const match = $expenditureKindsStore.items.find((k) => k.id === item.kind);
    if (match) return match.en_ui_label;
    // Fallback for blank kind (shouldn't happen after migration): derive from job presence.
    if (!item.purchase_order) {
      const hasJob = item.job && item.job !== "";
      const fallbackName = hasJob ? "project" : "capital";
      return (
        $expenditureKindsStore.items.find((k) => k.name === fallbackName)?.en_ui_label ?? "Unknown"
      );
    }
    return "Unknown";
  });
  const linkedPurchaseOrderNumber = $derived.by(() => {
    if (data.linked_purchase_order?.po_number) {
      return data.linked_purchase_order.po_number;
    }
    if (isExpensesResponse(item) && item.purchase_order !== "") {
      return item.expand.purchase_order.po_number;
    }
    return "";
  });
  const linkedPurchaseOrderType = $derived.by(() => {
    if (data.linked_purchase_order?.type) {
      return data.linked_purchase_order.type;
    }
    if (isExpensesResponse(item) && item.purchase_order !== "") {
      return item.expand.purchase_order.type;
    }
    return "";
  });
  const linkedPurchaseOrderUID = $derived.by(() => {
    if (data.linked_purchase_order?.uid) {
      return data.linked_purchase_order.uid;
    }
    if (isExpensesResponse(item) && item.purchase_order !== "") {
      return item.expand.purchase_order.uid;
    }
    return "";
  });
  const linkedPurchaseOrderStatus = $derived.by(() => data.linked_purchase_order?.status ?? "");
  const linkedRecurringRemainingOccurrences = $derived.by(
    () => data.linked_purchase_order?.recurring_remaining_occurrences ?? null,
  );
  const linkedRecurringExpectedOccurrences = $derived.by(
    () => data.linked_purchase_order?.recurring_expected_occurrences ?? null,
  );
  const linkedRemainingAmount = $derived.by(
    () => data.linked_purchase_order?.remaining_amount ?? null,
  );
  const authUserID = $derived.by(() => $authStore?.model?.id ?? "");
  const existingAttachmentHref = $derived.by(() =>
    data.editing && data.id !== null && item.attachment ? expenseAttachmentHref(data.id) : "",
  );
  const selectedCurrency = $derived.by(() =>
    $currencies.items.find((row) => row.id === item.currency),
  );
  const selectedCurrencyCode = $derived.by(() => selectedCurrency?.code ?? "CAD");
  const homeCurrency = $derived.by(() => $currencies.items.find((row) => row.code === "CAD"));
  const fixedHomePaymentType = $derived.by(
    () =>
      item.payment_type === "Allowance" ||
      item.payment_type === "FuelCard" ||
      item.payment_type === "Mileage" ||
      item.payment_type === "PersonalReimbursement",
  );
  const linkedPurchaseOrderCurrency = $derived.by(() => {
    if (data.linked_purchase_order?.currency) {
      return data.linked_purchase_order.currency;
    }
    if (isExpensesResponse(item) && item.purchase_order !== "") {
      return item.expand.purchase_order.currency ?? "";
    }
    return "";
  });
  // A PO's amounts are in its own currency. An expense must use that currency,
  // and a PO with expenses can't change it, so both totals share this code.
  const linkedPurchaseOrderCurrencyCode = $derived.by(() => {
    if (data.linked_purchase_order?.currency_code) {
      return data.linked_purchase_order.currency_code;
    }
    if (linkedPurchaseOrderCurrency === "") {
      return "CAD";
    }
    return $currencies.items.find((row) => row.id === linkedPurchaseOrderCurrency)?.code ?? "";
  });
  const currencySelectionDisabled = $derived.by(
    () => item.purchase_order !== "" || fixedHomePaymentType,
  );
  const showSettledTotalInput = $derived.by(
    () => selectedCurrencyCode !== "CAD" && item.payment_type === "Expense",
  );
  // The server wants an attachment except for these three payment types. An
  // older expense saved with a reason for its missing receipt needs none.
  const attachmentRequired = $derived.by(
    () =>
      !["Allowance", "Mileage", "PersonalReimbursement"].includes(item.payment_type) &&
      !(data.editing && (item.attachment_missing_reason ?? "").trim() !== ""),
  );
  const suggestedSettledTotal = $derived.by(() =>
    showSettledTotalInput
      ? indicativeCadAmount(Number(item.total ?? 0), selectedCurrency?.rate)
      : 0,
  );
  const settledTotalBounds = $derived.by(() => settlementToleranceBounds(suggestedSettledTotal));
  const settledTotalHelperText = $derived.by(() => {
    if (!showSettledTotalInput || suggestedSettledTotal <= 0) {
      return "Enter the final CAD settlement amount before submitting.";
    }

    return `Latest CAD equivalent: ${formatCurrencyAmount(suggestedSettledTotal, "CAD")} · allowed range ${formatCurrencyAmount(settledTotalBounds.min, "CAD")} to ${formatCurrencyAmount(settledTotalBounds.max, "CAD")}. Enter a settled CAD total in this range.`;
  });
  const nonOwnerEditMessage = "You can view this expense, but only its creator can edit it.";
  const effectiveOwnerID = $derived.by(() => {
    if (isExpensesResponse(item)) {
      return item.creator;
    }
    return item.uid;
  });
  const isEditingAnotherUsersExpense = $derived.by(
    () =>
      data.editing &&
      authUserID !== "" &&
      effectiveOwnerID !== "" &&
      effectiveOwnerID !== authUserID,
  );
  const isEligibleBookkeeperOnBehalfCreate = $derived.by(
    () =>
      !data.editing &&
      $globalStore.claims.includes("book_keeper") &&
      item.purchase_order !== "" &&
      linkedPurchaseOrderUID !== "" &&
      linkedPurchaseOrderUID !== authUserID &&
      linkedPurchaseOrderNumber !== "" &&
      (item.payment_type === "OnAccount" || item.payment_type === "CorporateCreditCard"),
  );

  const paymentTypeOptions = $derived.by(() => {
    return selectableExpensePaymentTypeOptions(
      $globalStore.allow_personal_reimbursement.value,
      item.payment_type,
    );
  });
  const defaultablePaymentTypeOptions = $derived.by(() =>
    defaultableExpensePaymentTypeOptions($globalStore.allow_personal_reimbursement.value),
  );
  const defaultExpensePaymentType = $derived(
    $globalStore.profile.default_expense_payment_type ?? "",
  );
  const selectedPaymentTypeIsPinned = $derived(
    defaultExpensePaymentType !== "" && defaultExpensePaymentType === item.payment_type,
  );
  const showPaymentTypePin = $derived(
    authUserID !== "" &&
      !isEditingAnotherUsersExpense &&
      isExpensePaymentType(item.payment_type) &&
      defaultablePaymentTypeOptions.some((option) => option.id === item.payment_type),
  );

  // create a local state object to hold the allowance types
  const allowanceTypes = $state({
    Breakfast: false,
    Lunch: false,
    Dinner: false,
    Lodging: false,
  });

  // The vendor's default currency: it prefills a new expense, a note warns
  // when the expense's currency differs, and the pin makes the expense's
  // currency the default. All three apply only where the currency selector
  // is free.
  const vendorDefaultCurrency = $derived.by(
    () =>
      ($vendors.items as { id: string; default_currency?: string }[]).find(
        (vendor) => vendor.id === (item.vendor ?? ""),
      )?.default_currency ?? "",
  );
  const vendorCurrencyApplies = $derived((item.vendor ?? "") !== "" && !currencySelectionDisabled);
  const currencyWarning = $derived.by(() => {
    if (!vendorCurrencyApplies || !differsFromVendorDefault(item.currency, vendorDefaultCurrency)) {
      return "";
    }
    const code = $currencies.items.find((row) => row.id === vendorDefaultCurrency)?.code ?? "";
    return code === "" ? "" : vendorDefaultCurrencyWarning(code);
  });
  const showVendorCurrencyPin = $derived(
    vendorCurrencyApplies &&
      item.currency !== "" &&
      $expensesEditingEnabled &&
      !isEditingAnotherUsersExpense,
  );
  const currencyPrefill = new VendorCurrencyPrefill(untrack(() => item.vendor ?? ""));
  $effect(() => {
    const next = currencyPrefill.next({
      enabled: !data.editing,
      free: !currencySelectionDisabled,
      vendor: item.vendor ?? "",
      vendorDefault: vendorDefaultCurrency,
      current: item.currency,
    });
    if (next !== null) item.currency = next;
  });

  // Watch for changes to the job and fetch categories accordingly
  $effect(() => {
    syncCategoriesForJob(item.job);
  });

  // Default division from caller's profile if creating and empty
  $effect(() => applyDefaultDivisionOnce(item, data.editing));

  $effect(() => {
    if (data.editing || defaultPaymentTypeApplied || item.purchase_order !== "") {
      return;
    }
    if (!isExpensePaymentType(defaultExpensePaymentType)) {
      return;
    }
    defaultPaymentTypeApplied = true;
    if (item.payment_type !== ExpensesPaymentTypeOptions.OnAccount) {
      return;
    }
    if (!defaultablePaymentTypeOptions.some((option) => option.id === defaultExpensePaymentType)) {
      return;
    }

    item.payment_type = defaultExpensePaymentType;
    defaultPaymentTypeApplied = true;
  });

  $effect(() => {
    if (item.purchase_order !== "") {
      if (linkedPurchaseOrderCurrency !== "" && item.currency !== linkedPurchaseOrderCurrency) {
        item.currency = linkedPurchaseOrderCurrency;
      }
      return;
    }

    if (item.currency !== "") {
      return;
    }

    // New records should persist an explicit CAD relation once currencies are
    // loaded, while legacy edited rows may continue to rely on blank=CAD.
    if (!data.editing && homeCurrency?.id) {
      item.currency = homeCurrency.id;
      return;
    }

    if (!currencySelectionDisabled) {
      return;
    }
    item.currency = homeCurrency?.id ?? "";
  });

  async function save(event: Event) {
    event.preventDefault();
    if (isEditingAnotherUsersExpense) {
      errors = {
        ...errors,
        global: {
          code: "not_owner",
          message: nonOwnerEditMessage,
        },
      };
      return;
    }
    // pay_period_ending is server-managed and must not be sent from the editor.
    const payload: ExpenseSavePayload = {
      uid: item.uid,
      date: item.date,
      division: item.division,
      description: item.description,
      total: item.total,
      payment_type: item.payment_type,
      job: item.job,
      category: item.category,
      kind: item.kind,
      allowance_types: item.allowance_types,
      distance: item.distance,
      cc_last_4_digits: item.cc_last_4_digits,
      currency: item.currency,
      settled_total: item.settled_total,
      purchase_order: item.purchase_order,
      vendor: item.vendor,
    };
    // `attachment` is intentionally the expense editor's request field even
    // though the uploaded file is stored on expense_documents. The user is
    // editing an expense and should not need to know about the document storage
    // collection. The backend treats this as a virtual input: it validates the
    // expense, creates or reuses the document row, links attachment_document,
    // and rolls everything back together if the expense save fails.
    //
    // Do not change this to a direct client upload to expense_documents unless
    // the backend grows an equivalent transactional API. A direct document write
    // would make it much easier to create orphaned documents or bypass the
    // source_expense, duplicate-file, PO-backed reuse, and permission rules.
    const attachment = item.attachment as string | File;
    if ((typeof File !== "undefined" && attachment instanceof File) || attachment === "") {
      payload.attachment = attachment;
    }
    if (!data.editing) {
      payload.uid = isEligibleBookkeeperOnBehalfCreate ? linkedPurchaseOrderUID : authUserID;
    }
    if (data.source_expense) {
      payload.source_expense = data.source_expense;
    }
    // The server refuses taxes that break the rules of their regime. The tax
    // fields already show what doesn't add up, so don't send them.
    if (hasTaxes) {
      if (Object.keys(taxErrors).length > 0) {
        errors = {
          ...errors,
          global: { code: "taxes", message: "Correct the taxes before you save." },
        };
        return;
      }
      payload.tax_regime = taxRegime as TaxRegime;
      payload.subtotal = fromCents(taxCents.subtotal);
      payload.hst = fromCents(taxCents.hst);
      payload.gst = fromCents(taxCents.gst);
      payload.pst = fromCents(taxCents.pst);
    }
    // Send the invoice details only when they are filled in. Left out, the
    // server keeps the document's details, so a reused invoice carries them.
    if (
      invoiceFieldsShown &&
      (vendorInvoice.number !== "" || vendorInvoice.date !== "" || vendorInvoice.total)
    ) {
      payload.vendor_invoice_number = vendorInvoice.number;
      payload.vendor_invoice_date = vendorInvoice.date;
      payload.vendor_invoice_total = Number(vendorInvoice.total || 0);
    }

    // if the job is empty, set the category to empty
    if (payload.job === "") {
      payload.category = "";
    }
    // if the payment_type is not CorporateCreditCard, then the cc_last_4_digits
    // should be empty
    if (payload.payment_type !== "CorporateCreditCard") {
      payload.cc_last_4_digits = "";
    }

    try {
      if (data.editing && data.id !== null) {
        await pb.send(`/api/expenses/${data.id}`, {
          method: "PATCH",
          body: payload,
        });
      } else {
        await pb.send("/api/expenses", {
          method: "POST",
          body: payload,
        });
      }

      errors = {};
      goto(resolve("/expenses/list"));
    } catch (err: unknown) {
      const error = err as {
        data?: {
          data?: Record<string, { message: string; code?: string; data?: Record<string, string> }>;
        };
      };
      // Check if this is a cumulative PO overflow error
      if (error.data?.data?.total?.code === "cumulative_po_overflow") {
        // Show the child PO creation modal populated with relevant data
        const errorData = error.data.data.total.data!;
        overflowModal?.openModal({
          parent_po: errorData.purchase_order,
          parent_po_number: errorData.po_number,
          po_total: parseFloat(errorData.po_total),
          overflow_amount: parseFloat(errorData.overflow_amount),
          currency_code: linkedPurchaseOrderCurrencyCode,
        });
      } else {
        errors = error.data?.data ?? {};
      }
    }
  }

  async function pinVendorCurrency() {
    if ((item.vendor ?? "") === "" || item.currency === "") return;
    try {
      await pinVendorDefaultCurrency(item.vendor as string, item.currency);
      if (errors.global?.code === "vendor_currency_save_failed") {
        const remainingErrors = { ...errors };
        delete remainingErrors.global;
        errors = remainingErrors;
      }
    } catch {
      errors = {
        ...errors,
        global: {
          code: "vendor_currency_save_failed",
          message: "Could not save the vendor's default currency.",
        },
      };
    }
  }

  async function pinCurrentPaymentType() {
    if (!isExpensePaymentType(item.payment_type) || authUserID === "") {
      return;
    }

    try {
      const profile = await pb
        .collection("profiles")
        .getFirstListItem<ProfilesResponse>(pb.filter("uid={:uid}", { uid: authUserID }), {
          requestKey: null,
        });
      await pb.collection("profiles").update(
        profile.id,
        {
          default_expense_payment_type: item.payment_type,
        },
        { requestKey: null },
      );
      globalStore.setDefaultExpensePaymentType(item.payment_type);
      if (errors.global?.code === "default_payment_type_save_failed") {
        const remainingErrors = { ...errors };
        delete remainingErrors.global;
        errors = remainingErrors;
      }
    } catch {
      errors = {
        ...errors,
        global: {
          code: "default_payment_type_save_failed",
          message: "Could not save your default payment type.",
        },
      };
    }
  }
</script>

<CumulativePOOverflowModal bind:this={overflowModal} />

{#if !$expensesEditingEnabled}
  <DsEditingDisabledBanner
    message="Expense editing is currently disabled during a system transition."
  />
{/if}

<form
  class="flex w-full flex-col items-center gap-2 p-2 max-lg:[&_button]:text-base max-lg:[&_input]:text-base max-lg:[&_label]:text-base max-lg:[&_select]:text-base max-lg:[&_textarea]:text-base"
  enctype="multipart/form-data"
  onsubmit={save}
>
  <div class="flex w-full items-center gap-2">
    <h1 class="min-w-0 flex-1 text-xl font-bold text-neutral-800">
      {#if data.editing}
        Editing Expense
      {:else}
        Create Expense
      {/if}
    </h1>
    {@render help?.()}
  </div>
  <div class="w-full">
    <DSRequiredLegend />
  </div>

  {#if isEditingAnotherUsersExpense}
    <div class="w-full rounded-sm border border-amber-300 bg-amber-100 p-2 text-sm text-amber-900">
      {nonOwnerEditMessage}
    </div>
  {/if}

  <span class="flex w-full gap-2 {errors.date !== undefined ? 'bg-red-200' : ''}">
    <label for="date">Date<DSRequiredMark /></label>
    <DsDateInput
      class="flex-1 md:flex-none"
      name="date"
      required
      min={DATE_INPUT_MIN}
      max={dateInputMax}
      bind:value={item.date}
    />
    {#if errors.date !== undefined}
      <span class="text-red-600">{errors.date.message}</span>
    {/if}
  </span>

  {#if item.purchase_order !== "" && linkedPurchaseOrderNumber}
    <span class="flex w-full gap-2">
      <DsLabel color="cyan">PO {linkedPurchaseOrderNumber}</DsLabel>
    </span>
  {/if}
  {#if item.purchase_order !== "" && linkedPurchaseOrderType === "One-Time"}
    <span
      class="w-full rounded-sm border border-amber-300 bg-amber-50 px-2 py-1 text-sm text-amber-900"
    >
      This PO will be closed after any expense is committed.
    </span>
  {/if}
  {#if item.purchase_order !== "" && linkedPurchaseOrderType === "Recurring" && linkedRecurringRemainingOccurrences !== null}
    <span
      class="w-full rounded-sm border border-cyan-300 bg-cyan-50 px-2 py-1 text-sm text-cyan-900"
    >
      {#if linkedRecurringExpectedOccurrences}
        {linkedRecurringRemainingOccurrences} of {linkedRecurringExpectedOccurrences} expenses remaining
        before this PO closes.
      {:else}
        {linkedRecurringRemainingOccurrences} expense{linkedRecurringRemainingOccurrences === 1
          ? ""
          : "s"} remaining before this PO closes.
      {/if}
    </span>
  {/if}
  {#if item.purchase_order !== "" && linkedPurchaseOrderType === "Cumulative" && linkedPurchaseOrderStatus !== "Closed" && linkedRemainingAmount !== null}
    <span
      class="w-full rounded-sm border border-cyan-300 bg-cyan-50 px-2 py-1 text-sm text-cyan-900"
    >
      Provisional Remaining: {formatCurrencyAmount(
        linkedRemainingAmount,
        linkedPurchaseOrderCurrencyCode,
      )} (includes uncommitted expenses)
    </span>
  {/if}

  <div class="flex w-full flex-col gap-1 {errors.kind !== undefined ? 'bg-red-200' : ''}">
    <div class="flex items-center gap-3">
      <label for="expense-kind">Kind</label>
      <DsLabel color="cyan">{selectedKindLabel}</DsLabel>
    </div>
    {#if errors.kind !== undefined}
      <span class="text-red-600">{errors.kind.message}</span>
    {/if}
  </div>

  {#snippet proposeDivision()}
    <DivisionProposalAction job={item.job as string} division={item.division as string} />
  {/snippet}
  {#if $divisions.index !== null}
    <DsAutoComplete
      bind:value={item.division as string}
      index={$divisions.index}
      {errors}
      fieldName="division"
      uiName="Division"
      required
      errorAction={errors.division?.code === divisionErrorCodes.division
        ? proposeDivision
        : undefined}
    >
      {#snippet resultTemplate(item)}{item.code} - {item.name}{/snippet}
    </DsAutoComplete>
  {/if}

  <DsSelector
    bind:value={item.payment_type as string}
    items={paymentTypeOptions}
    {errors}
    fieldName="payment_type"
    uiName="Payment Type"
  >
    {#snippet optionTemplate(item)}
      {item.name}
    {/snippet}
    {#snippet trailing()}
      {#if showPaymentTypePin}
        <DSDefaultPin
          pinned={selectedPaymentTypeIsPinned}
          pinnedTitle="This is your default payment type"
          unpinnedTitle="Use this payment type by default for new expenses"
          action={pinCurrentPaymentType}
        />
      {/if}
    {/snippet}
  </DsSelector>

  <!-- Job + category visibility rules:
   if a purchase order is present, keep Job locked to the PO but allow Category edits.
   Without a purchase order, show/edit these fields only for Allowance, Mileage,
   FuelCard, or PersonalReimbursement.
   -->
  {#if $jobs.index !== null}
    <DsAutoComplete
      bind:value={item.job as string}
      index={$jobs.index}
      {errors}
      fieldName="job"
      uiName="Job"
      errorAction={errors.job?.code === divisionErrorCodes.job ? proposeDivision : undefined}
      disabled={item.purchase_order !== "" ||
        !(
          item.payment_type === "Allowance" ||
          item.payment_type === "Mileage" ||
          item.payment_type === "FuelCard" ||
          item.payment_type === "PersonalReimbursement"
        )}
    >
      {#snippet resultTemplate(item)}{formatJobLabel(item)}{/snippet}
    </DsAutoComplete>
  {/if}

  {#if item.job !== "" && categories.length > 0}
    <DsSelector
      bind:value={item.category as string}
      items={categories}
      {errors}
      fieldName="category"
      uiName="Category"
      clear={true}
    >
      {#snippet optionTemplate(item: CategoriesResponse)}
        {item.name}
      {/snippet}
    </DsSelector>
  {/if}

  {#if item.payment_type === "Allowance"}
    <div
      class="flex w-full flex-col gap-2 {errors['allowance_types'] !== undefined
        ? 'bg-red-200'
        : ''}"
    >
      <span class="flex w-full gap-4">
        <label for="allowanceTypes">Type<DSRequiredMark /></label>
        {#each Object.keys(allowanceTypes) as type (type)}
          <span class="flex items-center gap-1">
            <input
              type="checkbox"
              checked={item.allowance_types.includes(type as ExpensesAllowanceTypesOptions)}
              onchange={(e) => {
                if ((e.target as HTMLInputElement).checked) {
                  item.allowance_types = [
                    ...item.allowance_types,
                    type as ExpensesAllowanceTypesOptions,
                  ];
                } else {
                  item.allowance_types = item.allowance_types.filter((t) => t !== type);
                }
              }}
            />
            {type}
          </span>
        {/each}
      </span>
      {#if errors["allowance_types"] !== undefined}
        <span class="text-red-600">{errors["allowance_types"].message}</span>
      {/if}
    </div>
  {:else}
    {#if item.payment_type === "CorporateCreditCard"}
      <DsTextInput
        bind:value={item.cc_last_4_digits as string}
        {errors}
        fieldName="cc_last_4_digits"
        uiName="Credit Card"
        required
        placeholder="Last 4 Digits of Corporate Credit Card"
      />
    {/if}

    <DsTextInput
      bind:value={item.description as string}
      {errors}
      fieldName="description"
      uiName="Description"
      required
    />

    {#if item.payment_type !== "Mileage"}
      <DSCurrencyInput
        bind:amount={() => item.total, setTotal}
        bind:currency={item.currency}
        items={$currencies.items}
        {errors}
        amountFieldName="total"
        currencyFieldName="currency"
        uiName="Total"
        required
        disabledCurrency={currencySelectionDisabled}
        homeEquivalent={selectedCurrency && selectedCurrency.code !== "CAD"
          ? Number(item.total ?? 0) * Number(selectedCurrency.rate ?? 1)
          : null}
        rate={selectedCurrency?.rate}
        rateDate={selectedCurrency?.rate_date}
        warning={currencyWarning}
        oncurrencychange={() => currencyPrefill.markTouched()}
      >
        {#snippet trailing()}
          {#if showVendorCurrencyPin}
            <DSDefaultPin
              pinned={item.currency === vendorDefaultCurrency}
              pinnedTitle={vendorCurrencyPinTitles.pinned}
              unpinnedTitle={vendorCurrencyPinTitles.unpinned}
              action={pinVendorCurrency}
            />
          {/if}
          {#if hasTaxes}
            <div class="shrink-0 md:pl-2">
              <DsSelector
                bind:value={() => taxRegime, setTaxRegime}
                items={taxRegimeOptions}
                errors={{ ...errors, ...taxErrors }}
                fieldName="tax_regime"
                uiName="Tax regime"
                required
              >
                {#snippet optionTemplate(option)}{option.name}{/snippet}
              </DsSelector>
            </div>
          {/if}
        {/snippet}
      </DSCurrencyInput>
      {#if hasTaxes}
        <!-- The subtotal and the tax fields of the regime. The others are 0. -->
        {#each shownTaxFields as field, index (field)}
          <DSCurrencyInput
            bind:amount={() => taxAmounts[field], (value) => setTaxAmount(field, value)}
            currency={item.currency}
            items={$currencies.items}
            errors={{ ...errors, ...taxErrors }}
            amountFieldName={field}
            currencyFieldName={`${field}_currency`}
            uiName={taxFieldLabels[field]}
            required
            disabledCurrency={true}
            helperText={index === shownTaxFields.length - 1 ? taxHelp : ""}
          />
        {/each}
      {/if}
      {#if showSettledTotalInput}
        <DSCurrencyInput
          bind:amount={item.settled_total}
          currency={homeCurrency?.id ?? ""}
          items={$currencies.items}
          {errors}
          amountFieldName="settled_total"
          currencyFieldName="settled_total_currency"
          uiName="Settled CAD Total"
          required
          disabledCurrency={true}
          helperText={settledTotalHelperText}
        />
      {/if}
      <VendorSelector
        bind:value={item.vendor as string}
        {errors}
        required={item.payment_type !== "PersonalReimbursement"}
      />
    {:else}
      <DsTextInput
        bind:value={item.distance as number}
        {errors}
        fieldName="distance"
        uiName="Distance"
        required
        placeholder="in kilometers"
        type="number"
        step={1}
        min={1}
      />
    {/if}

    <!--
      Keep fieldName="attachment" as a stable expense-form input, not as a
      storage contract. The backend converts this virtual request field into an
      expense_documents row and stores only the attachment_document relation on
      the expense. This keeps the UI simple and preserves transactional server
      validation around ownership, duplicate reuse, missing historical receipts,
      and rollback cleanup.
    -->
    <DsFileSelect
      bind:record={item}
      {errors}
      fieldName="attachment"
      uiName="Attachment"
      required={attachmentRequired}
      fileHref={existingAttachmentHref}
      fileAction={() => {
        if (!data.id) return;
        return openExpenseAttachment(data.id, item.attachment as string);
      }}
    />

    {#if invoiceFieldsShown}
      <!-- Vendor invoice details are stored on the attached document. They are
      required on on-account expenses and optional on the other types shown. -->
      {#if invoiceLocked && invoiceBlank}
        <DSCallout tone="warning" title="Only a bookkeeper can add these invoice details">
          This invoice has no details yet, and {invoiceLockingOthers.length === 1
            ? "another expense on it is"
            : `${invoiceLockingOthers.length} other expenses on it are`} already submitted.
        </DSCallout>
      {:else if invoiceLocked}
        <DSCallout tone="info" title="These invoice details are locked">
          {invoiceLockingOthers.length === 1
            ? "Another expense on this invoice is"
            : `${invoiceLockingOthers.length} other expenses on this invoice are`} submitted for approval
          against them.
        </DSCallout>
      {:else if invoiceBlank && invoiceOthers.length > 0}
        <DSCallout tone="warning" title="These details apply to every expense on this invoice">
          This invoice is already used by {invoiceOthers.length === 1
            ? "another expense"
            : `${invoiceOthers.length} other expenses`}, {invoiceLockingOthers.length} of them submitted.
          Check them below before saving.
        </DSCallout>
      {/if}
      <DsTextInput
        bind:value={vendorInvoice.number}
        {errors}
        fieldName="vendor_invoice_number"
        uiName="Invoice number"
        placeholder="As printed on the vendor's invoice"
        required={invoiceRequired}
        disabled={invoiceLocked}
      >
        {#snippet help()}
          <DSHelp doc="vendor-invoices#invoice-number" iconOnly />
        {/snippet}
      </DsTextInput>
      <span
        class="flex w-full gap-2 {errors.vendor_invoice_date !== undefined ? 'bg-red-200' : ''}"
      >
        <label for="vendor_invoice_date"
          >Invoice date{#if invoiceRequired}<DSRequiredMark />{/if}</label
        >
        <DsDateInput
          class="flex-1 md:flex-none"
          id="vendor_invoice_date"
          name="vendor_invoice_date"
          bind:value={vendorInvoice.date}
          disabled={invoiceLocked}
        />
        {#if errors.vendor_invoice_date !== undefined}
          <span class="text-red-600">{errors.vendor_invoice_date.message}</span>
        {/if}
      </span>
      <DSCurrencyInput
        bind:amount={vendorInvoice.total}
        currency={item.currency}
        items={$currencies.items}
        {errors}
        amountFieldName="vendor_invoice_total"
        currencyFieldName="vendor_invoice_currency"
        uiName="Invoice total"
        required={invoiceRequired}
        disabledCurrency={true}
        disabledAmount={invoiceLocked}
        helperText="The full invoice total, taxes included."
      />
      {#if invoiceView && invoiceOthers.length > 0}
        <VendorInvoiceParts
          invoice={invoiceView}
          currentExpenseId={data.editing ? (data.id ?? "") : ""}
        />
      {/if}
    {/if}
  {/if}

  <div class="flex w-full flex-col gap-2 {errors.global !== undefined ? 'bg-red-200' : ''}">
    <span class="flex w-full gap-2">
      {#if !isEditingAnotherUsersExpense}
        <DsActionButton type="submit">Save</DsActionButton>
      {/if}
      <DsActionButton action="/expenses/list"
        >{isEditingAnotherUsersExpense ? "Back" : "Cancel"}</DsActionButton
      >
    </span>
    {#if errors.global !== undefined}
      <span class="text-red-600">{errors.global.message}</span>
    {/if}
  </div>
</form>
