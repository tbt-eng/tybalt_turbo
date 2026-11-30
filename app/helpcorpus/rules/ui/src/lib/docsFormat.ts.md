<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/docsFormat.ts","sha256":"d07080b058d19edf654c8a03ada8374109a08a41e3624f034721f14688870c6a","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/docsFormat.ts

## Links in Help pages use the link style and open in the same tab

Lines 33-39

Asked as: link opens same tab; help link new tab; link styling in help; markdown link target

Turbo renders every Markdown link in a Help page as an anchor with the class "link" and the address (href) as written. The renderer adds no target, so a link opens in the same tab. A separate step adds the new-tab setting for popovers.

## Commit link address

Lines 45-49

Asked as: commit link url; what's new commit link; github commit address; link to commit on github

A What's new commit links to https://github.com/tbt-eng/tybalt_turbo/commit/<commit>.

## Doc content before the first section is the intro

Lines 51-57

Asked as: text before first heading; intro of help page; section id from title; heading becomes anchor

Content before the first level-2 heading is the page intro. Content after a level-2 heading belongs to that section. Section ids are made from the title in lowercase, with apostrophes removed and other non-alphanumeric runs turned into hyphens.

## What counts as a word

Lines 59-61

Asked as: word count wrong; numbers not counted as words; word counter ignores digits; how words are counted

The word counter counts only runs that start with a letter. Letters, digits, underscores, apostrophes and hyphens can follow. A number on its own, such as 2026, does not count.

## Flow lines need exactly three parts or a Note

Lines 63-80

Asked as: flow line error; flow step needs three parts; a flow line needs actor; empty part in flow

Each line of a flow block is either "Note: text" or "Actor | Step | Detail". A line with other than three parts, or with an empty part, fails with: A flow line needs "Actor | Step | Detail". Empty lines are skipped.

## A flow code block becomes a step table

Lines 82-100

Asked as: flow code block not showing; flow block as table; steps shown as table; code block flow splits text

A code block marked "flow" in a doc becomes a flow block of steps and notes. It splits the surrounding content, so the text before it and the text after it become separate HTML blocks. All other content becomes HTML. Blank spacing between blocks is dropped.

## Only the first level-1 heading is the page title

Lines 106-120

Asked as: second h1 heading; multiple titles in doc; extra level one heading; which heading is page title

The first "# " heading in a doc becomes the page title. A later level-1 heading does not become a title and stays in the content of the section or intro where it appears.

## A doc without a title is an error

Lines 107-121

Asked as: doc parse error no title; missing title error; doc needs title line; help page fails to load

A doc needs a first level-1 heading ("# Title"). Without it, parsing fails with the error: Doc <slug> needs a "# Title" line. Only the first level-1 heading is the title.

## What's new heading carries its last commit

Lines 109-116

Asked as: whats new commit missing; commit id in heading; week has no commit; commit text in whats new title

A level-2 heading in a doc that ends with "(to" and a hex commit ID of 8 to 40 characters sets the commit of that What's new week. Turbo removes the commit text from the section title. A heading without it has no commit.

## Level-2 headings start sections and own the content after them

Lines 109-119

Asked as: where section starts; help section content; what belongs under heading; h2 section boundaries

Each "## " heading starts a new Help section. The content after it, up to the next level-2 heading, belongs to that section.

## Section anchor comes from the heading without its commit

Lines 126-128

Asked as: help section anchor; section link not working; section id from heading; hash link to section

Each Help section gets an id (id) made from its title by slugify. The title is the heading text without the trailing "(to commit)" part. Help section references such as "project-requests#approve-a-request" match this id.

## Word count of sections and pages

Lines 131-133

Asked as: section word count; page word total; words per section wrong; word count excludes heading

Each section's word count (words) comes from the raw text of its content, without its heading. The page's word count comes from the whole source, including the title and headings.

## Help page order in the side navigation

Lines 137-201

Asked as: help page ordering; sidebar page order; move page in help menu; unlisted page position

Help lists pages in this order: start-here, time, purchase-orders, expenses, proposals, project-requests, rate-sheets, clients, absorb-proposals, computers, profile, glossary, whats-new (docPageOrder). A page that is not in the list goes just before What's new, sorted by title.

## Child pages follow their parent page in Help

Lines 161-207

Asked as: child page indent; help subpage under parent; shorter label in sidebar; nested help page

Some Help pages are children of another page and show indented under it with a shorter label (childDocPages). For example, "review-time" shows as "Review and track" under Time, and "close-a-purchase-order" shows as "Close or cancel" under Purchase Orders. Children keep the order of the childDocPages list. A page that has no child entry uses its own title and is not indented.

## Help popover links open in a new tab

Lines 209-222

Asked as: popover link opens new window; help popup link tab; link in popover loses form; popover links new tab

Links in a help popover open in a new tab (target="_blank", rel="noopener"). This keeps the form under the popover from losing unsaved work. It applies to links in text blocks, flow step details and flow notes.

## Help section reference needs both page and section

Lines 224-233

Asked as: help reference not found; section link finds nothing; wrong page or section name; broken help hash link

A help reference such as "project-requests#approve-a-request" finds a section only when both the page slug and the section id exist. If either is missing, Turbo finds nothing.
