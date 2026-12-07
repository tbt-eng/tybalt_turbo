# UI Design System Proposal

Status: accepted 2026-10-15 with the section 7 recommendations. Phases 1 (rules and check), 2 (building blocks and the `/dev/components` gallery) and 3 (job details pilot) are implemented; phases 4–6 are not.

## 1. Why

Pages have been built one at a time, mostly by AI models, each seeing only the page in front of it. Where a shared component exists it is mostly used (`DSActionButton` 238 uses, `DsLabel` 31, `DSList` 39). Where none exists, every page invents its own:

| Pattern          | Shared component today                     | What the code does                                                                                                                                                                                                                |
| ---------------- | ------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Modal dialog     | `DSPopover` (confirm dialog only)          | 7 more hand-built overlays (`RejectModal`, `ShareModal`, `CumulativePOOverflowModal`, `BranchResourceFlowDialog`, `StoredFileHashRepairPopover`, `JobValueProposal`, the review dialog in `JobValueStatus`) at `z-50` or `z-9999` |
| Anchored flyout  | none                                       | 4 hand-built click-away panels (`JobValueLine` history, `VersionInfo`, `DSCurrencyInput` guidance, `TimeEntriesEditor`)                                                                                                           |
| Button           | `DSActionButton`                           | 144 raw `<button>`s in 58 files, about 20 background colours                                                                                                                                                                      |
| Notice box       | `DsEditingDisabledBanner` (single purpose) | 27 files hand-tint boxes: 18 amber, 5 yellow, the rest red/blue/green                                                                                                                                                             |
| Label: value row | none                                       | written by hand ~30 times each on the job, expense, PO and admin-profile detail pages                                                                                                                                             |
| Page header      | none                                       | 11 different `<h1>` class strings; 8 detail pages use about 4 layouts                                                                                                                                                             |
| Status chip      | `DsLabel`                                  | status-to-colour ternaries repeated in 3 files                                                                                                                                                                                    |
| Collapsible      | `DSCollapsible` (1 use)                    | the job page hand-builds a `<details>` with identical classes                                                                                                                                                                     |
| Link             | none                                       | `text-blue-600 hover:underline` (45) vs `text-blue-700 underline` (45), plus 4 other variants                                                                                                                                     |

Palette and shape drift too: `neutral` 623 uses, `gray` 26, `slate` 17; `rounded-sm` 222, `rounded` 51, `rounded-lg` 30, `rounded-md` 18. `DsExternalLinkButton` and `QueryBox` have no importers.

The root cause is that the house style is not written anywhere a model reads it, and nothing checks it. This proposal (a) writes down the look we already mostly have, (b) fills the gaps in the component set, (c) puts the rules in `ui/CLAUDE.md`, and (d) adds a check so drift is caught at lint time.

## 2. Principles

1. **Reuse before writing.** Before writing markup, look for a `DS` component or a sibling page that already does it.
2. **A new pattern becomes a shared component.** If nothing fits, add or extend a component in `lib/components/` rather than styling the page. Extend with a prop before forking a near-copy.
3. **Pages compose, components style.** Pages may use layout utilities (`flex`, `grid`, `gap-*`, `space-y-*`, `p-*`, widths). Colour, border, radius, shadow and type-size classes belong inside components.
4. **One way to do each thing.** When two styles exist, pick the majority and migrate the rest.
5. **Write down what exists.** The canonical look below is the app's current majority style, not a redesign.

## 3. Canonical look

### Colour

- **Greys:** `neutral` only. No `gray`, `slate`, `zinc`, `stone`.
- **Tones** (what a colour means). Components take a `tone` prop, never a raw colour:

  | Tone      | Tailwind colour | Use for                                       |
  | --------- | --------------- | --------------------------------------------- |
  | `neutral` | neutral         | default, closed/cancelled states              |
  | `info`    | blue            | links, primary actions, informational notices |
  | `success` | green           | active/approved states, create actions        |
  | `warning` | amber           | needs attention, pending, mismatches          |
  | `danger`  | red             | rejected, destructive actions, errors         |

- **Categorical colours** (`cyan`, `teal`, `purple`, `orange`, `yellow`) are allowed only on `DsLabel` and filter chips, where colour distinguishes kinds of thing and carries no meaning. `yellow` also stays as `DSActionButton`'s existing default.
- **Static class maps.** Components look up full class strings from a map (`{ warning: "border-amber-300 bg-amber-50 text-amber-900" }`) instead of building `bg-${color}-200`. Tailwind then sees every class, and the `@source inline(...)` safelist in `app.css` can shrink as components migrate.

