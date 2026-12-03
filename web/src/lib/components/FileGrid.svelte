<script lang="ts">
	import { untrack } from 'svelte';
	import { handleCollectionKeydown, limitFor, nearEnd, PAGE_SIZE } from '#lib/collection.ts';
	import { selection } from '#lib/state/selection.svelte.ts';
	import { ui } from '#lib/state/ui.svelte.ts';
	import type { Entry } from '#lib/types.ts';
	import FileCard from './FileCard.svelte';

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

	// Folders and files share one CSS grid, so Up and Down are plain column
	// arithmetic over the whole order. `handleCollectionKeydown` reads the
	// column count from the `data-grid="files"` element; `folderCount: 0` tells
	// it there is no separate folder section to step across.
	function onkeydown(e: KeyboardEvent) {
		if (root) handleCollectionKeydown(e, { root, view: 'grid', folderCount: 0 });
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
	<div class="tiles" role="presentation" data-grid="files">
		{#each shownFolders as entry, i (entry.path)}
			<FileCard
				{entry}
				{showLocation}
				selected={selection.has(entry.path)}
				cursor={tabStop === entry.path}
				pos={i + 1}
				setsize={total}
			/>
		{/each}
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
	{#if limit < total}
		<div class="sentinel" use:nearEnd={more}></div>
	{/if}
</div>

<style>
	/* The tiles carry 4px of padding of their own, so the thumbnails line up
	   20px from the edge and sit 16px apart. */
	.grid {
		padding: var(--s-2) var(--s-4) 0;
		outline: none;
	}

	.tiles {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(168px, 1fr));
		gap: var(--s-2);
	}

	.sentinel {
		height: 1px;
	}

	@media (max-width: 767px) {
		.grid {
			padding: var(--s-1) var(--s-2) 0;
		}

		.tiles {
			grid-template-columns: repeat(auto-fill, minmax(144px, 1fr));
			gap: var(--s-1);
		}
	}
</style>
