import assert from "node:assert/strict";
import test from "node:test";
import {
  VendorCurrencyPrefill,
  differsFromVendorDefault,
  type VendorCurrencyPrefillState,
} from "../src/lib/vendorDefaultCurrency.ts";

const CAD = "cad";
const USD = "usd";
const JPY = "jpy";

// Apply each state in turn, as the editor's $effect does, and return the
// field's value after each step.
function run(prefill: VendorCurrencyPrefill, steps: Omit<VendorCurrencyPrefillState, "current">[]) {
  let current = CAD;
  return steps.map((step) => {
    const next = prefill.next({ ...step, current });
    if (next !== null) current = next;
    return current;
  });
}

const base = { enabled: true, free: true, vendor: "", vendorDefault: "" };

test("picking a vendor fills its default, and the field follows the vendor", () => {
  const prefill = new VendorCurrencyPrefill("");
  assert.deepEqual(
    run(prefill, [
      base,
      { ...base, vendor: "v1", vendorDefault: USD },
      { ...base, vendor: "v2", vendorDefault: JPY },
      { ...base, vendor: "v3", vendorDefault: "" },
      { ...base, vendor: "", vendorDefault: "" },
    ]),
    [CAD, USD, JPY, CAD, CAD],
  );
});

test("a currency picked by hand ends the prefill", () => {
  const prefill = new VendorCurrencyPrefill("");
  assert.equal(prefill.next({ ...base, vendor: "v1", vendorDefault: USD, current: CAD }), USD);
  prefill.markTouched();
  assert.equal(prefill.next({ ...base, vendor: "v2", vendorDefault: JPY, current: CAD }), null);
});

test("an existing record is never prefilled", () => {
  const prefill = new VendorCurrencyPrefill("");
  assert.equal(
    prefill.next({ ...base, enabled: false, vendor: "v1", vendorDefault: USD, current: CAD }),
    null,
  );
});

test("the vendor a record starts with does not prefill it", () => {
  const prefill = new VendorCurrencyPrefill("v1");
  assert.equal(prefill.next({ ...base, vendor: "v1", vendorDefault: USD, current: CAD }), null);
  assert.equal(prefill.next({ ...base, vendor: "v2", vendorDefault: JPY, current: CAD }), JPY);
});

test("when the selector stops being free the prefill is undone, and comes back", () => {
  const prefill = new VendorCurrencyPrefill("");
  assert.deepEqual(
    run(prefill, [
      { ...base, vendor: "v1", vendorDefault: USD },
      { ...base, free: false, vendor: "v1", vendorDefault: USD },
      { ...base, vendor: "v1", vendorDefault: USD },
    ]),
    [USD, CAD, USD],
  );
});

test("a value set by something else is left alone", () => {
  const prefill = new VendorCurrencyPrefill("");
  assert.equal(prefill.next({ ...base, vendor: "v1", vendorDefault: USD, current: CAD }), USD);
  // A linked PO set the field to JPY and locked it.
  assert.equal(
    prefill.next({ ...base, free: false, vendor: "v1", vendorDefault: USD, current: JPY }),
    null,
  );
});

test("the warning needs a known default that differs", () => {
  assert.equal(differsFromVendorDefault(USD, CAD), true);
  assert.equal(differsFromVendorDefault(USD, USD), false);
  assert.equal(differsFromVendorDefault(USD, ""), false);
  assert.equal(differsFromVendorDefault("", USD), false);
});
