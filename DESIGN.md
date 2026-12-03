---
name: Kestrel
description: A self-hosted file browser built like a well-made appliance.
colors:
  housing: "#e7e5e0"
  panel: "#f6f5f2"
  well: "#dedbd5"
  paper: "#ffffff"
  rule: "#d3d0c9"
  rule-soft: "#dcd9d3"
  ink: "#2a2a28"
  ink-2: "#5a574f"
  ink-3: "#67645c"
  signal: "#c64f19"
  signal-press: "#a8410f"
  signal-ink: "#ffffff"
  danger: "#b8321f"
  ok: "#2e7d4f"
  t-pdf: "#c2412d"
  t-doc: "#2f5fa7"
  t-sheet: "#2e7d4f"
  t-slides: "#a8590f"
  t-image: "#6b6860"
  t-media: "#6a4c93"
  t-archive: "#5f5c55"
  t-other: "#5f5c55"
  t-folder: "#2a2a28"
  key-face: "#f6f5f2"
  key-skirt: "#c4c1b9"
  key-light: "#ffffff"
  key-pressed: "#ecebe6"
typography:
  display:
    fontFamily: "Archivo Variable, Helvetica Neue, Helvetica, Arial, sans-serif"
    fontSize: "clamp(1.6rem, 1.1rem + 1.4vw, 2.1rem)"
    fontWeight: 700
    lineHeight: 1.1
    letterSpacing: "-0.025em"
    fontFeature: "tnum"
  headline:
    fontFamily: "Archivo Variable, Helvetica Neue, Helvetica, Arial, sans-serif"
    fontSize: "1.6rem"
    fontWeight: 700
    letterSpacing: "-0.02em"
    fontFeature: "tnum"
  title:
    fontFamily: "Archivo Variable, Helvetica Neue, Helvetica, Arial, sans-serif"
    fontSize: "1.15rem"
    fontWeight: 650
    lineHeight: 1.3
    letterSpacing: "-0.01em"
    fontFeature: "tnum"
  body:
    fontFamily: "Archivo Variable, Helvetica Neue, Helvetica, Arial, sans-serif"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: 1.45
    fontFeature: "tnum"
  meta:
    fontFamily: "Archivo Variable, Helvetica Neue, Helvetica, Arial, sans-serif"
    fontSize: "0.85rem"
    fontWeight: 400
    fontFeature: "tnum"
  label:
    fontFamily: "Archivo Variable, Helvetica Neue, Helvetica, Arial, sans-serif"
    fontSize: "0.72rem"
    fontWeight: 600
    letterSpacing: "0.1em"
    fontFeature: "tnum"
  mark:
    fontFamily: "Archivo Variable, Helvetica Neue, Helvetica, Arial, sans-serif"
    fontSize: "0.66rem"
    fontWeight: 700
    letterSpacing: "0.04em"
rounded:
  mark: "3px"
  segment: "4px"
  key: "6px"
  dialog: "10px"
  unit: "12px"
spacing:
  hair: "0.15rem"
  xs: "0.4rem"
  sm: "0.5rem"
  md: "0.75rem"
  lg: "1rem"
  xl: "1.25rem"
  gutter: "1.5rem"
  rail: "224px"
  preview: "380px"
