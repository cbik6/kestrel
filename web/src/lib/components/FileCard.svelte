<script lang="ts">
	import { item, itemLabel, locationOf, openKebab } from '#lib/collection.ts';
	import { formatBytes, formatDay } from '#lib/format.ts';
	import { dragSource, dropTarget, itemDrag } from '#lib/state/dnd.ts';
	import type { Entry } from '#lib/types.ts';
	import Icon from './Icon.svelte';
	import Thumb from './Thumb.svelte';

	// One grid tile, the same shape for a folder and a file: a bordered
	// thumbnail area, then the name and a meta line. A folder shows a large
	// folder glyph in the thumbnail area and takes drops.

	let {
		entry,
		selected,
		cursor,
		showLocation = false,
		pos,
		setsize,
		onKebab = (el: HTMLElement) => openKebab(entry, el)
	}: {
		entry: Entry;
		selected: boolean;
		/** This is the collection's tab stop. */
		cursor: boolean;
		/** Search results and Recent: the meta line leads with the parent folder. */
		showLocation?: boolean;
		/** 1-based position in the full visible order, and its length. */
		pos: number;
		setsize: number;
		onKebab?: (el: HTMLElement) => void;
	} = $props();

	const dragging = $derived(itemDrag.paths.includes(entry.path));
	const where = $derived(locationOf(entry));
	// "Folder · Nov 30", "1.2 MB · Nov 30"; with a location, "docs/2026 · 1.2 MB".
	const meta = $derived.by(() => {
		const what = entry.isDir ? 'Folder' : formatBytes(entry.size);
		const parts = showLocation ? [where, entry.isDir ? '' : what] : [what, formatDay(entry.modTime)];
		return parts.filter(Boolean).join(' · ');
	});
</script>

<div
	class="tile"
	class:selected
	class:dragging
	role="option"
	aria-selected={selected}
	aria-label={itemLabel(entry)}
	aria-posinset={pos}
	aria-setsize={setsize}
	tabindex={cursor ? 0 : -1}
	data-item-path={entry.path}
	use:item={entry}
	use:dragSource={{ entry }}
	use:dropTarget={{ dir: entry.path, disabled: !entry.isDir }}
>
	<div class="well">
		<Thumb {entry} size="sm" fit="cover" iconSize={entry.isDir ? 56 : 40} />
		{#if selected}<span class="check"><Icon name="check" size={14} /></span>{/if}
	</div>
	<div class="label">
		<span class="text">
			<span class="name truncate" title={entry.name}>{entry.name}</span>
			<span class="meta truncate tabular" title={showLocation ? where : undefined}>{meta}</span>
		</span>
		<button
			type="button"
			class="icon-btn icon-btn-sm on-2 kebab"
			tabindex="-1"
			aria-hidden="true"
			onclick={(e) => onKebab(e.currentTarget)}
		>
			<Icon name="more-vertical" />
		</button>
	</div>
</div>

<style>
	/* The tile itself has no fill. Its padding is the room the focus ring and
	   the selection outline are drawn in: `content-visibility` clips anything
	   painted outside the tile. */
	.tile {
		display: flex;
		flex-direction: column;
		gap: var(--s-1);
		min-width: 0;
		padding: var(--s-1);
		border-radius: var(--r-lg);
		color: var(--text);
		cursor: default;
		user-select: none;
		-webkit-touch-callout: none;
		touch-action: manipulation;
		content-visibility: auto;
		contain-intrinsic-block-size: auto 192px;
	}

	.tile:focus-visible {
		outline-offset: -2px;
	}

	.well {
		position: relative;
		aspect-ratio: 4 / 3;
		border: 1px solid var(--border);
		border-radius: var(--r-md);
		background: var(--surface);
	}

	.well > :global(.thumb) {
		position: absolute;
		inset: 0;
	}

	/* The selection and drop outline: 2px, drawn over the border and the picture. */
	.well::after {
		content: '';
		position: absolute;
		inset: -1px;
		border: 2px solid transparent;
		border-radius: inherit;
		pointer-events: none;
	}

	.check {
		position: absolute;
		top: var(--s-2);
		left: var(--s-2);
		display: grid;
		place-items: center;
		width: 20px;
		height: 20px;
		border-radius: var(--r-sm);
		background: var(--accent);
		color: var(--on-accent);
		pointer-events: none;
	}

	.label {
		display: flex;
		align-items: center;
		min-width: 0;
		min-height: 44px;
		padding: var(--s-1) 0 var(--s-1) var(--s-2);
		border-radius: var(--r-md);
	}

	.text {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
	}

	.meta {
		color: var(--text-3);
		font-size: var(--text-xs);
		line-height: var(--leading-xs);
	}

	.selected .well::after,
	.tile:global([data-drop='true']) .well::after {
		border-color: var(--accent);
	}

	.selected .label,
	.tile:global([data-drop='true']) .label {
		background: var(--accent-container);
		color: var(--on-accent-container);
	}

	.selected .meta,
	.selected .kebab,
	.tile:global([data-drop='true']) .meta {
		color: var(--on-accent-container);
	}

	.tile:global([data-drop='true']) .well {
		background: var(--accent-container);
	}

	.dragging {
		opacity: 0.4;
	}

	@media (hover: hover) and (pointer: fine) {
		.well,
		.label {
			transition:
				background-color var(--dur-hover) var(--ease-out),
				border-color var(--dur-hover) var(--ease-out);
		}

		.tile:hover:not(.selected) .well {
			border-color: var(--border-strong);
		}

		.tile:hover:not(.selected) .label {
			background: var(--surface-2);
		}

		/* --text-3 is too faint on --surface-2. */
		.tile:hover:not(.selected) .meta {
			color: var(--text-2);
		}

		.selected:hover .label {
			background: var(--accent-container-hover);
		}

		.kebab {
			opacity: 0;
		}

		.tile:hover .kebab,
		.tile:focus-within .kebab,
		.selected .kebab {
			opacity: 1;
		}
	}

	@media (forced-colors: active) {
		.selected .well::after,
		.tile:global([data-drop='true']) .well::after {
			border-color: Highlight;
		}

		.check {
			border: 1px solid CanvasText;
		}

		.tile:focus-visible {
			outline: 3px solid Highlight;
			outline-offset: -3px;
		}
	}
</style>
