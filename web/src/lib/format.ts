import type { Entry } from './types.ts';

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

export function formatDate(iso: string): string {
	return dateFmt.format(new Date(iso));
}

/** "Nov 30" this year, "Nov 30, 2025" otherwise. */
export function formatDay(iso: string): string {
	const d = new Date(iso);
	return (d.getFullYear() === new Date().getFullYear() ? dayFmt : dayYearFmt).format(d);
}

/**
 * Width in px of a file's size mark: about 12px per tenfold step, so 10 KB
 * is a stub, 300 KB a short bar and 50 MB a long one.
 */
export function magnitude(bytes: number): number {
	if (bytes <= 0) return 0;
	return Math.round(Math.max(2, Math.min(52, (Math.log10(bytes) - 3.7) * 12)));
}

const count = new Intl.NumberFormat();

export function formatCount(n: number): string {
	return count.format(n);
}

const collator = new Intl.Collator(undefined, { numeric: true, sensitivity: 'base' });

/** Folders first, then natural name order ("img2" before "img10"). */
export function sortEntries(entries: Entry[]): Entry[] {
	return [...entries].sort((a, b) => {
		if (a.isDir !== b.isDir) return a.isDir ? -1 : 1;
		return collator.compare(a.name, b.name);
	});
}

export function parentOf(path: string): string {
	const i = path.lastIndexOf('/');
	return i < 0 ? '' : path.slice(0, i);
}

export function joinPath(dir: string, name: string): string {
	return dir ? `${dir}/${name}` : name;
}

export function folderHref(path: string): string {
	return path ? `/?path=${encodeURIComponent(path)}` : '/';
}
