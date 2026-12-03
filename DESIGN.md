---
name: Kestrel
description: A calm self-hosted file browser on a quiet canvas, with one teal accent.
colors:
  bg: "#f4f6f5"
  surface: "#ffffff"
  surface-2: "#edf0ef"
  surface-3: "#e3e7e6"
  border: "#dadfdd"
  border-strong: "#7c8683"
  text: "#1c2120"
  text-2: "#4a5351"
  text-3: "#616b68"
  accent: "#0b6b62"
  accent-hover: "#095a52"
  accent-press: "#074a44"
  on-accent: "#ffffff"
  accent-container: "#d3ece8"
  accent-container-hover: "#c2e3de"
  on-accent-container: "#06403a"
  danger: "#b3261e"
  on-danger: "#ffffff"
  danger-container: "#fbe9e7"
  ok: "#1e6b3a"
  warn: "#8a5300"
  inverse: "#2a302e"
  on-inverse: "#f1f4f3"
  inverse-accent: "#8fe0d4"
  t-folder: "#56605d"
  t-pdf: "#c0362c"
  t-doc: "#3b5ba9"
  t-sheet: "#2e7d32"
  t-slides: "#b25e09"
  t-image: "#9c3d7a"
  t-media: "#6a4c93"
  t-archive: "#5f6664"
  t-other: "#5f6664"
  viewer-bar: "#191d1c"
  viewer-text: "#e6eae9"
  viewer-text-2: "#b4bcba"
  viewer-accent: "#62cfc1"
  viewer-on-accent: "#06302c"
  paper: "#ffffff"
  paper-text: "#1c2120"
typography:
  headline:
    fontFamily: "Inter Variable, system-ui, -apple-system, Segoe UI, Roboto, sans-serif"
    fontSize: "1.375rem"
    fontWeight: 500
    lineHeight: "1.75rem"
  title:
    fontFamily: "Inter Variable, system-ui, -apple-system, Segoe UI, Roboto, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 500
    lineHeight: "1.5rem"
  subtitle:
    fontFamily: "Inter Variable, system-ui, -apple-system, Segoe UI, Roboto, sans-serif"
    fontSize: "1rem"
    fontWeight: 500
    lineHeight: "1.5rem"
  body:
    fontFamily: "Inter Variable, system-ui, -apple-system, Segoe UI, Roboto, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: "1.25rem"
  meta:
    fontFamily: "Inter Variable, system-ui, -apple-system, Segoe UI, Roboto, sans-serif"
    fontSize: "0.8125rem"
    fontWeight: 400
    lineHeight: "1.25rem"
  label:
    fontFamily: "Inter Variable, system-ui, -apple-system, Segoe UI, Roboto, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 400
    lineHeight: "1rem"
  mono:
    fontFamily: "ui-monospace, SF Mono, Cascadia Mono, Menlo, Consolas, monospace"
    fontSize: "0.8125rem"
    fontWeight: 400
    lineHeight: "1.25rem"
rounded:
  sm: "4px"
  md: "8px"
  lg: "12px"
  xl: "16px"
  full: "9999px"
spacing:
  s-1: "4px"
  s-2: "8px"
  s-3: "12px"
  s-4: "16px"
  s-5: "20px"
  s-6: "24px"
  s-8: "32px"
  s-12: "48px"
  gutter: "16px"
  topbar: "64px"
  nav: "256px"
  details: "360px"
