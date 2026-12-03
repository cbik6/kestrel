import { goto } from '$app/navigation';
import { api, ApiError, errorMessage, isUnauthorized, rawUrl } from '#lib/api.ts';
import { folderHref, isWithin, joinPath, nameOf, parentOf } from '#lib/format.ts';
import type { Entry } from '#lib/types.ts';
import { announce } from './announce.ts';
import { listing } from './listing.svelte.ts';
import { selection } from './selection.svelte.ts';
import { session } from './session.svelte.ts';
import { toasts } from './toasts.svelte.ts';
import { ui } from './ui.svelte.ts';
import { uploads } from './uploads.svelte.ts';

/**
 * Every write goes through here: the API call(s), the refresh, the selection
 * fix-up, the toast (with Undo where the server can reverse it), the
 * announcement and 401 handling. Nothing here throws.
 */

const MAX_DOWNLOADS = 20;
const DOWNLOAD_GAP_MS = 300;
const DELETE_CONCURRENCY = 4;
const NAME_TAKEN = 'Something with that name already exists';

/** Lets a dialog show the failure inline instead of as a toast (10.3). */
export interface InlineErrors {
	onError?: (message: string, status: number) => void;
}

type Pair = { from: string; to: string };
type Failure = { name: string; message: string };

const statusOf = (e: unknown) => (e instanceof ApiError ? e.status : 0);
const folderLabel = (dir: string) => (dir ? nameOf(dir) : 'Library');
const plural = (n: number, one: string, many: string) => (n === 1 ? one : many);

/** Signs out on a 401 and says so. */
function unauthorized(e: unknown): boolean {
	if (!isUnauthorized(e)) return false;
	session.signedOut();
	return true;
}

function report(message: string, status: number, inline?: InlineErrors) {
	if (inline?.onError) inline.onError(message, status);
	else toasts.show({ message, kind: 'error' });
}

/** After paths changed: follow the current folder if it moved, else reload the listing. */
async function settle(pairs: Pair[]): Promise<void> {
	const here = listing.path;
	const moved = here ? pairs.find((p) => isWithin(here, p.from)) : undefined;
	if (moved && !listing.isSearch && !listing.isRecent) {
		await goto(folderHref(moved.to + here.slice(moved.from.length)), { replace: true });
	} else {
		await listing.refresh();
	}
	if (pairs.some((p) => parentOf(p.from) === '' || parentOf(p.to) === '')) void session.reloadRootFolders();
	void session.refreshStats();
}

/** Run renames one at a time. Stops entirely on a 401. */
async function renameAll(
	pairs: (Pair & { name: string })[],
	describe: (e: unknown) => string
): Promise<{ done: Pair[]; failures: Failure[]; signedOut: boolean }> {
	const done: Pair[] = [];
	const failures: Failure[] = [];
	for (const p of pairs) {
		try {
			await api.rename(p.from, p.to);
			done.push({ from: p.from, to: p.to });
		} catch (e) {
			if (unauthorized(e)) return { done, failures, signedOut: true };
			failures.push({ name: p.name, message: describe(e) });
		}
	}
	return { done, failures, signedOut: false };
}

async function undo(pairs: Pair[]): Promise<void> {
	const back = pairs.map((p) => ({ from: p.to, to: p.from, name: nameOf(p.to) })).reverse();
	const res = await renameAll(back, errorMessage);
	if (res.signedOut) return;
	if (res.done.length) await settle(res.done);
	if (res.failures.length) {
		toasts.show({ message: `Couldn’t undo: ${res.failures[0].message}`, kind: 'error' });
		return;
	}
	const restored = res.done.map((p) => p.to).filter((p) => listing.byPath(p));
	if (restored.length === 1) {
		selection.only(restored[0]);
		ui.focusItem(restored[0]);
	}
	announce('Undone');
}

function failuresToast(verb: string, past: string, ok: number, total: number, failures: Failure[]) {
	const n = failures.length;
	toasts.show({
		message: `${past} ${ok} of ${total}. ${n} couldn’t be ${verb}.`,
		kind: 'error',
		action: {
			label: 'Details',
			run: () => {
				ui.dialog = {
					kind: 'failures',
					title: `${n} ${plural(n, 'item', 'items')} couldn’t be ${verb}`,
					rows: failures
				};
			}
		}
	});
}

