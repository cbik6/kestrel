<script lang="ts">
	import { listing } from '#lib/state/listing.svelte.ts';
	import { menu } from '#lib/state/menu.svelte.ts';
	import { sortItems } from '#lib/state/menus.ts';
	import { prefs } from '#lib/state/prefs.svelte.ts';
	import { ui } from '#lib/state/ui.svelte.ts';
	import type { SortKey, ViewMode } from '#lib/types.ts';
	import Icon from './Icon.svelte';
	import { tooltip } from './Tooltip.svelte';

	const keyLabels: Record<SortKey, string> = {
		name: 'Name',
		modified: 'Modified',
		size: 'Size',
		relevance: 'Relevance'
	};

	const sort = $derived(prefs.sort);
	const byRelevance = $derived(sort.key === 'relevance');
	// List headers sort by name, date and size; Relevance is only in the sort menu.
	const needsSort = $derived(prefs.view === 'grid' || prefs.relevanceAvailable);
	// Phones sort from the folder menu; where there is no folder menu they get a button here.
	const noFolderMenu = $derived(listing.isSearch || listing.isRecent);

	let sortEl = $state<HTMLElement>();
	let compactEl = $state<HTMLElement>();
	let layoutEl = $state<HTMLElement>();

	function openSort(anchor: HTMLElement | undefined, withDirection: boolean) {
		if (anchor) menu.open(sortItems(withDirection), { anchor, align: 'end' }, { label: 'Sort by' });
	}

	function flip() {
		if (!byRelevance) prefs.sort = { key: sort.key, desc: !sort.desc };
	}

	const layouts: { id: ViewMode; label: string; icon: string }[] = [
		{ id: 'list', label: 'List layout', icon: 'list' },
		{ id: 'grid', label: 'Grid layout', icon: 'grid' }
	];

	function onLayoutKey(e: KeyboardEvent) {
		if (!['ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown'].includes(e.key)) return;
		e.preventDefault();
		prefs.view = prefs.view === 'grid' ? 'list' : 'grid';
		queueMicrotask(() => layoutEl?.querySelector<HTMLElement>('[aria-checked="true"]')?.focus());
	}
</script>

<div class="controls">
	<!-- From 1280px: the sort key in words and a direction button. -->
	{#if needsSort}
		<div class="sort">
			<button
				bind:this={sortEl}
				type="button"
				class="btn btn-text btn-sm key"
				aria-haspopup="menu"
				aria-expanded={menu.anchor === sortEl}
				aria-label="Sort by: {keyLabels[sort.key]}"
				onclick={() => openSort(sortEl, false)}
				use:tooltip={'Sort by'}
			>
				{keyLabels[sort.key]}
			</button>
			<button
				type="button"
				class="icon-btn"
				aria-label={sort.desc ? 'Sort descending' : 'Sort ascending'}
				aria-disabled={byRelevance}
				onclick={flip}
				use:tooltip={byRelevance ? 'Best matches come first' : 'Reverse sort direction'}
			>
				<Icon name={sort.desc ? 'arrow-down' : 'arrow-up'} />
			</button>
		</div>
	{/if}

	<!-- Narrower: one button whose menu holds both key and direction. -->
	{#if needsSort || noFolderMenu}
		<button
			bind:this={compactEl}
			type="button"
			class="icon-btn compact"
			class:phone-only={!needsSort}
			class:not-phone={!noFolderMenu}
			aria-haspopup="menu"
			aria-expanded={menu.anchor === compactEl}
			aria-label="Sort by: {keyLabels[sort.key]}"
			onclick={() => openSort(compactEl, true)}
			use:tooltip={'Sort by'}
		>
			<Icon name={sort.desc ? 'arrow-down' : 'arrow-up'} />
		</button>
	{/if}

	<!-- svelte-ignore a11y_interactive_supports_focus -->
	<div bind:this={layoutEl} class="layout" role="radiogroup" aria-label="Layout" onkeydown={onLayoutKey}>
		{#each layouts as l (l.id)}
			{@const on = prefs.view === l.id}
			<button
				type="button"
				class="seg"
				role="radio"
				aria-checked={on}
				aria-label={l.label}
				tabindex={on ? 0 : -1}
				onclick={() => (prefs.view = l.id)}
				use:tooltip={l.label}
			>
				<Icon name={l.icon} size={18} />
			</button>
		{/each}
	</div>

	<button
		type="button"
		class="icon-btn details"
		aria-label="Details"
		aria-pressed={ui.detailsOpen}
		aria-controls="details"
		onclick={() => ui.toggleDetails()}
		use:tooltip={'Details'}
	>
		<Icon name="info" />
	</button>
</div>

<style>
	.controls {
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--s-1);
	}

	.sort {
		display: none;
		align-items: center;
	}

	.key {
		color: var(--text-2);
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
	}

	/* Two plain icon buttons in one bordered group; the chosen one is filled. */
	.layout {
		display: flex;
		flex: none;
		height: 32px;
		overflow: hidden;
		border: 1px solid var(--border);
		border-radius: var(--r-md);
	}

	.seg {
		display: inline-grid;
		place-items: center;
		width: 32px;
		color: var(--text-3);
	}

	.seg + .seg {
		border-left: 1px solid var(--border);
	}

	.seg[aria-checked='true'] {
		background: var(--surface-3);
		color: var(--text);
	}

	.seg:focus-visible {
		outline-offset: -2px;
		border-radius: var(--r-sm);
	}

	@media (hover: hover) and (pointer: fine) {
		.seg:hover:not([aria-checked='true']) {
			background: var(--surface-2);
			color: var(--text);
			transition: background-color var(--dur-hover) var(--ease-out);
		}
	}

	/* Below 1024px details is a sheet, opened from the menus and the selection bar. */
	@media (max-width: 1023px) {
		.details {
			display: none;
		}
	}

	@media (max-width: 767px) {
		.compact.not-phone {
			display: none;
		}
	}

	@media (min-width: 768px) {
		.compact.phone-only {
			display: none;
		}
	}

	@media (min-width: 1280px) {
		.sort {
			display: flex;
		}

		.compact {
			display: none;
		}
	}

	@media (pointer: coarse) {
		.layout {
			height: 44px;
		}

		.seg {
			width: 44px;
		}
	}

	@media (forced-colors: active) {
		.layout,
		.seg + .seg {
			border-color: ButtonText;
		}

		.seg[aria-checked='true'] {
			outline: 2px solid Highlight;
			outline-offset: -2px;
		}
	}
</style>