components:
  button-filled:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.on-accent}"
    typography: "{typography.body}"
    rounded: "{rounded.full}"
    padding: "0 24px"
    height: "40px"
  button-filled-hover:
    backgroundColor: "{colors.accent-hover}"
    textColor: "{colors.on-accent}"
  button-filled-active:
    backgroundColor: "{colors.accent-press}"
    textColor: "{colors.on-accent}"
  button-tonal:
    backgroundColor: "{colors.accent-container}"
    textColor: "{colors.on-accent-container}"
    rounded: "{rounded.full}"
    padding: "0 24px"
    height: "40px"
  button-tonal-hover:
    backgroundColor: "{colors.accent-container-hover}"
    textColor: "{colors.on-accent-container}"
  button-text:
    textColor: "{colors.accent}"
    rounded: "{rounded.full}"
    padding: "0 12px"
    height: "40px"
  button-text-hover:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.accent}"
  button-danger:
    backgroundColor: "{colors.danger}"
    textColor: "{colors.on-danger}"
    rounded: "{rounded.full}"
    padding: "0 24px"
    height: "40px"
  icon-button:
    textColor: "{colors.text-2}"
    rounded: "{rounded.full}"
    size: "40px"
  icon-button-hover:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.text-2}"
  icon-button-pressed:
    backgroundColor: "{colors.accent-container}"
    textColor: "{colors.on-accent-container}"
  new-button:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.on-accent}"
    rounded: "{rounded.xl}"
    padding: "0 20px 0 16px"
    height: "56px"
  field:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    typography: "{typography.body}"
    rounded: "{rounded.md}"
    padding: "0 16px"
    height: "48px"
  search-pill:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.text}"
    typography: "{typography.subtitle}"
    rounded: "{rounded.full}"
    padding: "0 4px 0 16px"
    height: "48px"
  search-pill-focus:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
  chip:
    textColor: "{colors.text-2}"
    typography: "{typography.body}"
    rounded: "{rounded.md}"
    padding: "0 12px"
    height: "32px"
  chip-selected:
    backgroundColor: "{colors.accent-container}"
    textColor: "{colors.on-accent-container}"
  nav-item:
    textColor: "{colors.text-2}"
    rounded: "{rounded.full}"
    padding: "0 16px 0 12px"
    height: "36px"
  nav-item-hover:
    backgroundColor: "{colors.surface-3}"
    textColor: "{colors.text-2}"
  nav-item-current:
    backgroundColor: "{colors.accent-container}"
    textColor: "{colors.on-accent-container}"
  file-row:
    textColor: "{colors.text}"
    typography: "{typography.body}"
    height: "48px"
  file-row-hover:
    backgroundColor: "{colors.surface-2}"
    rounded: "{rounded.md}"
  file-row-selected:
    backgroundColor: "{colors.accent-container}"
    textColor: "{colors.on-accent-container}"
    rounded: "{rounded.md}"
  file-card:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.text}"
    rounded: "{rounded.lg}"
  file-card-selected:
    backgroundColor: "{colors.accent-container}"
    textColor: "{colors.on-accent-container}"
  folder-chip:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.text}"
    rounded: "{rounded.lg}"
    padding: "0 4px 0 16px"
    height: "48px"
  selection-bar:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.text}"
    rounded: "{rounded.full}"
    padding: "0 8px 0 4px"
    height: "40px"
  menu:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    rounded: "{rounded.lg}"
    padding: "8px 0"
  dialog:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text-2}"
    rounded: "{rounded.xl}"
    padding: "24px"
  toast:
    backgroundColor: "{colors.inverse}"
    textColor: "{colors.on-inverse}"
    typography: "{typography.body}"
    rounded: "{rounded.md}"
    padding: "0 8px 0 16px"
  tooltip:
    backgroundColor: "{colors.inverse}"
    textColor: "{colors.on-inverse}"
    typography: "{typography.label}"
    rounded: "{rounded.sm}"
    padding: "4px 8px"
  upload-panel:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    rounded: "{rounded.lg}"
    width: "360px"
---

# Design System: Kestrel

## Overview

**Creative North Star: "The Quiet Canvas"**

Kestrel is a calm file browser: a quiet grey-green canvas, one white content panel floating on it with 16px corners, one teal accent, and a fixed colour for each kind of file. The chrome (top bar and side navigation) sits directly on the canvas with no borders of its own; everything a person works on lives inside the panel. Nothing competes with file names.

The layout deliberately borrows the file-manager patterns people already know from cloud drives: a New button at the head of the side navigation, a folder list and Recent, a centred search pill with a Names / Photos switch, list and grid views, a details pane, context menus, a selection bar, an upload panel and toasts. It borrows the patterns only. Kestrel uses no third-party branding, fonts or brand colours: the typeface is self-hosted Inter, the accent is Kestrel's own teal, the mark is a teal rounded square with a white disc, and the icons are the project's own 24px stroke set.

