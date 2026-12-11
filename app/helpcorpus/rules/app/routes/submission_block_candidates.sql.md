<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/submission_block_candidates.sql","sha256":"ebeb280fdc2e71dc385174d60b6f532739d45f3ffd2732010030293352823195","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/submission_block_candidates.sql

## Who can be chosen as cover when blocking submissions

Lines 1-14

Asked as: who can cover submissions; eligible cover person; block submissions cover list; who receives blocked submissions

The list of possible covers (people who can receive a blocked manager's submissions) includes only people who pass four checks. They have an active admin profile (active = 1). They hold the tapr claim. They have not blocked submissions themselves (do_not_accept_submissions is not set). They are not the manager who is choosing.

## Order of the cover candidate list

Lines 3-15

Asked as: cover list order; sort cover candidates; candidates listed by surname; why is list in this order

Turbo sorts the possible covers by surname, then given name, then uid. Each entry shows the person's id, given name and surname.

## Cover candidates need an admin profile and the tapr claim

Lines 5-14

Asked as: missing from cover list; person not showing as cover; no admin profile cover; needs tapr claim to cover

A person with no admin profile does not appear as a possible cover. A person without the tapr claim does not appear either, even if their admin profile is active.

## Cover candidates without a block setting still qualify

Lines 7-7

Asked as: blank block setting cover; null do not accept submissions; not showing despite no block; empty blocking flag candidate

A person whose do_not_accept_submissions value is empty (null) counts as not blocking, so Turbo lists them as a possible cover. Only a set value excludes them.

## Manager is excluded from own cover candidates

Lines 8-8

Asked as: I cannot cover myself; my name not in cover list; manager as own cover; remove myself from covers

The manager choosing a cover never appears in their own list of candidates, because Turbo leaves out the person whose uid matches the manager's uid.
