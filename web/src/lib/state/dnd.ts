import type { Action } from 'svelte/action';
import { api, errorMessage, isUnauthorized, ApiError } from '#lib/api.ts';
import { glyphIcons, glyphOf, junkNames } from '#lib/files.ts';
import { isWithin, joinPath, nameOf, parentOf } from '#lib/format.ts';
import { iconPath } from '#lib/icons.ts';
import type { Entry } from '#lib/types.ts';
import { actions } from './actions.ts';
import { fileDrag, itemDrag } from './drag.svelte.ts';
import { listing } from './listing.svelte.ts';
import { selection } from './selection.svelte.ts';
import { session } from './session.svelte.ts';
import { toasts } from './toasts.svelte.ts';
import { uploads, type DroppedItem } from './uploads.svelte.ts';

/**
 * Drag and drop (spec section 6).
 *
 *   use:dropTarget={{ dir, disabled? }}  a folder that takes drops: OS files are
 *       uploaded into `dir`, Kestrel items are moved into it. While a valid drag
 *       is over the node it carries `data-drop="true"`.
 *   use:dragSource={{ entry }}           an item that can be dragged to a folder.
 *   fileDrag  { active, overDir }        an OS file drag is over the window.
 *   itemDrag  { paths }                  the items being dragged (40% opacity).
 *
 * Targets nest: the innermost valid one takes the drop, so a folder tile
 * inside the main panel wins over the panel.
 */

export { fileDrag, itemDrag };

export const KESTREL_PATHS = 'application/x-kestrel-paths';

/** A drag that began inside the page is never an upload, whatever types it carries. */
let pageDrag = false;

function isOsFiles(e: DragEvent): boolean {
	return !pageDrag && !!e.dataTransfer && Array.from(e.dataTransfer.types).includes('Files');
}

function isKestrelItems(e: DragEvent): boolean {
	return itemDrag.paths.length > 0 && !!e.dataTransfer && Array.from(e.dataTransfer.types).includes(KESTREL_PATHS);
}

/** Not onto itself, not into its own subtree, and not where everything already is. */
function canMoveInto(dir: string, paths: string[]): boolean {
	if (paths.some((p) => isWithin(dir, p))) return false;
	return !paths.every((p) => parentOf(p) === dir);
}

function resetFileDrag() {
	fileDrag.active = false;
	fileDrag.overDir = null;
}

/**
 * Window-level listeners: keep `fileDrag` current and stop the browser from
 * navigating to a dropped file. Called once from the root layout.
 */
export function trackFileDrags(): () => void {
	let depth = 0;
	const reset = () => {
		depth = 0;
		pageDrag = false;
		resetFileDrag();
	};
	const onStart = () => {
		pageDrag = true;
	};
	const onEnter = (e: DragEvent) => {
		if (!isOsFiles(e)) return;
		depth++;
		fileDrag.active = true;
	};
	const onLeave = (e: DragEvent) => {
		if (!isOsFiles(e)) return;
		depth = Math.max(0, depth - 1);
		if (depth === 0) resetFileDrag();
	};
	const onOver = (e: DragEvent) => {
		if (!isOsFiles(e) || e.defaultPrevented) return;
		// Nothing under the pointer takes files: say so, and never navigate to them.
		e.preventDefault();
		if (e.dataTransfer) e.dataTransfer.dropEffect = 'none';
		if (fileDrag.overDir !== null) fileDrag.overDir = null;
	};
	const onDrop = (e: DragEvent) => {
		if (isOsFiles(e) && !e.defaultPrevented) e.preventDefault();
		reset();
	};
	window.addEventListener('dragstart', onStart, true);
	window.addEventListener('dragenter', onEnter);
	window.addEventListener('dragleave', onLeave);
	window.addEventListener('dragover', onOver);
	window.addEventListener('drop', onDrop);
	window.addEventListener('dragend', reset);
	window.addEventListener('blur', reset);
	return () => {
		window.removeEventListener('dragstart', onStart, true);
		window.removeEventListener('dragenter', onEnter);
		window.removeEventListener('dragleave', onLeave);
		window.removeEventListener('dragover', onOver);
		window.removeEventListener('drop', onDrop);
		window.removeEventListener('dragend', reset);
		window.removeEventListener('blur', reset);
		reset();
	};
}

/* ------------------------------------------------------------ dropped files */

function readAll(reader: FileSystemDirectoryReader): Promise<FileSystemEntry[]> {
	return new Promise((resolve, reject) => {
		const all: FileSystemEntry[] = [];
		// readEntries returns batches (100 in Chrome) until an empty one.
		const next = () =>
			reader.readEntries((batch) => {
				if (batch.length === 0) resolve(all);
				else {
					all.push(...batch);
					next();
				}
			}, reject);
		next();
	});
}