Density is medium and even. Rows are 48px, controls are 40px, and every measure comes from one eight-step spacing scale. State is shown by tone, not by decoration: hover steps a surface one shade darker, selection fills with the pale teal container, and motion is short, single-curve and optional. Light and dark are the same system with the tokens redefined; the viewer is dark in both, and text and table previews stay on light paper in both.

**Key Characteristics:**
- One floating white panel on a quiet canvas; chrome has no borders of its own.
- One teal accent for the primary action, focus, selection and progress.
- Fixed file-type colours on icons only, never on text.
- Pill-shaped controls, soft rounded containers, 1px hairlines inside the panel.
- One typeface (Inter) in three weights: 400, 500 and 600 for the wordmark.
- Shadows only on layers that float above the panel.
- Familiar drive patterns, none of anyone else's brand.

## Colors

A cool, slightly green neutral ramp with a single deep teal and a mid-saturation spectrum reserved for file-type icons.

### Primary
- **Kestrel Teal** (`accent`): filled buttons, the New button, text buttons and links, the focus ring, the text caret, drag-target outlines, the drop pill, progress bars and rings, and the brand mark. Its hover and press steps are `accent-hover` and `accent-press`; text on it is `on-accent`.
- **Teal Container** (`accent-container`, text `on-accent-container`): the selected state everywhere: selected rows, cards and folder chips, the current navigation item, pressed chips and icon buttons, the checked view segment, tonal buttons and text selection. It steps to `accent-container-hover` under the pointer.

### Secondary: file types
One colour per family, applied to the type icon and nothing else: `t-folder` slate, `t-pdf` red, `t-doc` blue, `t-sheet` green, `t-slides` amber, `t-image` magenta, `t-media` violet (video and audio), `t-archive` and `t-other` grey. Family membership and the icon each family draws live in `web/src/lib/files.ts`. On a selected item the icon switches to `accent`; in the viewer bar it switches to `viewer-text-2`.

### Neutral
- **Canvas** (`bg`): the page, the top bar, the side navigation and the navigation drawer.
- **Surface** (`surface`): the main panel, the details pane, menus, dialogs, sheets, the upload panel, fields, the focused search pill, the checked mode segment and thumbnail wells in cards.
- **Surface 2** (`surface-2`): resting fill for cards, folder chips, the search pill, the selection bar, the upload panel header and the details preview well; hover fill for rows, menu items and controls sitting on `surface`.
- **Surface 3** (`surface-3`): hover fill for anything already on `surface-2` or on the canvas (cards, folder chips, navigation items), the mode switch tray, meter and ring tracks.
- **Border** (`border`): 1px hairlines: row separators, the list header rule, menu dividers, the status readout rule.
- **Strong Border** (`border-strong`): outlines that must read as a control edge: fields, chips, the view switch, the sheet handle, scrollbar thumbs.
- **Text** / **Text 2** / **Text 3** (`text`, `text-2`, `text-3`): names and headings; secondary text, icons and list cells; tertiary text (labels, placeholders, counts, shortcut hints).
- **Inverse** (`inverse`, `on-inverse`, `inverse-accent`): toasts, tooltips and the blocked-drop pill; `inverse-accent` is the toast action and the focus ring on inverse surfaces.
- **Danger** (`danger`, `on-danger`, `danger-container`), **OK** (`ok`), **Warn** (`warn`): destructive buttons, menu items and field errors; upload success; upload conflicts and the nearly-full storage meter.
- **Viewer** (`viewer-*`): the viewer's own dark set, used in both themes; its backdrop is `rgb(14 16 15 / 0.94)` and its controls are white at 8% and 16%.
- **Paper** (`paper`, `paper-text`): text and table previews, light in both themes.

