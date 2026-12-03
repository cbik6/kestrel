import { SvelteSet } from 'svelte/reactivity';
import type { Entry } from '#lib/types.ts';
import { listing } from './listing.svelte.ts';

/**
 * The one place selection lives (spec 13.3). Paths are the ids. The views,
 * the selection bar, the details pane, the menus and `actions` all read this.
 */
class Selection {
	/** Selected entry paths. */
	readonly paths = new SvelteSet<string>();
	/** Pivot for ranges. */
	anchor = $state<string | null>(null);
	/** The roving-tabindex item; may be unselected. */
	cursor = $state<string | null>(null);
	/** Visible order, from `listing.visible`. */
	#order: string[] = [];
	#index = new Map<string, number>();
	/** Touch selection mode, entered by a long press only (9.5). */
	#touchMode = $state(false);

	get count(): number {
		return this.paths.size;
	}

	/**
	 * True while touch selection mode is on: taps toggle instead of opening.
	 * A selection made any other way (after a rename, closing the viewer, the
	 * kebab) leaves taps opening files.
	 */
	get selecting(): boolean {
		return this.#touchMode && this.paths.size > 0;
	}

	/** A long press: select this item and enter touch selection mode. */
	startSelecting(path: string): void {
		if (this.paths.size === 0 || !this.#touchMode) this.only(path);
		else if (!this.paths.has(path)) this.toggle(path);
		this.#touchMode = true;
	}

	has(path: string): boolean {
		return this.paths.has(path);
	}

	/** The selected entries, in visible order. */
	entries(): Entry[] {
		if (this.paths.size === 0) return [];
		const out: Entry[] = [];
		for (const e of listing.visible) if (this.paths.has(e.path)) out.push(e);
		return out;
	}

	/** Called by `listing` whenever the visible list changes. Prunes what left. */
	setOrder(paths: string[]): void {
		this.#order = paths;
		this.#index = new Map(paths.map((p, i) => [p, i]));
		for (const p of [...this.paths]) if (!this.#index.has(p)) this.paths.delete(p);
		if (this.anchor !== null && !this.#index.has(this.anchor)) this.anchor = null;
		if (this.cursor !== null && !this.#index.has(this.cursor)) this.cursor = null;
	}

	/** Click, arrow: select only this; it becomes anchor and cursor. */
	only(path: string): void {
		this.#touchMode = false;
		if (!(this.paths.size === 1 && this.paths.has(path))) {
			this.paths.clear();
			this.paths.add(path);
		}
		this.anchor = this.cursor = path;
	}

	/** Ctrl+click, Space: flip this one; it becomes anchor and cursor. */
	toggle(path: string): void {
		if (!this.paths.delete(path)) this.paths.add(path);
		if (this.paths.size === 0) this.#touchMode = false;
		this.anchor = this.cursor = path;
	}

	/**
	 * Shift+click, Shift+arrow: the range anchor..path replaces the selection
	 * (or is added to it). The cursor moves; the anchor stays. With no anchor
	 * the range starts at the first item.
	 */
	rangeTo(path: string, add = false): void {
		const to = this.#index.get(path);
		if (to === undefined) return;
		let from = this.anchor === null ? undefined : this.#index.get(this.anchor);
		if (from === undefined) {
			from = 0;
			this.anchor = this.#order[0] ?? null;
		}
		const [lo, hi] = from <= to ? [from, to] : [to, from];
		if (!add) this.paths.clear();
		for (let i = lo; i <= hi; i++) this.paths.add(this.#order[i]);
		this.cursor = path;
	}

	/** Ctrl+A: everything visible (all loaded data). Anchor = first; cursor unchanged. */
	all(): void {
		for (const p of this.#order) this.paths.add(p);
		this.anchor = this.#order[0] ?? null;
	}

	/** Empties the selection. The cursor stays; the anchor follows it. */
	clear(): void {
		if (this.paths.size) this.paths.clear();
		this.#touchMode = false;
		this.anchor = this.cursor;
	}

	/** Ctrl+arrow: move the cursor without selecting. */
	setCursor(path: string | null): void {
		this.cursor = path !== null && !this.#index.has(path) ? null : path;
	}

	/**
	 * Index-based move in visible order, clamped to the ends. `extend` grows
	 * the range from the anchor; `select: false` moves the cursor only; the
	 * default selects only the target. Returns the new cursor path, or null
	 * when there is nothing to move to.
	 */
	step(delta: number, opts: { extend?: boolean; select?: boolean } = {}): string | null {
		const n = this.#order.length;
		if (n === 0) return null;
		const at = this.cursor === null ? undefined : this.#index.get(this.cursor);
		let next: number;
		if (at === undefined) next = delta < 0 ? n - 1 : 0;
		else next = Math.min(n - 1, Math.max(0, at + delta));
		const path = this.#order[next];
		if (opts.extend) this.rangeTo(path);
		else if (opts.select === false) this.setCursor(path);
		else this.only(path);
		return path;
	}

	/** Position of a path in visible order, or -1. */
	indexOf(path: string): number {
		return this.#index.get(path) ?? -1;
	}

	/** The path at a position in visible order. */
	at(index: number): string | undefined {
		return this.#order[index];
	}

	/** Number of items in visible order (all loaded data, not the rendered subset). */
	get size(): number {
		return this.#order.length;
	}
}

export const selection = new Selection();
