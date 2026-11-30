<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/jobSearch.ts","sha256":"a599b8816c762bc545889eaadd4b47057aae6eeeebeffbefb67dd897d7f9f604","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/jobSearch.ts

## Jobs list and client Jobs tab search the same way

Lines 1-3

Asked as: client jobs tab search; same search on client page; jobs list search results differ; search jobs from client

The jobs list (/jobs/list) and the Jobs tab of a client use one shared search definition. The same words find the same jobs in both places.

## Job search matches the start of words in five fields

Lines 7-28

Asked as: search by client alias; find job by location; search job by description; partial word job search

A job search looks in the job number, description, location, client name and client alias (client_alias). Each word you type must match the start of a word in one of these fields (prefix: true). The client alias is searched but shown nowhere.

## A match in the job number ranks first

Lines 17-27

Asked as: job number ranked first; search results order; best match jobs top; job number not on top

Job search results are ordered best match first. A match in the job number counts three times as much as a match in another field (boost number: 3).

## Job search needs every word to match

Lines 23-25

Asked as: job search missing results; multiple words no results; search returns fewer jobs; every word must match

When you type several words, a job appears only if all of them match (combineWith: AND). A job that matches only some of the words does not appear.

## Job search needs at least 2 characters

Lines 30-44

Asked as: one letter job search; search does nothing; job list not filtering; short search shows all jobs

With fewer than 2 characters (JOB_SEARCH_MIN_LENGTH), Turbo does not search. Spaces at the start and end are not counted. It then shows every job in its normal order, not filtered.

## Job search covers only the jobs already loaded

Lines 33-46

Asked as: job not found in search; search missing old job; job from another page not found; search only loaded jobs

The search runs over the list of jobs already loaded. It builds its index from those jobs, and it returns only jobs from that list.
