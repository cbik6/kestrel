<script lang="ts">
	import { SvelteSet } from 'svelte/reactivity';
	import { rawUrl, thumbUrl } from '#lib/api.ts';
	import { folderHref, formatBytes, formatDate, parentOf } from '#lib/format.ts';
	import type { Entry } from '#lib/types.ts';
	import Icon from './Icon.svelte';

	let {
		entries,
		view,
		readOnly,
		showLocation = false,
		onOpen,
		onRename,
		onDelete
	}: {
		entries: Entry[];
		view: 'grid' | 'list';
		readOnly: boolean;
		showLocation?: boolean;
		onOpen: (e: Entry) => void;
		onRename: (e: Entry) => void;
		onDelete: (e: Entry) => void;
	} = $props();

	// Thumbnails that failed to load fall back to the file-type icon.
	const broken = new SvelteSet<string>();

	const hasThumb = (e: Entry) =>
		(e.kind === 'image' || e.kind === 'video') && !broken.has(e.path);
</script>

{#snippet preview(e: Entry, iconSize: number)}
	{#if hasThumb(e)}
		<img
			src={thumbUrl(e)}
			alt=""
			loading="lazy"
			decoding="async"
			onerror={() => broken.add(e.path)}
		/>
		{#if e.kind === 'video'}<span class="badge"><Icon name="video" size={14} /></span>{/if}
	{:else}
		<span class="kind kind-{e.kind}"><Icon name={e.kind} size={iconSize} /></span>
	{/if}
{/snippet}

{#snippet label(e: Entry)}
	<span class="name" title={e.name}>{e.name}</span>
	{#if showLocation}
		<span class="location">{parentOf(e.path) || 'Home'}</span>
	{/if}
{/snippet}

{#snippet actions(e: Entry)}
	<div class="actions">
		{#if !e.isDir}
			<a class="icon-btn" href={rawUrl(e, true)} title="Download" aria-label="Download {e.name}">
				<Icon name="download" size={16} />
			</a>
		{/if}
		{#if !readOnly}
			<button class="icon-btn" title="Rename" aria-label="Rename {e.name}" onclick={() => onRename(e)}>
				<Icon name="pencil" size={16} />
			</button>
			<button
				class="icon-btn danger"
				title="Delete"
				aria-label="Delete {e.name}"
				onclick={() => onDelete(e)}
			>
				<Icon name="trash" size={16} />
			</button>
		{/if}
	</div>
{/snippet}

{#if view === 'grid'}
	<ul class="grid">
		{#each entries as e (e.path)}
			<li class="tile">
				{#if e.isDir}
					<a class="hit" href={folderHref(e.path)}>
						<span class="thumb">{@render preview(e, 44)}</span>
						<span class="meta">{@render label(e)}</span>
					</a>
				{:else}
					<button class="hit" onclick={() => onOpen(e)}>
						<span class="thumb">{@render preview(e, 44)}</span>
						<span class="meta">{@render label(e)}</span>
					</button>
				{/if}
				{@render actions(e)}
			</li>
		{/each}
	</ul>
{:else}
	<ul class="list">
		{#each entries as e (e.path)}
			<li class="row">
				{#if e.isDir}
					<a class="hit" href={folderHref(e.path)}>
						<span class="thumb">{@render preview(e, 20)}</span>
						<span class="meta">{@render label(e)}</span>
						<span class="size muted"></span>
						<span class="date muted">{formatDate(e.modTime)}</span>
					</a>
				{:else}
					<button class="hit" onclick={() => onOpen(e)}>
						<span class="thumb">{@render preview(e, 20)}</span>
						<span class="meta">{@render label(e)}</span>
						<span class="size muted">{formatBytes(e.size)}</span>
						<span class="date muted">{formatDate(e.modTime)}</span>
					</button>
				{/if}
				{@render actions(e)}
			</li>
		{/each}
	</ul>
{/if}

<style>
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.hit {
		display: flex;
		width: 100%;
		padding: 0;
		border: 0;
		background: none;
		text-align: left;
	}

	.thumb {
		position: relative;
		display: grid;
		place-items: center;
		overflow: hidden;
		background: var(--tile);
	}

	.thumb img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}

	.badge {
		position: absolute;
		right: 6px;
		bottom: 6px;
		display: grid;
		place-items: center;
		width: 22px;
		height: 22px;
		border-radius: 6px;
		background: rgb(0 0 0 / 0.6);
		color: #fff;
	}

	.kind {
		color: var(--faint);
	}
	.kind-folder {
		color: var(--accent);
	}

	.meta {
		display: grid;
		min-width: 0;
	}

	.name {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.location {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.8rem;
		color: var(--faint);
	}

	.actions {
		display: flex;
		gap: 2px;
	}

	/* Grid */
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
		gap: 14px;
	}

	.tile {
		position: relative;
		/* Lets the browser skip layout and paint for off-screen tiles in
		   folders with thousands of files. */
		content-visibility: auto;
		contain-intrinsic-size: auto 190px;
	}

	.tile .hit {
		flex-direction: column;
		gap: 0.45rem;
	}

	.tile .thumb {
		aspect-ratio: 1;
		width: 100%;
		border-radius: var(--radius);
		transition: filter 120ms ease;
	}

	.tile .hit:hover .thumb {
		filter: brightness(1.12);
	}

	.tile .meta {
		padding: 0 2px;
		font-size: 0.875rem;
	}

	.tile .actions {
		position: absolute;
		top: 6px;
		right: 6px;
		padding: 2px;
		border-radius: 9px;
		background: var(--panel);
		box-shadow: var(--shadow);
		opacity: 0;
		transition: opacity 120ms ease;
	}

	.tile:hover .actions,
	.tile:focus-within .actions {
		opacity: 1;
	}

	@media (hover: none) {
		.tile .actions {
			display: none;
		}
	}

	/* List */
	.row {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		padding: 0 0.5rem;
		border-bottom: 1px solid var(--border);
		content-visibility: auto;
		contain-intrinsic-size: auto 49px;
	}

	.row:hover {
		background: var(--panel);
	}

	.row .hit {
		flex: 1;
		align-items: center;
		gap: 0.75rem;
		min-width: 0;
		padding: 0.5rem 0;
	}

	.row .thumb {
		flex: none;
		width: 32px;
		height: 32px;
		border-radius: 6px;
	}

	.row .badge {
		display: none;
	}

	.row .meta {
		flex: 1;
	}

	.row .size {
		width: 6rem;
		text-align: right;
		font-variant-numeric: tabular-nums;
	}

	.row .date {
		width: 11rem;
		text-align: right;
	}

	@media (max-width: 640px) {
		.row .date {
			display: none;
		}
	}
</style>
