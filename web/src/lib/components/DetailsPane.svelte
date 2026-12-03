<script lang="ts">
	import { SvelteSet } from 'svelte/reactivity';
	import { thumbUrl } from '#lib/api.ts';
	import { extOf, familyNames, familyOf } from '#lib/files.ts';
	import { folderHref, formatBytes, formatCount, formatDate, nameOf, parentOf } from '#lib/format.ts';
	import { actions } from '#lib/state/actions.ts';
	import { listing } from '#lib/state/listing.svelte.ts';
	import { selection } from '#lib/state/selection.svelte.ts';
	import type { Entry } from '#lib/types.ts';
	import Icon from './Icon.svelte';
	import { tooltip } from './Tooltip.svelte';
	import TypeIcon from './TypeIcon.svelte';

	// What the details pane says about the selection: one file, one folder,
	// several items, or (nothing selected) the folder or results on screen.
	// AppShell decides where it is drawn: inline, as an overlay, or in a sheet.
	// It never offers Rename, Move or Delete; those live in the toolbar and menus.

	let {
		onClose,
		modal = false
	}: {
		onClose: () => void;
		/** Drawn inside a modal sheet: opening something closes the sheet first. */
		modal?: boolean;
	} = $props();

	const selected = $derived(selection.entries());
	const one = $derived(selected.length === 1 ? selected[0] : null);

	// Several items.
	const selectedFiles = $derived(selected.filter((e) => !e.isDir));
	const selectedBytes = $derived(selectedFiles.reduce((sum, e) => sum + e.size, 0));

	// Nothing selected: what is on screen, before any type filter.
	const hereFolders = $derived(listing.raw.filter((e) => e.isDir).length);
	const hereFiles = $derived(listing.raw.length - hereFolders);
	const hereBytes = $derived(listing.raw.reduce((sum, e) => sum + (e.isDir ? 0 : e.size), 0));
	const inFolder = $derived(!listing.isSearch && !listing.isRecent);
	const hereIcon = $derived(listing.isSearch ? 'search' : listing.isRecent ? 'clock' : listing.path ? 'folder' : 'library');

	const title = $derived(
		one
			? one.name
			: selected.length > 1
				? `${formatCount(selected.length)} items selected`
				: listing.isSearch
					? 'Search results'
					: listing.folderName
	);

	function typeOf(e: Entry): string {
		if (e.isDir) return 'Folder';
		const ext = extOf(e.name);
		return familyNames[familyOf(e)] + (ext ? ` (${ext.toUpperCase()})` : '');
	}

	// Thumbnails that failed, by URL: the URL is captured when the image is
	// drawn, so a late error can never be pinned on whatever is selected by then.
	const failed = new SvelteSet<string>();
	let loaded = $state('');
	const preview = $derived.by(() => {
		if (!one || one.isDir || !one.thumb) return null;
		const url = thumbUrl(one, 'lg');
		return failed.has(url) ? null : url;
	});

	function open(e: Entry) {
		if (modal) onClose();
		actions.open(e);
	}
</script>