components:
  key:
    backgroundColor: "{colors.key-face}"
    textColor: "{colors.ink}"
    rounded: "{rounded.key}"
    padding: "0 0.9rem"
    height: "2.25rem"
  key-pressed:
    backgroundColor: "{colors.key-pressed}"
    textColor: "{colors.ink}"
  key-signal:
    backgroundColor: "{colors.signal}"
    textColor: "{colors.signal-ink}"
    rounded: "{rounded.key}"
    padding: "0 0.9rem"
    height: "2.25rem"
  key-signal-pressed:
    backgroundColor: "{colors.signal-press}"
    textColor: "{colors.signal-ink}"
  key-quiet:
    textColor: "{colors.ink-2}"
    rounded: "{rounded.key}"
    height: "2.25rem"
  key-icon:
    rounded: "{rounded.key}"
    size: "2.25rem"
  type-key:
    backgroundColor: "{colors.key-face}"
    textColor: "{colors.ink}"
    rounded: "{rounded.key}"
    padding: "0.45rem 0.6rem"
    width: "5.1rem"
    height: "3.4rem"
  field:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.ink}"
    rounded: "{rounded.key}"
    padding: "0 0.8rem"
    height: "2.4rem"
  search-well:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.ink}"
    rounded: "{rounded.key}"
    padding: "0 0.4rem 0 0.85rem"
    height: "2.5rem"
  type-mark:
    textColor: "{colors.paper}"
    typography: "{typography.mark}"
    rounded: "{rounded.mark}"
    width: "2.6rem"
    height: "1.3rem"
  rail-place:
    textColor: "{colors.ink-2}"
    rounded: "{rounded.key}"
    padding: "0.3rem 0.5rem"
    height: "2.15rem"
  rail-place-active:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.ink}"
  file-row:
    textColor: "{colors.ink}"
    padding: "0 0.75rem"
    height: "2.75rem"
  file-row-selected:
    backgroundColor: "{colors.panel}"
  toast:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.housing}"
    rounded: "{rounded.key}"
    padding: "0.7rem 1.1rem"
  dialog:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.ink}"
    rounded: "{rounded.dialog}"
    padding: "1.5rem"
---

# Design System: Kestrel

## Overview

**Creative North Star: "The Control Panel"**

Kestrel is a file browser built like a well-made 1960s appliance: a warm grey housing, charcoal type, hairline rules, and one signal orange for the action that matters. Every control is a physical key with a raised edge and 2px of travel; every place you type is a recessed well. The screen reads as one precise instrument for documents, not as a cloud drive.

Density is high and calm. The folder is a table with one tabular column grammar: type mark, name, size with a magnitude bar, modified date. Files are identified by a fixed colour per family, so a person knows what a file is before reading its name. Previews stand on one baseline at one scale, like specimens in a case, so pages are compared by shape rather than by thumbnail cropping.

The world explicitly rejects the cloud-drive default of a white sidebar, a blue accent, and a photo-first thumbnail grid. Light and dark are the same housing logic: in the dark scheme the housing turns charcoal, but paper stays paper.

**Key Characteristics:**
- Warm neutral housing with lighter panels and darker wells; no pure white chrome.
- One signal orange, reserved for the primary action, focus, selection and the brand dot.
- Fixed file-family colours, used only to identify file type.
- Raised keys with a 2px skirt that collapses on press; recessed wells for input.
- One grotesk (Archivo) with tabular figures everywhere.
- Hairline rules for structure; shadows only for paper and floating layers.

## Colors

A warm, desaturated grey appliance palette with one hot signal and a fixed, mid-saturation spectrum for file families.

### Primary
- **Signal Orange** (`signal`): a deep, burnt-leaning orange chosen so white key labels on it hold text contrast (about 4.6:1) and the focus ring reads against the housing (about 3.7:1). It marks the primary action key in each context (Upload, Open, Save, Create, Delete-confirm, Sign in, viewer Close), the focus ring, the text caret and accent colour, the selected-page underline in Pages view, the drop-zone outline, the spinner head, and the brand dot. Its press state is **Burnt Signal** (`signal-press`), which also forms the signal key's skirt.

### Secondary: File families
Each family owns one colour (`t-pdf` PDF Red, `t-doc` Document Blue, `t-sheet` Ledger Green, `t-slides` Slide Amber, `t-image` Print Grey, `t-media` Media Violet, `t-archive` / `t-other` Carton Grey, `t-folder` charcoal). They appear on type marks, type plates, type-key bars, the pressed type key's ring and tint, and the folder breakdown bars in the preview panel. Family membership lives in `web/src/lib/files.ts`.

