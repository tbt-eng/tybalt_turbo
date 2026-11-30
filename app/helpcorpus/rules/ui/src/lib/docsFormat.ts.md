<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/docsFormat.ts","sha256":"241701b74351f7e13e131f27a936626dc8416837df08107c1d53091107d06666","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/docsFormat.ts

## Help links render with the link style

Lines 33-39

Asked as: help page link style; link looks like plain text; links not styled in help; help link class

Turbo renders every Markdown link in a Help page as an anchor with the class "link" and the given address. The link text keeps its inline formatting.

## Flow notes and details allow inline Markdown only

Lines 41-43

Asked as: flow note formatting; bold text in flow steps; markdown in flow details; no paragraphs in flow notes

Turbo parses the detail of a flow step and the text of a flow note as inline Markdown (bold, links and so on). It does not make paragraphs or lists from them.

## What's new headings carry the last commit they cover

Lines 45-49

Asked as: whats new commit suffix; commit hash in heading; whats new github link; to commit in whats new title

A What's new heading that ends with "(to <commit>)", where the commit is 8 to 40 hex characters, shows the title without that suffix. Turbo keeps the commit as the last commit that the week covers. It links the commit to the tbt-eng/tybalt_turbo repository on GitHub.

## Section anchors come from the heading text

Lines 51-57

Asked as: section anchor id; help heading anchor link; anchor from heading text; help section link broken

Each section's anchor id is its heading in lowercase. Apostrophes are dropped, and each run of other characters becomes a hyphen. Hyphens at the start and end are trimmed.

## Help page word count ignores numbers and symbols

Lines 59-61

Asked as: help word count wrong; numbers counted as words; word count help page; countWords numbers

Turbo counts a word in a Help page as a run that starts with a letter and continues with letters, digits, underscores, apostrophes or hyphens. Numbers alone do not count as words. Each section gets its own count, and the page gets a count of its whole source (countWords).

## A help doc needs a title and well-formed flow lines

Lines 63-121

Asked as: help doc fails to load; missing title in help doc; flow line error; Actor Step Detail format error

A help doc without a "# Title" line fails to load, with the error `Doc <slug> needs a "# Title" line`. A flow line that does not have exactly three non-empty parts fails with `A flow line needs "Actor | Step | Detail"`. Lines that start with "Note:" are notes, not steps.

## A flow code block becomes a step list

Lines 82-100

Asked as: flow code block not showing; steps not rendering in help; flow block becomes list; help code block as steps

In a Help page, a code block marked "flow" becomes a list of steps and notes. Other content around it becomes HTML blocks, and blank space between blocks is dropped.

## Help content before the first section is the page intro

Lines 102-135

Asked as: help intro text before section; content before first heading; second h1 in help page; page title in help doc

Turbo treats content before the first level-2 heading as the intro of a Help page. Content after a level-2 heading belongs to that section. Only the first level-1 heading becomes the title; a later level-1 heading stays in the content.

## Help sections have a word count and a page word count

Lines 122-135

Asked as: section word count; help section count missing intro; page word total help; intro words in count

Turbo gives each Help section a word count from its own text, and gives the page a count from the whole source. The intro text is in the page count only, not in a section count.

## Order of pages in the Help side navigation

Lines 145-159

Asked as: help menu order; help sidebar page order; proposals before project requests; glossary before whats new

Help lists the main pages in this order: start-here, time, purchase-orders, expenses, proposals, project-requests, rate-sheets, clients, absorb-proposals, computers, profile, glossary, whats-new. Proposals come before project requests. The glossary comes before What's new.

## Child pages sit under a parent page with a shorter label

Lines 163-180

Asked as: help subpage name shorter; child page label in help; review and track menu; close or cancel label

Help lists some pages under a parent page, with a shorter label. Examples: review-time shows as "Review and track" under time, and close-a-purchase-order shows as "Close or cancel" under purchase-orders. Project requests have the children Proposed rates, Project value and Approvers. Rate sheets have Periods, Duplicates, Codes and names, and Delete. Absorb proposals have Suggestions and History.

## Help places child pages after their parent

Lines 184-200

Asked as: child page position in help; subpage order under parent; help children sorted wrong; sub page after parent

A child page follows its parent page in Help. The children of one parent show in the order of the child list, not by title.

## Help puts unlisted pages before What's new, sorted by title

Lines 184-193

Asked as: unlisted help page position; help page missing from menu; extra help pages order; help page before whats new

A page that is not in the main page order goes just before What's new. Unlisted pages sort by title among themselves.

## Help navigation shows child pages indented with a short label

Lines 203-206

Asked as: help nav indent; sidebar subpage indentation; help menu short name; nested help page not indented

In the Help side navigation, a child page shows its short label and is indented. Any other page shows its own title and is not indented.

## Links in help popovers open in a new tab

Lines 208-221

Asked as: help popover link opens; link closes form; help link new tab; popover links lose work

A help popover sits over a form. Its links open in a new tab (target="_blank", rel="noopener"), so a person does not lose unsaved work. This applies to links in text blocks and in the steps and notes of flow blocks.

## A help reference with a missing page or section finds nothing

Lines 223-232

Asked as: help reference not found; broken help link section; page#section link empty; help section link finds nothing

A help reference has the form "page#section", such as "project-requests#approve-a-request". Turbo finds the section only when both the page and the section exist. If either is missing, it finds nothing.