### Dark scheme
Applied under `prefers-color-scheme: dark` unless `data-theme='light'` is set, and forced by `data-theme='dark'` from the account menu. The same token names are redefined in `web/src/app.css`: canvas `#111413`, surface `#191d1c`, surface-2 `#232827`, surface-3 `#2c3231`, border `#323938`, text `#e6eae9`, accent `#62cfc1` with dark text `#06302c` on it, accent container `#1d4a45` with `#cdf3ee` text, inverse swapped to light (`#e6eae9`), and lifted file-type colours (PDF `#f0857a`, doc `#9db4f5`, sheet `#7cc98a`, slides `#f0a955`, image `#e59ac6`, media `#b9a2e3`, folder `#a9b2b0`). Floating surfaces gain a 1px `border` outline because shadows read weakly on dark.

### Named Rules
**The One Accent Rule.** Teal is the only accent. The solid teal marks the primary action, focus and progress; the pale container marks what is selected or current. Neither is used to decorate, and no second accent hue is introduced.

**The Icon-Only Colour Rule.** File-type colours appear on type icons only: never on text, backgrounds, borders or status. A new family needs a `--t-*` token in both schemes before it gets a colour.

**The Tokens Only Rule.** Components take colour from the custom properties in `web/src/app.css`. No raw hex in a component; ask for a token instead of adding one locally.

**The Own Brand Rule.** The layout may follow familiar drive conventions; the identity may not. No third-party logos, product names, typefaces or brand colours.

## Typography

**Display Font:** Inter Variable (with system-ui, -apple-system, Segoe UI, Roboto, sans-serif)
**Body Font:** Inter Variable
**Label/Mono Font:** the platform monospace stack (ui-monospace, SF Mono, Cascadia Mono, Menlo, Consolas), in text previews only

**Character:** One self-hosted neutral sans at a small, tight ramp. Hierarchy comes from size and a single step of weight (400 to 500), never from capitals, tracking or bold. Sizes are in rem so text zooms with the browser.

### Hierarchy
- **Headline** (500, 1.375rem / 22px, 1.75rem line): dialog titles, empty-state and error headings. The Kestrel wordmark uses the same size at 600, the only 600 in the product.
- **Title** (500, 1.125rem / 18px, 1.5rem line): the current folder in the breadcrumb; parent crumbs use the same size at 400 in `text-2`.
- **Subtitle** (500, 1rem / 16px, 1.5rem line): the details pane title, the viewer file name and the sign-in heading. The search input and bottom-sheet rows use this size at 400.
- **Body** (400, 0.875rem / 14px, 1.25rem line): the default. File names, buttons, chips, navigation items and menu headers use it at 500.
- **Meta** (400, 0.8125rem / 13px, 1.25rem line): list cells (location, modified, size), mode segments, menu shortcut hints, sign-in field labels (500), counts.
- **Label** (400, 0.75rem / 12px, 1rem line): the navigation group label (500), details field names, second lines under names, tooltips, field errors, the status readout. Sentence case, no tracking.
- **Mono** (0.8125rem): text-file previews in the viewer.

### Named Rules
**The Two Weights Rule.** 400 for reading, 500 for names, controls and headings. 600 belongs to the wordmark alone. Nothing bolder exists.

**The Sentence Case Rule.** No uppercase and no letter-spacing anywhere. Small labels name a field, a column or a navigation group in sentence case.

**The Tabular Where It Counts Rule.** Tabular figures are opt-in through the `tabular` helper: the Size and Modified columns, counters and progress. Running text keeps proportional figures.

**The 16px On Touch Rule.** Under a coarse pointer every input renders at 1rem so mobile browsers do not zoom the page on focus.

## Layout

The shell is a full-height grid on the canvas: a 64px top bar across the top (brand, a centred search pill up to 720px wide, account), a 256px side navigation at the left, and the main panel filling the rest with a 16px gutter on its right and bottom. The brand occupies the navigation's column so the search starts where the panel does. The side navigation stacks the New button, Library and Recent, a small "Folders" label, the library's top-level folders (the only part that scrolls) and a status readout pinned to the foot.