### Surfaces and shape

| Element                      | Classes                                                                                       |
| ---------------------------- | --------------------------------------------------------------------------------------------- |
| Page                         | `mx-auto space-y-4 p-4`                                                                       |
| Card (grey box)              | `rounded-sm bg-neutral-100 p-4`                                                               |
| Card header strip (optional) | `bg-neutral-200 px-4 py-2`                                                                    |
| Borders                      | `border-neutral-300`                                                                          |
| Radius                       | `rounded-sm` everywhere; `rounded-full` only for pills; `rounded-lg` only for the modal panel |
| Shadow                       | none, except modal panel (`shadow-xl`) and flyouts (`shadow-lg`)                              |

### Type

| Role                 | Classes                                      |
| -------------------- | -------------------------------------------- |
| Page title (`h1`)    | `text-2xl font-bold`                         |
| Section title (`h2`) | `text-lg font-semibold`                      |
| Card title (`h3`)    | `font-semibold`                              |
| Field label          | `text-sm text-neutral-600` (see decision D1) |
| Meta and hints       | `text-sm text-neutral-600`                   |

### Links, icons, values

- **Links:** one `link` utility defined with `@utility` in `app.css`: `text-blue-700 hover:underline`, with a visible focus outline. Blue-700 is the more legible of the two current shades on grey cards.
- **Icons:** `mdi:` via `@iconify/svelte`; 24px in buttons, 18px inline in text.
- **Dates:** always `shortDate()`; never print a raw date string.
- **Money:** always `formatCurrency()` / `formatCurrencyAmount()`.
- **Empty values:** omit the field. Use `—` only where a grid position must hold its place.
- **Booleans:** `Yes` / `No` in a field. A flag that is rarely true and worth noticing may instead be a label in the page header.

## 4. Building blocks

All new components use the `DS` prefix (decision D5). Existing components keep their names for now.

### Existing components: keep, with small changes

**`DSActionButton`**, the only button. Add a `variant` prop:

- `"chip"` (default): today's compact button.
- `"primary"`: filled blue, white text, `px-4 py-2`. For form submits and dialog confirms.
- `"danger"`: filled red. For destructive confirms.
- `"secondary"`: filled grey. For Cancel beside a primary or danger button (added in phase 2 so `DSPopover` keeps its look).
- `"plain"`: text-only, styled like a link.

`onexplain` runs when the pointer or keyboard focus reaches the button, so a form can explain each button in one line of text below them; `describedBy` is that line's id. The invoicing profile editor uses it.

Colour classes move into a static map. This replaces the raw buttons inside `DSPopover` and most of the 144 raw buttons elsewhere.

**`DsLabel`**:

- Add `size: "md" | "sm"`. `sm` replaces the hand-built `text-xs py-0.5` amber chips on the expense page.
- Accept `tone` alongside `color`, and move colours to a static map.

**`DSPopover`**: becomes a thin wrapper over the new `DSModal` (Cancel plus submit footer). Same API, so the 11 call sites don't change.

**`DSCollapsible`**: use it wherever `<details>` appears.

**`DSTabBar`**: swap `text-gray-700` for `text-neutral-700`.

**`DsEditingDisabledBanner`**: becomes `<DSCallout tone="warning">` internally.

### New components

#### `DSPageHeader`

The top of every detail page. It replaces "X Details" titles: the title is the thing itself.

```ts
{
  title: string;            // "25-123", "PO 2410-0042", "Jane Doe"
  subtitle?: string;        // description, job title, …
  badges?: Snippet;         // status and kind labels
  context?: Snippet;        // one muted line: "Subjob of 25-100 · from proposal P25-033"
  actions?: Snippet;        // frequent actions, right-aligned DSActionButtons
  menu?: Snippet;           // rare and admin actions, shown in a "⋯" DSFlyout as DSMenuItems
  keepInPrint?: boolean;    // print the header; page headers hide in print by default
}
```

On mobile, actions wrap below the title. The `⋯` menu appears only when `menu` renders something.

#### `DSCard`

A grey box with an optional title row.

```ts
{
  title?: string;
  actions?: Snippet;        // right side of the title row
  span?: 1 | 2 | "full";    // column span inside a DSCardGrid
  children: Snippet;
}
```

`DSCardGrid` wraps cards: `grid gap-4 md:grid-cols-2 lg:grid-cols-3`, one column on phones.

#### `DSSection`

A page-level section with an `h2` heading and optional actions, and no box. For "Notes", "Claims", "Visible Expenses", "Rate Entries".

