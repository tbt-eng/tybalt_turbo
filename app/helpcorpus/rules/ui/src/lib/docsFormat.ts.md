<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/docsFormat.ts","sha256":"5960f61ccffc9ae2a86d391b97db70d6725ab8e212baccf904a99dba16aabdf7","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/docsFormat.ts

## Help renders links with the link style

Lines 33-39

Asked as: link looks wrong in help; markdown link style; help link not styled; anchor class in help

Every Markdown link in a help page renders as an anchor with the class "link". It keeps its original address (href).

## Text in flow steps and notes allows inline Markdown

Lines 41-43

Asked as: bold text in flow step; markdown in flow notes; formatting in step detail; flow step formatting not showing

The detail of a flow step and the text of a Note render as inline Markdown. Their actor and step text show as plain text.

## Help links open the Project commit page on GitHub

Lines 45-49

Asked as: what's new commit link; link to github commit; view commit on github; commit hash link

A What's new section that has a commit links to the commit on GitHub. The link is the tbt-eng/tybalt_turbo commit address plus the commit hash (commitUrl).

## Help section ids come from titles

Lines 51-57

Asked as: help link section not found; anchor link to heading; section id from title; link to help section

A section id is its title in lower case, apostrophes removed, other runs of characters outside a-z and 0-9 changed to a hyphen, and leading or trailing hyphens trimmed. A help reference like "project-requests#approve-a-request" finds the page by slug and the section by id, and gives nothing if either is missing.

## Word count of docs

Lines 59-61

Asked as: doc word count wrong; words counted in docs; why numbers not counted; word count apostrophes hyphens

Turbo counts a word as a run that starts with a letter and can contain letters, digits, underscores, apostrophes and hyphens. Numbers alone are not counted.

## Flow lines need three parts or a Note

Lines 63-80

Asked as: flow line error; flow step missing part; actor step detail error; flow line invalid format

Each line in a flow block is "Actor | Step | Detail" or starts with "Note:". A line that does not have exactly three non-empty parts fails with: A flow line needs "Actor | Step | Detail". Empty lines are ignored.

## A flow code block becomes a step list

Lines 82-100

Asked as: code block turned into steps; flow block not rendering; text around flow block; flow code block as list

A code block marked "flow" in a help page becomes a list of steps and notes. All other content, apart from blank space, renders as normal Markdown text in order. Each flow block splits the text around it into separate blocks.

## A doc page needs a title line

Lines 107-121

Asked as: doc page won't load; help page load error; missing title in doc; doc needs heading

A doc page without a level-1 "# Title" line fails to load with the error: Doc <slug> needs a "# Title" line. Only the first level-1 heading is the title.

## Only the first level-1 heading sets the page title

Lines 107-108

Asked as: second heading as title; wrong page title in help; extra h1 in doc; level one heading ignored

The first "# " heading sets the page title. A later level-1 heading is not a title and goes into the content of the current section, or into the introduction when no section has begun.

## What's new heading carries its last commit

Lines 109-116

Asked as: commit missing from whats new; commit removed from heading; release heading commit hash; version heading with commit

A level-2 heading that ends with "(to <8 to 40 hex characters>)" gives the section its last commit, and the commit text is removed from the title. A heading without this ending keeps its full title and has no commit.

## Level-2 headings start sections; earlier text is the intro

Lines 109-119

Asked as: text before first heading; intro section of help page; content above first section; where does intro text go

Each "## " heading starts a new section of the page. Content before the first section goes to the page introduction. Other content goes to the latest section.

## Section word count and page word count

Lines 126-133

Asked as: section word count; page word count off; how words are counted per section; count includes headings

Each section's word count comes from the raw text of its own content, without its heading. The page word count comes from the whole source, headings included.

## Help page order and unlisted pages

Lines 137-159

Asked as: help pages wrong order; help page missing from list; why is page at bottom; sidebar page order

Help lists pages in the order of docPageOrder: start-here, time, purchase-orders, expenses, proposals, project-requests, rate-sheets, clients, absorb-proposals, computers, profile, glossary, whats-new. A page missing from the list goes just before What's new, sorted by title.

## Child pages sit under their parent page in Help

Lines 161-208

Asked as: subpage under parent; child help page indent; nested help page; sub page order in help

Help lists certain pages (such as review-time, close-a-purchase-order and rate-sheet-codes) under a parent page, indented, with a shorter label. A child page follows its parent, and children show in the order of the childDocPages list.

## Help popover links open in a new tab

Lines 210-223

Asked as: help link opens new tab; popover link leaves form; help link losing my work; help link opens in tab

Links in a help popover over a form open in a new tab (target _blank, rel noopener). This keeps unsaved work on the form.