Inside the panel: a 56px bar holding the breadcrumb or the selection bar at the left and sort and view controls at the right, a 48px row of filter chips whose trailing edge fades out, then the scroll region. The bar gains a bottom hairline only once the content has scrolled. List view is a CSS grid of name, modified (168px), size (104px) and actions (48px) under a sticky 40px header, with 48px rows; search results add a 220px location column when the panel is at least 820px wide, otherwise the location sits under the name. Grid view puts folders first as 48px chips and files as cards, both on `repeat(auto-fill, minmax(220px, 1fr))`.

The details pane is 360px wide. From 1280px it is an inline column beside the panel; from 1024px it floats over the panel's right edge; below 1024px it is a right-hand sheet.

Responsive steps:
- **Below 1024px:** the navigation becomes a left drawer (up to 280px) opened from a menu button; the brand shrinks to the mark; the Size column is dropped; grid columns start at 200px.
- **Below 768px:** the panel goes full bleed with square corners; the top bar is 56px with no brand and a 40px search pill; the mode switch moves to its own row under the bar while searching; the list header and Modified column go and rows grow to 56px with metadata under the name; the grid is two columns; the New button becomes a 56px floating button at the bottom right; its choices open as a bottom sheet with 56px rows; the toast and upload panel span the width.
- **Coarse pointers:** icon buttons, small buttons, menu items, navigation items and the view switch grow to 44px.

Spacing uses eight steps only: 4, 8, 12, 16, 20, 24, 32 and 48px. Stacking below the browser top layer has three named levels (floating New button, upload panel, toast); dialogs, sheets, menus, tooltips and the viewer use the native top layer (`dialog` and `popover`).

### Named Rules
**The One Panel Rule.** Content lives in a single `surface` panel on the canvas. The top bar and navigation are never boxed, bordered or given their own surface.

**The Eight Steps Rule.** Every gap and padding is one of the eight spacing tokens. Control heights are a small fixed set: 32, 36, 40, 48 and 56px, with 44px as the touch minimum.

## Elevation & Depth

A hybrid: flat and tonal at rest, shadowed only when something floats. The canvas, the panel and the two fill tones do all the layering inside the page; cards, rows and chips never cast a shadow. Three shadow levels exist for surfaces above the panel, and in the dark scheme every floating surface also takes a 1px `border` outline (`--float-border`), because a shadow alone disappears on a dark canvas.

### Shadow Vocabulary
- **Shadow 1** (`box-shadow: 0 1px 2px rgb(0 0 0 / 0.08), 0 1px 3px rgb(0 0 0 / 0.06)`): a slight lift on something that stays in place: the New button in the navigation, the focused search pill, the checked mode segment.
- **Shadow 2** (`box-shadow: 0 2px 6px rgb(0 0 0 / 0.1), 0 8px 24px rgb(0 0 0 / 0.12)`): small transient layers: menus, toasts, the drop pill, the skip link.
- **Shadow 3** (`box-shadow: 0 4px 12px rgb(0 0 0 / 0.12), 0 16px 48px rgb(0 0 0 / 0.18)`): large layers: dialogs, sheets, the overlay details pane, the upload panel, the floating New button.
- **Scrim** (`rgb(17 20 19 / 0.4)`, dark `rgb(0 0 0 / 0.56)`): behind dialogs and sheets. The viewer is its own scrim.

### Named Rules
**The Float To Cast Rule.** A shadow means the surface is above the panel and will go away or can be dismissed. Rows, cards, chips and the panel itself are flat.

**The Tone For State Rule.** Hover is one tonal step (`surface` to `surface-2`, `surface-2` to `surface-3`); selection is the teal container. State never adds a shadow or a border.

## Shapes

Round and soft. Anything a person presses in one go is a full pill or circle (9999px): buttons, icon buttons, navigation items, the search pill, the mode and view switches, the selection bar, the drop pill, meters. Containers step down by size: 16px for the main panel, details pane, dialogs, sheets, the sign-in card and the New button; 12px for cards, folder chips, menus, the upload panel and preview wells; 8px for fields, filter chips, toasts, thumbnail wells, hovered and selected rows, and breadcrumb hit areas; 4px for tooltips, skeleton blocks and the storage badge. Sheets round only the edge that faces the page.

