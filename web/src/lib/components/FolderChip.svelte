<script lang="ts">
	import { item, itemLabel, openKebab } from '#lib/collection.ts';
	import { dragSource, dropTarget, itemDrag } from '#lib/state/dnd.ts';
	import type { Entry } from '#lib/types.ts';
	import Icon from './Icon.svelte';
	import TypeIcon from './TypeIcon.svelte';

	let {
		entry,
		selected,
		cursor,
		pos,
		setsize,
		onKebab = (el: HTMLElement) => openKebab(entry, el)
	}: {
		entry: Entry;
		selected: boolean;
		/** This is the collection's tab stop. */
		cursor: boolean;
		/** 1-based position in the full visible order, and its length. */
		pos: number;
		setsize: number;
		onKebab?: (el: HTMLElement) => void;
	} = $props();

	const dragging = $derived(itemDrag.paths.includes(entry.path));
</script>

<div
	class="folder"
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
	use:dropTarget={{ dir: entry.path }}
>
	<span class="lead">
		{#if selected}<Icon name="check-circle" />{:else}<TypeIcon {entry} />{/if}
	</span>
	<span class="name truncate" title={entry.name}>{entry.name}</span>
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

<style>
	.folder {
		display: flex;
		align-items: center;
		gap: var(--s-3);
		min-width: 0;
		height: 48px;
		padding: 0 var(--s-1) 0 var(--s-4);
		border-radius: var(--r-lg);
		background: var(--surface-2);
		color: var(--text);
		cursor: default;
		user-select: none;
		-webkit-touch-callout: none;
		touch-action: manipulation;
		content-visibility: auto;
		contain-intrinsic-block-size: auto 48px;
	}

	.folder:focus-visible {
		outline-offset: -2px;
	}

	.lead {
		display: inline-flex;
		flex: none;
	}

	.name {
		flex: 1;
		font-weight: 500;
	}

	.selected {
		background: var(--accent-container);
		color: var(--on-accent-container);
	}

	.selected .lead {
		color: var(--accent);
	}

	.selected .kebab {
		color: var(--on-accent-container);
	}

	.folder:global([data-drop='true']) {
		background: var(--accent-container);
		color: var(--on-accent-container);
		outline: 2px solid var(--accent);
		outline-offset: -2px;
	}

	.dragging {
		opacity: 0.4;
	}

	@media (hover: hover) and (pointer: fine) {
		.folder:hover:not(.selected) {
			background: var(--surface-3);
			transition: background-color var(--dur-hover) var(--ease-out);
		}

		.selected:hover {
			background: var(--accent-container-hover);
		}

		.kebab {
			opacity: 0;
		}

		.folder:hover .kebab,
		.folder:focus-within .kebab,
		.selected .kebab {
			opacity: 1;
		}
	}

	@media (forced-colors: active) {
		.selected {
			outline: 2px solid Highlight;
			outline-offset: -2px;
		}

		.folder:focus-visible {
			outline: 3px solid Highlight;
			outline-offset: -3px;
		}
	}
</style>
