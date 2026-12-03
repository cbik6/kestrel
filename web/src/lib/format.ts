import type { Entry, SearchMode, Sort } from './types.ts';

const units = ['B', 'KB', 'MB', 'GB', 'TB'];

export function formatBytes(n: number): string {
	let i = 0;
	while (n >= 1024 && i < units.length - 1) {
		n /= 1024;
		i++;
	}
	return `${i === 0 ? n : n.toFixed(n < 10 ? 1 : 0)} ${units[i]}`;
}

const dateFmt = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });
const dayFmt = new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric' });
const dayYearFmt = new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric', year: 'numeric' });

const valid = (d: Date) => !Number.isNaN(d.getTime());

export function formatDate(iso: string): string {
	const d = new Date(iso);
	return valid(d) ? dateFmt.format(d) : '';
}

/** "Nov 30" this year, "Nov 30, 2025" otherwise. */
export function formatDay(iso: string): string {
	const d = new Date(iso);
	if (!valid(d)) return '';
	return (d.getFullYear() === new Date().getFullYear() ? dayFmt : dayYearFmt).format(d);
}

const count = new Intl.NumberFormat();

export function formatCount(n: number): string {
	return count.format(n);
}

const collator = new Intl.Collator(undefined, { numeric: true, sensitivity: 'base' });

/** Natural name order: "img2" before "img10". */
export function compareNames(a: string, b: string): number {
	return collator.compare(a, b);
}

/**
 * The order things are drawn in. Folders always come before files.
 * `relevance` keeps the order the server sent (smart search). Under `size`
 * folders are ordered by name, since a folder has no size. Ties fall back to
 * the name so the order is stable.
 */
export function sortEntries(entries: Entry[], sort: Sort): Entry[] {
	const folders = entries.filter((e) => e.isDir);
	const files = entries.filter((e) => !e.isDir);
	if (sort.key === 'relevance') return [...folders, ...files];

	const dir = sort.desc ? -1 : 1;
	const byName = (a: Entry, b: Entry) => compareNames(a.name, b.name) || (a.path < b.path ? -1 : 1);
	const time = (e: Entry) => Date.parse(e.modTime) || 0;
	const cmp = (a: Entry, b: Entry) => {
		let c = 0;
		if (sort.key === 'size') c = a.size - b.size;
		else if (sort.key === 'modified') c = time(a) - time(b);
		return c ? c * dir : byName(a, b) * (sort.key === 'name' ? dir : 1);
	};
	folders.sort(sort.key === 'size' ? byName : cmp);
	files.sort(cmp);
	return [...folders, ...files];
}

/** "docs//2026/" -> "docs/2026". */
export function normalizePath(path: string): string {
	return path.split('/').filter(Boolean).join('/');
}

export function parentOf(path: string): string {
	const i = path.lastIndexOf('/');
	return i < 0 ? '' : path.slice(0, i);
}

export function nameOf(path: string): string {
	return path.slice(path.lastIndexOf('/') + 1);
}

export function joinPath(dir: string, name: string): string {
	if (!name) return dir;
	return dir ? `${dir}/${name}` : name;
}

/** True when `path` is `dir` or anything inside it. */
export function isWithin(path: string, dir: string): boolean {
	return dir === '' || path === dir || path.startsWith(dir + '/');
}

export function folderHref(path: string): string {
	return path ? `/?path=${encodeURIComponent(path)}` : '/';
}

export const recentHref = '/?view=recent';

/** `/?path=<folder>&q=<text>&mode=name|smart`; an empty query is the folder itself. */
export function searchHref(path: string, q: string, mode: SearchMode): string {
	if (!q.trim()) return folderHref(path);
	const params = new URLSearchParams();
	if (path) params.set('path', path);
	params.set('q', q);
	params.set('mode', mode);
	return `/?${params}`;
}

/** Why a file or folder name can't be used, or null when it can. */
export function validateName(name: string): string | null {
	const trimmed = name.trim();
	if (!trimmed) return 'Enter a name';
	if (/[\\/]/.test(trimmed)) return 'Names can’t contain / or \\';
	if (trimmed === '.' || trimmed === '..') return 'That name isn’t allowed';
	return null;
}
