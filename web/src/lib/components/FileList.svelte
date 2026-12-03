<script lang="ts">
	import { untrack } from 'svelte';
	import {
		handleCollectionKeydown,
		item,
		limitFor,
		locationOf,
		nearEnd,
		openKebab,
		PAGE_SIZE
	} from '#lib/collection.ts';
	import { folderHref, formatBytes, formatDate, formatDay, parentOf } from '#lib/format.ts';
	import { dragSource, dropTarget, itemDrag } from '#lib/state/dnd.ts';
	import { prefs } from '#lib/state/prefs.svelte.ts';
	import { selection } from '#lib/state/selection.svelte.ts';
	import { ui } from '#lib/state/ui.svelte.ts';
	import type { Entry, SortKey } from '#lib/types.ts';
	import Icon from './Icon.svelte';
	import TypeIcon from './TypeIcon.svelte';

	let {
		entries,
		showLocation = false,
		label = 'Files'
	}: {
		/** Folders first, then files: the visible order. */
		entries: Entry[];
		showLocation?: boolean;
		/** Accessible name of the grid: the folder, or the results title. */
		label?: string;
	} = $props();

	let root = $state<HTMLElement>();
	// Rendered so far. Selection, counts and the keyboard work on the full array.
	let limit = $state(PAGE_SIZE);

	const total = $derived(entries.length);
	const shown = $derived(total > limit ? entries.slice(0, limit) : entries);
	const tabStop = $derived(selection.cursor ?? entries[0]?.path ?? null);
	const sort = $derived(prefs.sort);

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

	const columns: { key: SortKey; label: string; cls: string }[] = [
		{ key: 'name', label: 'Name', cls: 'c-name' },
		{ key: 'modified', label: 'Modified', cls: 'c-modified' },
		{ key: 'size', label: 'Size', cls: 'c-size' }
	];

	function sortBy(key: SortKey) {
		// The same header flips the direction; a new one starts A to Z, or newest / largest first.
		if (sort.key === key) prefs.sort = { key, desc: !sort.desc };
		else prefs.sort = { key, desc: key !== 'name' };
	}

	const ariaSort = (key: SortKey) => (sort.key !== key ? undefined : sort.desc ? 'descending' : 'ascending');

	function onkeydown(e: KeyboardEvent) {
		if (root) handleCollectionKeydown(e, { root, view: 'list', folderCount: 0 });
	}
</script>

