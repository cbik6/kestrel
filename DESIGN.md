---
name: Kestrel
description: A flat, dense self-hosted file browser. A hairline frame, tools beside the content, one teal accent.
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
  md: "6px"
  lg: "8px"
  xl: "10px"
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
  toolbar: "52px"
  nav: "256px"
  details: "360px"
components:
  button-filled:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.on-accent}"
    typography: "{typography.body}"
    rounded: "{rounded.md}"
    padding: "0 16px"
    height: "36px"
  button-filled-hover:
    backgroundColor: "{colors.accent-hover}"
    textColor: "{colors.on-accent}"
  button-filled-active:
    backgroundColor: "{colors.accent-press}"
    textColor: "{colors.on-accent}"
  button-tonal:
    backgroundColor: "{colors.accent-container}"
    textColor: "{colors.on-accent-container}"
    rounded: "{rounded.md}"
    padding: "0 16px"
    height: "36px"
  button-tonal-hover:
    backgroundColor: "{colors.accent-container-hover}"
    textColor: "{colors.on-accent-container}"
  button-text:
    textColor: "{colors.accent}"
    rounded: "{rounded.md}"
    padding: "0 12px"
    height: "36px"
  button-text-hover:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.accent}"
  button-danger:
    backgroundColor: "{colors.danger}"
    textColor: "{colors.on-danger}"
    rounded: "{rounded.md}"
    padding: "0 16px"
    height: "36px"
  icon-button:
    textColor: "{colors.text-2}"
    rounded: "{rounded.md}"
    size: "32px"
  icon-button-hover:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.text-2}"
  icon-button-pressed:
    backgroundColor: "{colors.surface-3}"
    textColor: "{colors.text}"
  upload-button:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.on-accent}"
    typography: "{typography.meta}"
    rounded: "{rounded.md}"
    padding: "0 12px 0 8px"
    height: "32px"
  upload-button-hover:
    backgroundColor: "{colors.accent-hover}"
    textColor: "{colors.on-accent}"
  upload-button-active:
    backgroundColor: "{colors.accent-press}"
    textColor: "{colors.on-accent}"
  new-fab:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.on-accent}"
    rounded: "{rounded.lg}"
    size: "56px"
  field:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    typography: "{typography.body}"
    rounded: "{rounded.md}"
    padding: "0 12px"
    height: "40px"
  search-field:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.text}"
    typography: "{typography.meta}"
    rounded: "{rounded.md}"
    padding: "0 4px 0 8px"
    height: "32px"
  search-field-focus:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
  filter-tab:
    textColor: "{colors.text-2}"
    typography: "{typography.meta}"
    height: "28px"
  filter-tab-selected:
    textColor: "{colors.text}"
  view-toggle:
    textColor: "{colors.text-3}"
    rounded: "{rounded.md}"
    height: "32px"
  view-toggle-selected:
    backgroundColor: "{colors.surface-3}"
    textColor: "{colors.text}"
  nav-item:
    textColor: "{colors.text-2}"
    typography: "{typography.meta}"
    rounded: "{rounded.sm}"
    padding: "0 12px"
    height: "32px"
  nav-item-hover:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.text-2}"
  nav-item-current:
    backgroundColor: "{colors.surface-3}"
    textColor: "{colors.text}"
  account-row:
    textColor: "{colors.text}"
    typography: "{typography.meta}"
    rounded: "{rounded.sm}"
    padding: "4px 8px"
    height: "44px"
  account-row-hover:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.text}"
  file-row:
    textColor: "{colors.text}"
    typography: "{typography.body}"
    height: "36px"
  file-row-hover:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.text}"
  file-row-selected:
    backgroundColor: "{colors.accent-container}"
    textColor: "{colors.on-accent-container}"
  file-tile:
    textColor: "{colors.text}"
    typography: "{typography.body}"
    rounded: "{rounded.lg}"
    padding: "4px"
  file-tile-well:
    backgroundColor: "{colors.surface}"
    rounded: "{rounded.md}"
  file-tile-label-hover:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.text}"
    rounded: "{rounded.md}"
  file-tile-label-selected:
    backgroundColor: "{colors.accent-container}"
    textColor: "{colors.on-accent-container}"
    rounded: "{rounded.md}"
  selection-bar:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.text}"
    rounded: "{rounded.md}"
    padding: "0 8px 0 4px"
    height: "36px"
  menu:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    rounded: "{rounded.md}"
    padding: "4px 0"
  dialog:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text-2}"
    rounded: "{rounded.lg}"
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
    rounded: "{rounded.md}"
    width: "360px"