### Neutral
- **Housing** (`housing`): the app background, sticky table headers, sheet backgrounds on small screens.
- **Panel** (`panel`): the preview column, the selected row, the active rail place, dialogs, and field and search-well fill.
- **Well** (`well`): the recessed tray behind the Names / Photos mode switch.
- **Paper** (`paper`): document pages and type plates only. It stays light in the dark scheme.
- **Rule** / **Soft Rule** (`rule`, `rule-soft`): column and section dividers; table row separators use the soft rule.
- **Ink** / **Ink 2** / **Ink 3** (`ink`, `ink-2`, `ink-3`): primary text; secondary text (dates, totals, quiet keys); tertiary text (labels, placeholders, crumbs, counts).
- **Key Face / Skirt / Light / Pressed** (`key-*`): the four materials of a key.
- **Danger** (`danger`) for destructive icon keys and errors; **OK** (`ok`) for the idle status light.

### Dark scheme
Under `prefers-color-scheme: dark` the same token names are redefined in `web/src/app.css`: housing `#1f1f1d`, panel `#282826`, well `#171716`, paper `#f4f3ef`, ink `#ecebe6`, signal `#ee7230` with `signal-ink` `#141413` (dark label on orange, 5.0:1 even on the pressed key), and lifted family colours (PDF `#e0614c`, Doc `#6b97e0`, Sheet `#4fae77`, Slides `#e59a45`). Type-mark labels switch to near-black on the lifted colours.

### Named Rules
**The One Signal Rule.** Orange marks the single primary action in a context, focus, and selection. It never decorates, never fills a panel, and never appears twice as a primary key in one group.

**The Family Colour Rule.** File-family colours mean file type and nothing else. Do not reuse them for status, charts of unrelated data, or decoration; do not give a new family a colour without adding it to the `--t-*` set in both schemes.

**The Paper Stays Paper Rule.** Document pages and plates sit on `paper` in both schemes; only the housing goes dark.

## Typography

**Display Font:** Archivo Variable (with Helvetica Neue, Helvetica, Arial)
**Body Font:** Archivo Variable
**Label Font:** Archivo Variable, uppercase and tracked

**Character:** One self-hosted grotesk at many weights (400, 500, 600, 650, 700), set with tabular figures globally so sizes, counts and dates align in columns like an instrument readout.

### Hierarchy
- **Display** (700, `clamp(1.6rem, 1.1rem + 1.4vw, 2.1rem)`, 1.1, -0.025em): the current folder name or search query; one per view, single line with ellipsis.
- **Headline** (700, 1.6rem, -0.02em): the sign-in unit's wordmark.
- **Title** (650, 1.15rem, 1.3, -0.01em): the selected file's name in the preview panel, balanced wrap; dialog headings run at 1.1rem and viewer file names at 650 body size.
- **Body** (400 to 500, 14px, 1.45): table names (500), rail places (500), facts lists (0.9rem).
- **Meta** (400, 0.82 to 0.85rem): breadcrumbs, folder totals, inline row meta, viewer counts.
- **Label** (600, 0.72rem, 0.1em, uppercase): column sort headers, the rail's Folders group heading, and form field labels. It names the control or column beneath it.
- **Mark** (700, 0.66rem, 0.04em): extension text inside type marks; plate stamps use 0.72rem.

### Named Rules
**The Tabular Everything Rule.** `font-variant-numeric: tabular-nums` is set on the root; never switch it off. Sizes, counts and dates are right-aligned in their columns.

**The Functional Label Rule.** Uppercase tracked labels name a column, a field or a navigation group. They are never placed above a headline as a kicker or category tag.

## Layout

Desktop is a three-column instrument at full viewport height: a 224px rail, a fluid centre, and a 380px preview panel, separated by 1px rules. The centre stacks a top bar (search well, mode switch, New folder, Upload), a folder head (breadcrumb over the display name, folder totals right-aligned on the same baseline), a row of type keys with the List / Pages switch at the right, and then the scrolling file view. The centre gutter is 1.5rem; it drops to 0.75rem on phones.

