<script lang="ts">
	import { listing } from '#lib/state/listing.svelte.ts';
	import { uploads, type UploadItem } from '#lib/state/uploads.svelte.ts';
	import type { Entry } from '#lib/types.ts';
	import Icon from './Icon.svelte';
	import ProgressRing from './ProgressRing.svelte';
	import TypeIcon from './TypeIcon.svelte';

	// One file in the upload panel (spec 6.4): icon, name, and a status that is
	// a ring, a cancel button, a tick or an alert. Failures add a second line
	// with the reason and what can be done about it.

	let { item }: { item: UploadItem } = $props();

	const waiting = $derived(item.state === 'queued' || item.state === 'uploading');
	const problem = $derived(item.state === 'error' || item.state === 'conflict' || item.state === 'cancelled');
	const fullName = $derived(item.rel ? `${item.rel}/${item.name}` : item.name);

	// Enough of an entry for the type icon, until the server returns the real one.
	const iconEntry = $derived<Entry>(
		item.entry ?? {
			name: item.name,
			path: item.name,
			isDir: false,
			size: item.size,
			modTime: '',
			kind: item.kind ?? 'other'
		}
	);

	function reveal() {
		const entry = item.entry;
		if (entry) void listing.reveal(entry.path);
	}
</script>

{#snippet label()}
	{#if item.rel}<span class="path">{item.rel}/</span>{/if}<span class="name">{item.name}</span>
{/snippet}

<li class="row" data-state={item.state}>
	<span class="type"><TypeIcon entry={iconEntry} /></span>

	{#if item.state === 'done' && item.entry}
		<button class="label go" type="button" title={fullName} onclick={reveal}>
			{@render label()}
			<span class="visually-hidden">, uploaded. Show in folder</span>
		</button>
	{:else}
		<span class="label" title={fullName}>{@render label()}</span>
	{/if}

	<span class="status">
		{#if waiting}
			<span class="progress">
				{#if item.state === 'uploading'}
					<ProgressRing value={item.size > 0 ? item.sent / item.size : 0} label="Uploading {item.name}" />
				{:else}
					<svg class="idle" width="20" height="20" viewBox="0 0 20 20" role="img" aria-label="Waiting to upload">
						<circle cx="10" cy="10" r="8.75" />
					</svg>
				{/if}
			</span>
			<button class="cancel" type="button" aria-label="Cancel upload of {item.name}" onclick={() => uploads.cancel(item.id)}>
				<span class="x-fine"><Icon name="x" size={20} /></span>
				<span class="x-touch"><Icon name="x" size={10} /></span>
			</button>
		{:else if item.state === 'done'}
			<span class="mark ok"><Icon name="check-circle" /></span>
		{:else if item.state === 'conflict'}
			<span class="mark warn"><Icon name="alert" /></span>
		{:else if item.state === 'error'}
			<span class="mark bad"><Icon name="alert" /></span>
		{:else}
			<span class="mark off"><Icon name="x" /></span>
		{/if}
	</span>

	{#if problem}
		<div class="more">
			<span class="message">{item.message}</span>
			<span class="actions">
				{#if item.state === 'conflict'}
					{#if !item.folderClash}
						<button class="btn btn-text btn-sm" type="button" onclick={() => uploads.retry(item.id, { overwrite: true })}>
							Replace<span class="visually-hidden"> {item.name}</span>
						</button>
					{/if}
					<button class="btn btn-text btn-sm" type="button" onclick={() => uploads.retry(item.id, { keepBoth: true })}>
						Keep both<span class="visually-hidden"> copies of {item.name}</span>
					</button>
				{:else if item.retryable}
					<button class="btn btn-text btn-sm" type="button" onclick={() => uploads.retry(item.id)}>
						Retry<span class="visually-hidden"> {item.name}</span>
					</button>
				{/if}
			</span>
		</div>
	{/if}
</li>

<style>
	.row {
		position: relative;
		display: grid;
		grid-template-columns: 20px minmax(0, 1fr) 32px;
		align-items: center;
		column-gap: var(--s-3);
		min-height: 48px;
		padding: 0 var(--s-2) 0 var(--s-4);
	}

	.type {
		display: inline-flex;
	}

	.label {
		display: flex;
		min-width: 0;
		height: 48px;
		align-items: center;
		color: var(--text);
		font-size: var(--text-md);
		line-height: var(--leading-md);
		text-align: start;
		white-space: nowrap;
	}

	/* The folder part gives way first, so the file's own name stays readable. */
	.path {
		flex: 0 1000 auto;
		min-width: 0;
		overflow: hidden;
		color: var(--text-3);
		text-overflow: ellipsis;
	}

	.name {
		flex: 0 1 auto;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	/* A finished row is one target: the whole row shows the file in its folder. */
	.go::after {
		content: '';
		position: absolute;
		inset: 0;
	}

	.go:focus-visible {
		outline: none;
	}

	.go:focus-visible::after {
		outline: 2px solid var(--focus);
		outline-offset: -2px;
		border-radius: var(--r-sm);
	}

	.status {
		position: relative;
		display: grid;
		place-items: center;
		width: 32px;
		height: 32px;
	}

	.progress,
	.mark {
		display: grid;
		place-items: center;
	}

	.idle circle {
		fill: none;
		stroke: var(--border-strong);
		stroke-width: 1.5;
	}

	.ok {
		color: var(--ok);
	}

	.warn {
		color: var(--warn);
	}

	.bad {
		color: var(--danger);
	}

	.off {
		color: var(--text-3);
	}

	.cancel {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		border-radius: var(--r-full);
		color: var(--text-2);
		opacity: 0;
	}

	.x-fine,
	.x-touch {
		display: grid;
		place-items: center;
	}

	.x-touch {
		display: none;
	}

	.cancel:focus-visible {
		opacity: 1;
		background: var(--surface);
	}

	@media (hover: hover) and (pointer: fine) {
		.row:hover .cancel {
			opacity: 1;
			background: var(--surface-2);
		}

		.row:hover .progress {
			visibility: hidden;
		}

		.go {
			cursor: pointer;
		}

		.row[data-state='done']:hover {
			background: var(--surface-2);
		}
	}

	/* No hover to reveal it: the cancel mark sits inside the ring, always there. */
	@media (hover: none), (pointer: coarse) {
		.cancel {
			opacity: 1;
		}

		.x-fine {
			display: none;
		}

		.x-touch {
			display: grid;
		}

		/* A 44px target around the 32px box. */
		.cancel::before {
			content: '';
			position: absolute;
			inset: -6px;
		}
	}

	.more {
		display: flex;
		grid-column: 2 / -1;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		column-gap: var(--s-2);
		min-height: 16px;
		margin-top: calc(-1 * var(--s-2));
		padding-bottom: var(--s-2);
	}

	.message {
		font-size: var(--text-xs);
		line-height: var(--leading-xs);
	}

	.row[data-state='error'] .message {
		color: var(--danger);
	}

	.row[data-state='conflict'] .message {
		color: var(--warn);
	}

	.row[data-state='cancelled'] .message {
		color: var(--text-3);
	}

	.actions {
		display: flex;
		margin-inline-start: auto;
		/* Sits above a finished row's full-row target if the state flips mid-click. */
		position: relative;
	}

	@media (forced-colors: active) {
		.cancel:focus-visible,
		.row:hover .cancel {
			background: Canvas;
		}
	}
</style>