---

# Design System: Kestrel

## Overview

**Creative North Star: "The Hairline Frame"**

Kestrel reads as a well-made desktop file manager, not a web suite: flat, precise and dense, with the tools sitting next to the content they act on. The window is one full-bleed frame divided by 1px hairlines. A tinted navigation column runs the full height on the left, the white content area is flush to every edge, and details dock as a third column on the right. Nothing floats on a canvas and nothing is boxed in a rounded panel.

There is no global top bar. The navigation column opens with the Kestrel mark and wordmark and closes with a status line and the account row. The content area has its own 52px toolbar: the path on the left, then the Upload split button, a rectangular search field, the list/grid toggle and the details toggle. Under it sit plain text filter tabs and then the listing, as a 36px-row list or one unified grid of same-shaped tiles. The identity is Kestrel's own: self-hosted Inter, one teal accent, a fixed colour per file type on icons, and the project's own 24px stroke icon set.

Density is high and even: 32px toolbar controls and navigation rows, 36px list rows and buttons, small corners (4 to 8px). State is shown by tone: hover steps a surface one shade darker, chrome that is "on" takes a neutral fill, and only selected files take the pale teal container. Motion is short, single-curve and optional. Light and dark are the same system with the tokens redefined; the viewer is dark in both, and text and table previews stay on light paper in both.

**Key Characteristics:**
- A flat, full-bleed frame divided by 1px hairlines; no floating panel, no canvas gutter.
- No top bar: brand and account live in the navigation column, tools live in the content toolbar.
- One teal accent for the primary action, focus, file selection and progress; chrome state is neutral.
- Fixed file-type colours on icons only, never on text.
- Small rectangular shapes (4, 6 and 8px corners); nothing pressable is a pill.
- One typeface (Inter) in three weights: 400, 500 and 600.
- Shadows only on layers that float above the frame.

## Colors

A cool, slightly green neutral ramp with a single deep teal and a mid-saturation spectrum reserved for file-type icons.

### Primary
- **Kestrel Teal** (`accent`): filled buttons, the Upload split button and the floating New button, text buttons and links, the focus ring, the text caret, the 2px bar on the current navigation row, the 2px underline on the active filter tab, the selection outline and check on grid tiles, drag-target outlines, the drop notice, progress bars and rings, and the brand mark. Its hover and press steps are `accent-hover` and `accent-press`; text on it is `on-accent`.
- **Teal Container** (`accent-container`, text `on-accent-container`): selected files and drop targets only: selected list rows, the label of a selected tile, a folder (row, tile, navigation row or breadcrumb) with a drag over it, tonal buttons and text selection. It steps to `accent-container-hover` under the pointer. It is no longer the "current" or "pressed" fill for chrome.

### Secondary: file types
One colour per family, applied to the type icon and nothing else: `t-folder` slate, `t-pdf` red, `t-doc` blue, `t-sheet` green, `t-slides` amber, `t-image` magenta, `t-media` violet (video and audio), `t-archive` and `t-other` grey. Family membership and the icon each family draws live in `web/src/lib/files.ts`. On a selected list row the icon switches to `accent`; in the viewer bar it switches to `viewer-text-2`.