Below 1100px the rail and preview become fixed sheets over a scrim: the rail slides in from the left (`min(19rem, 85vw)`), the preview from the right (`min(26rem, 100vw)`). Below 720px the preview rises from the bottom (max 88dvh, 12px top corners), size and date columns fold into inline meta under the name, the type keys become a single horizontally scrolling strip (4.6rem by 3.1rem), and the view switch is hidden.

Spacing is a compact rem rhythm: 0.15rem between list items, 0.4 to 0.6rem inside controls, 0.75rem cell padding, 1 to 1.25rem between groups, 1.5rem for gutters. Rows are 2.75rem (3.25rem on phones).

### Named Rules
**The One Baseline Rule.** Previews (panel stage, Pages view stages, type plates) are bottom-aligned on a hairline at one fixed stage height (`min(25rem, 48dvh)` in the panel, 11rem in Pages), so documents compare by true shape. Portrait pages use 8.5:11, slides, sheets and media 16:10, images square.

**The Magnitude Rule.** File size is shown as text plus a log-scaled bar (about 12px per tenfold step, 2 to 52px, 5px tall, ink at 70%), so relative size reads at a glance.

## Elevation & Depth

The system is flat and tonal at rest: housing, panel and well are three tones of the same grey, divided by hairline rules. Depth is physical rather than atmospheric. Keys rise on a 2px skirt and an inner top highlight; fields and the search well sink with an inset shadow. Real drop shadows are reserved for two things: paper (pages and plates) and floating layers (sheets, dialogs, toast, drop zone).

### Shadow Vocabulary
- **Key skirt** (`box-shadow: 0 2px 0 var(--key-skirt), inset 0 1px 0 var(--key-light)`): every resting key; signal keys use `signal-press` as the skirt.
- **Key pressed** (`box-shadow: 0 0 0 var(--key-skirt), inset 0 1px 3px rgb(0 0 0 / 0.16)` with `translateY(2px)`): active and `aria-pressed` keys.
- **Well** (`box-shadow: inset 0 1px 2px rgb(0 0 0 / 0.1)`): fields and the search well.
- **Page** (`--shadow-page`): document pages, plates and the viewer's paper.
- **Float** (`--shadow-float`): mobile sheets, dialogs, toast, drop zone.

### Named Rules
**The Keys Rise, Wells Sink Rule.** Things you press stand up on a skirt; things you type into are recessed. The sign-in unit borrows the skirt as the appliance faceplate; nothing else gets a hard edge shadow.

**The Paper Or Floating Rule.** A soft drop shadow means either a sheet of paper or a layer above the app. Cards, rows and panels do not float.

## Shapes

Corners are gently rounded and consistent: 6px (`--radius`) for keys, fields, rail places and toast; 3px for type marks and stamps; 4px for the mode switch segments and the shortcut keycap; 10px for dialogs and the drop zone; 12px for the sign-in unit and the top of the phone bottom sheet. Pages and plates are square-cornered paper. Round shapes are reserved for indicators: the brand dot, the status light, and the spinner. Lines are 1px hairlines; 2px only for the signal focus ring, the selected Pages underline and the dashed drop outline.

## Components

### Keys
The one control shape in Kestrel, taken from a calculator keypad: tactile, short-travel, quiet until pressed.
- **Shape:** 6px corners, 2.25rem tall, 0 0.9rem padding, 600 weight, icon gap 0.45rem.
- **Default:** key face on a key-skirt edge with a 1px top highlight.
- **Signal:** signal orange with a burnt-orange skirt; one per group, for the primary action.
- **Quiet:** transparent, no skirt, ink-2 text; for toolbar and close icons.
- **Icon:** square 2.25rem; Danger variant colours the glyph only.
- **Hover (fine pointers only):** default keys take the pressed face colour; signal keys lighten 8% toward white; quiet keys darken text to ink.
- **Press:** 2px downward travel over 100ms ease-out, skirt collapses, inner shadow appears. `aria-pressed="true"` keys hold the pressed state.
- **Disabled:** 50% opacity.

