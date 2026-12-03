<script lang="ts">
	import { formatBytes, formatCount } from '#lib/format.ts';
	import { session } from '#lib/state/session.svelte.ts';

	// The foot of the left nav, above the account row: one line saying what the
	// index is doing (or, when it is idle, what the library holds) and a thin
	// disk meter. The account row under it carries the storage caption.
	// Polling is started by AppShell.

	const stats = $derived(session.stats);

	const counts = $derived.by(() => {
		if (!stats) return '';
		const files = `${formatCount(stats.files)} ${stats.files === 1 ? 'file' : 'files'}`;
		const folders = `${formatCount(stats.folders)} ${stats.folders === 1 ? 'folder' : 'folders'}`;
		return `${files} · ${folders}`;
	});

	const activity = $derived.by(() => {
		if (!stats) return 'Connecting';
		if (stats.scanning) return 'Scanning the library';
		if (stats.pendingThumbs > 0) return `Making previews · ${formatCount(stats.pendingThumbs)} left`;
		if (stats.pendingEmbeds > 0) return `Preparing photo search · ${formatCount(stats.pendingEmbeds)} left`;
		return '';
	});
	/** Storage in words. Shown here only when there is no account row to carry it. */
	const hasAccount = $derived(!!session.status?.user);

	// Share of the disk in use, 0 to 1. Null when the server can't tell.
	const used = $derived.by(() => {
		if (!stats || !(stats.diskTotal > 0)) return null;
		return Math.min(1, Math.max(0, (stats.diskTotal - stats.diskFree) / stats.diskTotal));
	});
	const percent = $derived(used === null ? 0 : Math.round(used * 100));
</script>

<div class="status">
	<!-- The slot is always there, so the lines don't shift when work starts. -->
	<div class="busy" aria-hidden="true">
		{#if session.busy}<span class="bar-indeterminate"></span>{/if}
	</div>

	<p class="line tabular">
		<span class="truncate">{activity || counts}</span>
		{#if session.readOnly}<span class="badge">Read-only</span>{/if}
	</p>

	{#if stats}
		{#if used !== null}
			<div
				class="meter"
				class:nearly-full={used > 0.9}
				role="meter"
				aria-label="Disk space used"
				aria-valuemin="0"
				aria-valuemax="100"
				aria-valuenow={percent}
				aria-valuetext="{percent}% used, {formatBytes(stats.diskFree)} free"
			>
				<span class="fill" style:width="{percent}%"></span>
			</div>
		{/if}
		{#if !hasAccount}
			<p class="tabular">
				{formatBytes(stats.bytes ?? 0)}{#if used !== null}&nbsp;· {formatBytes(stats.diskFree)} free{:else}&nbsp;in library{/if}
			</p>
		{/if}
	{/if}
</div>

<style>
	.status {
		flex: none;
		padding: 0 var(--s-3) var(--s-2);
		color: var(--text-3);
		font-size: var(--text-xs);
		line-height: var(--leading-xs);
	}

	/* Runs along the foot's hairline. */
	.busy {
		height: 2px;
		margin: -1px calc(-1 * var(--s-3) - var(--s-2)) calc(var(--s-2) - 1px);
	}

	.busy :global(.bar-indeterminate) {
		border-radius: 0;
	}

	.line {
		display: flex;
		align-items: center;
		gap: var(--s-2);
		min-height: 20px;
	}

	/* A 2px line, not a bar. */
	.meter {
		height: 2px;
		margin: var(--s-2) 0 0;
		overflow: hidden;
		border-radius: var(--r-sm);
		background: var(--surface-3);
	}

	.meter + p {
		margin-top: var(--s-1);
	}

	.fill {
		display: block;
		height: 100%;
		min-width: 2px;
		background: var(--accent);
	}

	.nearly-full .fill {
		background: var(--warn);
	}

	.badge {
		flex: none;
		margin-left: auto;
		padding: 1px var(--s-1);
		border: 1px solid var(--warn);
		border-radius: var(--r-sm);
		color: var(--warn);
		font-weight: 500;
	}

	@media (forced-colors: active) {
		.meter {
			height: 4px;
			border: 1px solid CanvasText;
		}

		.fill {
			background: Highlight;
		}
	}
</style>
