import type { Sort, Theme, ViewMode } from '#lib/types.ts';

/** Preferences kept in localStorage. Assign a property to change and persist it. */

const KEY = {
	view: 'kestrel.view',
	sort: 'kestrel.sort',
	details: 'kestrel.details',
	theme: 'kestrel.theme'
} as const;

const DEFAULT_SORT: Sort = { key: 'name', desc: false };

function read(key: string): string | null {
	try {
		return localStorage.getItem(key);
	} catch {
		return null;
	}
}

function write(key: string, value: string | null) {
	try {
		if (value === null) localStorage.removeItem(key);
		else localStorage.setItem(key, value);
	} catch {
		// private mode or storage full: the preference lasts for this visit only
	}
}

function readView(): ViewMode {
	// 'pages' is the old name for the grid.
	return read(KEY.view) === 'list' ? 'list' : 'grid';
}

function readSort(): Sort {
	try {
		const v = JSON.parse(read(KEY.sort) ?? 'null') as Partial<Sort> | null;
		if (v && (v.key === 'name' || v.key === 'modified' || v.key === 'size')) {
			return { key: v.key, desc: v.desc === true };
		}
	} catch {
		// fall through to the default
	}
	return DEFAULT_SORT;
}

function readTheme(): Theme {
	const v = read(KEY.theme);
	return v === 'light' || v === 'dark' ? v : 'system';
}

const CANVAS = { light: '#F4F6F5', dark: '#111413' };

function applyTheme(theme: Theme) {
	if (typeof document === 'undefined') return;
	const root = document.documentElement;
	if (theme === 'system') root.removeAttribute('data-theme');
	else root.setAttribute('data-theme', theme);
	// Keep the browser chrome in step: the two metas follow the system unless a theme is forced.
	document.querySelectorAll<HTMLMetaElement>('meta[name="theme-color"]').forEach((meta) => {
		const system = meta.media.includes('dark') ? CANVAS.dark : CANVAS.light;
		meta.content = theme === 'system' ? system : CANVAS[theme];
	});
}

class Prefs {
	#view = $state<ViewMode>(readView());
	#saved = $state.raw<Sort>(readSort());
	#detailsOpen = $state(read(KEY.details) === '1');
	#theme = $state<Theme>(readTheme());
	/** Set by `listing` for contexts with their own default order (photo results, Recent). */
	#contextDefault = $state.raw<Sort | null>(null);
	#contextChoice = $state.raw<Sort | null>(null);

	get view(): ViewMode {
		return this.#view;
	}
	set view(v: ViewMode) {
		this.#view = v;
		write(KEY.view, v);
	}

	/**
	 * The sort in effect right now. In a folder or a name search this is the
	 * saved preference. Photo results default to relevance and Recent to
	 * newest first; a choice made there lasts until the context changes and
	 * is never saved. Assign a whole `{ key, desc }` object.
	 */
	get sort(): Sort {
		if (this.#contextDefault) return this.#contextChoice ?? this.#contextDefault;
		return this.#saved;
	}
	set sort(v: Sort) {
		const next: Sort = { key: v.key, desc: v.key === 'relevance' ? false : v.desc };
		if (this.#contextDefault) {
			this.#contextChoice = next;
			return;
		}
		if (next.key === 'relevance') return;
		this.#saved = next;
		write(KEY.sort, JSON.stringify(next));
	}

	/** True where "Relevance" is a valid sort key (photo search results). */
	get relevanceAvailable(): boolean {
		return this.#contextDefault?.key === 'relevance';
	}

	/** `listing` only: enter or leave a context with its own default sort. */
	setSortContext(defaultSort: Sort | null): void {
		this.#contextDefault = defaultSort;
		this.#contextChoice = null;
	}

	/** Applies at >= 1024px only; below that details is a sheet (`ui.detailsSheetOpen`). */
	get detailsOpen(): boolean {
		return this.#detailsOpen;
	}
	set detailsOpen(v: boolean) {
		this.#detailsOpen = v;
		write(KEY.details, v ? '1' : '0');
	}

	get theme(): Theme {
		return this.#theme;
	}
	set theme(v: Theme) {
		this.#theme = v;
		write(KEY.theme, v === 'system' ? null : v);
		applyTheme(v);
	}
}

export const prefs = new Prefs();
