<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/vendorDefaultCurrency.ts","sha256":"dca9786e9e3cee7e0d600e4f6d69a386ea544b9e915bd49cd2a912f467082df0","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/vendorDefaultCurrency.ts

## Vendor default currency is never enforced

Lines 1-5

Asked as: currency forced to vendor default; can't change currency from vendor; currency locked to vendor; why won't it let me pick currency

A vendor's default currency (vendorDefault) only prefills the currency of a new PO or expense and triggers a warning note. Turbo never forces a record to use it. A blank default means Turbo does not know it, so it prefills nothing and warns about nothing.

## What changes a vendor's default currency

Lines 4-5

Asked as: how to change vendor currency; set vendor's default currency; pin currency button; backfill vendor currency

The default currency changes only by the one-time backfill, the pin beside the currency input, or the vendor editor.

## Only new records get the vendor currency prefill

Lines 10-11

Asked as: old PO currency not updating; existing expense currency unchanged; saved record currency won't change; currency stays on old record

Turbo prefills the currency only on a new record (enabled). An existing record is never prefilled.

## Prefill needs a free currency selector

Lines 12-14

Asked as: currency dropdown greyed out; can't change currency on linked expense; currency field disabled; child PO currency locked

The currency selector counts as free only when the record is not a PO-linked expense, a child PO, a CAD-only payment type or a legacy PO. When it is not free, Turbo does not prefill the vendor's default currency.

## Prefill starts only after the vendor changes

Lines 29-31

Asked as: copied expense wrong currency; duplicated expense currency not changing; currency doesn't change until vendor picked; copy expense keeps currency

Turbo prefills only after the user picks a vendor different from the one the record started with. A copied expense starts with its original vendor, so it gets no prefill until the user changes the vendor.

## Vendor default fills the currency when conditions hold

Lines 32-33

Asked as: currency fills in automatically; currency changes when I pick vendor; why did currency switch by itself; currency auto set from vendor

While the user has not picked a currency by hand, the selector is free, a vendor is chosen and that vendor has a default currency, the field holds the vendor's default. The field updates when the user picks another vendor.

## Currency reverts when the default no longer applies

Lines 32-35

Asked as: currency went back to original; currency reset after changing vendor; vendor has no currency so it reverted; currency changed back on its own

When the new vendor has no default currency, or the selector stops being free, the field returns to the value it had before the first prefill. This happens only if Turbo had prefilled it.

## Picking a currency by hand ends prefill for good

Lines 34-35

Asked as: currency stopped following vendor; I chose currency and it stopped changing; currency no longer auto updates; stop automatic currency change

Once the user picks a currency by hand, Turbo stops prefilling that field for the rest of the session.

## Manual currency pick clears the prefilled marker

Lines 50-54

Asked as: my currency choice keeps sticking; currency won't change anymore after I select; manual currency choice remembered

When the user picks a currency by hand, Turbo marks the field as touched and forgets its prefilled value. Turbo never prefills that field again.

## Prefill does nothing while the vendor is unchanged

Lines 57-62

Asked as: same vendor currency not updating; copied expense currency unchanged; currency doesn't change for same vendor; no currency change without new vendor

On a new PO or expense, Turbo leaves the currency alone while the chosen vendor is the one the record started with. A copied expense starts with a vendor, so its currency stays until the user picks a different vendor.

## Prefill never runs on existing records or after a manual pick

Lines 57-58

Asked as: editing old PO currency won't change; saved expense won't auto currency; currency frozen on existing record

Turbo returns no currency change when the record is not new (enabled is false). It does the same once the user has picked a currency by hand (touched).

## Currency set by something else is not overwritten back

Lines 63-66

Asked as: linked PO changed my currency; currency jumped after linking PO; linked purchase order overwrote currency; currency reset by other field

If something else, such as the currency of a linked PO, changes the field after a prefill, Turbo forgets its prefill. It then does not restore the earlier value when the vendor default stops applying.

## Vendor default fills currency only with a vendor and a known default

Lines 67-71

Asked as: blank vendor default currency; no currency filled for vendor; vendor has no default currency; currency not filled when vendor blank

After the vendor changes, Turbo sets the currency to the vendor's default when the selector is free, a vendor is chosen and the vendor's default currency is not blank. If the currency already equals the default, Turbo changes nothing.

## Earlier value is saved only at the start of a prefill run

Lines 67-70

Asked as: what currency does it go back to; remembers my previous currency; saved earlier currency value; previous currency restore

Turbo records the currency held before the first prefill only when no prefill is active. A new vendor's default replaces the prefilled value without changing that saved earlier value. After something else sets the field, the next prefill saves the field's current value as the new earlier value.

## Currency returns to its earlier value when the default stops applying

Lines 72-75

Asked as: currency reverts to previous value; switch vendor restores currency; currency back to original value; vendor default removed currency reset

If Turbo had prefilled the currency and the vendor now has no default, no vendor is chosen or the selector is no longer free, Turbo restores the value the field held before the first prefill (baseline). If the field already holds that value, Turbo changes nothing.

## No change when no prefill is active

Lines 76-76

Asked as: currency unchanged without vendor default; field untouched when no default; currency stays same no prefill

If Turbo has not prefilled the currency and the default cannot apply, it leaves the field alone.

## Warning when currency differs from vendor default

Lines 80-84

Asked as: currency warning showing; currency mismatch warning; vendor currency note differs; orange currency warning

Turbo shows the warning only when the record's currency and the vendor's default are both filled in and differ. A blank on either side shows no warning.

## Vendor default currency warning text

Lines 86-88

Asked as: what does the currency warning say; check currency on quote message; vendor default currency message text; currency note wording

The warning says: "This vendor's default currency is <code>. Check the currency on the quote or invoice."

## Pin button titles for vendor default currency

Lines 90-93

Asked as: pin tooltip text; what does the pin mean; hover over currency pin; pin icon title

The pin beside the currency input reads "This is the vendor's default currency" when pinned. It reads "Make this the vendor's default currency" when not pinned.
