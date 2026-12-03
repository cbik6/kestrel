import { api, isUnauthorized } from '#lib/api.ts';
import { compareNames } from '#lib/format.ts';
import type { AuthStatus, Entry, MlState, Stats } from '#lib/types.ts';
import { menu } from './menu.svelte.ts';
import { toasts } from './toasts.svelte.ts';
import { ui } from './ui.svelte.ts';
import { uploads } from './uploads.svelte.ts';

const BUSY_MS = 4000;
const IDLE_MS = 30000;

/** Who is signed in, what the server can do, and the index's progress. */
class Session {
	status = $state<AuthStatus | null>(null);
	stats = $state<Stats | null>(null);
	/** The library root's folders, natural name order (left nav, 2.2). */
	rootFolders = $state.raw<Entry[]>([]);

	#pollers = 0;
	#timer: ReturnType<typeof setTimeout> | undefined;
	#rootSeq = 0;

	get readOnly(): boolean {
		return this.status?.readOnly ?? false;
	}

	/** 'off' when the server has no ML; 'loading' until the first stats arrive. */
	get mlState(): MlState {
		if (!this.status?.mlEnabled) return 'off';
		const s = this.stats;
		if (!s) return 'loading';
		return s.mlState ?? (s.mlAvailable ? 'ok' : 'down');
	}

	/** Photos mode can be used: ML is up and at least one photo is embedded (14.2). */
	get smartReady(): boolean {
		return this.mlState === 'ok' && (this.stats?.embedded ?? 0) > 0;
	}

	/** True while the index has work queued. */
	get busy(): boolean {
		const s = this.stats;
		return !!s && (s.scanning || s.pendingThumbs > 0 || s.pendingEmbeds > 0);
	}

	/**
	 * Read the auth status. Rejects when the server can't be reached, so the
	 * boot screen can show why. When someone is signed in, the nav's folders
	 * and the stats start loading in the background.
	 */
	async refresh(): Promise<void> {
		this.status = await api.status();
		if (this.status.user) {
			void this.reloadRootFolders();
			void this.refreshStats();
		}
	}

	/** Any 401 lands here: drop everything that belongs to the session and show Login. */
	signedOut(): void {
		if (this.status?.user) this.status = { ...this.status, user: null };
		this.stats = null;
		this.rootFolders = [];
		this.#rootSeq++;
		menu.close();
		toasts.dismiss();
		ui.reset();
		uploads.cancelAll();
		uploads.clear();
		// Setup may have been completed (or the mode changed) elsewhere.
		api.status().then(
			(s) => {
				if (!this.status?.user) this.status = s;
			},
			() => {}
		);
	}

	async reloadRootFolders(): Promise<void> {
		const seq = ++this.#rootSeq;
		try {
			const res = await api.list('');
			if (seq !== this.#rootSeq) return;
			this.rootFolders = (res.entries ?? [])
				.filter((e) => e.isDir)
				.sort((a, b) => compareNames(a.name, b.name));
		} catch (e) {
			// The nav keeps what it had; a 401 still signs out.
			if (seq === this.#rootSeq && isUnauthorized(e)) this.signedOut();
		}
	}

	/** Fetch stats now (after a rescan, an upload, a delete) and re-time the poll. */
	async refreshStats(): Promise<void> {
		if (!this.status?.user) return;
		try {
			this.stats = await api.stats();
		} catch (e) {
			if (isUnauthorized(e)) this.signedOut();
			// otherwise keep the last value
		}
		if (this.#pollers > 0) this.#schedule();
	}

	#schedule() {
		clearTimeout(this.#timer);
		// No stats yet reads as "Connecting": keep trying at the short interval.
		const soon = !this.stats || this.busy || this.mlState === 'loading';
		this.#timer = setTimeout(() => void this.refreshStats(), soon ? BUSY_MS : IDLE_MS);
	}

	/** Poll stats: every 4s while the index is busy, every 30s when idle. Returns stop. */
	startStatsPolling(): () => void {
		this.#pollers++;
		if (this.#pollers === 1) {
			if (this.status?.user) void this.refreshStats();
			else this.#schedule();
		}
		let stopped = false;
		return () => {
			if (stopped) return;
			stopped = true;
			if (--this.#pollers === 0) clearTimeout(this.#timer);
		};
	}
}

export const session = new Session();
