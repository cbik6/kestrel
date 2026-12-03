<script lang="ts">
	import { untrack } from 'svelte';
	import { handleCollectionKeydown, limitFor, nearEnd, PAGE_SIZE } from '#lib/collection.ts';
	import { selection } from '#lib/state/selection.svelte.ts';
	import { ui } from '#lib/state/ui.svelte.ts';
	import type { Entry } from '#lib/types.ts';
	import FileCard from './FileCard.svelte';
	import FolderChip from './FolderChip.svelte';

	let {
		folders,
		files,
		showLocation = false,
		label = 'Files'
	}: {
		folders: Entry[];
		files: Entry[];
		showLocation?: boolean;
		/** Accessible name of the listbox: the folder, or the results title. */
		label?: string;
	} = $props();

	let root = $state<HTMLElement>();
	// Rendered so far. Selection, counts and the keyboard work on the full arrays.
	let limit = $state(PAGE_SIZE);

	const total = $derived(folders.length + files.length);
	const shownFolders = $derived(folders.length > limit ? folders.slice(0, limit) : folders);
	const shownFiles = $derived.by(() => {
		const room = Math.max(0, limit - folders.length);
		return files.length > room ? files.slice(0, room) : files;
	});
	// One tab stop: the cursor, or the first item when there is none.
	const tabStop = $derived(selection.cursor ?? (folders[0] ?? files[0])?.path ?? null);

	// Moving the cursor past the rendered end renders up to it first.
	$effect(() => {
		void ui.focusTick;
		const cursor = selection.cursor;
		if (cursor === null) return;
		const i = selection.indexOf(cursor);
		untrack(() => {
			if (i >= limit) limit = limitFor(i);
		});
	});

	const more = () => {
		if (limit < total) limit += PAGE_SIZE;
	};

	function onkeydown(e: KeyboardEvent) {
		if (root) handleCollectionKeydown(e, { root, view: 'grid', folderCount: folders.length });
	}
</script>

<div
	bind:this={root}
	class="grid"
	role="listbox"
	aria-multiselectable="true"
	aria-label={label}
	tabindex="-1"
	{onkeydown}
>
	{#if shownFolders.length}
		<h2 id="h-folders">Folders</h2>
		<div class="folders" role="group" aria-labelledby="h-folders" data-grid="folders">
			{#each shownFolders as entry, i (entry.path)}
				<FolderChip
					{entry}
					selected={selection.has(entry.path)}
					cursor={tabStop === entry.path}
					pos={i + 1}
					setsize={total}
				/>
			{/each}
		</div>
	{/if}
	{#if shownFiles.length}
		<h2 id="h-files">Files</h2>
		<div class="files" role="group" aria-labelledby="h-files" data-grid="files">
			{#each shownFiles as entry, i (entry.path)}
				<FileCard
					{entry}
					{showLocation}
					selected={selection.has(entry.path)}
					cursor={tabStop === entry.path}
					pos={folders.length + i + 1}
					setsize={total}
				/>
			{/each}
		</div>
	{/if}
	{#if limit < total}
		<div class="sentinel" use:nearEnd={more}></div>
	{/if}
</div>

<style>
	.grid {
		padding: 0 var(--s-5);
		outline: none;
	}

	h2 {
		display: flex;
		align-items: center;
		height: 40px;
		color: var(--text-2);
		font-size: var(--text-md);
		line-height: var(--leading-md);
		font-weight: 500;
		user-select: none;
	}

	/* More room above a heading than below it. */
	.folders + h2 {
		margin-top: var(--s-2);
	}

	.folders,
	.files {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
		gap: var(--s-3);
	}

	.files {
		gap: var(--s-4);
	}

	.sentinel {
		height: 1px;
	}

	@media (min-width: 768px) and (max-width: 1023px) {
		.folders,
		.files {
			grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
		}
	}

	@media (max-width: 767px) {
		.grid {
			padding: 0 var(--s-3);
		}

		.folders,
		.files {
			grid-template-columns: repeat(2, minmax(0, 1fr));
			gap: var(--s-2);
		}
	}
</style>