Lines are 1px: `border` for separators and `border-strong` for control outlines. 2px is reserved for the focus ring, the drag-target outline (dashed over the whole panel for a file drop from the operating system), invalid-field outlines and thin progress bars. Icons are 24px-grid strokes at 1.75 width with round caps and joins, drawn at 20px by default; only the folder icon is filled.

## Components

### Buttons
Quiet pills that change tone, never shape.
- **Shape:** full pill (9999px), 40px tall, 24px side padding, 500 weight, 8px icon gap; a small 32px height exists for tight rows. A transparent 1px border is always present so forced-colours mode can draw it.
- **Filled:** `accent` with `on-accent` text; one per dialog or action group. Hover `accent-hover`, press `accent-press`.
- **Tonal:** `accent-container` with `on-accent-container` text, for a secondary action that still deserves weight.
- **Text:** `accent` text on nothing, 12px side padding; hover fills `surface-2`. Used for Cancel and other low-emphasis actions.
- **Danger:** `danger` with `on-danger` text for a confirmed destructive action.
- **Icon button:** a 40px circle (32px small), `text-2` icon; hover fills `surface-2` (or `surface-3` when it sits on `surface-2`); pressed or checked fills with the teal container.
- **Press:** every button scales to 0.97 for 100ms. **Disabled:** 38% opacity.
- **Focus:** the global 2px `accent` outline at 2px offset; items inside the file collection draw it inset.

### New button (signature)
The one primary action of the whole app. In the navigation it is a 56px-tall teal block with 16px corners, a plus icon and the word "New", lifted on Shadow 1; it opens a menu of upload and new-folder choices. On phones it becomes a 56px square floating at the bottom right on Shadow 3, and it rises out of the way of the upload panel.

### Chips
- **Style:** 32px tall, 8px corners, 1px `border-strong` outline, transparent fill, `text-2` at 500; an optional count in `text-3`.
- **Selected:** outline removed, teal container fill and text. Filter chips scroll horizontally in a 48px row with a fading trailing edge.

### Cards / Containers
- **File card:** `surface-2`, 12px corners, no border and no shadow; an inset 4:3 thumbnail well on `surface` with 8px corners, then a 48px footer with the type icon, the name at 500 and a "more" button that appears on hover, focus or selection.
- **Folder chip:** a 48px `surface-2` bar with 12px corners: filled folder icon, name, "more" button.
- **States:** hover steps to `surface-3`; selected fills with the teal container and turns the type icon teal; a drag target adds a 2px teal inset outline; an item being dragged drops to 40% opacity.

### File list
Rows are 48px with a 1px `border` separator, the type icon and name (500) at the left and `text-2` cells in the meta size. Hover rounds the row to 8px and fills `surface-2`; selected rounds it, removes the separator and fills with the teal container. The sticky 40px header holds sort buttons with an arrow on the active column.

### Inputs / Fields
- **Field:** `surface` fill, 1px `border-strong` outline, 8px corners, 48px tall (56px in dialogs and on sign-in), 16px padding.
- **Focus:** a 2px `accent` outline drawn inset over the border, so the text does not move. **Error:** the same in `danger`, with a 12px message beneath.
- **Search pill:** a 48px full pill on `surface-2` with a leading search icon, a 16px input, a clear button and the Names / Photos switch at its trailing end (a `surface-3` tray whose checked segment is a `surface` pill on Shadow 1). Focused, the pill turns `surface`, lifts on Shadow 1 and takes the 2px focus ring itself.

### Navigation
Items are 36px full pills with a 20px icon and a 500 label in `text-2`. Hover fills `surface-3`; the current item fills with the teal container. Folders in the list are drop targets and show the 2px teal inset outline during a drag. The foot carries a 12px status readout with a 4px storage meter (teal, amber when nearly full) and a 2px indeterminate bar while scanning. Breadcrumbs in the panel are 18px crumbs with 8px-cornered hover areas and chevron separators; the current one opens the folder's menu.

### Selection bar
When anything is selected it replaces the breadcrumb: a 40px `surface-2` pill holding a close button, the count at 500 and icon buttons for the available actions.

