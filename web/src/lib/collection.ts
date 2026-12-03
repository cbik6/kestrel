import { tick } from 'svelte';
import type { Action } from 'svelte/action';
import { actions } from '#lib/state/actions.ts';
import { listing } from '#lib/state/listing.svelte.ts';
import { menu } from '#lib/state/menu.svelte.ts';
import { emptyMenu, itemMenu } from '#lib/state/menus.ts';
import { lastInput } from '#lib/state/modality.ts';
import { selection } from '#lib/state/selection.svelte.ts';
import { ui } from '#lib/state/ui.svelte.ts';
import { familyNames, familyOf } from '#lib/files.ts';
import { formatBytes, formatDate } from '#lib/format.ts';
import type { Entry } from '#lib/types.ts';

/**
 * Gestures and keys shared by the grid and the list (spec section 4, 5.2, 9.5).
 * Selection lives in `selection`; this file only decides what a click, a
 * press or a key does to it.
 */

/** Items rendered at first, and added each time the end comes near (3.6). */
export const PAGE_SIZE = 200;

const LONG_PRESS_MS = 500;
const LONG_PRESS_SLOP = 10;
const TYPE_AHEAD_MS = 500;
/** How long after Enter on a folder the new listing may still take focus. */
const ENTER_NAV_MS = 10000;

const isTouch = () => lastInput() === 'touch';

export function findItem(root: ParentNode, path: string): HTMLElement | null {
	return root.querySelector<HTMLElement>(`[data-item-path="${CSS.escape(path)}"]`);
}

/** Focus an item once it is rendered, and bring it into view. Never smooth. */
export async function focusPath(root: ParentNode, path: string): Promise<void> {
	await tick();
	let el = findItem(root, path);
	if (!el) {
		// The view was still rendering up to the cursor.
		await tick();
		el = findItem(root, path);
	}
	if (!el) return;
	el.focus({ preventScroll: true });
	el.scrollIntoView({ block: 'nearest' });
}

/** What a screen reader hears for an item: "{name}, {type}, {size}, modified {date}". */
export function itemLabel(e: Entry): string {
	if (e.isDir) return `${e.name}, Folder`;
	const when = formatDate(e.modTime);
	return `${e.name}, ${familyNames[familyOf(e)]}, ${formatBytes(e.size)}${when ? `, modified ${when}` : ''}`;
}

/** The folder an entry sits in, as shown on its location line. */
export function locationOf(e: Entry): string {
	const i = e.path.lastIndexOf('/');
	return i < 0 ? 'Library' : e.path.slice(0, i);
}

/* ----------------------------------------------------------------- pointer */

/** The path a long press just selected: the click that may follow it is not a tap. */
let longPressed: string | null = null;
/** A keyboard-opened menu already handled the `contextmenu` that follows the key. */
let keyMenuAt = -Infinity;

function onClick(e: MouseEvent, node: HTMLElement, entry: Entry) {
	// The kebab and links inside an item do their own thing.
	if (e.target instanceof Element && e.target.closest('button, a')) return;
	const path = entry.path;
	if (isTouch()) {
		if (longPressed === path) {
			longPressed = null;
			return;
		}
		// Tap opens; in selection mode (entered by a long press) it toggles (9.5).
		if (selection.selecting) selection.toggle(path);
		else actions.open(entry);
		return;
	}
	const mod = e.ctrlKey || e.metaKey;
	if (e.shiftKey) selection.rangeTo(path, mod);
	else if (mod) selection.toggle(path);
	else selection.only(path);
	if (document.activeElement !== node) node.focus({ preventScroll: true });
}

function onDblClick(e: MouseEvent, entry: Entry) {
	if (isTouch() || e.ctrlKey || e.metaKey || e.shiftKey) return;
	if (e.target instanceof Element && e.target.closest('button, a')) return;
	actions.open(entry);
}

function onContextMenu(e: MouseEvent, node: HTMLElement, entry: Entry) {
	// A menu opened with Shift+F10 or the Menu key is already up.
	if (performance.now() - keyMenuAt < 500) {
		e.preventDefault();
		e.stopPropagation();
		return;
	}
	if (lastInput() === 'keyboard') {
		e.preventDefault();
		e.stopPropagation();
		openMenuAt(node, entry);
		return;
	}
	// A long press selects; it never opens the menu, ours or the system's.
	if (isTouch()) {
		e.preventDefault();
		e.stopPropagation();
		return;
	}
	// Shift + right click asks for the browser's own menu.
	if (e.shiftKey) return;
	e.preventDefault();
	e.stopPropagation();
	if (!selection.has(entry.path)) selection.only(entry.path);
	menu.open(itemMenu(selection.entries()), { x: e.clientX, y: e.clientY }, { returnFocus: node, label: 'Actions' });
}

