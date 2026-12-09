// The taxes of an expense (issue 153, section 7): a tax regime, the subtotal
// before tax and the tax amounts in the total. All arithmetic is in whole
// cents, so half a cent rounds up exactly. The server checks the same rules in
// app/utilities/expense_taxes.go; keep the two in step.
//
// This file has no imports so that node --test can load it.

export type TaxRegime = "HST" | "GST_PST" | "NO_CAD_TAX";
export type TaxField = "subtotal" | "hst" | "gst" | "pst";

export const taxRegimeOptions: { id: TaxRegime; name: string }[] = [
  { id: "HST", name: "HST" },
  { id: "GST_PST", name: "GST and PST" },
  { id: "NO_CAD_TAX", name: "No Canadian tax" },
];

// The labels of the amount fields on the screen.
export const taxFieldLabels: Record<TaxField, string> = {
  subtotal: "Subtotal",
  hst: "HST",
  gst: "GST/TPS",
  pst: "PST (TVQ/QST)",
};

export function taxRegimeLabel(regime: string) {
  return taxRegimeOptions.find((option) => option.id === regime)?.name ?? "";
}

// Allowance, Mileage and PersonalReimbursement record no taxes.
export function paymentTypeHasTaxes(paymentType: string) {
  return !["Allowance", "Mileage", "PersonalReimbursement"].includes(paymentType);
}

// HST on a CAD expense, and no Canadian tax on any other currency. An empty
// currency code is CAD.
export function defaultTaxRegime(currencyCode: string): TaxRegime {
  return currencyCode === "" || currencyCode === "CAD" ? "HST" : "NO_CAD_TAX";
}

// The fields of a regime, in the order the editor shows them. The other tax
// fields must be 0.
export function regimeFields(regime: TaxRegime): TaxField[] {
  switch (regime) {
    case "HST":
      return ["subtotal", "hst"];
    case "GST_PST":
      return ["subtotal", "gst", "pst"];
    default:
      return ["subtotal"];
  }
}

export function toCents(amount: number | string | null | undefined): number {
  const value = Number(amount ?? 0);
  return Number.isFinite(value) ? Math.round(value * 100) : 0;
}

export function fromCents(cents: number): number {
  return cents / 100;
}

// The tax in a tax-included amount at numerator/denominator of the amount
// (13/113 for 13% HST, 5/105 for 5% GST), rounded to the nearest cent with
// half a cent rounded up.
export function includedTaxCents(amountCents: number, numerator: number, denominator: number) {
  if (amountCents <= 0) return 0;
  return Math.floor((2 * amountCents * numerator + denominator) / (2 * denominator));
}

export type TaxCents = { subtotal: number; hst: number; gst: number; pst: number };

// The default amounts of a regime for a total. Under GST_PST the PST can't be
// worked out from the total, so the user enters it, and GST comes from what
// remains: (total − PST) × 5 / 105. The subtotal is always what is left, so
// the amounts add up to the total.
export function defaultTaxCents(regime: TaxRegime, totalCents: number, pstCents = 0): TaxCents {
  switch (regime) {
    case "HST": {
      const hst = includedTaxCents(totalCents, 13, 113);
      return { subtotal: totalCents - hst, hst, gst: 0, pst: 0 };
    }
    case "GST_PST": {
      const gst = includedTaxCents(totalCents - pstCents, 5, 105);
      return { subtotal: totalCents - pstCents - gst, hst: 0, gst, pst: pstCents };
    }
    default:
      return { subtotal: totalCents, hst: 0, gst: 0, pst: 0 };
  }
}

// Whether the amounts are the ones Turbo fills in for the total, so the user
// has corrected nothing. Under GST_PST the entered PST is taken as given.
export function taxesAreDefault(regime: TaxRegime, totalCents: number, taxes: TaxCents) {
  const expected = defaultTaxCents(regime, totalCents, regime === "GST_PST" ? taxes.pst : 0);
  return (
    expected.subtotal === taxes.subtotal &&
    expected.hst === taxes.hst &&
    expected.gst === taxes.gst &&
    expected.pst === taxes.pst
  );
}

// The subtotal that makes the amounts add up after a tax amount changes.
export function followingSubtotalCents(regime: TaxRegime, totalCents: number, taxes: TaxCents) {
  switch (regime) {
    case "HST":
      return totalCents - taxes.hst;
    case "GST_PST":
      return totalCents - taxes.gst - taxes.pst;
    default:
      return totalCents;
  }
}

const labels: Record<TaxField, string> = {
  subtotal: "The subtotal",
  hst: "HST",
  gst: "GST/TPS",
  pst: "PST (TVQ/QST)",
};

function money(cents: number) {
  const sign = cents < 0 ? "-" : "";
  const abs = Math.abs(cents);
  return `${sign}${Math.floor(abs / 100)}.${String(abs % 100).padStart(2, "0")}`;
}

// The rules that taxes break against a total, keyed by field, as the server
// checks them. Empty when they keep them all.
export function taxProblems(
  regime: TaxRegime | "",
  totalCents: number,
  taxes: TaxCents,
): Partial<Record<TaxField | "tax_regime", string>> {
  if (regime === "") return { tax_regime: "Select the tax regime." };
  const problems: Partial<Record<TaxField | "tax_regime", string>> = {};
  const fields = regimeFields(regime);
  for (const field of ["subtotal", "hst", "gst", "pst"] as TaxField[]) {
    if (taxes[field] < 0) problems[field] = `${labels[field]} cannot be negative.`;
    else if (!fields.includes(field) && taxes[field] !== 0) {
      problems[field] = `${labels[field]} must be 0 with this tax regime.`;
    }
  }
  if (Object.keys(problems).length > 0) return problems;
  const sum = taxes.subtotal + taxes.hst + taxes.gst + taxes.pst;
  if (sum !== totalCents) {
    const difference = Math.abs(sum - totalCents);
    problems.subtotal = `The subtotal and taxes add up to ${money(sum)}, ${money(difference)} ${
      sum > totalCents ? "more" : "less"
    } than the total of ${money(totalCents)}.`;
  }
  return problems;
}
