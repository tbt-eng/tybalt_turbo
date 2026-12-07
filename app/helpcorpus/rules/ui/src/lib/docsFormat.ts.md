<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/docsFormat.ts","sha256":"0801e208752413cf5c6f3564ed6284e0c75b8bd8ba542f9e243ee9b311777387","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/docsFormat.ts

## Help links are built as styled links

Lines 33-39

Asked as: help link styling; markdown link class; help page links look plain; link formatting in help

Turbo renders every Markdown link in a help page as a link with the class "link". The link text is parsed inline.

## Commit links in What's new point to GitHub

Lines 45-49

Asked as: commit link in whats new; github commit link; whats new commit url; link to commit on github

A commit link in What's new is the base address https://github.com/tbt-eng/tybalt_turbo/commit followed by a slash and the commit ID.

## Section links come from the heading text

Lines 51-57

Asked as: section anchor link; heading link broken; section id from heading; jump to section link

Turbo builds a section's ID (the link anchor) from its heading. It makes the text lower case, removes apostrophes (' and ’), turns each run of other characters outside a-z and 0-9 into one hyphen, and trims a hyphen at the start or end.

## Word count of a help page or section

Lines 59-61

Asked as: word count wrong; how words are counted; help page word total; numbers not counted as words

Turbo counts a word as a run that starts with a letter and continues with letters, digits, underscores, apostrophes or hyphens. Numbers alone do not count. Each section count uses its own raw text, and the page count uses the full source.

## Flow blocks need Actor | Step | Detail lines

Lines 64-80

Asked as: flow block error; flow code block not working; actor step detail format; flow block showing error

A code block marked 'flow' becomes a step list. Each line needs exactly three non-empty parts split by '|': actor, step and detail. Otherwise the parser throws 'A flow line needs "Actor | Step | Detail"'. Blank lines are skipped.

## Blank lines in a flow block are skipped

Lines 67-78

Asked as: empty lines in flow; blank line in flow block; flow block spacing; markdown in flow details

Turbo trims each line of a flow block and ignores the empty ones. The Detail of a step and the text of a note are rendered as inline Markdown.

## Flow lines starting with Note: are notes

Lines 69-72

Asked as: note in flow block; flow note line; note line treated as step; flow note not splitting

A flow line that starts with 'Note:' becomes a note and not a step. The note is not split on '|'.

## A flow line with a missing part is rejected

Lines 73-76

Asked as: flow line error message; missing part in flow line; empty field in flow step; flow step rejected

A flow line that does not have exactly three parts separated by "|" is an error. A flow line with an empty part is also an error. The message is `A flow line needs "Actor | Step | Detail": ` followed by the line.

## Only code blocks marked flow become flow steps

Lines 82-100

Asked as: code block not becoming steps; flow code block language; flow block not rendering; plain code block as steps

A code block with the language "flow" becomes a flow block of steps and notes. Blank space between blocks is dropped. Other content is grouped into HTML blocks.

## Help page needs a level-1 title

Lines 102-121

Asked as: help page won't load; missing page title error; doc needs title line; help page no heading

Turbo's docs parser refuses a help page that has no level-1 heading ('# Title'). The error is 'Doc <slug> needs a "# Title" line'. Only the first level-1 heading becomes the page title.

## Level-2 headings split a help page into sections

Lines 102-135

Asked as: help page sections split; new section in help page; level 2 heading section; help page intro text

Each level-2 heading starts a new section of a help page. Content before the first level-2 heading is the page intro. The section id is the heading in lowercase, apostrophes removed and other characters turned into hyphens.

## Only the first level-1 heading is the page title

Lines 107-108

Asked as: second title in help page; two h1 headings; extra big heading help; which heading is the title

The first level-1 heading is the page title. Any later level-1 heading is treated as ordinary content.

## What's new heading carries its last commit

Lines 109-116

Asked as: commit shown in whats new title; whats new hash in heading; commit id removed from title; to commit heading suffix

A section heading that ends with '(to ' plus 8 to 40 hex characters and ')' sets the section's last commit (commit). The commit text is cut from the displayed title. Other headings have no commit.

## Content before the first level-2 heading is the intro

Lines 117-119

Asked as: text above first section; help page intro content; content before heading; where intro text goes

Content before the first level-2 heading goes into the page's intro. Content after a level-2 heading goes into that section.

## Order of pages in Help

Lines 145-198

Asked as: help page order; help pages sorted wrong; which order help lists pages; new page position in help

Help lists pages in the fixed order of docPageOrder: start-here, time, purchase-orders, expenses, proposals, project-requests, division-proposals, rate-sheets, clients, absorb-proposals, computers, profile, glossary, whats-new. A page not in the list goes just before What's new, sorted by title.

## Child pages follow their parent in Help

Lines 164-211

Asked as: subpage indent in help; child page not indented; child page label short; nested help pages order

Pages in childDocPages show under their parent page, indented, with a shorter label (for example 'Child POs' for child-purchase-orders). Children keep the order of that list. A page with no entry shows its full title with no indent.

## Help popover links open in a new tab

Lines 213-226

Asked as: help popover link new tab; help link opens new window; popup link closes form; link in help popup target

In help popovers over forms, every link opens in a new tab (target _blank, rel noopener) so that unsaved work is not lost. This covers links in text, flow step details and notes.

## Help reference needs a real page and section

Lines 228-237

Asked as: help link to section not working; broken help reference; section link goes nowhere; hash link help page missing

A help reference like 'project-requests#approve-a-request' finds a section only if both the page slug and the section id exist. Otherwise Turbo finds nothing. A reference with no '#' part finds nothing.