/** Collects the files under an entry, and the folders that hold nothing to upload. */
async function walk(entry: FileSystemEntry, relDir: string, out: DroppedItem[], emptyDirs: string[]): Promise<void> {
	if (entry.isFile) {
		const file = await new Promise<File>((resolve, reject) => (entry as FileSystemFileEntry).file(resolve, reject));
		out.push({ file, relDir });
	} else if (entry.isDirectory) {
		const dir = joinPath(relDir, entry.name);
		const before = out.length;
		const children = await readAll((entry as FileSystemDirectoryEntry).createReader());
		// OS litter is skipped by the upload queue, so a folder holding only that is empty too.
		const real = children.filter((c) => c.isDirectory || !junkNames.has(c.name));
		for (const child of real) await walk(child, dir, out, emptyDirs);
		if (out.length === before && !emptyDirs.some((d) => isWithin(d, dir))) emptyDirs.push(dir);
	}
}

/**
 * The upload queue creates folders as it uploads the files in them, so a
 * folder with no files would be lost. Make those here, parents first; one
 * that already exists (409) is fine.
 */
async function makeEmptyDirs(dir: string, relDirs: string[]): Promise<void> {
	const made = new Set<string>();
	let failed = '';
	for (const rel of relDirs) {
		let path = dir;
		for (const part of rel.split('/')) {
			path = joinPath(path, part);
			if (made.has(path)) continue;
			made.add(path);
			try {
				await api.mkdir(path);
			} catch (e) {
				if (isUnauthorized(e)) {
					session.signedOut();
					return;
				}
				if (e instanceof ApiError && e.status === 409) continue;
				failed ||= errorMessage(e);
				break;
			}
		}
	}
	if (failed) toasts.show({ message: `Couldn’t create a dropped folder: ${failed}`, kind: 'error' });
	if (!listing.isSearch && listing.targetDir === dir) void listing.refresh();
	if (dir === '') void session.reloadRootFolders();
}

/**
 * What a drop holds. The entries must be taken from the event before the
 * first await: the DataTransfer is emptied when the handler returns.
 */
function collectDrop(dt: DataTransfer): Promise<{ files: File[] | DroppedItem[]; emptyDirs: string[] }> {
	const roots: FileSystemEntry[] = [];
	for (const it of Array.from(dt.items ?? [])) {
		if (it.kind !== 'file') continue;
		const entry = it.webkitGetAsEntry?.();
		if (entry) roots.push(entry);
	}
	const plain = Array.from(dt.files);
	if (!roots.some((r) => r.isDirectory)) return Promise.resolve({ files: plain, emptyDirs: [] });
	return (async () => {
		const out: DroppedItem[] = [];
		const emptyDirs: string[] = [];
		for (const root of roots) {
			try {
				await walk(root, '', out, emptyDirs);
			} catch {
				// An unreadable entry is skipped; the rest still upload.
			}
		}
		return { files: out, emptyDirs };
	})();
}

/* -------------------------------------------------------------- dropTarget */

export interface DropTargetParams {
	/** The folder path that receives the drop. */
	dir: string;
	disabled?: boolean;
}

export const dropTarget: Action<HTMLElement, DropTargetParams> = (node, initial) => {
	let params = initial;

	const mark = (on: boolean) => {
		if (on) node.dataset.drop = 'true';
		else delete node.dataset.drop;
	};

	const kindOf = (e: DragEvent): 'files' | 'move' | null => {
		if (params.disabled || session.readOnly) return null;
		if (isOsFiles(e)) return 'files';
		if (isKestrelItems(e) && canMoveInto(params.dir, itemDrag.paths)) return 'move';
		return null;
	};

	const onOver = (e: DragEvent) => {
		// A target nested inside this one already took it.
		const kind = e.defaultPrevented ? null : kindOf(e);
		if (!kind) {
			mark(false);
			return;
		}
		e.preventDefault();
		if (e.dataTransfer) e.dataTransfer.dropEffect = kind === 'files' ? 'copy' : 'move';
		mark(true);
		if (kind === 'files' && fileDrag.overDir !== params.dir) fileDrag.overDir = params.dir;
	};

	const onLeave = (e: DragEvent) => {
		if (!(e.relatedTarget instanceof Node) || !node.contains(e.relatedTarget)) mark(false);
	};

	const onDrop = (e: DragEvent) => {
		const kind = e.defaultPrevented ? null : kindOf(e);
		mark(false);
		if (!kind || !e.dataTransfer) return;
		e.preventDefault();
		// Captured now: the folder on screen may change before the files are read.
		const dir = params.dir;
		if (kind === 'files') {
			void collectDrop(e.dataTransfer).then(({ files, emptyDirs }) => {
				if (files.length) uploads.add(dir, files);
				if (emptyDirs.length) void makeEmptyDirs(dir, emptyDirs);
			});
			return;
		}
		const entries = itemDrag.paths.map(
			(path): Entry =>
				listing.byPath(path) ?? { name: nameOf(path), path, isDir: false, size: 0, modTime: '', kind: 'other' }
		);
		void actions.move(entries, dir);
	};

	const onEnd = () => mark(false);

	node.addEventListener('dragenter', onOver);
	node.addEventListener('dragover', onOver);
	node.addEventListener('dragleave', onLeave);
	node.addEventListener('drop', onDrop);
	window.addEventListener('dragend', onEnd);
	window.addEventListener('drop', onEnd, true);

	return {
		update(next) {
			params = next;
			if (next.disabled) mark(false);
		},
		destroy() {
			node.removeEventListener('dragenter', onOver);
			node.removeEventListener('dragover', onOver);
			node.removeEventListener('dragleave', onLeave);
			node.removeEventListener('drop', onDrop);
			window.removeEventListener('dragend', onEnd);
			window.removeEventListener('drop', onEnd, true);
		}
	};
};

