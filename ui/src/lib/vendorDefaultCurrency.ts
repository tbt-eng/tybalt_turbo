// A vendor's default currency (issue 223) prefills the currency of a new PO or
// expense, and a note warns when a record's currency differs from it. Blank
// means the default is not known, so it prefills nothing and warns about
// nothing. The default is never enforced. It changes only by the one-time
// backfill, the pin beside the currency input, or the vendor editor.
//
// This file has no imports so that node --test can load it.

export type VendorCurrencyPrefillState = {
  // The record is new. An existing record is never prefilled.
  enabled: boolean;
  // The currency selector is free: not a PO-linked expense, a child PO, a
  // CAD-only payment type or a legacy PO.
  free: boolean;
  // The vendor chosen now, blank for none.
  vendor: string;
  // That vendor's default currency id, blank when not known.
  vendorDefault: string;
  // The currency the field holds now.
  current: string;
};

// VendorCurrencyPrefill drives one currency field. Create one for each field
// that the vendor's default should fill: the currency of a PO or an expense
// now, and the vendor invoice currency of an expense document once #153
// lands. It holds plain state, not runes, so an $effect that calls next()
// depends only on what it passes in.
//
// The field follows the vendor once the user picks a vendor other than the
// one the record started with (a copied expense starts with one). From then,
// while the user has not chosen a currency by hand and the selector is free,
// the field holds the vendor's default. When the vendor has no default, or the
// selector stops being free, the field goes back to the value it had before
// the first prefill. A currency the user picks by hand ends the prefill for
// good.
export class VendorCurrencyPrefill {
  private readonly initialVendor: string;
  private picked = false;
  private touched = false;
  // The value this prefill put in the field, or null when the field holds
  // something else.
  private prefilled: string | null = null;
  // The value the field held before the first prefill.
  private baseline = "";

  constructor(initialVendor: string) {
    this.initialVendor = initialVendor;
  }

  // Call when the user picks a currency by hand.
  markTouched(): void {
    this.touched = true;
    this.prefilled = null;
  }

  // Returns the currency the field should hold now, or null to leave it.
  next(state: VendorCurrencyPrefillState): string | null {
    if (!state.enabled || this.touched) return null;
    if (!this.picked) {
      if (state.vendor === this.initialVendor) return null;
      this.picked = true;
    }
    // Something else set the field, such as the currency of a linked PO.
    if (this.prefilled !== null && state.current !== this.prefilled) {
      this.prefilled = null;
    }
    if (state.free && state.vendor !== "" && state.vendorDefault !== "") {
      if (this.prefilled === null) this.baseline = state.current;
      this.prefilled = state.vendorDefault;
      return state.current === state.vendorDefault ? null : state.vendorDefault;
    }
    if (this.prefilled !== null) {
      this.prefilled = null;
      return state.current === this.baseline ? null : this.baseline;
    }
    return null;
  }
}

// The warning shows when the record's currency differs from the vendor's
// known default.
export function differsFromVendorDefault(currency: string, vendorDefault: string): boolean {
  return currency !== "" && vendorDefault !== "" && currency !== vendorDefault;
}

export function vendorDefaultCurrencyWarning(vendorDefaultCode: string): string {
  return `This vendor's default currency is ${vendorDefaultCode}. Check the currency on the quote or invoice.`;
}

export const vendorCurrencyPinTitles = {
  pinned: "This is the vendor's default currency",
  unpinned: "Make this the vendor's default currency",
} as const;
