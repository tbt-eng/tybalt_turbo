import assert from "node:assert/strict";
import test from "node:test";
import { firstApproverChoice } from "../src/lib/poFirstApprover.ts";

const owner = "owner0000000001";
const pool = [{ id: "approver0000001" }, { id: "approver0000002" }];

test("a requester on the list is the approver", () => {
  // The list names the owner of a small PO after the pool.
  assert.deepEqual(firstApproverChoice([...pool, { id: owner }], owner, ""), {
    requesterQualifies: true,
    approver: owner,
  });
});

test("a requester on the list replaces an earlier selection", () => {
  assert.deepEqual(firstApproverChoice([...pool, { id: owner }], owner, "approver0000001"), {
    requesterQualifies: true,
    approver: owner,
  });
});

test("a requester who is no longer listed is not left assigned", () => {
  // The total went over the no-PO limit, so the list no longer names the owner.
  assert.deepEqual(firstApproverChoice(pool, owner, owner), {
    requesterQualifies: false,
    approver: "",
  });
});

test("a selection keeps while it is still listed", () => {
  assert.deepEqual(firstApproverChoice(pool, owner, "approver0000002"), {
    requesterQualifies: false,
    approver: "approver0000002",
  });
  assert.deepEqual(firstApproverChoice([{ id: "approver0000001" }], owner, "approver0000002"), {
    requesterQualifies: false,
    approver: "",
  });
});

test("an empty list or a blank requester assigns nobody", () => {
  assert.deepEqual(firstApproverChoice([], owner, ""), { requesterQualifies: false, approver: "" });
  assert.deepEqual(firstApproverChoice([{ id: "" }], "", ""), {
    requesterQualifies: false,
    approver: "",
  });
});
