import type { Entry } from './types';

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

export function formatDate(iso: string): string {
	return dateFmt.format(new Date(iso));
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
