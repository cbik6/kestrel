import { goto } from '$app/navigation';
import { rawUrl } from '#lib/api.ts';
import { folderHref, parentOf } from '#lib/format.ts';
import type { Entry, SortKey } from '#lib/types.ts';
import { actions } from './actions.ts';
import { listing } from './listing.svelte.ts';
import type { MenuItem } from './menu.svelte.ts';
import { prefs } from './prefs.svelte.ts';
import { selection } from './selection.svelte.ts';
import { session } from './session.svelte.ts';
import { canPickFolder, ui } from './ui.svelte.ts';

/** Builders for every menu in sections 5.1, 3.2 and 2.2. Items that don't apply are left out. */

type Item = Extract<MenuItem, { kind: 'item' }>;
const divider: MenuItem = { kind: 'divider' };
const item = (id: string, label: string, icon: string, run: () => void, more: Partial<Item> = {}): MenuItem => ({
	kind: 'item',
	id,
	label,
	icon,
	run,
	...more
});

/** No divider first, last, or twice in a row. */
function tidy(items: (MenuItem | false | null | undefined)[]): MenuItem[] {
	const out: MenuItem[] = [];
	for (const it of items) {
		if (!it) continue;
		if (it.kind === 'divider' && (out.length === 0 || out[out.length - 1].kind === 'divider')) continue;
		out.push(it);
	}
	while (out.length && out[out.length - 1].kind === 'divider') out.pop();
	return out;
}

const isPhone = () => window.matchMedia('(max-width: 767px)').matches;

function createItems(dir: string): MenuItem[] {
	if (session.readOnly) return [];
	return [
		item('new-folder', 'New folder', 'folder-plus', () => (ui.dialog = { kind: 'newFolder', dir })),
		divider,
		item('upload-files', 'Upload files', 'file-upload', () => ui.pickFiles(dir)),
		...(canPickFolder() ? [item('upload-folder', 'Upload folder', 'folder-upload', () => ui.pickFolder(dir))] : [])
	];
}

function downloadItem(entries: Entry[]): MenuItem {
	const ok = actions.can.download(entries);
	return item('download', 'Download', 'download', () => actions.download(entries), {
		disabled: ok === true ? undefined : ok
	});
}

function deleteItem(entries: Entry[]): MenuItem {
	return item('delete', 'Delete', 'trash', () => (ui.dialog = { kind: 'delete', entries }), {
		danger: true,
		shortcut: 'Del'
	});
}

/** Right click, kebab or Shift+F10 on one or more items. */
export function itemMenu(entries: Entry[]): MenuItem[] {
	if (entries.length === 0) return emptyMenu();
	const write = !session.readOnly;
	const details = item('details', 'Details', 'info', () => ui.showDetails(), { shortcut: 'I' });
	const move = write && item('move', 'Move to…', 'folder-move', () => (ui.dialog = { kind: 'move', entries }));

	if (entries.length > 1) {
		return tidy([
			{ kind: 'header', label: `${entries.length} items` },
			downloadItem(entries),
			move,
			{ ...details, shortcut: undefined } as MenuItem,
			divider,
			write && deleteItem(entries)
		]);
	}

	const e = entries[0];
	return tidy([
		item('open', 'Open', e.isDir ? 'folder' : 'eye', () => actions.open(e), { shortcut: 'Enter' }),
		!e.isDir &&
			item('open-tab', 'Open in new tab', 'external', () => {
				window.open(rawUrl(e), '_blank', 'noopener');
			}),
		!e.isDir && downloadItem(entries),
		divider,
		write && item('rename', 'Rename', 'pencil', () => (ui.dialog = { kind: 'rename', entry: e }), { shortcut: 'F2' }),
		move,
		listing.showLocation && item('show-in-folder', 'Show in folder', 'folder', () => void listing.reveal(e.path)),
		details,
		divider,
		write && deleteItem(entries)
	]);
}

/** Right click on empty space, a section heading or an empty state. */
export function emptyMenu(): MenuItem[] {
	const refresh = item('refresh', 'Refresh', 'refresh', () => void listing.refresh());
	if (listing.isSearch) {
		return [refresh, item('clear-search', 'Clear search', 'x', () => void goto(folderHref(listing.path)))];
	}
	return tidy([...createItems(listing.targetDir), divider, refresh, folderDetails()]);
}

function folderDetails(): MenuItem {
	return item('folder-details', 'Folder details', 'info', () => {
		selection.clear();
		ui.showDetails();
	});
}

/** The last breadcrumb's menu: the current folder itself (3.2), plus sorting on phones (9.3). */
export function folderMenu(): MenuItem[] {
	const path = listing.path;
	const write = !session.readOnly;
	const atRoot = path === '' || listing.isRecent;
	const self: Entry = {
		name: listing.folderName,
		path,
		isDir: true,
		size: 0,
		modTime: '',
		kind: 'folder'
	};
	return tidy([
		...createItems(listing.targetDir),
		divider,
		write && !atRoot && item('rename', 'Rename', 'pencil', () => (ui.dialog = { kind: 'rename', entry: self })),
		write && !atRoot && item('move', 'Move to…', 'folder-move', () => (ui.dialog = { kind: 'move', entries: [self] })),
		write &&
			!atRoot &&
			item('delete', 'Delete', 'trash', () => (ui.dialog = { kind: 'delete', entries: [self] }), { danger: true }),
		divider,
		folderDetails(),
		...(isPhone() ? [divider, ...sortItems()] : [])
	]);
}

/** Sort entries as radio items: the sort control's menu, and the phone folder menu. */
export function sortItems(includeDirection = true): MenuItem[] {
	const sort = prefs.sort;
	const keys: [SortKey, string][] = [
		...(prefs.relevanceAvailable ? ([['relevance', 'Relevance']] as [SortKey, string][]) : []),
		['name', 'Name'],
		['modified', 'Modified'],
		['size', 'Size']
	];
	const pick = (key: SortKey) => {
		// A new key starts ascending for Name, descending for Modified and Size.
		if (key !== sort.key) prefs.sort = { key, desc: key === 'modified' || key === 'size' };
	};
	const items: MenuItem[] = [
		{ kind: 'header', label: 'Sort by' },
		...keys.map(([key, label]): MenuItem => ({
			kind: 'item',
			id: `sort-${key}`,
			label,
			checked: sort.key === key,
			run: () => pick(key)
		}))
	];
	if (includeDirection && sort.key !== 'relevance') {
		const direction = (desc: boolean, label: string): MenuItem => ({
			kind: 'item',
			id: desc ? 'sort-desc' : 'sort-asc',
			label,
			checked: sort.desc === desc,
			run: () => (prefs.sort = { key: sort.key, desc })
		});
		items.push(divider, direction(false, 'Ascending'), direction(true, 'Descending'));
	}
	return items;
}

/** The New button and the FAB. Empty in read-only mode (the button is hidden then). */
export function newMenu(): MenuItem[] {
	return tidy(createItems(listing.targetDir));
}