### Neutral
- **Canvas** (`bg`): the navigation column and the navigation drawer, the page behind sign-in, and the details preview well. It is a column tint, not a backdrop the content floats on.
- **Surface** (`surface`): the content area, the docked details column, menus, dialogs, sheets, the upload panel, fields, the focused search field, tile thumbnail wells and the `/` key hint.
- **Surface 2** (`surface-2`): resting fill for the search field, the selection bar and skeletons; hover fill for list rows, tile labels, navigation rows, the account row, menu items and controls sitting on `surface` or `bg`.
- **Surface 3** (`surface-3`): the neutral "on" fill: the current navigation row, the chosen half of the view toggle, the checked search mode, pressed or checked icon buttons, the open account row, the avatar and the storage meter track. Also the hover step for controls already on `surface-2`.
- **Border** (`border`): every 1px hairline: the frame dividers (navigation, toolbar, details, navigation foot), list row separators, the list header rule, tile thumbnail outlines, the search field and view toggle outlines, menu dividers and details property rules.
- **Strong Border** (`border-strong`): the outline of form fields, a tile thumbnail under the pointer, the hover underline on a filter tab, the sheet handle and scrollbar thumbs.
- **Text** / **Text 2** / **Text 3** (`text`, `text-2`, `text-3`): names, headings and anything "on"; secondary text, icons, list cells and resting navigation rows; tertiary text (labels, column headers, tile metadata, placeholders, counts, shortcut hints, unchosen toggle icons).
- **Inverse** (`inverse`, `on-inverse`, `inverse-accent`): toasts, tooltips and the blocked-drop notice; `inverse-accent` is the toast action and the focus ring on inverse surfaces.
- **Danger** (`danger`, `on-danger`, `danger-container`), **OK** (`ok`), **Warn** (`warn`): destructive buttons, menu items and field errors; upload success; upload conflicts, the nearly-full storage meter and the Read-only badge.
- **Viewer** (`viewer-*`): the viewer's own dark set, used in both themes; its backdrop is `rgb(14 16 15 / 0.94)` and its controls are white at 8% and 16%.
- **Paper** (`paper`, `paper-text`): text and table previews, light in both themes.

### Dark scheme
Applied under `prefers-color-scheme: dark` unless `data-theme='light'` is set, and forced by `data-theme='dark'` from the account menu. The same token names are redefined in `web/src/app.css`: canvas `#111413`, surface `#191d1c`, surface-2 `#232827`, surface-3 `#2c3231`, border `#323938`, text `#e6eae9`, accent `#62cfc1` with dark text `#06302c` on it, accent container `#1d4a45` with `#cdf3ee` text, inverse swapped to light (`#e6eae9`), and lifted file-type colours (PDF `#f0857a`, doc `#9db4f5`, sheet `#7cc98a`, slides `#f0a955`, image `#e59ac6`, media `#b9a2e3`, folder `#a9b2b0`). Floating surfaces gain a 1px `border` outline because shadows read weakly on dark.

### Named Rules
**The One Accent Rule.** Teal is the only accent. The solid teal marks the primary action, focus, progress and the thin "you are here" marks (the navigation bar, the tab underline); the pale container marks selected files and drop targets. Neither is used to decorate, and no second accent hue is introduced.

**The Neutral Chrome Rule.** Chrome that is on, current or pressed takes `surface-3` and `text`, as in a desktop toolbar. The teal container is kept for the files a person has selected, so selection never competes with the frame.

**The Icon-Only Colour Rule.** File-type colours appear on type icons only: never on text, backgrounds, borders or status. A new family needs a `--t-*` token in both schemes before it gets a colour.

**The Tokens Only Rule.** Components take colour from the custom properties in `web/src/app.css`. No raw hex in a component; ask for a token instead of adding one locally.

**The Own Brand Rule.** The layout may follow familiar file-manager conventions; the identity may not be anyone else's. No third-party logos, product names, typefaces or brand colours.

## Typography

**Display Font:** Inter Variable (with system-ui, -apple-system, Segoe UI, Roboto, sans-serif)
**Body Font:** Inter Variable
**Label/Mono Font:** the platform monospace stack (ui-monospace, SF Mono, Cascadia Mono, Menlo, Consolas), in text previews only

**Character:** One self-hosted neutral sans at a small, tight ramp, one size smaller than before in the chrome. Hierarchy comes from tone and a step of weight, never from capitals or large type: the biggest text in the browser itself is 16px. Sizes are in rem so text zooms with the browser.

