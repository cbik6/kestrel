import { api, ApiError, errorMessage, isUnauthorized } from '#lib/api.ts';
import { junkNames } from '#lib/files.ts';
import { joinPath, nameOf, normalizePath, parentOf } from '#lib/format.ts';
import type { Entry, Kind } from '#lib/types.ts';
import { announce } from './announce.ts';
import { listing } from './listing.svelte.ts';
import { session } from './session.svelte.ts';
import { toasts } from './toasts.svelte.ts';

/** A file with the folder it sits in, relative to what was dropped or picked ('' = top level). */
export type DroppedItem = { file: File; relDir: string };

export type UploadItem = {
	id: string;
	name: string;
	/** The folder the file is uploaded into. */
	dir: string;
	size: number;
	/** Bytes of the file sent so far. */
	sent: number;
	state: 'queued' | 'uploading' | 'done' | 'error' | 'conflict' | 'cancelled';
	message?: string;
	entry?: Entry;
	/** Folder uploads: the file's folder inside the uploaded tree ("trip/day 1"). */
	rel?: string;
	/** Guessed from the file's MIME type, for the row's icon. */
	kind?: Kind;
	/** A failed upload that is worth trying again as it is (network, 5xx, cancelled). */
	retryable?: boolean;
	/** The conflict is with a folder: Replace can't help, only Keep both. */
	folderClash?: boolean;
};

/** Uploads running at once (spec 6.3). */
const CONCURRENCY = 3;
/** "Keep both" counts up to `name (99).ext`. */
const MAX_COPIES = 99;
/** The listing on screen is refreshed at most this often while files land in it. */
const REFRESH_MS = 1000;

const CONFLICT = 'A file with this name already exists';

type DirFailure = { status: number; message: string };
type DirFailures = Map<string, DirFailure>;

interface Job {
	/** The reactive item in `uploads.items`. */
	item: UploadItem;
	file: File;
	/** Where the batch was dropped; `item.dir` is `base` + `rel`. */
	base: string;
	rel: string;
	ctrl: AbortController | null;
	overwrite: boolean;
	keepBoth: boolean;
	/** Resolves once the batch's folders exist, with the ones that couldn't be made. */
	ready: Promise<DirFailures> | null;
}

const abortError = () => new DOMException('Upload cancelled', 'AbortError');
const isAbort = (e: unknown) => e instanceof DOMException && e.name === 'AbortError';
const statusOf = (e: unknown) => (e instanceof ApiError ? e.status : 0);
const depthOf = (path: string) => path.split('/').length;
const plural = (n: number, one: string, many: string) => (n === 1 ? one : many);

function kindOf(file: File): Kind {
	const type = file.type;
	if (type.startsWith('image/')) return 'image';
	if (type.startsWith('video/')) return 'video';
	if (type.startsWith('audio/')) return 'audio';
	return 'other';
}

/** "report.pdf", 2 -> "report (2).pdf" */
function copyName(name: string, n: number): string {
	const dot = name.lastIndexOf('.');
	return dot > 0 ? `${name.slice(0, dot)} (${n})${name.slice(dot)}` : `${name} (${n})`;
}

/** Rejects when the signal aborts, so a wait can be raced against Cancel. */
function untilAborted(signal: AbortSignal): Promise<never> {
	return new Promise((_, reject) => {
		if (signal.aborted) reject(abortError());
		else signal.addEventListener('abort', () => reject(abortError()), { once: true });
	});
}

/**
 * The upload queue (spec 6.3): one request per file, three at a time, each
 * with its own progress, error, cancel and retry. `UploadPanel` draws it.
 */
class Uploads {
	items = $state<UploadItem[]>([]);
	collapsed = $state(false);

	#jobs = new Map<string, Job>();
	#queue: Job[] = [];
	#running = 0;
	#seq = 0;
	/** Bumped by `clear`, so requests from a dropped queue change nothing when they settle. */
	#gen = 0;
	#guarded = false;
	#dirty = new Set<string>();
	#flushTimer: ReturnType<typeof setTimeout> | undefined;
	#lastFlush = 0;