### Menus, dialogs, sheets
- **Menu:** `surface`, 12px corners, Shadow 2, 8px vertical padding; 36px items with a 20px leading icon, optional shortcut hint in `text-3`, 1px dividers; the focused item fills `surface-2` (hover moves focus); destructive items are `danger`. Grows from 0.97 scale at the corner it hangs from; opened from the keyboard it appears instantly.
- **Dialog:** `surface`, 16px corners, 24px padding, Shadow 3 over the scrim; headline title, `text-2` body, actions right-aligned with 8px gaps (text button, then filled or danger). Scales in from 0.97.
- **Sheet:** the navigation drawer from the left, details from the right, the New choices from the bottom on phones (max 85dvh, with a 32px by 4px handle). Sheets follow the finger while dragged.

### Details pane
A 56px header (type icon, title, close), a 4:3 preview well on `surface-2` with 12px corners, a definition list with 12px `text-3` field names over `text` values, and a wrapping row of action buttons.

### Upload panel and toasts
- **Upload panel:** fixed at the bottom right, 360px wide, 12px corners, Shadow 3; a 48px `surface-2` header with a 2px teal progress bar along its bottom edge, and a collapsible list (max 280px) of rows with a type icon, the name, and a progress ring, tick or alert.
- **Toast:** an inverse slab at the bottom left (bottom centre on phones), 8px corners, minimum 48px tall, Shadow 2, with an optional action in `inverse-accent` and a close button. It never overlaps the upload panel.
- **Tooltip:** inverse, 4px corners, 12px text.

### Viewer
Full-viewport and dark in both themes: a 64px bar with close, the file name, a count, a Download pill on white at 8%, and circular 40px controls; 48px previous and next buttons at the sides (a bottom bar on phones). Documents and tables render on `paper`. It fades in while the stage scales up from 0.98.

### Motion
One curve, `cubic-bezier(0.23, 1, 0.32, 1)`, for every transition. Durations are tokens and nothing exceeds 250ms: 100ms hover and press, 140ms menus, 150ms fades and the drop pill, 180ms toasts, 200ms dialogs, the viewer and panels, 240ms drawers and sheets. Exits are shorter than entries and are plain fades. The only keyframe loops are the skeleton pulse (1.2s), the indeterminate bar (1.5s) and the spinner (0.8s); progress bars and rings follow real progress linearly. Keyboard-driven opens do not animate. Under reduced motion all transforms and layout transitions are removed, durations drop to 100ms fades, and only the spinner keeps moving.

## Do's and Don'ts

### Do:
- **Do** take every colour, radius, space, shadow, duration and easing from the tokens in `web/src/app.css`.
- **Do** keep one filled teal button per dialog or action group; use tonal or text buttons for the rest.
- **Do** show selection with the teal container and hover with one tonal step.
- **Do** colour file-type icons with the `--t-*` tokens and leave the file name in `text`.
- **Do** make pressable controls full pills or circles, and size containers at 16, 12 or 8px corners by their scale.
- **Do** give floating surfaces `border: var(--float-border)` with their shadow so they hold up in the dark scheme.
- **Do** gate hover styles behind `(hover: hover) and (pointer: fine)` and grow targets to 44px under `(pointer: coarse)`.
- **Do** keep the 2px focus outline visible on everything focusable.
- **Do** follow familiar file-manager conventions for where things live, so nobody has to learn the layout.

### Don't:
- **Don't** use any third-party logo, product name, typeface or brand colour, or a multi-colour mark; the borrowed part is the layout, not the identity.
- **Don't** introduce a second accent hue or use teal as decoration.
- **Don't** put file-type colours on text, fills, borders or status.
- **Don't** put shadows or borders on rows, cards, chips or the main panel.
- **Don't** set type in uppercase, add letter-spacing, or use a weight above 500 outside the wordmark.
- **Don't** write raw hex, raw durations or a second easing curve in a component.
- **Don't** animate anything longer than 250ms, or animate an action triggered from the keyboard.
- **Don't** add spacing values outside the eight-step scale.
