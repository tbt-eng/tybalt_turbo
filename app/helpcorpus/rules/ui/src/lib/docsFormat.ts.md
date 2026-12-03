<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/docsFormat.ts","sha256":"c85d9b9753a20d54425f1c9119dd5af53e5b0a363b9a298c15ffca67c8129c85","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/docsFormat.ts

## Links in help pages use the link style

Lines 33-39

Asked as: help page link style; links look plain; link class anchor; markdown link looks wrong

Turbo shows every Markdown link in a help page as an anchor with the class 'link'.

## What's new sections link to their last commit

Lines 45-49

Asked as: what's new commit link; which commit is this week; commit hash in heading; link to github commit

A What's new heading that ends with "(to <commit hash>)" has that hash as the last commit the week covers. The hash must be 8 to 40 hex characters. The commit link points to the tbt-eng/tybalt_turbo repository on GitHub. A heading without such a hash has no commit.

## Section ids are lowercase slugs

Lines 51-57

Asked as: section anchor id; heading id format; section link not working; slug for heading

A section id (slugify) is the title in lowercase. Apostrophes (' and ’) are removed. Each run of other characters that are not a-z or 0-9 becomes one hyphen, and hyphens at the start and end are removed. A help reference such as 'project-requests#approve-a-request' uses this id.

## Help page word counts count only words that start with a letter

Lines 59-61

Asked as: help page word count; how many words page; word count wrong; numbers not counted words

The word count of a page or section counts only words that start with a letter A-Z. Numbers alone are not counted. Letters, digits, underscores, apostrophes and hyphens continue a word. A section's count uses only its own text.

## Flow blocks need Actor | Step | Detail lines

Lines 64-80

Asked as: flow block format error; flow line needs three parts; actor step detail error; flow line parse failed

A code block marked 'flow' in a help page shows as a flow of steps. Each line must have exactly three non-empty parts separated by '|': Actor, Step and Detail. Otherwise the parser fails with 'A flow line needs "Actor | Step | Detail": <line>'. Blank lines are skipped.

## Flow notes start with Note:

Lines 69-72

Asked as: flow note line; note in flow steps; note prefix flow; flow note not showing

A flow line that starts with 'Note:' is a note and not a step. The text after 'Note:' is kept as the note.

## Code blocks marked flow become step-by-step flow blocks

Lines 82-100

Asked as: flow code block not showing; steps not displayed help; fenced flow block; help page steps layout

In a help page, a fenced code block whose language is `flow` becomes a flow block with steps and notes. Turbo parses its text with the flow rules. Any other content around it becomes ordinary HTML blocks, in the same order.

## Blank space between help page elements is dropped

Lines 90-97

Asked as: extra blank space help; empty gaps in help page; whitespace between help blocks; stray empty blocks

When Turbo splits help content into blocks, it ignores blank-space tokens (space). Only real content goes into the HTML blocks.

## Help page needs a level-1 title

Lines 103-121

Asked as: help page won't load; doc missing title error; no title in help page; page title line missing

Turbo's docs parser refuses a help page source that has no level-1 heading (a line starting with '# '). It fails with the error 'Doc <slug> needs a "# Title" line'. Only the first level-1 heading becomes the page title.

## Content before the first level-2 heading is the page intro

Lines 104-119

Asked as: help intro text; text above first section; content before heading help; page introduction placement

Turbo puts content that comes before the first level-2 heading in the page's intro. Content after a level-2 heading goes into that section. A level-3 or deeper heading stays in the content of its section.

## Level-2 headings split a help page into sections

Lines 106-134

Asked as: help sections split; new section in help page; level two heading section; help page section breaks

Each level-2 heading ('## ') in a help page starts a new section. Text before the first level-2 heading is the page's intro. The section id is the heading's slug (slugify).

## Only the first level-1 heading is the page title

Lines 106-108

Asked as: two titles help page; second heading one wrong; which title shows help; duplicate h1 help page

Turbo takes the first level-1 heading (`# Title`) as the help page title. A later level-1 heading is not a title and goes into the content as ordinary text.

## What's new heading with commit sets the section's last commit

Lines 109-116

Asked as: what's new commit missing; heading shows commit hash; commit suffix in title; week commit not set

A level-2 heading that ends with ' (to <8 to 40 hex characters>)' gives the section its last commit (commit). The commit is removed from the section title. A heading without that ending has no commit.

## Section ids come from the section title without the commit suffix

Lines 109-128

Asked as: section id with commit; anchor changed after commit; help link broken commit; section id wrong suffix

Turbo makes each section's id from its title, after it removes a trailing "(to <commit>)" part. The page slug and section id together make a help reference.

## A section's word count covers only that section's text

Lines 126-133

Asked as: section word count wrong; words per section; count includes heading; section length counter

Turbo counts the words of each section from the raw text of that section's content, not its heading. It counts the page total from the whole source.

## Order of pages in the Help side navigation

Lines 137-159

Asked as: help menu order; sidebar page order; why pages in this order; navigation sequence help

Help lists top-level pages in this order: Start here, Time, Purchase Orders, Expenses, Proposals, Project Requests, Rate Sheets, Clients, Absorb Proposals, Computers, Profile, Glossary, What's new (docPageOrder). A proposal comes before the project request that it can lead to.

## Child pages sit under their parent with a shorter label

Lines 161-183

Asked as: subpage under parent; indented help page; shorter menu name; child page label

Some pages appear indented under a parent page, with a shorter label. For example, "project-approvers" shows as "Approvers" under Project Requests, and "close-a-purchase-order" shows as "Close or cancel" under Purchase Orders. The children of one parent show in the order of the childDocPages list.

## Pages missing from the order list go before What's new

Lines 185-203

Asked as: help page missing from menu; page not in sidebar; where is new help page; unlisted help page position

A page that is not in docPageOrder and is not a child page is listed just before What's new. Such pages are sorted by title among themselves. A child page follows directly after its parent.

## Navigation label and indent for a Help page

Lines 205-209

Asked as: sidebar label indent; child page name in menu; help menu indent wrong; menu title differs

The side navigation shows a child page with its short label and an indent. Any other page shows its own title with no indent.

## Links in help popovers open in a new tab

Lines 211-224

Asked as: help popover link opens; link closes form; help link new tab; popover links lose my work

Links inside a help popover over a form open in a new tab (target=_blank, rel=noopener). This keeps unsaved work on the form. The rule applies to links in text blocks, flow step details and flow notes.

## Help reference to a missing page or section finds nothing

Lines 226-235

Asked as: help shows nothing; help link empty; help reference not found; help section missing blank

A help reference such as "project-requests#approve-a-request" needs both an existing page and an existing section on it. If the page or the section is missing, the lookup returns nothing, so no help content is shown.