function downloadReason(es: Entry[]): true | string {
	if (es.length === 0) return 'Select a file to download';
	if (es.some((e) => e.isDir)) return 'Folders can’t be downloaded yet';
	if (es.length > MAX_DOWNLOADS) return `Select ${MAX_DOWNLOADS} files or fewer to download`;
	return true;
}

export const actions = {
	/** Folders navigate; files open in the viewer. */
	open(e: Entry): void {
		if (e.isDir) void goto(folderHref(e.path));
		else ui.openViewer(e);
	},

	/** One hidden-anchor download per file, 300ms apart. */
	download(entries: Entry[]): void {
		const ok = downloadReason(entries);
		if (ok !== true) {
			toasts.show({ message: ok });
			return;
		}
		entries.forEach((e, i) => {
			setTimeout(() => {
				const a = document.createElement('a');
				a.href = rawUrl(e, true);
				a.download = e.name;
				a.hidden = true;
				document.body.append(a);
				a.click();
				a.remove();
			}, i * DOWNLOAD_GAP_MS);
		});
		if (entries.length > 1) toasts.show({ message: `Downloading ${entries.length} files` });
	},

	/** Rename in place. False keeps a dialog open (name taken, server error). */
	async rename(e: Entry, name: string, inline?: InlineErrors): Promise<boolean> {
		const next = name.trim();
		if (next === e.name) return true;
		const from = e.path;
		const to = joinPath(parentOf(from), next);
		try {
			await api.rename(from, to);
		} catch (err) {
			if (unauthorized(err)) return false;
			const status = statusOf(err);
			report(status === 409 ? NAME_TAKEN : errorMessage(err), status, inline);
			return false;
		}
		const pair = { from, to };
		await settle([pair]);
		if (listing.byPath(to)) {
			selection.only(to);
			ui.focusItem(to);
		}
		toasts.show({
			message: `Renamed to “${next}”`,
			action: { label: 'Undo', run: () => void undo([pair]) }
		});
		return true;
	},

	/** Move into another folder: one rename per item, in order. */
	async move(entries: Entry[], destDir: string): Promise<void> {
		if (entries.length === 0) return;
		const dest = folderLabel(destDir);
		const first = selection.indexOf(entries[0].path);
		const view = viewKey();
		const res = await renameAll(
			entries.map((e) => ({ from: e.path, to: joinPath(destDir, e.name), name: e.name })),
			(err) => (statusOf(err) === 409 ? `Already exists in ${dest}` : errorMessage(err))
		);
		if (res.signedOut) return;
		if (res.done.length) {
			await settle(res.done);
			focusNeighbour(first, view);
		}
		if (res.failures.length) {
			if (entries.length === 1) toasts.show({ message: `Couldn’t move “${entries[0].name}”: ${res.failures[0].message}`, kind: 'error' });
			else failuresToast('moved', 'Moved', res.done.length, entries.length, res.failures);
			return;
		}
		const done = res.done;
		toasts.show({
			message:
				entries.length === 1
					? `Moved “${entries[0].name}” to ${dest}`
					: `Moved ${entries.length} items to ${dest}`,
			action: { label: 'Undo', run: () => void undo(done) }
		});
	},

	/** Permanent delete, four requests at a time. The caller has already confirmed. */
	async remove(entries: Entry[]): Promise<void> {
		if (entries.length === 0) return;
		const first = Math.min(...entries.map((e) => selection.indexOf(e.path)).filter((i) => i >= 0), Infinity);
		const view = viewKey();
		const removed: Entry[] = [];
		const failures: Failure[] = [];
		let signedOut = false;
		let next = 0;
		const worker = async () => {
			while (!signedOut && next < entries.length) {
				const e = entries[next++];
				try {
					await api.remove(e.path);
					removed.push(e);
				} catch (err) {
					if (unauthorized(err)) signedOut = true;
					// Already gone is as good as deleted.
					else if (statusOf(err) === 404) removed.push(e);
					else failures.push({ name: e.name, message: errorMessage(err) });
				}
			}
		};
		await Promise.all(Array.from({ length: Math.min(DELETE_CONCURRENCY, entries.length) }, worker));
		if (signedOut) return;

		if (removed.length) {
			const here = listing.path;
			const gone = here && !listing.isSearch && !listing.isRecent ? removed.find((e) => isWithin(here, e.path)) : undefined;
			if (gone) {
				await goto(folderHref(parentOf(gone.path)), { replace: true });
			} else {
				await listing.refresh();
				focusNeighbour(Number.isFinite(first) ? first : -1, view);
			}
			if (removed.some((e) => parentOf(e.path) === '')) void session.reloadRootFolders();
			void session.refreshStats();
		}
		if (failures.length) {
			if (entries.length === 1) toasts.show({ message: `Couldn’t delete “${entries[0].name}”: ${failures[0].message}`, kind: 'error' });
			else failuresToast('deleted', 'Deleted', removed.length, entries.length, failures);
			return;
		}
		toasts.show({
			message: entries.length === 1 ? `Deleted “${entries[0].name}”` : `Deleted ${entries.length} items`
		});
	},

	/** Create a folder in `dir`. Null keeps a dialog open. */
	async mkdir(dir: string, name: string, inline?: InlineErrors): Promise<Entry | null> {
		let entry: Entry;
		try {
			entry = await api.mkdir(joinPath(dir, name.trim()));
		} catch (err) {
			if (unauthorized(err)) return null;
			const status = statusOf(err);
			report(status === 409 ? NAME_TAKEN : errorMessage(err), status, inline);
			return null;
		}
		await listing.refresh();
		if (dir === '') void session.reloadRootFolders();
		void session.refreshStats();
		if (listing.byPath(entry.path)) {
			selection.only(entry.path);
			ui.focusItem(entry.path);
		}
		toasts.show({ message: 'Folder created' });
		return entry;
	},

	async rescan(): Promise<void> {
		try {
			await api.rescan();
			toasts.show({ message: 'Rescan started' });
		} catch (err) {
			if (unauthorized(err)) return;
			if (statusOf(err) === 409) toasts.show({ message: 'A scan is already running' });
			else toasts.show({ message: `Couldn’t start a rescan: ${errorMessage(err)}`, kind: 'error' });
		}
		void session.refreshStats();
	},

	/**
	 * Sign out. A failure is shown, never swallowed. Uploads still running are
	 * confirmed first, since signing out cancels them; orce skips that.
	 */
	async signOut(force = false): Promise<void> {
		if (!force && uploads.active > 0) {
			ui.dialog = { kind: 'cancelUploads', signOut: true };
			return;
		}
		try {
			await api.logout();
		} catch (err) {
			if (!isUnauthorized(err)) {
				toasts.show({ message: `Couldn’t sign out: ${errorMessage(err)}`, kind: 'error' });
				return;
			}
		}
		session.signedOut();
	},

	can: {
		/** True, or the reason the selection can't be downloaded (shown as a tooltip). */
		download: downloadReason,
		rename(es: Entry[]): boolean {
			return es.length === 1 && !session.readOnly;
		},
		move(es: Entry[]): boolean {
			return es.length >= 1 && !session.readOnly;
		},
		remove(es: Entry[]): boolean {
			return es.length >= 1 && !session.readOnly;
		}
	}
};

/**
 * After items left the listing: focus whatever now sits where the first one
 * was, else the one before it, else the empty state's action or the last
 * breadcrumb. The neighbour gets the cursor, not the selection.
 */
function focusNeighbour(index: number, view: string) {
	if (index < 0) return;
	// The user moved on while the requests ran: don't pull focus or scroll.
	if (viewKey() !== view) return;
	// Typing somewhere (the search box) keeps its focus.
	const active = document.activeElement;
	if (active instanceof HTMLElement && !active.closest('dialog') && (active.isContentEditable || active.matches('input, textarea, select'))) return;
	// `selection` learns the new order in an effect; read the listing itself.
	const visible = listing.visible;
	if (visible.length === 0) ui.focusFallback();
	else ui.focusItem(visible[Math.min(index, visible.length - 1)].path);
}

/** What is on screen: a different value means the user navigated away. */
function viewKey(): string {
	return [listing.path, listing.isRecent, listing.isSearch, listing.query, listing.mode].join('\u0000');
}
