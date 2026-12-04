<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/docsFormat.ts","sha256":"fde660dcfe94da3bdd2a658348600b17a7d759a55c7766df22371106db047b26","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/docsFormat.ts

## Help links inside pages use the link style

Lines 33-39

Asked as: link style in help; help link looks wrong; markdown link appearance; anchor class link

Every Markdown link in a Help page is drawn as an anchor with the class "link". It keeps the address that the author wrote.

## Help links open the commit on GitHub

Lines 45-49

Asked as: what's new commit link; link to github commit; open commit on github; commit hash link

A What's new section links its last commit to https://github.com/tbt-eng/tybalt_turbo/commit followed by the commit hash (commitUrl).

## Help section links come from the section title

Lines 51-57

Asked as: help section link broken; link to help section; section anchor not working; link to help page section

The id of a help section is its title in lower case. Apostrophes are removed, other runs of characters that are not letters or digits become one hyphen, and hyphens at the start or end are trimmed. A reference such as "project-requests#approve-a-request" finds a page by its slug and a section by this id. It finds nothing when either is missing.

## Help word counts

Lines 59-61

Asked as: help word count wrong; how words are counted; numbers not counted as words; word count in help

Turbo counts a word as a run that starts with a letter and may contain letters, digits, underscores, apostrophes and hyphens. Numbers alone do not count as words.

## Help docs flow lines need Actor, Step and Detail

Lines 63-80

Asked as: flow line error; flow block error message; help flow line invalid; actor step detail format

A flow block in a help page has lines of the form "Actor | Step | Detail", or "Note: text". A line that does not have exactly 3 non-empty parts fails with the error 'A flow line needs "Actor | Step | Detail": <line>'. Blank lines are skipped.

## A flow block in Help becomes a step list

Lines 82-100

Asked as: flow steps in help; numbered steps in help; code block flow showing wrong; help steps not displaying

A code block marked "flow" in a Help page becomes a list of steps and notes (a flow block). Turbo shows the Markdown around it as ordinary text. Blank space between blocks is dropped.

## Help page needs a level-1 title

Lines 102-121

Asked as: help page missing title; doc needs title error; help page no heading; help page title error

A help page must have a "# Title" heading. The first level-1 heading becomes the page title. A page without one fails with the error 'Doc <slug> needs a "# Title" line'.

## Only the first level-1 heading is the page title

Lines 102-120

Asked as: wrong help page title; second heading in help; h1 shows as plain text; help page intro text

The first level-1 heading becomes the Help page title. A later level-1 heading is shown as ordinary text. A level-2 heading starts a new section, and text before the first level-2 heading is the page's introduction.

## What's new headings carry the last commit

Lines 105-120

Asked as: what's new week commit; commit hash in heading; to commit suffix in title; what's new heading parsing

A level-2 heading starts a new section of a help page. When the heading ends with "(to <8 to 40 hex characters>)", Turbo removes that part from the title and stores it as the last commit that the week covers (commit). Content before the first level-2 heading belongs to the page intro.

## Help page word count covers the whole source

Lines 126-133

Asked as: help page word total; page word count differs; word count for whole help page; section word count mismatch

A Help page's word count (words) counts the whole source text. Each section counts only its own text. The page count is not the sum of the section counts.

## Order of pages in Help

Lines 137-204

Asked as: help pages wrong order; order of help menu; help sidebar sequence; where help page appears

Help lists pages in the order of docPageOrder: start-here, time, purchase-orders, expenses, proposals, project-requests, division-proposals, rate-sheets, clients, absorb-proposals, computers, profile, glossary, whats-new. A child page follows its parent, in the order of the childDocPages list. A page in neither list goes just before What's new, sorted by title.

## Child pages show shorter labels and indent

Lines 162-210

Asked as: help sub page label; indented help menu item; short name in help menu; child page not indented

A page in childDocPages shows in the side navigation of Help with its short label, such as "Child POs" or "Close or cancel", and is indented. Other pages show their title and are not indented.

## Links in help popovers open in a new tab

Lines 212-225

Asked as: help link opens same tab; help popover link new tab; links in help popup; lost work clicking help link

In a help popover over a form, every link opens in a new tab (target=_blank, rel=noopener), including links in flow steps and notes, so that unsaved work is not lost.
