<script lang="ts">
	import { item, itemLabel, locationOf, openKebab } from '#lib/collection.ts';
	import { dragSource, itemDrag } from '#lib/state/dnd.ts';
	import type { Entry } from '#lib/types.ts';
	import Icon from './Icon.svelte';
	import Thumb from './Thumb.svelte';
	import TypeIcon from './TypeIcon.svelte';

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
		/** Search results and Recent: a second line with the parent folder. */
		showLocation?: boolean;
		/** 1-based position in the full visible order, and its length. */
		pos: number;
		setsize: number;
		onKebab?: (el: HTMLElement) => void;
	} = $props();

	const dragging = $derived(itemDrag.paths.includes(entry.path));
	const where = $derived(locationOf(entry));
</script>

<div
	class="card"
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
>
	<div class="well"><Thumb {entry} size="sm" fit="cover" /></div>
	<div class="foot" class:two={showLocation}>
		<span class="lead">
			{#if selected}<Icon name="check-circle" />{:else}<TypeIcon {entry} />{/if}
		</span>
		<span class="text">
			<span class="name truncate" title={entry.name}>{entry.name}</span>
			{#if showLocation}<span class="where truncate" title={where}>{where}</span>{/if}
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
	.card {
		display: flex;
		flex-direction: column;
		min-width: 0;
		border-radius: var(--r-lg);
		background: var(--surface-2);
		color: var(--text);
		cursor: default;
		user-select: none;
		-webkit-touch-callout: none;
		touch-action: manipulation;
		content-visibility: auto;
		contain-intrinsic-block-size: auto 221px;
	}

	.card:focus-visible {
		outline-offset: -2px;
	}

	.well {
		margin: var(--s-2) var(--s-2) 0;
		aspect-ratio: 4 / 3;
		overflow: hidden;
		border-radius: var(--r-md);
		background: var(--surface);
	}

	.foot {
		display: flex;
		align-items: center;
		gap: var(--s-3);
		height: 48px;
		padding: 0 var(--s-1) 0 var(--s-3);
	}

	.foot.two {
		height: 56px;
	}

	.lead {
		display: inline-flex;
		flex: none;
	}

	.text {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
	}

	.name {
		font-weight: 500;
	}

	.where {
		color: var(--text-3);
		font-size: var(--text-xs);
		line-height: var(--leading-xs);
	}

	.selected {
		background: var(--accent-container);
		color: var(--on-accent-container);
	}

	.selected .lead {
		color: var(--accent);
	}

	.selected .where,
	.selected .kebab {
		color: var(--on-accent-container);
	}

	.dragging {
		opacity: 0.4;
	}

	@media (hover: hover) and (pointer: fine) {
		.card:hover:not(.selected) {
			background: var(--surface-3);
			transition: background-color var(--dur-hover) var(--ease-out);
		}

		/* --text-3 is too faint on --surface-3. */
		.card:hover:not(.selected) .where {
			color: var(--text-2);
		}

		.selected:hover {
			background: var(--accent-container-hover);
		}

		.kebab {
			opacity: 0;
		}

		.card:hover .kebab,
		.card:focus-within .kebab,
		.selected .kebab {
			opacity: 1;
		}
	}

	@media (max-width: 767px) {
		.foot,
		.foot.two {
			gap: var(--s-2);
			height: auto;
			min-height: 48px;
			padding-block: var(--s-2);
			padding-left: var(--s-2);
		}

		/* Phone cards are narrow: give the name two lines instead of a few letters. */
		.name {
			display: -webkit-box;
			-webkit-box-orient: vertical;
			-webkit-line-clamp: 2;
			line-clamp: 2;
			white-space: normal;
			overflow-wrap: anywhere;
		}
	}

	@media (forced-colors: active) {
		.selected {
			outline: 2px solid Highlight;
			outline-offset: -2px;
		}

		.card:focus-visible {
			outline: 3px solid Highlight;
			outline-offset: -3px;
		}
	}
</style>
