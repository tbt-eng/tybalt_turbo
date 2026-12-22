import assert from "node:assert/strict";
import test from "node:test";
import {
  ENTRY_SEARCH_MAX_WORDS,
  defaultEntrySearchRange,
  entrySearchDateError,
  entrySearchFilter,
  entrySearchParams,
  entrySearchWords,
  entrySheetStatus,
  readEntrySearch,
} from "../src/lib/timesheets/entrySearch.ts";

test("the default range is the last 12 months, to today", () => {
  assert.deepEqual(defaultEntrySearchRange(new Date(2026, 10, 17)), {
    from: "2025-11-17",
    to: "2026-11-17",
  });
  assert.deepEqual(defaultEntrySearchRange(new Date(2026, 0, 5)), {
    from: "2025-01-05",
    to: "2026-01-05",
  });
  // Feb 29 has no day a year earlier.
  assert.deepEqual(defaultEntrySearchRange(new Date(2028, 1, 29)), {
    from: "2027-02-28",
    to: "2028-02-29",
  });
});

test("the words are split on spaces, each once, ignoring case", () => {
  assert.deepEqual(entrySearchWords("  OSPE   board\tospe "), ["OSPE", "board"]);
  assert.deepEqual(entrySearchWords("   "), []);
  const many = Array.from({ length: ENTRY_SEARCH_MAX_WORDS + 3 }, (_, i) => `w${i}`).join(" ");
  assert.equal(entrySearchWords(many).length, ENTRY_SEARCH_MAX_WORDS);
});

test("both dates are required and must be in order", () => {
  assert.equal(entrySearchDateError("", "2026-01-01"), "Select both dates.");
  assert.equal(entrySearchDateError("2026-01-01", ""), "Select both dates.");
  assert.equal(
    entrySearchDateError("2026-02-01", "2026-01-01"),
    "The start date must be on or before the end date.",
  );
  assert.equal(entrySearchDateError("2026-01-01", "2026-01-01"), "");
});

test("the filter keeps to the person and the dates", () => {
  const { expression, params } = entrySearchFilter("u1", {
    text: "",
    from: "2025-11-17",
    to: "2026-11-17",
    noJob: false,
  });
  assert.equal(expression, "uid = {:uid} && date >= {:from} && date <= {:to}");
  assert.deepEqual(params, { uid: "u1", from: "2025-11-17", to: "2026-11-17" });
});

test("each word must match the description, job number, job or client", () => {
  const { expression, params } = entrySearchFilter("u1", {
    text: "ospe 24-321",
    from: "2025-11-17",
    to: "2026-11-17",
    noJob: false,
  });
  const fields = (key: string) =>
    `(description ~ {:${key}} || job.number ~ {:${key}} || job.description ~ {:${key}} || job.client.name ~ {:${key}})`;
  assert.equal(
    expression,
    `uid = {:uid} && date >= {:from} && date <= {:to} && ${fields("word0")} && ${fields("word1")}`,
  );
  assert.equal(params.word0, "ospe");
  assert.equal(params.word1, "24-321");
});

test("no job keeps to regular and training hours with no job", () => {
  const { expression, params } = entrySearchFilter("u1", {
    text: "",
    from: "2025-11-17",
    to: "2026-11-17",
    noJob: true,
  });
  assert.equal(
    expression,
    "uid = {:uid} && date >= {:from} && date <= {:to} && job = '' && (time_type.code = {:type0} || time_type.code = {:type1})",
  );
  assert.equal(params.type0, "R");
  assert.equal(params.type1, "RT");
});

test("a word is a value, not part of the expression", () => {
  const { expression, params } = entrySearchFilter("u1", {
    text: "x' || uid != '' 50%",
    from: "2025-11-17",
    to: "2026-11-17",
    noJob: false,
  });
  assert.ok(!expression.includes("'x"));
  assert.ok(!expression.includes("50"));
  assert.deepEqual(
    Object.keys(params).filter((key) => key.startsWith("word")),
    ["word0", "word1", "word2", "word3", "word4", "word5"],
  );
  // A % is escaped, so it is not a wildcard.
  assert.equal(params.word5, "50\\%");
});

test("the sheet status follows the CSV download", () => {
  assert.equal(entrySheetStatus(undefined), "Not submitted");
  assert.equal(entrySheetStatus({ submitted: false }), "Not submitted");
  assert.equal(entrySheetStatus({ submitted: true }), "Pending");
  assert.equal(entrySheetStatus({ submitted: true, approved: "2026-11-09" }), "Approved");
  // A rejected sheet stays submitted until it is recalled.
  assert.equal(
    entrySheetStatus({ submitted: true, approved: "2026-11-09", rejected: "2026-11-10" }),
    "Rejected",
  );
  assert.equal(
    entrySheetStatus({ submitted: true, approved: "2026-11-09", committed: "2026-11-12" }),
    "Committed",
  );
});

test("a search goes to the URL and back", () => {
  const search = { text: " ospe board ", from: "2025-01-01", to: "2025-12-31", noJob: true };
  const params = entrySearchParams(search);
  assert.equal(params.toString(), "q=ospe+board&from=2025-01-01&to=2025-12-31&nojob=1");
  assert.deepEqual(readEntrySearch(params), { ...search, text: "ospe board" });
});

test("a URL with no search, or bad dates, gets the default search", () => {
  const today = new Date(2026, 10, 17);
  assert.deepEqual(readEntrySearch(new URLSearchParams(""), today), {
    text: "",
    from: "2025-11-17",
    to: "2026-11-17",
    noJob: false,
  });
  assert.deepEqual(readEntrySearch(new URLSearchParams("from=yesterday&to=2026-13"), today), {
    text: "",
    from: "2025-11-17",
    to: "2026-11-17",
    noJob: false,
  });
});
