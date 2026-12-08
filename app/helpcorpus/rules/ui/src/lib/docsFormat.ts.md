<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/docsFormat.ts","sha256":"5d985a66ef690055172083c5048e32f2176c871f52bb326734a1907419f94a02","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/docsFormat.ts

## Help links look like Turbo links

Lines 33-39

Asked as: help link styling; links in help docs look wrong; help link not styled like turbo; link color in help

Turbo renders every Markdown link in the help docs as an anchor with the class "link" and the given href. Links inside the docs get the same style as other Turbo links.

## What's new heading carries its last commit

Lines 45-49

Asked as: what's new commit missing; commit link in what's new; release heading commit hash; what's new section commit

A level-2 heading that ends with " (to <hex>)", where the hex is 8 to 40 characters, gets that value as the section's last commit (commit). The commit text is removed from the section title. A heading that does not match keeps its full title and has no commit. A commit link points to the tbt-eng/tybalt_turbo repository on GitHub.

## Help pages split into sections at level-2 headings

Lines 51-57

Asked as: help page sections; section anchor id; why does help page split; help section id from title

Each "##" heading starts a new section in a help page. Content before the first "##" heading is the page's intro. The section id (id) is the title in lowercase, with apostrophes removed and other runs of characters that are not letters or digits turned into single hyphens.

## Word counts in help docs

Lines 59-61

Asked as: word count in help; how many words doc; help doc word total; section word count wrong

Turbo counts a word as a run that starts with a letter and continues with letters, digits, underscores, apostrophes or hyphens. Numbers alone do not count as words. Each section's count comes from its own text, and the page's count comes from the whole source.

## Flow blocks need three parts on each line

Lines 63-80

Asked as: flow step error; flow line needs actor step detail; help flow step format; flow block syntax error

A code block marked "flow" in a doc becomes a step list. Each line must read "Actor | Step | Detail" with all three parts filled in. Otherwise Turbo throws the error 'A flow line needs "Actor | Step | Detail": <line>'. Blank lines are skipped. A line that starts with "Note:" becomes a note and not a step.

## Help flow block ignores blank lines

Lines 67-68

Asked as: empty line in flow; blank line flow block; flow block spacing; extra blank lines in steps

Turbo trims each line of a help flow block and skips blank lines. A blank line is not a step and not an error.

## Help flow lines can carry a Note

Lines 69-72

Asked as: note in help steps; note line in flow; flow note not a step; add note to steps

In a help flow block, a line that starts with "Note:" is a note. Turbo shows the text after "Note:" as a note and does not count the line as a step.

## Flow step with a missing part is rejected

Lines 73-77

Asked as: docs fail to load; missing part in flow step; flow line empty field; help page won't load steps

A flow line that is not a note must split on "|" into exactly three parts, and none of them may be empty. Otherwise the docs fail to load with the error 'A flow line needs "Actor | Step | Detail": ' followed by the line. The detail part allows inline Markdown.

## Code block marked flow becomes a flow block

Lines 82-100

Asked as: code block flow language; flow code block not rendering; help steps not showing as list; flow fence turns into steps

In a help page, a code block with the language "flow" becomes a flow block of steps and notes. All other content becomes ordinary HTML blocks. Blank-line (space) tokens are dropped.

## Content before the first level-2 heading is the intro

Lines 102-120

Asked as: text before first heading; help page intro text; content above sections; second title in help page

On a help page, content before the first level-2 heading goes into the page intro and not into a section. Content after a level-2 heading belongs to that section. Only the first level-1 heading is the title; later ones stay as content.

## Help docs show a page's first level-1 heading as its title

Lines 106-121

Asked as: help page title missing; doc title from heading; page title not showing; which heading is the title

Turbo takes the first "# Title" line of a doc as the page title (title). A doc with no such line fails to load with the error 'Doc <slug> needs a "# Title" line'. Later level-1 headings do not become the title.

## What's new heading commit needs 8 to 40 hex characters

Lines 110-116

Asked as: uppercase hash in what's new; short commit hash heading; what's new hash not recognised; release title keeps hash text

A level-2 heading ending in " (to <hex>)" gives the section a commit if the hex has 8 to 40 lowercase hex characters. The commit is removed from the title. If the ending does not match, such as uppercase hex or a short hash, the whole text stays as the title and the section has no commit.

## Help page without a level-1 title is rejected

Lines 121-121

Asked as: doc won't load no title; help doc missing title error; doc needs title line; help page error on load

A help doc must have a level-1 heading ("# Title"). Without one, Turbo fails to load the doc with the error 'Doc <slug> needs a "# Title" line'.

## Page and section word counts

Lines 126-133

Asked as: counting words in help; numbers not counted as words; page word count total; section words only own text

A page's word count covers its whole source. A section's count covers only its own content. A word starts with a letter, so numbers alone do not count.

## Help page order in the side navigation

Lines 145-199

Asked as: help menu order; side navigation help order; why is help page in wrong place; sidebar help pages order

Help lists pages in this order: start-here, time, purchase-orders, expenses, proposals, project-requests, division-proposals, rate-sheets, client-invoices, clients, absorb-proposals, computers, profile, glossary, whats-new. A page that is in neither this list nor the child pages goes just before What's new, sorted by title. Pages in the same place sort by title.

## Child pages appear under their parent with a short label

Lines 165-212

Asked as: indented help menu item; sub page in help menu; shorter label under parent; revisions link under purchase orders

Some pages are listed under a parent page with an indent and a shorter label. For example, "revise-a-purchase-order" shows as "Revisions" under purchase-orders, and "rate-sheet-delete" shows as "Delete" under rate-sheets. The children of one parent follow the order of the child list. Other pages show their own title with no indent.

## Pages missing from the order list go before What's new

Lines 188-206

Asked as: help page at bottom of menu; new help page not in menu; page missing from help nav; unlisted help page position

A help page that is not in the page order list and is not a child page goes just before What's new, sorted by title. A child page follows its parent in the order of the child list.

## Help popover links open in a new tab

Lines 214-227

Asked as: help link opens new tab; popover link new window; help link closes my form; link in help popup opens tab

Links in a help popover over a form open in a new tab, so unsaved work is not lost. This applies to links in text blocks, and to the details and notes of flow steps.

## Help section references use page#section

Lines 229-238

Asked as: help link to section; link to help section hash; help anchor not working; section link in help broken

A help reference such as "project-requests#approve-a-request" finds the page by its slug and the section by its id. If the page or the section does not exist, Turbo finds nothing. A reference with no "#" part also finds nothing.