```ts
{ title: string; titleNote?: Snippet; actions?: Snippet; children: Snippet }
```

#### `DSFieldList` and `DSField`

Semantic `<dl>` / `<dt>` / `<dd>`. This replaces every hand-written `<span class="font-semibold">Label:</span> value`.

```ts
// DSFieldList
{ columns?: 1 | 2; children: Snippet }        // 2 = two columns from md up

// DSField
{
  label: string;
  value?: string | number | null;   // omitted entirely when empty, unless showEmpty
  href?: string;                    // renders value as a link
  hint?: string;                    // muted suffix, e.g. "as of Oct 1, 2026"
  showEmpty?: boolean;              // render "—" instead of hiding
  children?: Snippet;               // custom value (chips, buttons) instead of value
}
```

#### `DSHelp`

The one help popover. Pass `doc="page#section"` to show a section of the user docs in `ui/src/docs`, with a link to the full page. Pass `title` and children only for help that depends on the data on screen.

Page help sits at the far right of an existing row and never gets its own: the tab bar (`rightContent`), the list search bar (`searchBarExtra`), or the title row.

#### `DSFlow` and `DSDoc`

`DSDoc` renders parsed user docs, and `DSDocPage` renders a full page of them. `DSFlow` draws a `flow` block as cards. See `ui/src/docs/README.md` for the format.

#### `DSSideNav`

A second navigation column for one area of the app, beside the main menu. It takes a `title` and `items` with `label`, `href`, `active`, `indent`, which lists a link under the one before it, and `dotLabel`, which shows a `DSNotifyDot` on the link. The Help pages use it. On a phone, the links wrap above the content and nothing indents.

#### `DSInstantSearch`

A prominent search bar above one area of the app. While it holds a query, the hits replace the content below it, and **Clear** or Escape brings the content back. It takes a `label`, a `search` function that returns hits with `href`, `title`, `context` and a marked `excerpt`, and the content as children. The search runs on each keystroke, so it must answer from memory. The arrow keys move through the hits and Enter opens one. The Help pages use it to search the user docs with `ui/src/lib/docsSearch.ts`. With `actionLabel` and `onaction`, the first row is an action on the text itself, such as "Ask Help". Enter runs it, and the arrow keys reach the hits. The pointer picks a row only when it moves, so a row that appears under a pointer at rest does not take Enter.

#### `DSChat`

A conversation with an assistant, as a column that fills its space. A line of notice and a button to end the conversation are at the top. Each question follows with its answer as it arrives, the sources of the answer, and thumbs to rate it. The box for the next question is at the bottom. A new question moves to the top of the view, and its answer arrives under it.

It takes `turns` and a `notice`, and it reports what the person does through `onask`, `onrate`, `onnote`, `onopen`, `onnavigate`, `oncopy`, `onstop` and `onclose`. The caller owns the data and the calls to the server, and it must make each answer's `html` safe: `ui/src/lib/helpChatFormat.ts` does that for Help. With `onnavigate`, a link to a page of the app goes through the caller, so the caller can show that page in place of the conversation. A thumbs down asks for an optional note.

Help shows the conversation in an Ask tab beside a Docs tab, with `DSTabBar`. A tab there has `onselect`, which changes the view and does not follow the tab's `href`.

#### `DSLargeInput`

A large one-line input with an icon, for the main thing to type on a page. `DSInstantSearch` uses it for the search bar and `DSChat` uses it for the next question. It takes a `label`, an `icon`, a bindable `value`, and `actions` for buttons inside the box. A `suggestion` is an example that types itself into the empty box in place of the placeholder; Tab fills it in. The home page uses it for the Help question box.

#### `DSNotifyDot`

A small red dot beside a link, for something new that the person hasn't opened. It takes a `label` for screen readers. A count of items that need action uses the red number badge in the main menu instead.

#### `DSCallout`

The one notice box. It replaces the 27 hand-tinted boxes and the value-change banner, and sits under `DsEditingDisabledBanner`.

```ts
{
  tone: "info" | "success" | "warning" | "danger";
  title?: string;
  icon?: string | false;    // default per tone (mdi:information-outline, mdi:alert-outline, …)
  actions?: Snippet;        // buttons, right side or wrapped below
  children?: Snippet;
}
```

#### `DSModal`

The one modal shell, built on native `<dialog>` with `showModal()`. That gives the browser's top layer (no more z-index guessing), focus trapping, Escape to close, and `inert` page content.