function watchLongPress(e: PointerEvent, node: HTMLElement, entry: Entry) {
	if (e.pointerType !== 'touch') return;
	longPressed = null;
	const { clientX: x0, clientY: y0, pointerId } = e;
	const stop = () => {
		clearTimeout(timer);
		node.removeEventListener('pointermove', onMove);
		node.removeEventListener('pointerup', stop);
		node.removeEventListener('pointercancel', stop);
		node.removeEventListener('pointerleave', stop);
	};
	const onMove = (m: PointerEvent) => {
		if (m.pointerId !== pointerId) return;
		if (Math.hypot(m.clientX - x0, m.clientY - y0) > LONG_PRESS_SLOP) stop();
	};
	const timer = setTimeout(() => {
		stop();
		const path = entry.path;
		longPressed = path;
		selection.startSelecting(path);
		navigator.vibrate?.(10);
	}, LONG_PRESS_MS);
	node.addEventListener('pointermove', onMove);
	node.addEventListener('pointerup', stop);
	// Scrolling takes the pointer away, which cancels the press.
	node.addEventListener('pointercancel', stop);
	node.addEventListener('pointerleave', stop);
}

/**
 * `use:item={entry}` on a tile or row: the whole element is the hit
 * target. Click selects (with Ctrl/Cmd and Shift), double click opens, right
 * click opens the menu, and on touch a tap opens and a long press selects.
 */
export const item: Action<HTMLElement, Entry> = (node, initial) => {
	let entry = initial;
	const click = (e: MouseEvent) => onClick(e, node, entry);
	const dbl = (e: MouseEvent) => onDblClick(e, entry);
	const context = (e: MouseEvent) => onContextMenu(e, node, entry);
	const down = (e: PointerEvent) => watchLongPress(e, node, entry);
	node.addEventListener('click', click);
	node.addEventListener('dblclick', dbl);
	node.addEventListener('contextmenu', context);
	node.addEventListener('pointerdown', down);
	return {
		update(next) {
			entry = next;
		},
		destroy() {
			node.removeEventListener('click', click);
			node.removeEventListener('dblclick', dbl);
			node.removeEventListener('contextmenu', context);
			node.removeEventListener('pointerdown', down);
		}
	};
};

/** The kebab: select the item unless it is already part of the selection, then open its menu. */
export function openKebab(entry: Entry, button: HTMLElement): void {
	if (!selection.has(entry.path)) selection.only(entry.path);
	const owner = button.closest<HTMLElement>('[data-item-path]') ?? button;
	menu.open(itemMenu(selection.entries()), { anchor: button }, { returnFocus: owner, label: 'Actions' });
}

/** Keyboard position (5.4): the item's bottom-left plus (8, -8). */
function openMenuAt(el: HTMLElement, entry: Entry) {
	if (selection.count === 0) selection.only(entry.path);
	const r = el.getBoundingClientRect();
	menu.open(itemMenu(selection.entries()), { x: r.left + 8, y: r.bottom - 8 }, { returnFocus: el, label: 'Actions' });
}

/** Clear the selection and keep focus on the cursor item. */
export function clearSelection(): void {
	const cursor = selection.cursor;
	selection.clear();
	if (cursor !== null) ui.focusItem(cursor);
}

/* ---------------------------------------------------------------- keyboard */

let typed = '';
let typedAt = 0;
let enterNavAt = -Infinity;

/** True once after Enter opened a folder: the new listing should take focus (12.3). */
export function takeEnterNav(): boolean {
	const fresh = performance.now() - enterNavAt < ENTER_NAV_MS;
	enterNavAt = -Infinity;
	return fresh;
}

export interface KeyOptions {
	/** The listbox or grid element. */
	root: HTMLElement;
	view: 'grid' | 'list';
	/** Items laid out in a separate leading section; 0 when the grid is one run (the current grid). */
	folderCount: number;
}

