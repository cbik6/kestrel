import { untrack } from 'svelte';
import { page } from '$app/state';
import { goto } from '$app/navigation';
import { api, ApiError, errorMessage, isUnauthorized } from '#lib/api.ts';
import { familyKeys, familyOf, isUploadTemp, type Family } from '#lib/files.ts';
import { folderHref, formatCount, nameOf, normalizePath, parentOf, sortEntries } from '#lib/format.ts';
import type { Entry, SearchMode } from '#lib/types.ts';
import { announce } from './announce.ts';
import { prefs } from './prefs.svelte.ts';
import { selection } from './selection.svelte.ts';
import { session } from './session.svelte.ts';
import { ui } from './ui.svelte.ts';

/** Re-fetch when the tab comes back after being hidden this long (3.6). */
const STALE_MS = 30000;

/**
 * What the main panel shows: a folder, search results, or Recent. The URL is
 * the source of truth (`?path=`, `?q=&mode=`, `?view=recent`); this module
 * loads whatever it names and derives the visible order from it.
 *
 * While `loading` is true:
 * - `raw` is empty after moving to another folder (show the skeleton after 150ms);
 * - `raw` still holds the old entries during `refresh()` and while a search is
 *   refined (keep them on screen; dim search results).
 */
class Listing {
	loading = $state(false);
	error = $state<{ status: number; message: string } | null>(null);
	/** The entries as returned. */
	raw = $state.raw<Entry[]>([]);
	/** Type filter: hides non-matching files; folders stay. */
	filter = $state<Family | null>(null);

	#truncated = $state(false);
	#seq = 0;
	#reveal: string | null = null;
	#lastFilter: Family | null = null;
	#spoken = 'Selection cleared';

	#path = $derived(normalizePath(page.url.searchParams.get('path') ?? ''));
	#query = $derived((page.url.searchParams.get('q') ?? '').trim());
	#mode = $derived<SearchMode>(page.url.searchParams.get('mode') === 'smart' ? 'smart' : 'name');
	#recent = $derived(page.url.searchParams.get('view') === 'recent');