```ts
{
  show: boolean;            // $bindable
  title: string;
  subtitle?: string;
  size?: "sm" | "md" | "lg";       // max-w-md / max-w-lg / max-w-2xl
  dismissible?: boolean;           // backdrop click and Escape close it (default true; false while submitting)
  onclose?: () => void;            // called instead of setting show=false on Escape or backdrop click
  children: Snippet;
  footer?: Snippet;                // usually DSActionButtons, right-aligned
}
```

Migrate in this order: `JobValueProposal`, the `JobValueStatus` review dialog, `StoredFileHashRepairPopover`, `RejectModal`, `ShareModal`, `CumulativePOOverflowModal`, `BranchResourceFlowDialog`.

#### `DSFlyout` and `DSMenuItem`

An anchored panel that closes on outside click or Escape. It replaces the four hand-built click-away panels and powers the `⋯` menu in `DSPageHeader`.

```ts
// DSFlyout
{
  open?: boolean;           // $bindable
  label: string;            // accessible name for the trigger and panel
  align?: "start" | "end";
  hideWhenEmpty?: boolean;  // hide the trigger while no DSMenuItem is inside (DSPageHeader's menu)
  trigger: Snippet<[{ toggle: () => void; open: boolean }]>;
  children: Snippet;
}

// DSMenuItem
{
  label: string;
  icon?: string;
  action: (() => void) | string;   // same contract as DSActionButton
  tone?: "neutral" | "danger";
}
```

#### `DSStatusLabel`

One map from record status to tone, shared by jobs, POs and expenses. Expenses have no status field; pass the display status the page already derives from the submitted, approved, committed and rejected timestamps.

```ts
{ status: string; kind?: "job" | "po" | "expense"; size?: "md" | "sm" }
```

`size="sm"` is for compact list rows, such as the duplicate-work review on a project request.

- **Success:** Active, Awarded (jobs); Active (POs); Approved, Committed (expenses).
- **Warning:** Submitted, In Progress (jobs); Unapproved (POs); Submitted (expenses).
- **Danger:** Not Awarded (jobs); Rejected (POs and expenses).
- **Neutral:** Closed, Cancelled, No Bid.

This removes the ternaries in `PurchaseOrdersList`, `pos/[poid]/details` and `pos/search`.

#### `DSRecordLabel`

A record named by an identifier, such as a code, with an optional description in muted text after it. It is inline, so it fits in a sentence, a list headline or a `DSField`.

```ts
{ label: string; description?: string; href?: string; trailing?: Snippet }
```

`trailing` is a small control right after the identifier, before the description, such as a `DSCopyButton`. The identifier and the control stay on one line.

`rateSheets/RateSheetLabel` uses it for every rate sheet: the code and revision, linked to the sheet, then the name. Where only text fits, such as a dropdown option, use `rateSheetLabel()` from `$lib/rateSheetLabel`, which matches the server's label.

#### `DSCopyButton`

A small icon button that copies a value, such as a code, to the clipboard. It sits inline beside the value, in a sentence, a list row or a `DSField`, and doesn't change the line's height.

```ts
{
  text: string; // what to copy: "2026-02-00001"
  label: string; // the accessible name and tooltip: "Copy code 2026-02-00001"
}
```

- The icon is `mdi:clipboard-text-outline` in muted grey, 16px. `mdi:content-copy` is taken: it means **Use as Template**.
- After a copy, a green check mark shows for 1.5 seconds and a live region says "Copied". With no clipboard, or when the browser refuses, a red mark and "Copy failed" show instead. It never throws.
- A wider box behind the icon makes the touch target about 24 by 32 pixels without moving the line.
- The click stops at the button, so a row or a link around it does not react.
- It has `data-print-hide`, so it never prints.
- `copyText()` in `ui/src/lib/clipboard.ts` does the copy and returns whether it worked. Use it for any other copy control.

#### `DSTable`

A table of records under a blue title bar, as on **PO Approvers** and **Project Approvers**. Each header sorts its column; `aria-sort` and an arrow show the order. The row header column stays in view while the other columns scroll sideways, and the rows are striped. The caller sorts the rows by `sortColumn` and `ascending`, which the table changes, so a page can keep rows without a value last in both directions.