### Hierarchy
- **Headline** (500, 1.375rem / 22px, 1.75rem line): dialog titles and the full-page error heading; the brand on the sign-in card at 600. Never used inside the browser frame.
- **Subtitle** (500, 1rem / 16px, 1.5rem line): the sign-in heading and the viewer file name; at 600, the Kestrel wordmark and empty-state headings; at 400, bottom-sheet rows and inputs under a coarse pointer.
- **Body** (400, 0.875rem / 14px, 1.25rem line): the default. File names in the list and on tiles, breadcrumb crumbs, menu items and dialog text. Buttons use it at 500. The current folder in the breadcrumb, the search results title and the details title use it at 600.
- **Meta** (400, 0.8125rem / 13px, 1.25rem line): list cells (location, modified, size), details property rows, the search input, menu shortcut hints; at 500, navigation rows, the Upload button, filter tabs, the account name and sign-in field labels.
- **Label** (400, 0.75rem / 12px, 1rem line): tile metadata, list column headers (500), the navigation group label (500), search mode segments (500), filter tab counts, the storage caption, the status readout, the `/` key hint, tooltips and field errors. Sentence case, no tracking.
- **Mono** (0.8125rem): text-file previews in the viewer.

The 18px step (`--text-xl`) is still defined in `web/src/app.css` but nothing uses it since the breadcrumb became a 14px path.

### Named Rules
**The Three Weights Rule.** 400 for reading, 500 for controls and labels, 600 for the one line that says where you are or what this is: the wordmark, the current folder, the details and results titles, empty-state headings and the avatar initial. Nothing bolder exists.

**The Sentence Case Rule.** No uppercase anywhere, and no letter-spacing except the wordmark's slight tightening (-0.01em). Small labels name a field, a column or a navigation group in sentence case.

**The Tabular Where It Counts Rule.** Tabular figures are opt-in through the `tabular` helper: the Size and Modified columns, tile metadata, the storage caption, counters and progress. Running text keeps proportional figures.

**The 16px On Touch Rule.** Under a coarse pointer every input renders at 1rem so mobile browsers do not zoom the page on focus.

## Layout

The shell is a full-height grid with no outer margin: a 256px navigation column, the content area filling the rest, and (when open, from 1280px) a 360px details column. The columns are separated by 1px `border` hairlines and nothing else. The first row of every column is the same 52px (`--toolbar-h`) with a hairline under it in the content and details columns, so the brand row, the toolbar and the details header line up across the window.

The navigation column stacks: the brand row (mark and wordmark), Library and Recent, a small "Folders" label, the library's top-level folders (the only part that scrolls), and a foot pinned under a full-width hairline holding the status readout and the account row. It has 8px side padding; rows are 32px.

The content area stacks: the toolbar (20px left inset, 12px right, 8px gaps) with the breadcrumb or the selection bar taking the free width, then the Upload split button, the search field (260px basis, 320px when it carries the Names / Photos switch), and the view controls; a 36px row of filter tabs when the listing has file types to filter by, closed by its own hairline; then the scroll region. List rows run edge to edge and the cells carry the inset (20px before the icon). The list is a CSS grid of name, modified (152px), size (96px) and actions (48px) under a sticky 32px header; search results add a 220px location column when the content is at least 820px wide, otherwise the location sits under the name in a 48px row. The grid is one run of tiles, folders first and then files, with no section headings, on `repeat(auto-fill, minmax(168px, 1fr))` with 8px gaps; each tile carries 4px of its own padding so thumbnails sit 20px from the edge and 16px apart.

The details pane is 360px wide. From 1280px it is a docked column that narrows the content. From 1024px it is docked to the right edge under the toolbar, over the content, with a hairline and Shadow 3. Below 1024px it is a right-hand sheet.

Responsive steps:
- **Below 1280px:** the sort control leaves the toolbar for a compact menu.
- **Below 1024px:** the navigation becomes a left drawer (up to 280px, square, with a hairline on its open side) opened from a menu button at the start of the toolbar; the Upload split button gives way to a 56px floating New button at the bottom right; the Size column is dropped; the details toggle leaves the toolbar.
- **Below 768px:** the toolbar becomes two rows (menu button and search, then the path and view controls); the search modes drop to a second line inside the field while it is focused or showing results; the list header and Modified column go and rows grow to 52px with "date · size" under the name; tiles start at 144px with 4px gaps; the New choices open as a bottom sheet with 56px rows; the toast and upload panel span the width.
- **Coarse pointers:** buttons, icon buttons, navigation rows, menu items, list rows, the list header and the view toggle grow to 44px; the search field to 40px; filter tabs stay 28px tall inside a 44px target; the `/` hint is hidden.

