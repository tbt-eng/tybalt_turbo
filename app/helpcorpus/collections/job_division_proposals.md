<!-- `go run ./cmd/helpcollections` wrote this file from the migrations. Do not edit it. -->

# Collection: job_division_proposals

`job_division_proposals` is a collection of records. Turbo's screens reach it through PocketBase's API (`/api/collections/job_division_proposals/records`), and the rules below decide who may do each action there. A rule is a filter: a request passes when the filter is true. In a rule, `@request.auth` is the signed-in person, `@request.body` is what the request sends, and a plain name such as `uid` is a field of the record. These rules do not limit Turbo's own server code, such as a hook or a custom route.

## Who can list the records (list rule): job_division_proposals

```
@request.auth.id != ""
```

## Who can view one record (view rule): job_division_proposals

```
@request.auth.id != ""
```

## Who can create a record (create rule): job_division_proposals

No rule. Nobody can do this through the API, except a PocketBase superuser.

## Who can update a record (update rule): job_division_proposals

No rule. Nobody can do this through the API, except a PocketBase superuser.

## Who can delete a record (delete rule): job_division_proposals

No rule. Nobody can do this through the API, except a PocketBase superuser.

## Fields: job_division_proposals

| Field | Type | Details |
| --- | --- | --- |
| `id` | text | required; min 15; max 15; pattern "^[a-z0-9]+$" |
| `job` | relation | required; maxSelect 1; to `jobs`; cascadeDelete |
| `division` | relation | required; maxSelect 1; to `divisions` |
| `proposer` | relation | required; maxSelect 1; to `users` |
| `status` | select | required; values ["Open","Declined"]; maxSelect 1 |
| `decider` | relation | maxSelect 1; to `users` |
| `decided` | date |  |
| `decline_reason` | text | max 1000 |
| `created` | autodate | onCreate |
| `updated` | autodate | onCreate; onUpdate |

## Indexes: job_division_proposals

A unique index means that two records can't have the same values in its fields.

- `CREATE UNIQUE INDEX `idx_job_division_proposals_open` ON `job_division_proposals` (job, division) WHERE status = 'Open'`
- `CREATE INDEX `idx_job_division_proposals_status` ON `job_division_proposals` (status)`