```ts
// DSTableColumn<T>
{
  id: string;
  label: string;
  rowHeader?: boolean;              // the row's name: a sticky <th scope="row">
  numeric?: boolean;                // right aligned, tabular figures, no wrap
  wide?: boolean;                   // at least 10rem, for chips
  muted?: (row: T) => boolean;      // grey cell, such as $0.00
  firstSort?: "ascending" | "descending"; // the first click; default ascending
}

// DSTable
{
  title: string;
  titleExtra?: Snippet;             // right of the title: a note and DSHelp
  label: string;                    // the scrolling region's accessible name
  caption: string;                  // screen readers only
  columns: DSTableColumn<T>[];
  rows: T[];
  key: (row: T) => string;
  cell: Snippet<[T, DSTableColumn<T>]>;
  sortColumn: string;               // $bindable
  ascending?: boolean;              // $bindable
  emptyMessage: string;             // shown in place of the table
}
```

A toolbar, such as a search and a filter, goes above it, outside the component.

#### `DSMergeGroup`

A dense grey box of records where one is kept and others are ticked to merge
into it, such as a bucket on the absorb suggestions page. Each row has a radio
to keep it and, unless it is kept, a checkbox. The rest of the row is the
checkbox's label, so a click anywhere on it ticks. Choosing another record to
keep clears its tick, and the old one becomes an unticked row. A `locked` row
shows its reason as a warning label and can't be ticked. Each row may link to
its record in a new tab. The box has `tabindex="-1"`, so a page can move focus
to it. Each row takes focus too (`data-merge-row`; the first row of a group is
a tab stop): Up and Down move to the row above or below, across every group on
the page, and Space ticks or unticks the row. Enter calls `onenter`, the
page's main action for the group, once for each press.

```ts
{
  id: string;                 // DOM id, also the base of the inputs' ids
  title: string;
  subtitle?: string;
  rows: { id: string; label: string; detail?: string; count?: number; href?: string; locked?: string }[];
  keepId: string;             // $bindable
  picked: string[];           // $bindable
  suggestedId?: string;       // marked "Suggested" when another row is kept
  keepLabel?: string;         // column headings: "Keep", "Absorb"
  pickLabel?: string;
  countLabel?: string;
  disabled?: boolean;         // nothing can be kept or ticked (busy)
  actions?: Snippet;          // buttons at the right of the title row
  notice?: Snippet;           // a callout under the rows
}
```

#### `DSChipPicker`

Picks several records from a search index. Each chosen record is a `DsLabel` chip with a remove button, and one `DSAutoComplete` under the chips adds more; a chosen record leaves the search results. The caller owns the list: it gives `ids`, `add` and `remove`, and a `label` snippet for the chip and the result text. `filter` limits what the search offers. The job editor and the project request form use it for the divisions on a job. Use it for a set of records, not rows of single pickers with a remove button each, which put a Clear and a Remove side by side.

#### `DSFilterChips`

A row of pill chips that narrows a list to some kinds of item, such as the payment types on the expense commit queue. Each chip shows its label and a count that the caller computes. Nothing selected means no filter. Selecting a chip adds its kind; selecting it again removes it. A selected chip is blue with a check and has `aria-pressed="true"`. **Clear** shows while any chip is selected. `hideEmpty` hides a chip whose count is 0 unless it is selected, so it can still be unselected. `onchange` fires only on the person's change, so a page can keep the selection in the URL. Put it in `DSList`'s `filters` snippet, a full-width line under the search box. `DSList`'s `empty` snippet replaces `emptyMessage` when a message needs a control, such as one that clears the filter.

```ts
{
  options: { id: string; label: string; count: number }[];
  selected?: string[];               // $bindable, in the order of options
  label: string;                     // the group's accessible name
  hideEmpty?: boolean;
  onchange?: (selected: string[]) => void;
}
```

#### `DSCodeBlock`

Preformatted text, such as JSON, in a bordered box that scrolls past 24rem, with a `DSCopyButton` at the top right. It renders the text as text, never as HTML, so it is safe for data that came from outside Turbo, such as a rejected radiator report.

```ts
{ text: string; label?: string } // label: the copy button's accessible name
```

#### `DSRequiredMark` and `DSRequiredLegend`

The cue for a field that a save needs. `DSRequiredMark` is a red asterisk after the label, hidden from screen readers. The DS inputs (`DSTextInput`, `DSSelector`, `DSAutoComplete`, `DSPicker`, `DSCurrencyInput`, `DSToggle`, `DSTokenInput`, `DsFileSelect`, `VendorSelector`) take `required?: boolean`: it shows the mark and sets `aria-required` on the control. `DSDateInput` has no label, so it sets `aria-required` and the caller puts `DSRequiredMark` in its own label. No input sets the native `required` attribute, because the browser would block the save with its own bubble; the server validates and its errors show as usual. `DSRequiredLegend` is the one-line key ("\* Required") at the top of a form that marks its fields.

