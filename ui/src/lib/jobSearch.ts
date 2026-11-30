// The one definition of how a job search matches. The jobs list
// (/jobs/list) and the Jobs tab of a client both use it, so the same words
// find the same jobs in both places.
import MiniSearch from "minisearch";
import type { Options } from "minisearch";

// What a job search reads. client_alias is searched but shown nowhere.
export type JobSearchDocument = {
  id: string;
  number: string;
  description: string;
  location: string;
  client: string;
  client_alias: string;
};

// Every word must match the start of a word in one of the fields. A match in
// the number ranks first.
// eslint-disable-next-line @typescript-eslint/no-explicit-any
export const jobSearchIndexOptions: Options<any> = {
  fields: ["number", "description", "location", "client", "client_alias"],
  extractField: (document, fieldName) => (document as Record<string, unknown>)[fieldName] as string,
  searchOptions: {
    combineWith: "AND",
    prefix: true,
    boost: { number: 3 },
  },
};

// DSSearchList does not search on fewer characters than this.
export const JOB_SEARCH_MIN_LENGTH = 2;

// Returns a filter for a loaded list of jobs: the items that match the term,
// best match first, or every item in its own order when the term is too short
// to search.
export function createJobFilter<T extends { id: string }>(
  items: T[],
  toDocument: (item: T) => JobSearchDocument,
) {
  const index = new MiniSearch<JobSearchDocument>(jobSearchIndexOptions);
  index.addAll(items.map(toDocument));
  const byId = new Map(items.map((item) => [item.id, item]));
  return (all: T[], term: string): T[] => {
    if (term.trim().length < JOB_SEARCH_MIN_LENGTH) return all;
    return index.search(term).flatMap((result) => byId.get(result.id) ?? []);
  };
}