Spacing uses eight steps only: 4, 8, 12, 16, 20, 24, 32 and 48px. Stacking below the browser top layer has three named levels (floating New button, upload panel, toast); dialogs, sheets, menus, tooltips and the viewer use the native top layer (`dialog` and `popover`).

### Named Rules
**The Flush Frame Rule.** The window is divided, not layered. Columns and bars meet edge to edge and are separated by one 1px `border` hairline. No region is inset, rounded, given a gutter or lifted off a backdrop.

**The Tools With The Content Rule.** There is no global top bar. Anything that acts on the current folder (path, upload, search, view, details) lives in the content toolbar; brand, places, status and account live in the navigation column.

**The Shared Top Row Rule.** The brand row, the content toolbar and the details header are all `--toolbar-h` (52px) tall, so one line runs across the window under them.

**The Eight Steps Rule.** Every gap and padding is one of the eight spacing tokens. Control heights are a small fixed set: 24, 28, 32, 36 and 40px, with 44px as the touch minimum and 56px for the floating button and sheet rows.

## Elevation & Depth

Flat. Inside the frame, structure comes from hairlines and from two tones (`bg` for the navigation column, `surface` for everything else); rows, tiles, tabs, bars and columns never cast a shadow. Shadows are kept for surfaces that sit above the frame and can be dismissed. In the dark scheme every floating surface also takes a 1px `border` outline (`--float-border`), because a shadow alone disappears on a dark surface.

### Shadow Vocabulary
- **Shadow 2** (`box-shadow: 0 2px 6px rgb(0 0 0 / 0.1), 0 8px 24px rgb(0 0 0 / 0.12)`): small layers: menus, the account menu, toasts, the drop notice, the floating New button, the skip link.
- **Shadow 3** (`box-shadow: 0 4px 12px rgb(0 0 0 / 0.12), 0 16px 48px rgb(0 0 0 / 0.18)`): large layers: dialogs, sheets and drawers, the overlay details pane, the upload panel.
- **Scrim** (`rgb(17 20 19 / 0.4)`, dark `rgb(0 0 0 / 0.56)`): behind dialogs and sheets. The viewer is its own scrim.

`--shadow-1` is still defined in `web/src/app.css`; nothing uses it since the lifted New button and the lifted search pill were removed.

### Named Rules
**The Float To Cast Rule.** A shadow means the surface is above the frame and will go away or can be dismissed. Nothing that stays in place is lifted, including the primary button.

**The Tone For State Rule.** Hover is one tonal step (`surface` or `bg` to `surface-2`, `surface-2` to `surface-3`). On is `surface-3`. Selected is the teal container. State never adds a shadow.

**The Hairline For Structure Rule.** Borders are structural: they divide the frame, separate rows and outline wells and fields. The one stateful line is 2px of teal: the focus ring, the selection outline on a tile, the current-row bar, the active-tab underline, a drag target.

## Shapes

Small and rectangular. Corners come from four steps and nothing a person presses is a pill:
- **4px** (`sm`): navigation rows, the account row and its square avatar, breadcrumb crumbs, sort buttons, search mode segments, the `/` key hint, small icon buttons, the tile check, thumbnail badges, the Read-only badge, tooltips and skeleton blocks.
- **6px** (`md`): buttons, icon buttons, the Upload split button, fields, the search field, the view toggle, tile thumbnail wells and tile labels, the selection bar, menus, toasts, the upload panel, the drop notice and the details preview well.
- **8px** (`lg`): dialogs, the sign-in card, the floating New button, the top corners of a bottom sheet, and the tile's own focus outline.
- **10px** (`xl`): one use, the audio card in the viewer. Not a step for new chrome.
- **9999px** (`full`): only where the thing is a circle or a hairline by nature: the spinner, progress rings and bars, and the viewer's round controls. Never buttons, fields, tabs or rows.