	#tally = $derived.by(() => {
		let active = 0;
		let done = 0;
		let failed = 0;
		let sent = 0;
		let total = 0;
		for (const it of this.items) {
			if (it.state === 'queued' || it.state === 'uploading') {
				active++;
				total += it.size;
				sent += it.sent;
			} else if (it.state === 'done') {
				done++;
				total += it.size;
				sent += it.size;
			} else if (it.state === 'error' || it.state === 'conflict') {
				failed++;
			}
		}
		const progress = total > 0 ? Math.min(1, sent / total) : active > 0 ? 0 : 1;
		return { active, done, failed, progress };
	});

	/** Waiting or uploading. */
	get active(): number {
		return this.#tally.active;
	}
	get done(): number {
		return this.#tally.done;
	}
	/** Errors and name conflicts; cancelled uploads are not failures. */
	get failed(): number {
		return this.#tally.failed;
	}
	/** Bytes sent over total bytes, 0 to 1, across everything not failed or cancelled. */
	get progress(): number {
		return this.#tally.progress;
	}

	/**
	 * Queue files for `dir`. Items with a `relDir` recreate that folder tree
	 * under `dir` first. `dir` is the caller's snapshot of the target: it is
	 * never re-read from the listing after an await.
	 */
	add(dir: string, files: File[] | DroppedItem[]): void {
		if (!session.status?.user) return;
		if (session.readOnly) {
			toasts.show({ message: 'This library is read-only, so nothing can be uploaded', kind: 'error' });
			return;
		}
		const picked = files
			.map((f): DroppedItem => (f instanceof File ? { file: f, relDir: '' } : { file: f.file, relDir: normalizePath(f.relDir) }))
			.filter((f) => !junkNames.has(f.file.name));
		if (picked.length === 0) return;

		const rels = [...new Set(picked.map((p) => p.relDir).filter(Boolean))];
		const ready = rels.length ? this.#ensureDirs(dir, rels) : null;

		for (const { file, relDir } of picked) {
			const id = `u${++this.#seq}`;
			this.items.push({
				id,
				name: file.name,
				dir: joinPath(dir, relDir),
				size: file.size,
				sent: 0,
				state: 'queued',
				rel: relDir || undefined,
				kind: kindOf(file)
			});
			const job: Job = {
				// Read it back: the array hands out the reactive version.
				item: this.items[this.items.length - 1],
				file,
				base: dir,
				rel: relDir,
				ctrl: null,
				overwrite: false,
				keepBoth: false,
				ready: relDir ? ready : null
			};
			this.#jobs.set(id, job);
			this.#queue.push(job);
		}

		this.collapsed = false;
		const n = picked.length;
		announce(`Uploading ${n} ${plural(n, 'file', 'files')} to ${dir ? nameOf(dir) : 'Library'}`);
		this.#syncGuard();
		this.#pump();
	}

	/** Stop one upload. A waiting file is skipped; a running request is aborted. */
	cancel(id: string): void {
		const job = this.#jobs.get(id);
		if (!job) return;
		if (job.item.state === 'queued') this.#markCancelled(job.item);
		else if (job.item.state === 'uploading') job.ctrl?.abort();
		this.#syncGuard();
	}

	/** Queue a failed or cancelled upload again; `overwrite` replaces, `keepBoth` uploads as "name (1).ext". */
	retry(id: string, opts: { overwrite?: boolean; keepBoth?: boolean } = {}): void {
		const job = this.#jobs.get(id);
		if (!job) return;
		const { item } = job;
		if (item.state !== 'error' && item.state !== 'conflict' && item.state !== 'cancelled') return;
		// A plain Retry keeps the choice made before (Replace, Keep both).
		if (opts.overwrite !== undefined || opts.keepBoth !== undefined) {
			job.overwrite = opts.overwrite === true;
			job.keepBoth = opts.keepBoth === true;
		}
		// The folders may be why it failed; making them again is harmless (409 = already there).
		job.ready = job.rel ? this.#ensureDirs(job.base, [job.rel]) : null;
		item.state = 'queued';
		item.sent = 0;
		item.message = undefined;
		item.retryable = undefined;
		item.folderClash = undefined;
		this.#queue.push(job);
		this.#syncGuard();
		this.#pump();
	}

	cancelAll(): void {
		for (const job of this.#jobs.values()) {
			if (job.item.state === 'queued') this.#markCancelled(job.item);
			else if (job.item.state === 'uploading') job.ctrl?.abort();
		}
		this.#queue = [];
		this.#syncGuard();
	}

	/** Drop the whole queue (aborting anything still running) and remove the panel. */
	clear(): void {
		this.#gen++;
		for (const job of this.#jobs.values()) job.ctrl?.abort();
		this.#jobs.clear();
		this.#queue = [];
		this.#running = 0;
		this.items = [];
		this.collapsed = false;
		this.#syncGuard();
	}

	#markCancelled(item: UploadItem) {
		item.state = 'cancelled';
		item.message = 'Cancelled';
		item.retryable = true;
	}

	#pump() {
		while (this.#running < CONCURRENCY) {
			const job = this.#queue.shift();
			if (!job) return;
			// Cancelled while it waited.
			if (job.item.state !== 'queued') continue;
			this.#running++;
			void this.#run(job);
		}
	}

	async #run(job: Job): Promise<void> {
		const gen = this.#gen;
		const { item } = job;
		const ctrl = new AbortController();
		job.ctrl = ctrl;
		item.state = 'uploading';
		item.sent = 0;
		item.message = undefined;
		item.retryable = undefined;

		try {
			if (job.ready) {
				const failed = await Promise.race([job.ready, untilAborted(ctrl.signal)]);
				const why = failed.get(job.rel);
				if (why) throw new ApiError(why.status, why.message);
			}

			let copy = 0;
			let name: string | undefined;
			if (job.keepBoth) {
				copy = this.#nextCopy(item, 1);
				name = copyName(item.name, copy);
			}
			let entry: Entry;
			for (;;) {
				try {
					entry = await api.uploadFile(item.dir, job.file, {
						name,
						overwrite: job.overwrite,
						signal: ctrl.signal,
						onProgress: (sent, total) => {
							// The request's bytes include the multipart wrapper: scale to the file.
							if (gen === this.#gen && total > 0) item.sent = Math.round((sent / total) * item.size);
						}
					});
					break;
				} catch (e) {
					// Keep both: that copy name was taken too; count up.
					if (job.keepBoth && statusOf(e) === 409 && copy < MAX_COPIES) {
						copy = this.#nextCopy(item, copy + 1);
						name = copyName(item.name, copy);
						continue;
					}
					throw e;
				}
			}
			if (gen !== this.#gen) return;
			item.state = 'done';
			item.sent = item.size;
			item.entry = entry;
			item.name = entry.name;
			this.#landed(item.dir);
		} catch (e) {
			if (gen !== this.#gen) return;
			if (isAbort(e)) {
				this.#markCancelled(item);
			} else if (isUnauthorized(e)) {
				// Drops the queue (cancelAll + clear) and shows Login.
				session.signedOut();
			} else {
				this.#fail(item, e, job.overwrite && !job.keepBoth);
			}
		} finally {
			job.ctrl = null;
			if (gen === this.#gen) {
				this.#running--;
				this.#pump();
				this.#syncGuard();
				this.#announceIfFinished();
			}
		}
	}

	#fail(item: UploadItem, e: unknown, overwrite = false) {
		const status = statusOf(e);
		item.sent = 0;
		if (status === 409) {
			item.state = 'conflict';
			// Replace never overwrites a folder: the server still reports the clash.
			item.folderClash = overwrite;
			item.message = overwrite ? 'A folder has this name' : CONFLICT;
		} else {
			item.state = 'error';
			if (status === 403) item.message = 'Kestrel can’t write to this folder';
			else if (status === 404) item.message = 'The folder no longer exists';
			else if (status === 400 || status === 413 || status === 507) item.message = errorMessage(e);
			else item.message = 'Upload failed';
			item.retryable = status === 0 || status >= 500;
		}
		announce(`${item.name} failed to upload: ${item.message}`, 'assertive');
	}

	/** The first copy number from `from` whose name nothing known already uses. */
	#nextCopy(item: UploadItem, from: number): number {
		const taken = new Set<string>();
		if (!listing.isSearch && !listing.isRecent && listing.path === item.dir) {
			for (const e of listing.raw) taken.add(e.name.toLowerCase());
		}
		for (const other of this.items) {
			if (other !== item && other.dir === item.dir && other.state !== 'cancelled') taken.add(other.name.toLowerCase());
		}
		let n = from;
		while (n < MAX_COPIES && taken.has(copyName(item.name, n).toLowerCase())) n++;
		return n;
	}

	/**
	 * Create the folders a batch needs under `base`, shallowest first. A 409
	 * means the folder is already there. Resolves the folders that could not
	 * be made (and everything under them) with the reason.
	 */
	async #ensureDirs(base: string, rels: string[]): Promise<DirFailures> {
		const gen = this.#gen;
		const all = new Set<string>();
		for (const rel of rels) {
			for (let d = rel; d; d = parentOf(d)) all.add(d);
		}
		const ordered = [...all].sort((a, b) => depthOf(a) - depthOf(b) || (a < b ? -1 : 1));
		const failed: DirFailures = new Map();
		for (const rel of ordered) {
			if (gen !== this.#gen) break;
			const parent = parentOf(rel);
			const inherited = parent ? failed.get(parent) : undefined;
			if (inherited) {
				failed.set(rel, inherited);
				continue;
			}
			try {
				await api.mkdir(joinPath(base, rel));
				if (gen !== this.#gen) break;
				if (!parent) {
					// A new folder appeared in `base`.
					this.#landed(base);
					if (base === '') void session.reloadRootFolders();
				}
			} catch (e) {
				if (statusOf(e) === 409) continue;
				if (isUnauthorized(e)) {
					if (gen === this.#gen) session.signedOut();
					break;
				}
				const status = statusOf(e);
				failed.set(rel, {
					status,
					message: status === 403 || status === 404 ? '' : `Couldn’t create the folder: ${errorMessage(e)}`
				});
			}
		}
		return failed;
	}

	/** Something changed in `dir`: refresh what's on screen and the stats, at most once a second. */
	#landed(dir: string) {
		this.#dirty.add(dir);
		if (this.#flushTimer !== undefined) return;
		const wait = Math.max(0, REFRESH_MS - (Date.now() - this.#lastFlush));
		this.#flushTimer = setTimeout(() => this.#flush(), wait);
	}

	#flush() {
		this.#flushTimer = undefined;
		this.#lastFlush = Date.now();
		const dirs = this.#dirty;
		this.#dirty = new Set();
		if (!session.status?.user) return;
		// Read where the person is now, not where they were when the upload began.
		const onScreen = listing.isRecent || (!listing.isSearch && dirs.has(listing.path));
		if (onScreen) void listing.refresh();
		void session.refreshStats();
	}

	#announceIfFinished() {
		if (this.items.length === 0 || this.active > 0) return;
		const ok = this.done;
		const bad = this.failed;
		if (bad > 0) announce(`${ok} uploaded, ${bad} failed`);
		else if (ok > 0) announce(`${ok} ${plural(ok, 'upload', 'uploads')} complete`);
	}

	#onBeforeUnload = (e: BeforeUnloadEvent) => {
		e.preventDefault();
		// Still what makes some browsers ask.
		e.returnValue = '';
	};

	/** Ask before leaving the page, but only while something is uploading or waiting. */
	#syncGuard() {
		if (typeof window === 'undefined') return;
		const on = this.active > 0;
		if (on === this.#guarded) return;
		this.#guarded = on;
		if (on) window.addEventListener('beforeunload', this.#onBeforeUnload);
		else window.removeEventListener('beforeunload', this.#onBeforeUnload);
	}
}

export const uploads = new Uploads();