	#counts = $derived.by(() => {
		const m = new Map<Family, number>();
		for (const e of this.raw) {
			if (e.isDir) continue;
			const f = familyOf(e);
			m.set(f, (m.get(f) ?? 0) + 1);
		}
		return m;
	});
	#sorted = $derived(sortEntries(this.raw, prefs.sort));
	#folders = $derived(this.#sorted.filter((e) => e.isDir));
	#files = $derived.by(() => {
		const filter = this.filter;
		return this.#sorted.filter((e) => !e.isDir && (filter === null || familyOf(e) === filter));
	});
	#visible = $derived([...this.#folders, ...this.#files]);
	#byPath = $derived(new Map(this.raw.map((e) => [e.path, e])));

	/** The folder in the URL. Kept during a search, so clearing returns to it. */
	get path(): string {
		return this.#path;
	}
	get query(): string {
		return this.#query;
	}
	get mode(): SearchMode {
		return this.#mode;
	}
	get isSearch(): boolean {
		return this.#query !== '';
	}
	/** The Recent view (`/?view=recent`). False while searching. */
	get isRecent(): boolean {
		return this.#recent && !this.isSearch;
	}
	/** "Library" at the root, "Recent" in Recent, else the folder's own name. */
	get folderName(): string {
		if (this.isRecent) return 'Recent';
		return this.#path ? nameOf(this.#path) : 'Library';
	}
	/** Where New folder and uploads go from here: the URL's folder; the root in Recent. */
	get targetDir(): string {
		return this.isRecent ? '' : this.#path;
	}
	/** Entries carry a location line: search results and Recent. */
	get showLocation(): boolean {
		return this.isSearch || this.isRecent;
	}

	/** Files per family in the current set, before filtering. */
	get counts(): Map<Family, number> {
		return this.#counts;
	}
	/** Sorted. */
	get folders(): Entry[] {
		return this.#folders;
	}
	/** Sorted and filtered. */
	get files(): Entry[] {
		return this.#files;
	}
	/** Folders then files: THE visible order. */
	get visible(): Entry[] {
		return this.#visible;
	}
	/** The server capped the results. */
	get truncated(): boolean {
		return this.#truncated;
	}

	byPath(path: string): Entry | undefined {
		return this.#byPath.get(path);
	}

	/** Reload what is on screen, keeping it there until the new data arrives. */
	refresh(): Promise<void> {
		return this.#load(true);
	}

	/** Go to an entry's folder and select the entry once it has loaded ("Show in folder"). */
	async reveal(path: string): Promise<void> {
		const dir = parentOf(path);
		if (!this.isSearch && !this.isRecent && dir === this.#path) {
			await this.refresh();
			this.#select(path);
			return;
		}
		this.#reveal = path;
		await goto(folderHref(dir));
	}

	#select(path: string) {
		const entry = this.byPath(path);
		if (!entry) return;
		// Don't let a type filter hide what was asked for.
		if (!entry.isDir && this.filter !== null && familyOf(entry) !== this.filter) {
			this.filter = this.#lastFilter = null;
		}
		selection.setOrder(this.visible.map((e) => e.path));
		selection.only(path);
		ui.focusItem(path);
	}

	async #load(keep: boolean): Promise<void> {
		const seq = ++this.#seq;
		const path = this.#path;
		const query = this.#query;
		const mode = this.#mode;
		const recent = this.isRecent;

		this.loading = true;
		if (!keep) {
			this.raw = [];
			this.error = null;
			this.#truncated = false;
		}
		try {
			let entries: Entry[];
			let truncated = false;
			if (query) {
				const res = await api.search(query, mode);
				entries = res.entries ?? [];
				truncated = res.truncated === true;
			} else if (recent) {
				entries = (await api.recent()).entries ?? [];
			} else {
				entries = ((await api.list(path)).entries ?? []).filter((e) => !isUploadTemp(e.name));
			}
			if (seq !== this.#seq) return;
			this.raw = entries;
			this.#truncated = truncated;
			this.error = null;
			if (!keep) this.#announceLoaded(query);
			if (this.#reveal !== null) {
				const target = this.#reveal;
				this.#reveal = null;
				this.#select(target);
			}
		} catch (e) {
			if (seq !== this.#seq) return;
			if (isUnauthorized(e)) {
				session.signedOut();
				return;
			}
			this.raw = [];
			this.#truncated = false;
			this.error = { status: e instanceof ApiError ? e.status : 0, message: errorMessage(e) };
		} finally {
			if (seq === this.#seq) this.loading = false;
		}
	}

	#announceLoaded(query: string) {
		const n = this.raw.length;
		if (query) {
			announce(`${formatCount(n)} ${n === 1 ? 'result' : 'results'} for ${query}`);
			return;
		}
		const folders = this.raw.filter((e) => e.isDir).length;
		const files = n - folders;
		announce(
			`${this.folderName}: ${formatCount(folders)} ${folders === 1 ? 'folder' : 'folders'}, ` +
				`${formatCount(files)} ${files === 1 ? 'file' : 'files'}`
		);
	}

	/** Runs for the life of the page. Called once, below. */
	start() {
		$effect.root(() => {
			// Load whenever the URL names something else, or someone signs in or out.
			let wasSearch = false;
			let lastMode: SearchMode | null = null;
			$effect(() => {
				const signedIn = !!session.status?.user;
				const isSearch = this.isSearch;
				const mode = this.#mode;
				const recent = this.isRecent;
				// Dependencies only: the load reads them again.
				void this.#path;
				void this.#query;
				untrack(() => {
					this.#seq++;
					selection.clear();
					selection.setCursor(null);
					this.filter = this.#lastFilter = null;
					this.#spoken = 'Selection cleared';
					if (!signedIn) {
						this.raw = [];
						this.error = null;
						this.loading = false;
						wasSearch = false;
						return;
					}
					// Photo results arrive best-first; Recent is newest-first. Neither is re-sorted
					// until the person picks another order, and that choice is not saved.
					if (isSearch && mode === 'smart') prefs.setSortContext({ key: 'relevance', desc: false });
					else if (recent) prefs.setSortContext({ key: 'modified', desc: true });
					else prefs.setSortContext(null);
					// Refining a search keeps the previous results on screen; anything else starts clean.
					const refine = isSearch && wasSearch && mode === lastMode;
					wasSearch = isSearch;
					lastMode = mode;
					void this.#load(refine);
				});
			});

			// The selection store works on the full visible order, not the rendered subset.
			$effect(() => {
				const order = this.visible.map((e) => e.path);
				untrack(() => selection.setOrder(order));
			});

			// A filter whose family is gone (navigation, new search) resets; any filter
			// change clears the selection.
			$effect(() => {
				const filter = this.filter;
				const counts = this.counts;
				untrack(() => {
					if (filter !== null && !this.loading && !counts.has(filter)) {
						this.filter = null;
						return;
					}
					if (filter === this.#lastFilter) return;
					this.#lastFilter = filter;
					selection.clear();
					selection.setCursor(null);
					if (this.loading) return;
					if (filter === null) announce('Filter cleared');
					else {
						const label = familyKeys.find((k) => k.id === filter)?.label ?? filter;
						const n = counts.get(filter) ?? 0;
						announce(`Showing ${label}: ${formatCount(n)} ${n === 1 ? 'file' : 'files'}`);
					}
				});
			});

			// "{n} selected", debounced so arrowing through a list doesn't flood the reader.
			$effect(() => {
				const count = selection.count;
				const one = count === 1 ? [...selection.paths][0] : null;
				const text =
					count === 0
						? 'Selection cleared'
						: one !== null
							? `${untrack(() => this.byPath(one))?.name ?? nameOf(one)} selected`
							: `${formatCount(count)} selected`;
				const timer = setTimeout(() => {
					if (text === this.#spoken) return;
					this.#spoken = text;
					announce(text);
				}, 400);
				return () => clearTimeout(timer);
			});
		});

		let hiddenAt = 0;
		document.addEventListener('visibilitychange', () => {
			if (document.hidden) {
				hiddenAt = Date.now();
			} else if (hiddenAt && Date.now() - hiddenAt > STALE_MS && session.status?.user) {
				void this.refresh();
			}
		});
	}
}

export const listing = new Listing();

// Deferred a tick: the state modules import each other, so they must all have
// finished evaluating before the first effect reads one.
if (typeof window !== 'undefined') queueMicrotask(() => listing.start());
