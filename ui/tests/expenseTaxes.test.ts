import assert from "node:assert/strict";
import test from "node:test";
import {
  defaultTaxCents,
  defaultTaxRegime,
  followingSubtotalCents,
  includedTaxCents,
  paymentTypeHasTaxes,
  taxProblems,
  toCents,
  taxesAreDefault,
} from "../src/lib/expenseTaxes.ts";

test("HST on a total of 113.00 is 13.00, with a subtotal of 100.00", () => {
  assert.deepEqual(defaultTaxCents("HST", 11300), { subtotal: 10000, hst: 1300, gst: 0, pst: 0 });
});

test("GST and PST on a total of 112.00", () => {
  // PST 7.00 entered: GST 5.00 and subtotal 100.00.
  assert.deepEqual(defaultTaxCents("GST_PST", 11200, 700), {
    subtotal: 10000,
    hst: 0,
    gst: 500,
    pst: 700,
  });
  // PST left at 0: GST 5.33 and subtotal 106.67.
  assert.deepEqual(defaultTaxCents("GST_PST", 11200), {
    subtotal: 10667,
    hst: 0,
    gst: 533,
    pst: 0,
  });
});

test("a 1,130.00 invoice split as 600.00 and 530.00 carries HST of 69.03 and 60.97", () => {
  const first = defaultTaxCents("HST", 60000);
  const second = defaultTaxCents("HST", 53000);
  assert.equal(first.hst, 6903);
  assert.equal(second.hst, 6097);
  assert.equal(first.hst + second.hst, 13000);
  assert.equal(first.subtotal + first.hst, 60000);
  assert.equal(second.subtotal + second.hst, 53000);
});

test("half a cent rounds up and less than half rounds down", () => {
  // 50 cents × 13 / 113 = 5.75 cents: rounds up to 6.
  assert.equal(includedTaxCents(50, 13, 113), 6);
  // 113 cents × 13 / 113 = 13 cents exactly.
  assert.equal(includedTaxCents(113, 13, 113), 13);
  // 21 cents × 5 / 105 = 1 cent exactly; 10 cents gives 0.476 cents, down to 0.
  assert.equal(includedTaxCents(21, 5, 105), 1);
  assert.equal(includedTaxCents(10, 5, 105), 0);
  // 13/113 and 5/105 never land on exactly half a cent, so check the
  // half-up rule with 1/2: 0.5 cents rounds up to 1, and 1.5 cents to 2.
  assert.equal(includedTaxCents(1, 1, 2), 1);
  assert.equal(includedTaxCents(3, 1, 2), 2);
  // 0.49 cents rounds down: 49 cents × 1 / 100.
  assert.equal(includedTaxCents(49, 1, 100), 0);
  // 16.27 × 13 / 113 = 1.8717...: rounds to 1.87.
  assert.equal(includedTaxCents(1627, 13, 113), 187);
});

test("the default equals the tax on every subtotal from 0.01 to 1,000.00", () => {
  for (let subtotal = 1; subtotal <= 100000; subtotal++) {
    const hst = Math.floor((subtotal * 13 + 50) / 100);
    assert.equal(includedTaxCents(subtotal + hst, 13, 113), hst, `HST on ${subtotal}`);
    const gst = Math.floor((subtotal * 5 + 50) / 100);
    assert.equal(includedTaxCents(subtotal + gst, 5, 105), gst, `GST on ${subtotal}`);
  }
});

test("the subtotal follows a changed tax amount", () => {
  // A tip: the user lowers the HST on a 120.00 total to 13.00.
  assert.equal(
    followingSubtotalCents("HST", 12000, { subtotal: 0, hst: 1300, gst: 0, pst: 0 }),
    10700,
  );
  // Insurance in Ontario: PST and no GST.
  assert.equal(
    followingSubtotalCents("GST_PST", 10800, { subtotal: 0, hst: 0, gst: 0, pst: 800 }),
    10000,
  );
  assert.equal(
    followingSubtotalCents("NO_CAD_TAX", 5000, { subtotal: 0, hst: 0, gst: 0, pst: 0 }),
    5000,
  );
});

test("the regime defaults to HST on CAD and no Canadian tax otherwise", () => {
  assert.equal(defaultTaxRegime("CAD"), "HST");
  assert.equal(defaultTaxRegime(""), "HST");
  assert.equal(defaultTaxRegime("USD"), "NO_CAD_TAX");
});

test("Allowance, Mileage and PersonalReimbursement have no taxes", () => {
  for (const type of ["Allowance", "Mileage", "PersonalReimbursement"]) {
    assert.equal(paymentTypeHasTaxes(type), false);
  }
  for (const type of ["OnAccount", "Expense", "CorporateCreditCard", "FuelCard"]) {
    assert.equal(paymentTypeHasTaxes(type), true);
  }
});

test("taxProblems applies the server's rules", () => {
  assert.deepEqual(taxProblems("HST", 11300, defaultTaxCents("HST", 11300)), {});
  assert.deepEqual(taxProblems("", 11300, defaultTaxCents("HST", 11300)), {
    tax_regime: "Select the tax regime.",
  });
  assert.deepEqual(taxProblems("HST", 11300, { subtotal: 10000, hst: 1299, gst: 0, pst: 0 }), {
    subtotal: "The subtotal and taxes add up to 112.99, 0.01 less than the total of 113.00.",
  });
  assert.deepEqual(taxProblems("HST", 11300, { subtotal: 10000, hst: 1300, gst: 1, pst: 0 }), {
    gst: "GST/TPS must be 0 with this tax regime.",
  });
  assert.deepEqual(taxProblems("NO_CAD_TAX", 500, { subtotal: 600, hst: 0, gst: 0, pst: -100 }), {
    pst: "PST (TVQ/QST) cannot be negative.",
  });
  assert.deepEqual(taxProblems("GST_PST", 11200, { subtotal: 10100, hst: 0, gst: 500, pst: 700 }), {
    subtotal: "The subtotal and taxes add up to 113.00, 1.00 more than the total of 112.00.",
  });
});

test("amounts become cents without float error", () => {
  assert.equal(toCents(16.27), 1627);
  assert.equal(toCents("0.29"), 29);
  assert.equal(toCents(""), 0);
  assert.equal(toCents(16.26 + 0.01), 1627);
});

test("taxesAreDefault tells filled-in amounts from corrected ones", () => {
  // The amounts Turbo fills in for 113.00.
  assert.equal(taxesAreDefault("HST", 11300, { subtotal: 10000, hst: 1300, gst: 0, pst: 0 }), true);
  // HST corrected for a tip.
  assert.equal(
    taxesAreDefault("HST", 11300, { subtotal: 10300, hst: 1000, gst: 0, pst: 0 }),
    false,
  );
  // Under GST and PST the entered PST is taken as given.
  assert.equal(
    taxesAreDefault("GST_PST", 11200, { subtotal: 10000, hst: 0, gst: 500, pst: 700 }),
    true,
  );
  assert.equal(
    taxesAreDefault("GST_PST", 11200, { subtotal: 10100, hst: 0, gst: 400, pst: 700 }),
    false,
  );
  assert.equal(
    taxesAreDefault("NO_CAD_TAX", 5000, { subtotal: 5000, hst: 0, gst: 0, pst: 0 }),
    true,
  );
});
