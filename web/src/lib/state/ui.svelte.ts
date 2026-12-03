import { tick } from 'svelte';
import { MediaQuery } from 'svelte/reactivity';
import type { Entry } from '#lib/types.ts';
import { listing } from './listing.svelte.ts';
import { prefs } from './prefs.svelte.ts';
import { selection } from './selection.svelte.ts';
import { uploads, type DroppedItem } from './uploads.svelte.ts';

export type DialogState =
	| { kind: 'rename'; entry: Entry }
	| { kind: 'move'; entries: Entry[] }
	| { kind: 'delete'; entries: Entry[] }
	| { kind: 'newFolder'; dir: string }
	| { kind: 'failures'; title: string; rows: { name: string; message: string }[] }
	/** `signOut`: asked by Sign out, which goes ahead once the uploads are cancelled. */
	| { kind: 'cancelUploads'; signOut?: boolean }
	| null;

export interface ViewerState {
	items: Entry[];
	index: number;
}

/**
 * Details is drawn three ways (spec 9.2): inline beside the panel from 1280px,
 * an overlay over it from 1024px, a sheet below that. Only the inline pane
 * remembers being open across visits; an overlay or sheet that reopened by
 * itself on load would cover the files.
 */
const inlineWidth = new MediaQuery('(min-width: 1280px)');
const paneWidth = new MediaQuery('(min-width: 1024px)');

/** Transient UI state shared between streams: what is open on top of the page. */
class Ui {
	/** The nav drawer (< 1024px). */
	navOpen = $state(false);
	/** The details sheet (< 1024px). */
	detailsSheetOpen = $state(false);
	/** The details overlay (1024–1279px). Not persisted. */
	detailsOverlayOpen = $state(false);
	viewer = $state<ViewerState | null>(null);
	dialog = $state<DialogState>(null);
	/**
	 * Bumped by `focusItem`. Views that render incrementally watch it to
	 * render up to `selection.cursor` and focus that item.
	 */
	focusTick = $state(0);

	/** Open the viewer on a file. The list is the visible files: filtered, sorted, no folders. */
	openViewer(entry: Entry): void {
		if (entry.isDir) return;
		const files = listing.files;
		const index = files.findIndex((f) => f.path === entry.path);
		// A file that isn't in the listing (filtered out, opened from elsewhere) is shown alone.
		this.viewer = index < 0 ? { items: [entry], index: 0 } : { items: [...files], index };
	}

	/** Close the viewer; the file last shown becomes the selection and takes focus. */
	closeViewer(): void {
		const v = this.viewer;
		if (!v) return;
		this.viewer = null;
		const last = v.items[v.index];
		if (last && listing.byPath(last.path)) {
			selection.only(last.path);
			this.focusItem(last.path);
		}
	}

	/** Whether details is showing in the form this width uses. */
	get detailsOpen(): boolean {
		if (inlineWidth.current) return prefs.detailsOpen;
		if (paneWidth.current) return this.detailsOverlayOpen;
		return this.detailsSheetOpen;
	}

	/** Open the details pane, overlay or sheet, whichever this width uses. */
	showDetails(): void {
		if (inlineWidth.current) prefs.detailsOpen = true;
		else if (paneWidth.current) this.detailsOverlayOpen = true;
		else this.detailsSheetOpen = true;
	}

	hideDetails(): void {
		if (inlineWidth.current) prefs.detailsOpen = false;
		this.detailsOverlayOpen = false;
		this.detailsSheetOpen = false;
	}

	toggleDetails(): void {
		if (this.detailsOpen) this.hideDetails();
		else this.showDetails();
	}

	/**
	 * Move the cursor to an item and focus it once it is on screen (after a
	 * rename, a delete, closing the viewer). Items are found by
	 * `data-item-path`; the focus happens a frame later so it lands after a
	 * closing dialog has handed focus back to its opener.
	 */
	focusItem(path: string): void {
		// The selection store learns a new order in an effect; don't wait for it.
		if (selection.indexOf(path) < 0) selection.setOrder(listing.visible.map((e) => e.path));
		selection.setCursor(path);
		this.focusTick++;
		void tick().then(() =>
			requestAnimationFrame(() => {
				const el = document.querySelector<HTMLElement>(`[data-item-path="${CSS.escape(path)}"]`);
				if (!el) return;
				el.focus({ preventScroll: true });
				el.scrollIntoView({ block: 'nearest' });
			})
		);
	}

	/**
	 * Nothing is left to focus in the collection (the last item was deleted or
	 * moved away): focus the empty state's primary action, marked
	 * `data-empty-action`, else the last breadcrumb.
	 */
	focusFallback(): void {
		void tick().then(() =>
			requestAnimationFrame(() => {
				const el =
					document.querySelector<HTMLElement>('[data-empty-action]') ??
					document.querySelector<HTMLElement>('nav[aria-label="Breadcrumb"] [aria-current="page"]');
				el?.focus({ preventScroll: true });
			})
		);
	}

	/** Show the system file picker and upload what is chosen into `dir`. */
	pickFiles(dir: string): void {
		pick(false, (files) => uploads.add(dir, files));
	}

	/** Show the system folder picker and upload the folder, keeping its tree, into `dir`. */
	pickFolder(dir: string): void {
		pick(true, (files) => {
			const items: DroppedItem[] = files.map((file) => {
				const rel = file.webkitRelativePath || file.name;
				const cut = rel.lastIndexOf('/');
				return { file, relDir: cut < 0 ? '' : rel.slice(0, cut) };
			});
			uploads.add(dir, items);
		});
	}

	/** `session.signedOut` only: close everything. */
	reset(): void {
		this.navOpen = false;
		this.detailsSheetOpen = false;
		this.viewer = null;
		this.dialog = null;
	}
}

/** True where a folder can be picked for upload (spec 2.2). */
export function canPickFolder(): boolean {
	return (
		typeof HTMLInputElement !== 'undefined' &&
		'webkitdirectory' in HTMLInputElement.prototype &&
		!window.matchMedia('(pointer: coarse)').matches
	);
}

let picker: HTMLInputElement | null = null;

/** One hidden input, rebuilt per use so choosing the same file twice still fires `change`. */
function pick(folder: boolean, onFiles: (files: File[]) => void) {
	picker?.remove();
	const input = document.createElement('input');
	input.type = 'file';
	input.hidden = true;
	input.tabIndex = -1;
	input.setAttribute('aria-hidden', 'true');
	if (folder) input.webkitdirectory = true;
	else input.multiple = true;
	input.addEventListener('change', () => {
		const files = Array.from(input.files ?? []);
		input.remove();
		if (picker === input) picker = null;
		if (files.length) onFiles(files);
	});
	// The cancel event bubbles; keep it from closing a <dialog> that is open.
	input.addEventListener('cancel', (e) => {
		e.stopPropagation();
		input.remove();
		if (picker === input) picker = null;
	});
	document.body.append(input);
	picker = input;
	input.click();
}

export const ui = new Ui();