List rows, the frame columns, drawers and side sheets are square (radius 0); side sheets and the drawer take a hairline on their open edge instead of a rounded corner.

Lines are 1px: `border` for dividers and quiet outlines, `border-strong` for field outlines. 2px is reserved for teal marks (the focus ring, the selection and drop outlines, the navigation bar, the tab underline), the dashed outline over the whole content area for a file drop from the operating system, invalid-field outlines, the storage meter and thin progress bars. Icons are 24px-grid strokes at 1.75 width with round caps and joins, drawn at 20px by default; only the folder icon is filled.

## Components

### Buttons
Compact rectangles that change tone, never shape.
- **Shape:** 6px corners, 36px tall (32px small), 16px side padding, 500 weight, 8px icon gap. A transparent 1px border is always present so forced-colours mode can draw it.
- **Filled:** `accent` with `on-accent` text; one per dialog or action group. Hover `accent-hover`, press `accent-press`.
- **Tonal:** `accent-container` with `on-accent-container` text, for a secondary action that still deserves weight.
- **Text:** `accent` text on nothing, 12px side padding; hover fills `surface-2`. Used for Cancel and other low-emphasis actions.
- **Danger:** `danger` with `on-danger` text for a confirmed destructive action.
- **Icon button:** a 32px rounded square (6px corners; 28px with 4px corners when small), `text-2` icon; hover fills `surface-2` (or `surface-3` when it sits on `surface-2`); pressed or checked fills `surface-3` with a `text` icon.
- **Press:** every button scales to 0.97 for 100ms. **Disabled:** 38% opacity.
- **Focus:** the global 2px `accent` outline at 2px offset; items inside the file collection, navigation and fields draw it inset.

### Upload split button and floating New button
The one filled control in the frame, and it lives with the folder it uploads to.
- **Toolbar (1024px and up):** a 32px-tall split rectangle in the content toolbar between the path and the search field. The main half reads "Upload" with an icon (13px, 500) and picks files straight away; the 28px half beside it carries a chevron and opens New folder, Upload files and Upload folder. The halves share one 6px-cornered outline and are divided by a 1px line of `on-accent` at 32%. Hover `accent-hover`; press, or the menu open, `accent-press`. No shadow.
- **Floating (below 1024px):** a 56px rounded square (8px corners) at the bottom right on Shadow 2, labelled "New"; it opens the same choices as a menu, or as a bottom sheet with 56px rows on phones, and rises out of the way of the upload panel.

### Search field
A 32px rectangle in the toolbar: `surface-2` fill, 1px `border` outline, 6px corners, a `text-3` magnifier, a 13px input, a clear button and a `/` key hint (a 20px `surface` key with a hairline). The Names / Photos switch sits inside its right end after a hairline: two 24px text segments at 12px / 500, the checked one on `surface-3` in `text`. Focused, the field turns `surface` and takes the 2px focus ring on its own box. 40px tall under a coarse pointer.

### View toggle
Two plain 32px icon cells (list, grid) in one group with a 1px `border` outline, 6px corners and a hairline between them. The chosen cell fills `surface-3` with a `text` icon; the other is `text-3` and steps to `surface-2` on hover. No check mark. The details toggle beside it is an ordinary icon button.

### Filter tabs
Plain text, not chips. A 36px row under the toolbar, 20px between tabs, whose trailing edge fades out when it overflows. Each tab is 13px / 500 in `text-2` with an optional count at 12px in `text-3`. The active tab turns `text` and takes a 2px `accent` underline; hover turns the text `text` and shows a 2px `border-strong` underline. No fill, no outline, no corner.

