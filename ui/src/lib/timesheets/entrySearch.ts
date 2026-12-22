// Search your own time entries across weeks. The page asks PocketBase's
// collection API for time_entries, so the list rule of time_entries decides
// what a search can find. These helpers build the filter and read the result.
// They import nothing, so the node tests can load them.

export type EntrySearch = {
  // Free text. Each word must be in the entry's description, job number, job
  // description or client name.
  text: string;
  // YYYY-MM-DD, both inclusive.
  from: string;
  to: string;
  // Only work with no job: regular and training hours. Time off and payout
  // requests also have no job, and this leaves them out.
  noJob: boolean;
};

export type EntrySheet = {
  submitted?: boolean;
  approved?: string;
  rejected?: string;
  committed?: string;
};

export type EntrySheetStatus = "Not submitted" | "Pending" | "Approved" | "Rejected" | "Committed";

// One page of results. The page asks for one more page while a page is full.
export const ENTRY_SEARCH_PAGE_SIZE = 50;

// PocketBase refuses a filter longer than 3500 characters. Each word adds
// about 120, so a search uses its first words only.
export const ENTRY_SEARCH_MAX_WORDS = 10;

// The time types of work, the only ones that can have a job.
const WORK_TIME_TYPES = ["R", "RT"];

// The fields that a word can match.
const WORD_FIELDS = ["description", "job.number", "job.description", "job.client.name"];

function localDate(date: Date): string {
  const pad = (value: number) => String(value).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

// The last 12 months, to today.
export function defaultEntrySearchRange(reference = new Date()): { from: string; to: string } {
  const from = new Date(reference.getFullYear() - 1, reference.getMonth(), reference.getDate());
  // Feb 29 has no match a year earlier, and Date rolls it to Mar 1. Use Feb 28.
  if (from.getMonth() !== reference.getMonth()) from.setDate(0);
  return { from: localDate(from), to: localDate(reference) };
}

// The words of the search text, each once, ignoring case.
export function entrySearchWords(text: string): string[] {
  const seen = new Set<string>();
  const words: string[] = [];
  for (const word of text.trim().split(/\s+/)) {
    const key = word.toLowerCase();
    if (word === "" || seen.has(key)) continue;
    seen.add(key);
    words.push(word);
  }
  return words.slice(0, ENTRY_SEARCH_MAX_WORDS);
}

export function entrySearchDateError(from: string, to: string): string {
  if (!from || !to) return "Select both dates.";
  if (from > to) return "The start date must be on or before the end date.";
  return "";
}

// A % in a word would be a wildcard in PocketBase's ~ operator. Escape it so
// that the word matches as typed. PocketBase escapes _ itself.
function literal(word: string): string {
  return word.replace(/%/g, "\\%");
}

// The filter for pb.filter(expression, params). The values go in params, so
// pb.filter quotes them and a word can't change the expression.
export function entrySearchFilter(
  uid: string,
  search: EntrySearch,
): { expression: string; params: Record<string, string> } {
  const params: Record<string, string> = { uid, from: search.from, to: search.to };
  const parts = ["uid = {:uid}", "date >= {:from}", "date <= {:to}"];
  if (search.noJob) {
    const types = WORK_TIME_TYPES.map((code, index) => {
      params[`type${index}`] = code;
      return `time_type.code = {:type${index}}`;
    });
    parts.push("job = ''", `(${types.join(" || ")})`);
  }
  entrySearchWords(search.text).forEach((word, index) => {
    const key = `word${index}`;
    params[key] = literal(word);
    parts.push(`(${WORD_FIELDS.map((field) => `${field} ~ {:${key}}`).join(" || ")})`);
  });
  return { expression: parts.join(" && "), params };
}

// The status of an entry's time sheet, in the words of the time docs. The
// same order as the CSV download (app/routes/my_time_entries.sql): a rejected
// sheet stays submitted until it is recalled, so rejected comes before
// approved and pending.
export function entrySheetStatus(sheet: EntrySheet | undefined): EntrySheetStatus {
  if (!sheet) return "Not submitted";
  if (sheet.committed) return "Committed";
  if (sheet.rejected) return "Rejected";
  if (sheet.approved) return "Approved";
  if (sheet.submitted) return "Pending";
  return "Not submitted";
}

// The search as URL query parameters, so Back from a time sheet returns to
// the same search. Empty values are left out.
export function entrySearchParams(search: EntrySearch): URLSearchParams {
  const params = new URLSearchParams();
  if (search.text.trim()) params.set("q", search.text.trim());
  params.set("from", search.from);
  params.set("to", search.to);
  if (search.noJob) params.set("nojob", "1");
  return params;
}

// The search in the URL, or the default search when the URL has none.
export function readEntrySearch(params: URLSearchParams, reference = new Date()): EntrySearch {
  const range = defaultEntrySearchRange(reference);
  const date = (value: string | null, fallback: string) =>
    value && /^\d{4}-\d{2}-\d{2}$/.test(value) ? value : fallback;
  return {
    text: params.get("q") ?? "",
    from: date(params.get("from"), range.from),
    to: date(params.get("to"), range.to),
    noJob: params.get("nojob") === "1",
  };
}