Mark a field only when the server refuses a save without it in the form's current state, so a rule that depends on the form passes an expression (`required={kind === "project"}`). Leave out a control that always has a value, such as a toggle. Most editors use it; a short popover form shows the mark without the legend. A form that saves an incomplete draft marks what a later step needs and says so with the legend's `label`, as the project request form does (`label="Required to submit"`).

#### `DSDefaultPin`

The pin beside a field that makes the field's value a default: a filled green `mdi:pin` when the value already is the default, an outlined yellow `mdi:pin-outline` when it is not. Selecting it saves the value as the default. It goes in the field's `trailing` snippet (`DSSelector`, `DSCurrencyInput`). The expense editor uses it for the person's default payment type, and the PO and expense editors use it for the vendor's default currency. Use it for any other "make this the default" control rather than a link or a new button.

```ts
{ pinned: boolean; pinnedTitle: string; unpinnedTitle: string; action: () => void }
```

`DSCurrencyInput` also takes `warning` (an amber note under the field that never blocks a save), `trailing` (controls after the field on its row) and `oncurrencychange` (called only when the user picks a currency by hand).

### Component gallery

A `/dev/components` route, visible only to the admin claim, renders every `DS` component in each variant with sample data. People can see what exists. Models can be pointed at it, or at its source, as the reference.

### Print

An ordinary page prints through the print rules in `ui/src/app.css`. They hide the app shell's sidebar and headers and make every `div` a plain block, so the content fills the paper. `data-print-hide` hides an element, and `DSPageHeader`'s `keepInPrint` keeps a header. The rules apply only while the shell (`data-app-shell` in `+layout.svelte`) is on the page.

The print pages (`/print` routes: purchase order, rate sheet, project authorization) render without the shell, so those rules don't reach them. Chrome prints grid, flex, `break-inside: avoid` and repeated table headers correctly, so a print page can use them like any other page. `app.css` prints their body white, so the grey page background never prints, even with background graphics on. Each opens the print dialog with `printWhenReady()` (`ui/src/lib/printWhenReady.ts`), which waits for the render, the fonts and the images. The rate sheet and the project authorization repeat a reference line at the top of each printed page, from the `thead` of a table that holds the page.

The print pages share one stylesheet, `ui/src/lib/print.css`, which each imports, so the three documents read as one family. It holds the rules they have in common, as `print-` classes: `print-page` (the root: the paper, Arial 11pt, and on screen a white sheet as wide as the paper), `print-black` (black ink, no background), `print-title` (the document's title), `print-document` and `print-reference` (the repeated reference header), `print-table` with `print-number` (a table of values such as rates, with a repeated header row), `print-keep`, `print-break-before` and `print-box` (page breaks; a heading always stays with what follows, and a bordered box that breaks draws its border on the next page), and `print-signature` with `print-signature-line` (a party's signature block, two lines a row). They hide their screen-only notes with `data-print-hide`. Each page's own `<style>` keeps only its own look. `@page` is global and Svelte cannot scope it, so print.css names one paper, `@page print-document` (letter, 0.5in margins), and `print-page` sets `page: print-document`; a named `@page` affects only the documents that use it. The classes all start with `print-` because the stylesheet stays loaded after the app leaves a print page. It is not in a cascade layer, so its rules win over Tailwind classes on the same element.

### Enforcement: `ui/scripts/check-ui.mjs`

`npm run check:ui`, also the first step of `npm run lint`. It scans every `.svelte` file under `ui/src` except the `DS*` / `Ds*` components at the top of `src/lib/components/`, which own the styling.

| Rule                 | Flags                                                            | Use instead            | Status          |
| -------------------- | ---------------------------------------------------------------- | ---------------------- | --------------- |
| `raw-button`         | `<button`                                                        | `DSActionButton`       | error           |
| `raw-details`        | `<details`                                                       | `DSCollapsible`        | error           |
| `off-palette-grey`   | `*-gray-*`, `*-slate-*`, `*-zinc-*`, `*-stone-*`                 | `neutral`              | error           |
| `off-scale-radius`   | bare `rounded`, `rounded-(md\|lg\|xl\|2xl\|3xl)`                 | `rounded-sm`           | error           |
| `hand-styled-link`   | a class with `text-blue-NNN` and `underline` / `hover:underline` | `class="link"`         | error           |
| `hand-built-overlay` | `fixed inset-0`                                                  | `DSModal` / `DSFlyout` | error (phase 2) |
| `hand-tinted-box`    | `bg-(amber\|yellow\|red\|green\|blue\|…)-50` (not `hover:`)      | `DSCallout`            | error (phase 2) |
| `hand-written-field` | `<span class="…font-semibold…">Label:</span>`                    | `DSField`              | error (phase 2) |
| `raw-page-title`     | `<h1`                                                            | `DSPageHeader`         | error (phase 2) |