### Grid tiles
One shape for folders and files alike, in one grid with folders first.
- **Tile:** no fill of its own; 4px padding (the room the focus ring is drawn in), a 4px gap between its two parts.
- **Thumbnail well:** 4:3, `surface`, 1px `border`, 6px corners. Files show their thumbnail or a 40px type icon; folders show a 56px filled folder glyph.
- **Label:** under the well, at least 44px tall with 6px corners: the name on one line with an ellipsis, a 12px `text-3` line beneath (size or item count and modified date, or the location in search results), and a small "more" button that appears on hover, focus or selection.
- **States:** hover darkens the well outline to `border-strong` and fills the label `surface-2`; selected draws a 2px `accent` outline over the well, a 20px teal check in its top-left corner and fills the label with the teal container; a drag target does the same and tints the well; an item being dragged drops to 40% opacity.

### File list
Dense, full-width rows. 36px tall (48px when a second line shows, 52px on phones, 44px under a coarse pointer) with a 1px `border` separator, square corners, a 20px type icon and the name at 14px, then `text-2` cells at 13px. Hover fills `surface-2`; selected fills with the teal container, drops the separator so neighbouring selected rows join into one block, and turns the type icon teal. The sticky 32px header holds 12px / 500 column labels in `text-3`; sortable ones are 24px buttons with an arrow, and the active column is `text`.

### Inputs / Fields
- **Field:** `surface` fill, 1px `border-strong` outline, 6px corners, 40px tall (44px on sign-in, 48px under a coarse pointer), 12px padding.
- **Focus:** a 2px `accent` outline drawn inset over the border, so the text does not move. **Error:** the same in `danger`, with a 12px message beneath.

### Navigation
- **Brand row:** the mark and the "Kestrel" wordmark (16px / 600) at the head of the column, 52px tall.
- **Rows:** 32px, 4px corners, 12px side padding, a 20px-grid icon and a 13px / 500 label in `text-2`. Hover fills `surface-2`. The current row fills `surface-3`, turns `text` and carries a 2px `accent` bar on its left edge, inset 8px top and bottom. Folder rows are drop targets and take the teal container with a 2px teal inset outline during a drag.
- **Group label:** "Folders", 12px / 500 in `text-3`, sentence case.
- **Breadcrumb:** a 14px path in the toolbar. Parent crumbs are `text-2` at 400 with 4px-cornered hover areas and chevron separators; the current folder is `text` at 600 and opens the folder's menu.

### Status readout and account row
The foot of the navigation column, under a full-width hairline.
- **Status readout:** one 12px `text-3` line (file and folder counts, or current activity), a Read-only badge outlined in `warn` when it applies, a 2px storage meter on a `surface-3` track (teal, amber above 90%), and a 2px indeterminate bar running along the foot's hairline while scanning.
- **Account row:** one quiet row at least 44px tall with 4px corners: a 28px square avatar (4px corners, `surface-3`, the initial at 600), the username at 13px / 500 over a 12px `text-3` storage caption ("4.2 GB · 1.2 TB free"), and a small chevron. Hover fills `surface-2`; pressed or open fills `surface-3`. It opens the account menu (theme choice, sign out) upward from its corner.

### Selection bar
When anything is selected it replaces the breadcrumb in the toolbar: a 36px `surface-2` bar with 6px corners holding a close button, the count at 500 and icon buttons for the available actions.

### Menus, dialogs, sheets
- **Menu:** `surface`, 6px corners, Shadow 2, 4px vertical padding; 32px items with a 20px leading icon, optional shortcut hint in `text-3`, 1px dividers; the focused item fills `surface-2` (hover moves focus); destructive items are `danger`. Grows from 0.97 scale at the corner it hangs from; opened from the keyboard it appears instantly.
- **Dialog:** `surface`, 8px corners, 24px padding, Shadow 3 over the scrim; headline title, `text-2` body, actions right-aligned with 8px gaps (text button, then filled or danger). Scales in from 0.97.
- **Sheet:** the navigation drawer from the left and details from the right are square, full-height and docked to their edge with a hairline on the open side; the New choices rise from the bottom on phones (max 85dvh, 8px top corners, a 32px by 4px handle). Sheets follow the finger while dragged.

### Details pane
A column, not a card. A 52px header with a hairline under it (type icon, title at 14px / 600, close), a 4:3 preview well on `bg` with a 1px `border` and 6px corners, a property table (label in `text-3` on the left, value in `text` on the right, at 13px, hairlines between rows), and a wrapping row of action buttons.