/** Columns of a rendered CSS grid. */
function columnsOf(root: HTMLElement, name: string): number {
	const el = root.querySelector<HTMLElement>(`[data-grid="${name}"]`);
	if (!el) return 1;
	return Math.max(1, getComputedStyle(el).gridTemplateColumns.split(' ').filter(Boolean).length);
}

/**
 * One visual row up or down in the grid. Inside a section the column is kept;
 * crossing from a leading section into the rest keeps the column index, clamped to the
 * last item of the row.
 */
function verticalStep(i: number, dir: 1 | -1, folders: number, total: number, cf: number, cF: number): number {
	const files = total - folders;
	if (i < folders) {
		const col = i % cf;
		if (dir < 0) return i - cf >= 0 ? i - cf : i;
		const lastRow = Math.floor((folders - 1) / cf);
		if (Math.floor(i / cf) < lastRow) return Math.min(i + cf, folders - 1);
		return files > 0 ? folders + Math.min(col, Math.min(cF, files) - 1) : i;
	}
	const j = i - folders;
	const col = j % cF;
	if (dir < 0) {
		if (j - cF >= 0) return i - cF;
		if (folders === 0) return i;
		const lastRowStart = Math.floor((folders - 1) / cf) * cf;
		return Math.min(lastRowStart + col, folders - 1);
	}
	if (j + cF < files) return i + cF;
	return Math.floor(j / cF) < Math.floor((files - 1) / cF) ? total - 1 : i;
}

/** Rows that fit the scroll region, for PageUp / PageDown. */
function rowsPerPage(root: HTMLElement, from: HTMLElement | null): number {
	const scroller = root.closest<HTMLElement>('[data-scroll-root]');
	const h = from?.offsetHeight ?? 0;
	if (!scroller || h === 0) return 1;
	return Math.max(1, Math.floor(scroller.clientHeight / (h + 12)) - 1);
}

function typeAhead(char: string, at: number): number {
	const now = performance.now();
	const fresh = now - typedAt > TYPE_AHEAD_MS;
	typed = (fresh ? '' : typed) + char.toLowerCase();
	typedAt = now;
	const items = listing.visible;
	const n = items.length;
	// A new prefix looks past the cursor, so repeating a letter cycles; a longer one may stay put.
	const start = typed.length === 1 ? at + 1 : Math.max(at, 0);
	for (let k = 0; k < n; k++) {
		const i = (start + k + n) % n;
		if (items[i].name.toLowerCase().startsWith(typed)) return i;
	}
	return -1;
}

const typeAheadActive = () => typed !== '' && performance.now() - typedAt <= TYPE_AHEAD_MS;