Existing occurrences are counted per file in `ui/scripts/check-ui-baseline.json`. A file that goes above its count fails (or warns, for rules whose replacement isn't built yet). `--update` lowers counts after a cleanup but never raises one or adds a file; `--init` rewrites the baseline and is for humans only, for example after moving a file. A deliberate exception gets `ui-check-allow: <reason>` on the same line or the line above. When a planned component lands, flip its rule from `pending` to an error.

Baseline at adoption (2026-10-15):

| Rule               | Files | Occurrences |
| ------------------ | ----: | ----------: |
| raw-button         |    52 |         135 |
| raw-details        |     2 |           3 |
| off-palette-grey   |    17 |          37 |
| off-scale-radius   |    31 |          98 |
| hand-styled-link   |    47 |         100 |
| hand-built-overlay |    11 |          14 |
| hand-tinted-box    |    34 |          62 |
| hand-written-field |     7 |         117 |
| raw-page-title     |    40 |          40 |

## 5. `ui/CLAUDE.md`

Implemented in phase 1; see `ui/CLAUDE.md` for the current text. Claude Code loads a nested `CLAUDE.md` whenever it works on files under that directory, so the rules reach every model that touches the UI. Until a planned component exists, the file lists it as planned and tells models to match the nearest existing page rather than build the component as a side effect of another task. As each component lands, move it from the "planned" paragraph into the component table.

## 6. Pilot: job details page

`routes/jobs/[jid]/details/+page.svelte` (1045 lines) is the pilot because it needs every new component.

### Layout

```
┌───────────────────────────────────────────────────────────────────────────┐
│ 25-123  [Active] [T&M]                          [✎ Edit] [+ Subjob] [⋯]  │
│ Highway 7 bridge inspection                                               │
│ Subjob of 25-100 · from proposal P25-033                                  │
└───────────────────────────────────────────────────────────────────────────┘
 ⚠ Value change to $480,000 pending · awaiting R. Singh      [Review] [Correct]

┌ Client & team ──────────┐ ┌ Value & contract ───────┐ ┌ Invoicing ───── Open ↗ ┐
│ Client   Acme Municipal │ │ Value    $450,000 ⬇ ⟲ … │ │ Municipal AP           │
│ Contact  Sam Lee        │ │ Outstanding $12,300     │ │ Jane Doe ·             │
│ Owner    Acme Municipal │ │          as of Oct 1    │ │ jane@acme.ca           │
│ Manager  Pat Kim        │ │ Rate sheet 2026 (rev 2) │ │ Quote PO 4411 on every │
│ Alternate  Chris Wu     │ │ Client PO  4411         │ │ invoice; send PDF …    │
│ Branch   Thunder Bay    │ │ Client ref  R-2290      │ └────────────────────────┘
└─────────────────────────┘ │ Authorizing  Letter     │
                            │ FN agreement  No        │
┌ Structure ──────────────┐ └─────────────────────────┘ ┌ Dates ─────────────────┐
│ Children  25-123-01, -02│                             │ Awarded   Mar 4, 2026  │
│ Divisions [Civil · 120h]│                             │ Completion Nov 30, 2026│
│ Categories [Bridge] …   │                             │ Requested by … on …    │
└─────────────────────────┘                             └────────────────────────┘
▸ Location (collapsed map)

Notes ─────────────────────────────────────────────────────── [+ Add note]
…

[Time] [Expenses] [Active POs] [WIP]
```

### Where every current field goes

| Current element                                                                                                                                 | New home                                                                                                 |
| ----------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| "Job Details" H1                                                                                                                                | removed; `DSPageHeader` title is the job number                                                          |
| Job Number, Description                                                                                                                         | header title, subtitle                                                                                   |
| "proposal" label, Status                                                                                                                        | header badges (`DsLabel`, `DSStatusLabel`)                                                               |
| Time & Materials                                                                                                                                | header badge "T&M" when yes; otherwise omitted                                                           |
| Parent Job, Proposal (on projects)                                                                                                              | header context line                                                                                      |
| Edit, Create Subjob, Award, Create project from proposal                                                                                        | header actions                                                                                           |
| Change Number, Change Client, Close imported project                                                                                            | header `⋯` menu                                                                                          |
| `JobValueStatus` banner                                                                                                                         | `DSCallout` directly under the header                                                                    |
| Client, Contact, Job Owner, Manager, Alternate Manager, Branch                                                                                  | Client & team card                                                                                       |
| Project Value + `JobValueLine` actions, Outstanding Balance, Rate Sheet, Client PO, Client Reference Number, Authorizing Document, FN Agreement | Value & contract card                                                                                    |
| Proposal Value (proposals)                                                                                                                      | Value card, replacing the project fields; proposal opening and submission-due dates go in the Dates card |
| Invoicing profile block                                                                                                                         | Invoicing card (below)                                                                                   |
| Children, Projects (on proposals), Divisions, Categories                                                                                        | Structure card; divisions become chips ("Civil · 120 h")                                                 |
| Project Award Date, Completion Date, Project Request line                                                                                       | Dates card, all via `shortDate`                                                                          |
| Location map                                                                                                                                    | `DSCollapsible` "Location", closed by default                                                            |
| "Additional Details" `<details>`                                                                                                                | removed (decision D3)                                                                                    |
| `ClientNotesSection` inside the grey box                                                                                                        | its own `DSSection` "Notes"                                                                              |
| Tabs                                                                                                                                            | unchanged                                                                                                |

### Invoicing card

```svelte
<DSCard title="Invoicing">
  {#snippet actions()}<a class="link" href={profileHref}>Open profile</a>{/snippet}
  <DSFieldList>
    <DSField label="Profile" value={job.invoicing_profile_name} />
    <DSField label="Send to">{contactName} · <a class="link" href={`mailto:${email}`}>{email}</a></DSField>
  </DSFieldList>
  <InvoicingInstructions text={job.invoice_instructions} />   <!-- renders nothing when empty -->
</DSCard>
```

- When a project has no invoicing profile, the card shows a muted "No invoicing profile" so the gap is visible.
- Proposals don't show the card.
- `InvoicingInstructions` stops rendering "No additional instructions". The client page passes a prop if it still wants that text.

### Breaking up the file

- `lib/components/jobs/JobHeader.svelte`: header, actions, menu, and the change-number, change-client and close-project dialogs they open.
- `lib/components/jobs/JobSummary.svelte`: the card grid.
- `lib/components/jobs/JobInvoicingCard.svelte`.
- The page keeps loading, tabs and filter definitions, and should land well under 400 lines.

Out of scope for the pilot, but noted: the Staff and Divisions summary sub-tabs repeat the same start/end date inputs. They could share one control.

## 7. Decisions (all accepted as recommended, 2026-10-15)

| #   | Question                                                                                          | Decision                                                                                           |
| --- | ------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| D1  | Field style: label stacked above value (small muted label) or today's inline bold `Label: value`? | Stacked. It aligns in card grids and scans faster. This is the one deliberate visual change.       |
| D2  | Warning colour: amber or yellow?                                                                  | Amber (18 of 23 existing warning boxes). Yellow stays for `DSActionButton` and categorical labels. |
| D3  | Drop the "Additional Details" collapse?                                                           | Yes on desktop. Compact cards keep the tabs near the fold.                                         |
| D4  | Keep the name `DSPopover` for a modal confirm dialog?                                             | Keep it for now (11 call sites); consider `DSConfirm` in a later mechanical rename.                |
| D5  | Prefix: `DS` or `Ds`? Both exist today.                                                           | `DS` for new components. Rename the `Ds*` files in one mechanical commit later, or leave them.     |
| D6  | Baseline-ratchet lint, or fix everything before turning the check on?                             | Ratchet. It blocks new drift from day one without a big-bang migration.                            |

## 8. Rollout

Each phase is its own commit or PR.

1. **Rules and check (done):** `ui/CLAUDE.md`, the `link` utility, `ui/scripts/check-ui.mjs` with its baseline. No visual change.
2. **Building blocks:** the new components, the `DSActionButton` / `DsLabel` / `DSPopover` changes, and the gallery route.
3. **Pilot (done):** job details, as specified in section 6. It lives in `JobHeader`, `JobSummary` and `JobInvoicingCard` under `src/lib/components/jobs/`.
4. **Other detail pages:** expense, PO, admin profile, rate sheet, vendor, claims, onto `DSPageHeader` / `DSCard` / `DSField`.
5. **Overlays:** the seven modals and four flyouts move onto `DSModal` / `DSFlyout`.
6. **Sweep:** remaining raw buttons, callouts, grey shades and radii. Delete unused components, trim the `app.css` safelist, and empty the baseline.