{#snippet location(dir: string)}
	<div class="row">
		<dt>Location</dt>
		<dd><a class="link" href={folderHref(dir)} title={dir || 'Library'}>{dir ? nameOf(dir) : 'Library'}</a></dd>
	</div>
{/snippet}

<div class="pane">
	<header class="head">
		<span class="head-icon">
			{#if one}
				<TypeIcon entry={one} />
			{:else if selected.length > 1}
				<Icon name="check-circle" />
			{:else}
				<Icon name={hereIcon} />
			{/if}
		</span>
		<h2 class="title truncate" title={title}>{title}</h2>
		<button class="icon-btn icon-btn-sm" type="button" aria-label="Close details" use:tooltip={'Close details'} onclick={onClose}>
			<Icon name="x" />
		</button>
	</header>

	<div class="body">
		{#if one}
			<div class="well">
				{#if preview}
					{@const url = preview}
					{#key url}
						<img
							src={url}
							alt=""
							decoding="async"
							draggable="false"
							class:loaded={loaded === url}
							onload={() => (loaded = url)}
							onerror={() => failed.add(url)}
						/>
					{/key}
				{:else}
					<TypeIcon entry={one} size={56} />
				{/if}
			</div>

			<dl>
				<div class="row">
					<dt>Type</dt>
					<dd>{typeOf(one)}</dd>
				</div>
				{#if !one.isDir}
					<div class="row">
						<dt>Size</dt>
						<dd>{formatBytes(one.size)}</dd>
					</div>
				{/if}
				{#if formatDate(one.modTime)}
					<div class="row">
						<dt>Modified</dt>
						<dd>{formatDate(one.modTime)}</dd>
					</div>
				{/if}
				{@render location(parentOf(one.path))}
			</dl>

			<div class="actions">
				<button class="btn btn-tonal" type="button" onclick={() => open(one)}>Open</button>
				{#if !one.isDir}
					<button class="btn btn-text" type="button" onclick={() => actions.download([one])}>Download</button>
				{/if}
			</div>
		{:else if selected.length > 1}
			<dl>
				<div class="row">
					<dt>Files</dt>
					<dd>{formatCount(selectedFiles.length)}</dd>
				</div>
				<div class="row">
					<dt>Folders</dt>
					<dd>{formatCount(selected.length - selectedFiles.length)}</dd>
				</div>
				<div class="row">
					<dt>Total size of the selected files</dt>
					<dd>{formatBytes(selectedBytes)}</dd>
				</div>
			</dl>
		{:else}
			<dl>
				{#if !listing.isRecent}
					<div class="row">
						<dt>Folders</dt>
						<dd>{formatCount(hereFolders)}</dd>
					</div>
				{/if}
				<div class="row">
					<dt>Files</dt>
					<dd>{formatCount(hereFiles)}</dd>
				</div>
				<div class="row">
					<dt>Size of files here</dt>
					<dd>{formatBytes(hereBytes)}</dd>
				</div>
				{#if inFolder && listing.path}
					{@render location(parentOf(listing.path))}
				{/if}
			</dl>
		{/if}
	</div>
</div>

<style>
	/* The content of the details column. The frame draws the column itself
	   (docked, hairline on its left) or the sheet; nothing here is a card. */
	.pane {
		display: flex;
		flex-direction: column;
		width: 100%;
		height: 100%;
		min-height: 0;
	}

	/* Same height and hairline as the content toolbar beside it. */
	.head {
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--s-2);
		height: var(--toolbar-h);
		padding: 0 var(--s-2) 0 var(--s-4);
		border-bottom: 1px solid var(--border);
	}

	.head-icon {
		display: inline-flex;
		flex: none;
		color: var(--text-2);
	}

	.title {
		flex: 1;
		color: var(--text);
		font-size: var(--text-md);
		line-height: var(--leading-md);
		font-weight: 600;
		text-wrap: nowrap;
	}

	.body {
		flex: 1;
		min-height: 0;
		padding: var(--s-4) var(--s-4) max(var(--s-4), env(safe-area-inset-bottom));
		overflow-y: auto;
		overscroll-behavior: contain;
	}

	.well {
		display: grid;
		place-items: center;
		aspect-ratio: 4 / 3;
		margin-bottom: var(--s-4);
		overflow: hidden;
		border: 1px solid var(--border);
		border-radius: var(--r-md);
		background: var(--bg);
	}

	.well img {
		width: 100%;
		height: 100%;
		object-fit: contain;
		opacity: 0;
		transition: opacity var(--dur-fade) var(--ease-out);
	}

	.well img.loaded {
		opacity: 1;
	}

	/* A property table: label on the left, value on the right, hairlines between. */
	.row {
		display: grid;
		grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
		gap: var(--s-3);
		padding: var(--s-2) 0;
		border-bottom: 1px solid var(--border);
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
	}

	.row:last-child {
		border-bottom: 0;
	}

	dt {
		color: var(--text-3);
	}

	dd {
		color: var(--text);
		overflow-wrap: anywhere;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--s-2);
		margin-top: var(--s-4);
	}

	@media (forced-colors: active) {
		.well {
			border-color: CanvasText;
		}
	}
</style>