/* -------------------------------------------------------------- dragSource */

export interface DragSourceParams {
	entry: Entry;
}

const SVG = 'http://www.w3.org/2000/svg';

/** The same glyph `TypeIcon` draws, built by hand: the pill lives outside Svelte. */
function typeIcon(entry: Entry): SVGElement {
	const glyph = glyphIcons[glyphOf(entry)];
	const svg = document.createElementNS(SVG, 'svg');
	const attrs: Record<string, string> = {
		width: '20',
		height: '20',
		viewBox: '0 0 24 24',
		fill: glyph.icon === 'folder' ? 'currentColor' : 'none',
		stroke: 'currentColor',
		'stroke-width': '1.75',
		'stroke-linecap': 'round',
		'stroke-linejoin': 'round',
		'aria-hidden': 'true'
	};
	for (const [k, v] of Object.entries(attrs)) svg.setAttribute(k, v);
	svg.style.cssText = `flex:none;color:var(--t-${glyph.tone});`;
	const path = document.createElementNS(SVG, 'path');
	path.setAttribute('d', iconPath(glyph.icon));
	svg.append(path);
	return svg;
}

/** The pill that follows the pointer: the first item's icon and name, and a count when there are more. */
function dragImage(entry: Entry, count: number): HTMLElement {
	const name = entry.name;
	const pill = document.createElement('div');
	pill.style.cssText =
		'position:fixed;top:-200px;left:0;box-sizing:border-box;display:flex;align-items:center;gap:8px;' +
		'width:200px;height:40px;padding:0 12px;border-radius:var(--r-full);' +
		'background:var(--surface);color:var(--text);border:var(--float-border);box-shadow:var(--shadow-2);' +
		'font:500 var(--text-md)/var(--leading-md) var(--font-ui);pointer-events:none;';
	const label = document.createElement('span');
	label.textContent = name;
	label.style.cssText = 'flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;';
	pill.append(typeIcon(entry), label);
	if (count > 1) {
		const badge = document.createElement('span');
		badge.textContent = String(count);
		badge.style.cssText =
			'flex:none;min-width:20px;height:20px;padding:0 4px;border-radius:var(--r-full);text-align:center;' +
			'background:var(--accent);color:var(--on-accent);font-size:var(--text-xs);line-height:20px;' +
			'font-variant-numeric:tabular-nums;';
		pill.append(badge);
	}
	return pill;
}

export const dragSource: Action<HTMLElement, DragSourceParams> = (node, initial) => {
	let params = initial;
	// Moving by drag is for fine pointers; touch uses the menus (9.5).
	const fine = window.matchMedia('(pointer: fine)');
	const sync = () => {
		node.draggable = fine.matches;
	};
	sync();
	fine.addEventListener('change', sync);
	let dragging = false;

	const onStart = (e: DragEvent) => {
		if (session.readOnly || !e.dataTransfer || !fine.matches) {
			e.preventDefault();
			return;
		}
		const path = params.entry.path;
		// Dragging an unselected item selects only it first.
		if (!selection.has(path)) selection.only(path);
		const dragged = selection.entries();
		const paths = dragged.length ? dragged.map((d) => d.path) : [path];
		e.dataTransfer.setData(KESTREL_PATHS, JSON.stringify(paths));
		e.dataTransfer.effectAllowed = 'move';
		const pill = dragImage(dragged[0] ?? params.entry, paths.length);
		document.body.append(pill);
		e.dataTransfer.setDragImage(pill, 24, 20);
		// Changing the dragged node's look inside dragstart can cancel the drag in Chrome.
		dragging = true;
		setTimeout(() => {
			pill.remove();
			if (dragging) itemDrag.paths = paths;
		});
	};
	const onEnd = () => {
		dragging = false;
		itemDrag.paths = [];
	};

	node.addEventListener('dragstart', onStart);
	node.addEventListener('dragend', onEnd);

	return {
		update(next) {
			params = next;
		},
		destroy() {
			fine.removeEventListener('change', sync);
			node.removeEventListener('dragstart', onStart);
			node.removeEventListener('dragend', onEnd);
		}
	};
};
