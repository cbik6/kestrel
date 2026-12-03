<script lang="ts">
	import { folderHref, formatCount } from '#lib/format.ts';
	import type { AuthStatus, Entry, Stats } from '#lib/types.ts';
	import Icon from './Icon.svelte';

	let {
		path,
		folders,
		stats,
		status,
		onRescan,
		onSignOut
	}: {
		path: string;
		folders: Entry[];
		stats: Stats | null;
		status: AuthStatus;
		onRescan: () => void;
		onSignOut: () => void;
	} = $props();

	const top = $derived(path.split('/')[0] ?? '');
	const busy = $derived(
		!!stats && (stats.scanning || stats.pendingThumbs > 0 || stats.pendingEmbeds > 0)
	);
	const activity = $derived.by(() => {
		if (!stats) return 'Connecting';
		if (stats.scanning) return 'Scanning the library';
		if (stats.pendingThumbs > 0) return `Making previews · ${formatCount(stats.pendingThumbs)} left`;
		if (status.mlEnabled && stats.mlAvailable && stats.pendingEmbeds > 0)
			return `Preparing photo search · ${formatCount(stats.pendingEmbeds)} left`;
		return 'Up to date';
	});
</script>

<nav class="rail" aria-label="Library">
	<a class="brand" href="/">
		<i class="dot" aria-hidden="true"></i>Kestrel
	</a>

	<a class="place" class:on={!path} aria-current={!path ? 'page' : undefined} href="/">
		<Icon name="library" size={17} /> Library
	</a>

	{#if folders.length}
		<h2 class="label">Folders</h2>
		<ul>
			{#each folders as f (f.path)}
				<li>
					<a
						class="place"
						class:on={top === f.path}
						aria-current={path === f.path ? 'page' : undefined}
						href={folderHref(f.path)}
					>
						<Icon name="folder" size={17} /><span>{f.name}</span>
					</a>
				</li>
			{/each}
		</ul>
	{/if}

	<div class="readout" role="status">
		<p class="activity"><i class="led" class:busy aria-hidden="true"></i>{activity}</p>
		{#if stats}
			<dl>
				<dt>Files</dt>
				<dd>{formatCount(stats.files)}</dd>
				<dt>Folders</dt>
				<dd>{formatCount(stats.folders)}</dd>
			</dl>
		{/if}
	</div>

	<div class="account">
		<span class="user" title="Signed in as {status.user?.username}">{status.user?.username}</span>
		{#if status.user?.isAdmin}
			<button class="key icon quiet" title="Rescan library" aria-label="Rescan library" onclick={onRescan}>
				<Icon name="refresh" size={17} />
			</button>
		{/if}
		<button class="key icon quiet" title="Sign out" aria-label="Sign out" onclick={onSignOut}>
			<Icon name="logout" size={17} />
		</button>
	</div>
</nav>

<style>
	.rail {
		display: flex;
		flex-direction: column;
		gap: 0.15rem;
		height: 100%;
		padding: 1.15rem 0.75rem 0.75rem;
		overflow-y: auto;
	}

	.brand {
		display: flex;
		align-items: center;
		gap: 0.55rem;
		padding: 0 0.5rem 1.4rem;
		font-size: 1.05rem;
		font-weight: 700;
		letter-spacing: -0.01em;
	}

	.dot {
		width: 0.7rem;
		height: 0.7rem;
		border-radius: 50%;
		background: var(--signal);
	}

	.label {
		padding: 1.25rem 0.5rem 0.4rem;
	}

	ul {
		display: grid;
		gap: 0.15rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.place {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		min-height: 2.15rem;
		padding: 0.3rem 0.5rem;
		border-radius: var(--radius);
		color: var(--ink-2);
		font-weight: 500;
	}

	.place span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.place.on {
		background: var(--panel);
		box-shadow: inset 0 -1px 0 var(--rule);
		color: var(--ink);
	}

	@media (hover: hover) and (pointer: fine) {
		.place:not(.on):hover {
			color: var(--ink);
		}
	}

	.readout {
		margin-top: auto;
		padding: 0.85rem 0.6rem 0.75rem;
		border-top: 1px solid var(--rule);
		font-size: 0.82rem;
	}

	.activity {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		margin-bottom: 0.55rem;
		color: var(--ink-2);
	}

	/* The power light: steady green when idle, amber and breathing while working. */
	.led {
		flex: none;
		width: 0.5rem;
		height: 0.5rem;
		border-radius: 50%;
		background: var(--ok);
		box-shadow: 0 0 0 2px color-mix(in srgb, var(--ok) 20%, transparent);
	}

	.led.busy {
		background: #e0a21b;
		box-shadow: 0 0 0 2px rgb(224 162 27 / 0.22);
		animation: breathe 1.6s ease-in-out infinite;
	}

	@keyframes breathe {
		50% {
			opacity: 0.35;
		}
	}

	dl {
		display: grid;
		grid-template-columns: 1fr auto;
		gap: 0.2rem 0.75rem;
	}

	dt {
		color: var(--ink-3);
	}

	dd {
		text-align: right;
	}

	.account {
		display: flex;
		align-items: center;
		gap: 0.15rem;
		padding: 0.5rem 0 0 0.6rem;
		border-top: 1px solid var(--rule);
	}

	.user {
		flex: 1;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--ink-2);
		font-weight: 500;
	}
</style>