{#snippet header(col: (typeof columns)[number])}
	<div class="cell {col.cls}" role="columnheader" aria-sort={ariaSort(col.key)}>
		<button type="button" class="sort" onclick={() => sortBy(col.key)}>
			{col.label}
			{#if sort.key === col.key}<Icon name={sort.desc ? 'arrow-down' : 'arrow-up'} size={14} />{/if}
		</button>
	</div>
{/snippet}

<div class="wrap">
	<div
		bind:this={root}
		class="list"
		class:with-location={showLocation}
		role="grid"
		aria-multiselectable="true"
		aria-rowcount={total + 1}
		aria-label={label}
		tabindex="-1"
		{onkeydown}
	>
		<div class="row head" role="row" aria-rowindex="1">
			{@render header(columns[0])}
			{#if showLocation}<div class="cell c-where" role="columnheader">Location</div>{/if}
			{@render header(columns[1])}
			{@render header(columns[2])}
			<div class="cell c-actions" role="columnheader"><span class="visually-hidden">Actions</span></div>
		</div>
		{#each shown as entry, i (entry.path)}
			{@const selected = selection.has(entry.path)}
			{@const where = locationOf(entry)}
			{@const size = entry.isDir ? '—' : formatBytes(entry.size)}
			<div
				class="row item"
				class:selected
				class:dragging={itemDrag.paths.includes(entry.path)}
				role="row"
				aria-selected={selected}
				aria-rowindex={i + 2}
				tabindex={tabStop === entry.path ? 0 : -1}
				data-item-path={entry.path}
				use:item={entry}
				use:dragSource={{ entry }}
				use:dropTarget={{ dir: entry.path, disabled: !entry.isDir }}
			>
				<div class="cell c-name" role="gridcell">
					<span class="lead">
						{#if selected}<Icon name="check-circle" size={18} />{:else}<TypeIcon {entry} size={18} />{/if}
					</span>
					<span class="text">
						<span class="name truncate" title={entry.name}>{entry.name}</span>
						<span class="sub truncate">
							{#if showLocation}<span class="sub-where">{where}</span>{/if}
							<span class="sub-meta tabular">
								{formatDay(entry.modTime)}{#if !entry.isDir}{' · '}{size}{/if}
							</span>
						</span>
					</span>
				</div>
				{#if showLocation}
					<div class="cell c-where" role="gridcell">
						<a class="where truncate" href={folderHref(parentOf(entry.path))} tabindex="-1" title={where}>{where}</a>
					</div>
				{/if}
				<div class="cell c-modified tabular" role="gridcell" title={formatDate(entry.modTime)}>
					{formatDay(entry.modTime)}
				</div>
				<div class="cell c-size tabular" role="gridcell">{size}</div>
				<div class="cell c-actions" role="gridcell">
					<button
						type="button"
						class="icon-btn icon-btn-sm kebab"
						tabindex="-1"
						aria-label="More actions for {entry.name}"
						onclick={(e) => openKebab(entry, e.currentTarget)}
					>
						<Icon name="more-vertical" />
					</button>
				</div>
			</div>
		{/each}
		{#if limit < total}
			<div class="sentinel" use:nearEnd={more}></div>
		{/if}
	</div>
</div>

<style>
	/* Rows run the full width of the panel; the cells carry the inset. */
	.wrap {
		container-type: inline-size;
	}

	.list {
		--cols: minmax(240px, 1fr) 152px 96px 48px;
		--head-h: 32px;
		/* 36px for one line of text; taller wherever a second line shows. */
		--row-h: 36px;
		outline: none;
	}

	.row {
		display: grid;
		grid-template-columns: var(--cols);
		align-items: center;
		min-width: 0;
	}

	.cell {
		min-width: 0;
		color: var(--text-2);
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
	}

	.c-where {
		display: none;
		padding-right: var(--s-4);
	}

	.c-size {
		padding-right: var(--s-2);
		text-align: right;
	}

	.c-actions {
		display: grid;
		place-items: center;
	}

	/* Header */

	.head {
		position: sticky;
		top: 0;
		z-index: 1;
		height: var(--head-h);
		border-bottom: 1px solid var(--border);
		background: var(--surface);
		user-select: none;
	}

	.head .cell {
		color: var(--text-3);
		font-weight: 500;
		font-size: var(--text-xs);
		line-height: var(--leading-xs);
	}

	.head .c-name {
		padding-left: var(--s-3);
	}

	.sort {
		position: relative;
		display: inline-flex;
		align-items: center;
		gap: var(--s-1);
		height: 24px;
		padding: 0 var(--s-2);
		border-radius: var(--r-sm);
		color: inherit;
		font-weight: 500;
	}

	/* The header text lines up with the cell text under it. */
	.head .c-modified .sort {
		margin-left: calc(-1 * var(--s-2));
	}

	.head .c-size {
		padding-right: 0;
	}

	[aria-sort] .sort {
		color: var(--text);
	}

	/* Rows */

	.item {
		height: var(--row-h);
		border-bottom: 1px solid var(--border);
		color: var(--text);
		cursor: default;
		user-select: none;
		-webkit-touch-callout: none;
		touch-action: manipulation;
		scroll-margin-top: var(--head-h);
		content-visibility: auto;
		contain-intrinsic-block-size: auto var(--row-h);
	}

	.item:focus-visible {
		outline-offset: -2px;
	}

	.item .c-name {
		display: flex;
		align-items: center;
		gap: var(--s-3);
		padding: 0 var(--s-4) 0 var(--s-5);
		color: inherit;
		font-size: var(--text-md);
		line-height: var(--leading-md);
	}

	.lead {
		display: inline-flex;
		flex: none;
	}

	.text {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}

	.sub {
		display: none;
		color: var(--text-3);
		font-size: var(--text-xs);
		line-height: var(--leading-xs);
	}

	.sub-meta {
		display: none;
	}

	.where {
		display: block;
		border-radius: var(--r-sm);
	}

	/* Neighbouring selected rows join into one block. */
	.selected {
		border-bottom-color: transparent;
		background: var(--accent-container);
		color: var(--on-accent-container);
	}

	.selected .cell,
	.selected .sub,
	.selected .kebab {
		color: var(--on-accent-container);
	}

	.selected .lead {
		color: var(--accent);
	}

	.item:global([data-drop='true']) {
		border-bottom-color: transparent;
		background: var(--accent-container);
		color: var(--on-accent-container);
		outline: 2px solid var(--accent);
		outline-offset: -2px;
	}

	.item:global([data-drop='true']) .cell {
		color: var(--on-accent-container);
	}

	.dragging {
		opacity: 0.4;
	}

	.sentinel {
		height: 1px;
	}

	/* With a Location column, when the panel is wide enough for it;
	   otherwise the location sits under the name. */
	@media (min-width: 1024px) {
		@container (min-width: 820px) {
			.with-location {
				--cols: minmax(240px, 1fr) 220px 152px 96px 48px;
			}

			.with-location .c-where {
				display: block;
			}
		}

		@container (max-width: 819.98px) {
			.with-location {
				--row-h: 48px;
			}

			.with-location .sub {
				display: block;
			}
		}
	}

	@media (hover: hover) and (pointer: fine) {
		.item:hover:not(.selected) {
			background: var(--surface-2);
			transition: background-color var(--dur-hover) var(--ease-out);
		}

		.selected:hover {
			background: var(--accent-container-hover);
		}

		.sort:hover {
			background: var(--surface-2);
			color: var(--text);
		}

		.where:hover {
			color: var(--text);
			text-decoration: underline;
			text-underline-offset: 3px;
		}

		.selected .where:hover {
			color: var(--on-accent-container);
		}

		.kebab {
			opacity: 0;
		}

		.item:hover .kebab,
		.item:focus-within .kebab,
		.selected .kebab {
			opacity: 1;
		}
	}

	@media (pointer: coarse) {
		.list {
			--head-h: 44px;
			--row-h: 44px;
		}

		/* The sort button stays 24px tall; the target is the header's height. */
		.sort::after {
			content: '';
			position: absolute;
			inset: -10px 0;
		}
	}

	@media (max-width: 1023px) {
		.list {
			--cols: minmax(0, 1fr) 152px 48px;
		}

		.c-size {
			display: none;
		}

		.with-location {
			--row-h: 48px;
		}

		.with-location .sub {
			display: block;
		}
	}

	/* Phone: name over "date · size", no header. */
	@media (max-width: 767px) {
		.list,
		.with-location {
			--cols: minmax(0, 1fr) 48px;
			--row-h: 52px;
		}

		.head {
			display: none;
		}

		.c-modified {
			display: none;
		}

		.item {
			scroll-margin-top: 0;
		}

		.item .c-name {
			padding: 0 var(--s-2) 0 var(--s-4);
		}

		.sub,
		.with-location .sub {
			display: block;
		}

		.sub-meta {
			display: inline;
		}

		.sub-where + .sub-meta::before {
			content: ' · ';
		}
	}

	@media (forced-colors: active) {
		.selected {
			outline: 2px solid Highlight;
			outline-offset: -2px;
		}

		.item:focus-visible {
			outline: 3px solid Highlight;
			outline-offset: -3px;
		}
	}
</style>