/** The key table of 4.2, for a keydown that bubbled to the collection. */
export function handleCollectionKeydown(e: KeyboardEvent, opts: KeyOptions): void {
	if (e.defaultPrevented || e.altKey || e.isComposing) return;
	const target = e.target instanceof HTMLElement ? e.target : null;
	if (!target || (target !== opts.root && !target.closest('[data-item-path]'))) return;

	const n = selection.size;
	const mod = e.ctrlKey || e.metaKey;
	const at = selection.cursor === null ? -1 : selection.indexOf(selection.cursor);
	const cursorEl = selection.cursor === null ? null : findItem(opts.root, selection.cursor);

	const go = (index: number) => {
		e.preventDefault();
		const path = selection.at(Math.min(n - 1, Math.max(0, index)));
		if (path === undefined) return;
		if (e.shiftKey) selection.rangeTo(path);
		else if (mod) selection.setCursor(path);
		else selection.only(path);
		void focusPath(opts.root, path);
	};

	const vertical = (dir: 1 | -1, rows = 1) => {
		if (at < 0) return go(dir > 0 ? 0 : n - 1);
		if (opts.view === 'list') return go(at + dir * rows);
		const cf = columnsOf(opts.root, 'folders');
		const cF = columnsOf(opts.root, 'files');
		let i = at;
		for (let r = 0; r < rows; r++) i = verticalStep(i, dir, Math.min(opts.folderCount, n), n, cf, cF);
		go(i);
	};

	switch (e.key) {
		case 'ArrowDown':
			if (n) vertical(1);
			return;
		case 'ArrowUp':
			if (n) vertical(-1);
			return;
		case 'ArrowRight':
		case 'ArrowLeft': {
			// Focus is by row in the list: Left and Right do nothing there.
			if (opts.view === 'list' || n === 0) return;
			const dir = e.key === 'ArrowRight' ? 1 : -1;
			go(at < 0 ? 0 : at + dir);
			return;
		}
		case 'Home':
			if (n) go(0);
			return;
		case 'End':
			if (n) go(n - 1);
			return;
		case 'PageDown':
			if (n) vertical(1, rowsPerPage(opts.root, cursorEl));
			return;
		case 'PageUp':
			if (n) vertical(-1, rowsPerPage(opts.root, cursorEl));
			return;
		case 'Enter': {
			const entry = selection.cursor === null ? undefined : listing.byPath(selection.cursor);
			if (!entry || mod || e.shiftKey) return;
			e.preventDefault();
			if (entry.isDir) enterNavAt = performance.now();
			actions.open(entry);
			return;
		}
		case 'Escape':
			if (selection.count > 0 && !menu.isOpen) {
				e.preventDefault();
				e.stopPropagation();
				selection.clear();
			}
			return;
		case 'F2': {
			const es = selection.entries();
			if (!actions.can.rename(es)) return;
			e.preventDefault();
			ui.dialog = { kind: 'rename', entry: es[0] };
			return;
		}
		case 'Delete':
		case 'Backspace': {
			if (e.key === 'Backspace' && !e.metaKey) return;
			const es = selection.entries();
			if (!actions.can.remove(es)) return;
			e.preventDefault();
			ui.dialog = { kind: 'delete', entries: es };
			return;
		}
		case 'ContextMenu':
		case 'F10': {
			if (e.key === 'F10' && !e.shiftKey) return;
			e.preventDefault();
			keyMenuAt = performance.now();
			const entry = selection.cursor === null ? undefined : listing.byPath(selection.cursor);
			if (selection.count > 0 || entry) {
				const first = selection.entries()[0] ?? entry!;
				const el = (selection.cursor !== null && selection.has(selection.cursor) ? cursorEl : null) ??
					findItem(opts.root, first.path) ??
					cursorEl ??
					opts.root;
				openMenuAt(el, entry ?? first);
			} else {
				const r = opts.root.getBoundingClientRect();
				menu.open(emptyMenu(), { x: r.left + 8, y: r.top + 8 }, { returnFocus: opts.root, label: 'Folder actions' });
			}
			return;
		}
	}

	if ((e.key === 'a' || e.key === 'A') && mod) {
		e.preventDefault();
		selection.all();
		return;
	}

	if (e.key === ' ') {
		e.preventDefault();
		// A space in the middle of a typed name belongs to the name.
		if (typeAheadActive() && !mod) {
			const i = typeAhead(' ', at);
			if (i >= 0) go(i);
		} else if (selection.cursor !== null) {
			selection.toggle(selection.cursor);
		}
		return;
	}

	if (e.key.length === 1 && !mod && n > 0) {
		// `i` and `/` are page shortcuts (details, search) unless a name is being typed.
		if ((e.key === 'i' || e.key === 'I' || e.key === '/') && !typeAheadActive()) return;
		e.stopPropagation();
		const i = typeAhead(e.key, at);
		e.preventDefault();
		if (i < 0) return;
		const path = selection.at(i);
		if (path === undefined) return;
		selection.only(path);
		void focusPath(opts.root, path);
	}
}

/* ------------------------------------------------------ incremental render */

/**
 * `use:nearEnd={more}` on an element placed after the rendered items: calls
 * `more` whenever it comes within 600px of the visible part of the scroll
 * region, and again for as long as it stays there.
 */
export const nearEnd: Action<HTMLElement, () => void> = (node, initial) => {
	let more = initial;
	let frame = 0;
	const io = new IntersectionObserver(
		(records) => {
			if (!records.some((r) => r.isIntersecting)) return;
			more();
			// Observers only report changes: look again once the new items are in.
			io.unobserve(node);
			cancelAnimationFrame(frame);
			frame = requestAnimationFrame(() => node.isConnected && io.observe(node));
		},
		{ root: node.closest('[data-scroll-root]'), rootMargin: '0px 0px 600px 0px' }
	);
	io.observe(node);
	return {
		update(next) {
			more = next;
		},
		destroy() {
			cancelAnimationFrame(frame);
			io.disconnect();
		}
	};
};

/** How many items to render so that `index` is among them. */
export function limitFor(index: number): number {
	return Math.ceil((index + 1) / PAGE_SIZE) * PAGE_SIZE;
}
