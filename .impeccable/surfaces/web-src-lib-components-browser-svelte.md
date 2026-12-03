---
version: 1
slug: "web-src-lib-components-browser-svelte"
primary_target: "web/src/lib/components/Browser.svelte"
related_targets: ["web/src/lib/components/FileView.svelte","web/src/lib/components/Viewer.svelte","web/src/lib/components/Login.svelte","web/src/app.css"]
---

# Surface: Kestrel app (browser, search, preview, sign-in)

Mode: Operate. Desktop browser first, phone for "find one file quickly".
Audience: self-hosters and small offices browsing PDFs, Word, Excel, PowerPoint,
scans, then photos. Job: reach the right document in seconds, check it in a
preview, then open, download, rename, move or delete it.
Memorable moment: the file-type keys, pressed like calculator keys, that
filter the folder instantly.

## Unresolved decisions

- Rail folder counts: the API lists one folder at a time and the index has no
  per-folder totals, so the rail shows folder names without counts. Counts
  need a cheap per-folder aggregate in the index first.
- Sharing (a confirmed job) has no control yet: share links are not built
  (PRODUCT.md, "Not built yet"). Add the Share key beside Download when they
  are.
- Smart search covers photos and video only, so the UI calls it "Photos"
  until document text and meaning search land.

## Direction contract

THESIS: A file browser built like a well-made 1960s Braun appliance: one
precise instrument for documents. It refuses the cloud-drive default of white
sidebar, blue accent and a thumbnail grid built for photos.

OWN-WORLD: Warm light-grey housing (#e7e5e0), lighter panels (#f6f5f2),
charcoal type (#2a2a28), one signal orange (#c64f19, deepened from #e4611f for contrast) for the primary action
and focus. File types carry fixed colours: PDF red, Doc blue, Sheet green,
Slides amber, Image grey. Recessed square keys with a 2px travel, hairline
rules, a grotesk sans, tabular figures everywhere. A dark variant keeps the
same housing logic in charcoal.

STORY: The visitor sees their real folder as a dense, calm table, knows what
each file is from its type mark, sees how big it is from a magnitude bar,
and previews a page before deciding to open or download it. Search across
names (and contents and meaning as ML lands) is one keystroke ("/") away.

FIRST VIEWPORT: Left rail (about 220px): wordmark with orange dot, library
places, top-level folders with tabular counts. Centre: search well across
the top with the Upload key at its right; breadcrumb above a large folder
name, folder totals (items, size) right-aligned beside it; a row of type keys
(All, PDF, Doc, Sheet, Slides, Image, Other) with counts; then the file table
(type mark, name, size with magnitude bar, modified). Right: preview panel
(about 380px) with the first page at a fixed scale on a shared baseline,
details list, Open / Download / Rename / Delete. Primary action: Open in the
preview panel, orange.

FORM: Braun Control Panel, number 3 on the ordered list, assigned by the
roll. Raised by: size as magnitude mark (Star Atlas), fixed-scale previews on
one baseline (Botanical Folio), right-aligned folder totals (J-Card), one
tabular column grammar (Datamatics). Seed reference: seed:d765f100870e315c.
Signature interaction: type keys with physical press (2px travel, inset
shadow), filtering the table; motion grammar: short ease-out (160-220ms),
press scale on buttons, preview panel cross-fades between files, the viewer
opens from the selected row; all disabled under prefers-reduced-motion.

FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