### Upload panel and toasts
- **Upload panel:** fixed at the bottom right, 360px wide, 6px corners, Shadow 3; a 48px header with a 2px teal progress bar along its bottom edge, and a collapsible list (max 280px) of rows with a type icon, the name, and a progress ring, tick or alert.
- **Toast:** an inverse slab at the bottom left (bottom centre on phones), 6px corners, minimum 48px tall, Shadow 2, with an optional action in `inverse-accent` and a close button. It never overlaps the upload panel.
- **Drop notice:** a 36px teal rectangle (6px corners, Shadow 2) at the bottom centre of the content area naming where a dragged file will land; inverse when the drop is not allowed.
- **Tooltip:** inverse, 4px corners, 12px text.

### Viewer
Full-viewport and dark in both themes: a 64px bar with close, the file name, a count, a Download control on white at 8%, and round 40px controls; 48px previous and next buttons at the sides (a bottom bar on phones). Documents and tables render on `paper`. It fades in while the stage scales up from 0.98. The viewer is the one place round controls remain.

### Motion
One curve, `cubic-bezier(0.23, 1, 0.32, 1)`, for every transition. Durations are tokens and nothing exceeds 250ms: 100ms hover and press, 140ms menus, 150ms fades and the drop notice, 180ms toasts, 200ms dialogs, the viewer and panels, 240ms drawers and sheets. Exits are shorter than entries and are plain fades. The only keyframe loops are the skeleton pulse (1.2s), the indeterminate bar (1.5s) and the spinner (0.8s); progress bars and rings follow real progress linearly. Keyboard-driven opens do not animate, and the docked details column never animates. Under reduced motion all transforms and layout transitions are removed, durations drop to 100ms fades, and only the spinner keeps moving.

## Do's and Don'ts

### Do:
- **Do** take every colour, radius, space, shadow, duration and easing from the tokens in `web/src/app.css`.
- **Do** divide the frame with 1px `border` hairlines and keep every column and bar flush to its neighbours.
- **Do** put anything that acts on the current folder in the content toolbar, and keep the brand row, toolbar and details header at 52px.
- **Do** keep one filled teal control in the frame (Upload) and one filled teal button per dialog or action group.
- **Do** show hover with one tonal step, "on" chrome with `surface-3`, and selected files with the teal container.
- **Do** colour file-type icons with the `--t-*` tokens and leave the file name in `text`.
- **Do** use 6px corners for controls and wells, 4px for rows and small parts, 8px for dialogs and the floating button.
- **Do** give floating surfaces `border: var(--float-border)` with their shadow so they hold up in the dark scheme.
- **Do** gate hover styles behind `(hover: hover) and (pointer: fine)` and grow targets to 44px under `(pointer: coarse)`.
- **Do** keep the 2px focus outline visible on everything focusable.

### Don't:
- **Don't** use any third-party logo, product name, typeface or brand colour, or a multi-colour mark. Familiar file-manager conventions are fine; someone else's identity is not.
- **Don't** drift back to Drive or Material signatures: no grey canvas with a floating rounded content panel or floating details card; no pill or lifted "New" button at the head of the navigation and no circular floating button; no full-width top bar with a centred search pill and a round avatar; no pill navigation rows with an accent-tinted current item; no pill filter chips; no split of the grid into grey folder chips and grey file cards; no segmented toggle with a check mark in the chosen half.
- **Don't** make any button, field, tab, row or menu a pill; `--r-full` is for spinners, progress and the viewer's round controls.
- **Don't** give tiles, rows or columns a fill, a shadow or a card around them at rest.
- **Don't** use the teal container for chrome that is merely current or pressed; that is `surface-3`.
- **Don't** introduce a second accent hue or use teal as decoration.
- **Don't** put file-type colours on text, fills, borders or status.
- **Don't** set type in uppercase, add letter-spacing, or use a weight above 600.
- **Don't** write raw hex, raw durations or a second easing curve in a component.
- **Don't** animate anything longer than 250ms, or animate an action triggered from the keyboard.
- **Don't** add spacing values outside the eight-step scale.
