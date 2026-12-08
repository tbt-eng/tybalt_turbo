<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/docsFormat.ts","sha256":"db95e24dcd59776145e6120609272d267d20971229cc2289f8861fa47127368b","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/docsFormat.ts

## Links in help pages render with the link style

Lines 33-39

Asked as: link style in help; help page link looks plain; markdown link anchor class; links not styled in help

Turbo renders every Markdown link in a help page as an anchor with the class "link" and the given address (href). The link text keeps its inline formatting.

## Commit links in What's new point to the tbt-eng repository

Lines 45-49

Asked as: commit link goes to wrong repo; what's new commit url; github link for commit; commit link in release notes

Turbo builds the link for a What's new commit from the address https://github.com/tbt-eng/tybalt_turbo/commit followed by a slash and the commit hash.

## Doc heading ids are lowercase with dashes and no apostrophes

Lines 51-57

Asked as: section anchor id wrong; heading id with apostrophe; help section link not working; slug from heading title

Turbo builds a doc section's id (slugify) from its title. It lowercases the title, removes apostrophes (' and ’), and turns each run of other characters that are not a-z or 0-9 into one dash. It trims a dash from the start and end. A help reference such as page#section uses this id.

## Word count of docs counts only English words

Lines 59-61

Asked as: word count wrong on doc; doc counts numbers as words; how words are counted in docs; count of words in help page

Turbo counts a doc's words (countWords) as runs that begin with a letter A-Z or a-z and continue with letters, digits, underscores, apostrophes or hyphens. A number alone does not count as a word.

## Flow step lines need three parts

Lines 63-80

Asked as: flow step error message; flow line needs three parts; flow step missing detail; actor step detail format error

In a flow block, each line is either "Note: text" or "Actor | Step | Detail". A line without exactly three non-empty parts fails with the error that a flow line needs "Actor | Step | Detail".

## Flow note lines start with Note:

Lines 67-72

Asked as: note in flow shows as step; flow note line not showing; note prefix in flow block; blank lines in flow

In a flow block, a line that starts with "Note:" is a note and not a step. Turbo trims the text after "Note:" and shows it as a note. Blank lines are skipped.

## Only a flow code block becomes a flow

Lines 82-100

Asked as: code block not rendering as flow; flow code block shows as text; flow block language tag; text in flow block wrong

In a doc, a code block with the language "flow" becomes a flow of steps and notes. It also ends the text block before it. Other tokens stay as ordinary text, and blank space tokens are dropped.

## First level-1 heading is the page title; later ones are text

Lines 106-108

Asked as: page title changed by second heading; two h1 headings in doc; wrong title on help page; second main heading in doc

The first heading of depth 1 sets the doc page title. A later level-1 heading does not replace it and stays as page content.

## What's new heading ends with commit hash

Lines 109-116

Asked as: commit hash in whats new title; whats new heading shows hash; last commit of the week; (to hash in release title

A What's new section heading can end with "(to " and a commit hash of 8 to 40 hexadecimal characters. Turbo removes that part from the title and keeps the hash as the last commit that the week covers.

## Level-2 headings start sections; earlier content is the intro

Lines 109-132

Asked as: sections split in help page; text before first heading in help; intro text of help page; where a section starts in doc

Each level-2 heading starts a new section, and the content after it belongs to that section until the next level-2 heading. Content before the first level-2 heading is the page intro. Each section gets an id from its title and a word count.

## A doc page needs a title line

Lines 121-121

Asked as: help page fails to load; doc page won't open; doc error needs title; missing heading on help page

A help doc page without a level-1 "# Title" heading fails to load, with the error that the doc needs a "# Title" line.

## Page word count covers the whole source

Lines 133-133

Asked as: page word count too low; word count ignores sections; total words on help page; word count of whole page

A doc page's word count counts the whole source text, not only its sections.

## Help page order and unlisted pages

Lines 137-207

Asked as: help page order wrong; page missing from help menu; where unlisted help page goes; help sidebar order

Help lists pages in the order of docPageOrder, starting with start-here and ending with glossary and whats-new. A page that is not in that list appears just before What's new, sorted by title.

## Child pages appear under their parent page

Lines 162-213

Asked as: child page not under parent; sub page in help menu; indented page in side menu; child page label in help

Help shows a child page directly after its parent page in the side navigation. Child pages are indented and use a shorter label, such as "Child POs" or "Your own small PO". Children keep the order of the childDocPages list.

## Help popover links open in a new tab

Lines 215-228

Asked as: help link replaces my form; link in popover opens same tab; lose my work clicking help link; help link opens new window

Links in a help popover open in a new tab (target="_blank"), so a person does not lose unsaved work on a form. This applies to links in text blocks and in flow steps and notes.

## Help reference needs both page and section

Lines 230-239

Asked as: help link to section does nothing; section link returns nothing; help reference not finding section; broken page#section link

A help reference such as "project-requests#approve-a-request" finds a section only when both the page and the section id exist. Otherwise Turbo returns nothing.