### Type keys (signature)
The keypad that filters the folder. Each is a 5.1rem by 3.4rem key showing a short family-colour bar and count on the top line and the family name below; All has no bar. Pressed, the key sinks, tints 15% toward its family colour, draws a 1.5px inset ring in that colour, and its bar runs out to full width (scaleX over 180ms). Pressing the active key again returns to All.

### Type marks and plates
- **Type mark:** 2.6rem by 1.3rem, 3px corners, family-colour fill, white extension text (near-black in dark); folders show a charcoal folder glyph instead.
- **Type plate:** stands in for a file without a thumbnail: a blank sheet of the family's page shape on paper with the page shadow, a family-colour stamp at top and three grey text lines at the foot.

### Inputs / Fields
- **Style:** panel fill, no border, 6px corners, 2.4rem tall, inset well shadow; on housing-coloured containers (new-folder row, sign-in) the fill becomes housing.
- **Focus:** a 2px signal ring added outside the well.
- **Search well:** 2.5rem, leading search glyph, a `/` keycap hint that hides on focus, and a segmented Names / Photos switch sitting in a darker well with a raised face on the active segment.

### File table
Fixed-layout table with a sticky housing-coloured header of uppercase sort labels; rows 2.75rem, soft-rule separators, a 3.9rem mark column, right-aligned size (with magnitude bar) and date columns. Hover tints the row toward panel; the selected row fills with panel. In Pages view the same files sit as page specimens on a hairline baseline; the selected one swaps its hairline for a 2px signal line.

### Navigation (rail)
Wordmark with signal dot at top, then the Library place, a Folders label and folder places (2.15rem, ink-2, 500). The active place fills with panel and gains a 1px bottom rule. A footer readout carries the status light (green steady when idle, amber breathing while working), library totals in a two-column tabular list, and account keys. Below 1100px the rail is a left sheet.

### Preview panel
Fixed stage with cross-fading pages on one baseline, the file name as Title, a facts list (dt in ink-3), and an action row: a full-width signal Open key, Download, and icon keys for Rename and Delete. Folders show a per-family breakdown with family-colour bars.

### Dialogs, toast, viewer
Dialogs are panel-coloured, 10px, floated, scaling in from 0.97; the backdrop is a warm black at 35%. The toast is an ink slab with housing text, rising from the bottom centre. The viewer fills the viewport in housing, opens from a 0.985 scale over 200ms, and puts paper documents on the page shadow.

### Motion
Short and mechanical: 100ms key travel, 120 to 180ms state and fades, 200 to 240ms dialogs and toast, 280ms sheets on a drawer curve (`cubic-bezier(0.32, 0.72, 0, 1)`); everything else uses `cubic-bezier(0.23, 1, 0.32, 1)`. Under reduced motion, transitions keep only opacity and colour changes.

## Do's and Don'ts

### Do:
- **Do** build every standalone button as a key: 6px corners, 2px skirt, 2px travel on press.
- **Do** keep exactly one signal key per action group; everything else is a default or quiet key.
- **Do** identify files by family colour and type mark, using the existing `--t-*` tokens in both schemes.
- **Do** right-align numbers and keep tabular figures on.
- **Do** stand previews on one baseline at one scale, on paper with the page shadow.
- **Do** separate regions with 1px rules and tonal steps (housing, panel, well) rather than shadows.
- **Do** gate hover styles behind `(hover: hover) and (pointer: fine)`.

### Don't:
- **Don't** introduce a blue accent, a white sidebar, or a photo-first thumbnail grid as the default view.
- **Don't** use signal orange or family colours decoratively.
- **Don't** put drop shadows on rows, cards or panels; only paper and floating layers cast them.
- **Don't** use the uppercase label style as a kicker or eyebrow above a heading.
- **Don't** add a second typeface; Archivo carries every role.
