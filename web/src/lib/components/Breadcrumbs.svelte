<script lang="ts">
	import { untrack } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { goto } from '$app/navigation';
	import { folderHref } from '#lib/format.ts';
	import { dropTarget } from '#lib/state/dnd.ts';
	import { listing } from '#lib/state/listing.svelte.ts';
	import { menu, type MenuItem } from '#lib/state/menu.svelte.ts';
	import { folderMenu } from '#lib/state/menus.ts';
	import Icon from './Icon.svelte';
	import { tooltip } from './Tooltip.svelte';

	interface Crumb {
		name: string;
		path: string;
	}

	const phone = new MediaQuery('max-width: 767px');

	const crumbs = $derived.by(() => {
		const out: Crumb[] = [{ name: 'Library', path: '' }];
		let path = '';
		for (const part of listing.path.split('/').filter(Boolean)) {
			path = path ? `${path}/${part}` : part;
			out.push({ name: part, path });
		}
		return out;
	});

	let nav = $state<HTMLElement>();
	let list = $state<HTMLElement>();
	let currentEl = $state<HTMLElement>();
	let moreEl = $state<HTMLElement>();
	let width = $state(0);
	// Extra collapsing forced by a row that doesn't fit.
	let squeeze = $state(0);

	// 0: every crumb. 1: Library > … > parent > current. 2: … > current.
	const level = $derived.by(() => {
		const n = crumbs.length;
		let l = (phone.current ? 2 : n > 3 ? 1 : 0) + squeeze;
		if (l === 1 && n < 4) l = 2;
		if (n < 2) l = 0;
		return Math.min(2, l);
	});

	const head = $derived(level === 1 ? crumbs.slice(0, 1) : level === 0 ? crumbs.slice(0, -1) : []);
	const hidden = $derived(level === 1 ? crumbs.slice(1, -2) : level === 2 ? crumbs.slice(0, -1) : []);
	const tail = $derived(level === 1 ? crumbs.slice(-2, -1) : []);
	const current = $derived(crumbs[crumbs.length - 1]);

	$effect(() => {
		if (!nav) return;
		const ro = new ResizeObserver(() => (width = nav!.clientWidth));
		ro.observe(nav);
		return () => ro.disconnect();
	});

	// A new folder or a new width starts from the roomiest layout again...
	$effect(() => {
		void listing.path;
		void width;
		untrack(() => (squeeze = 0));
	});

	// ...and collapses one step at a time while the row overflows.
	$effect(() => {
		void listing.path;
		void width;
		const l = level;
		if (!list || l >= 2) return;
		if (list.scrollWidth > list.clientWidth + 1) untrack(() => squeeze++);
	});

	function openFolderMenu() {
		if (currentEl) menu.open(folderMenu(), { anchor: currentEl, align: 'start' }, { label: `${current.name} folder` });
	}

	function openHidden() {
		if (!moreEl) return;
		const items: MenuItem[] = hidden.map((c) => ({
			kind: 'item',
			id: `crumb-${c.path}`,
			label: c.name,
			icon: c.path ? 'folder' : 'library',
			run: () => void goto(folderHref(c.path))
		}));
		menu.open(items, { anchor: moreEl, align: 'start' }, { label: 'Hidden folders' });
	}
</script>

{#snippet separator()}
	<span class="sep" aria-hidden="true"><Icon name="chevron-right" size={14} /></span>
{/snippet}

{#snippet link(c: Crumb)}
	<li>
		<a class="crumb truncate" href={folderHref(c.path)} title={c.name} use:dropTarget={{ dir: c.path }}>{c.name}</a>
		{@render separator()}
	</li>
{/snippet}

<nav bind:this={nav} class="breadcrumbs" aria-label="Breadcrumb">
	<ol bind:this={list}>
		{#each head as c (c.path)}{@render link(c)}{/each}
		{#if hidden.length}
			<li>
				<button
					bind:this={moreEl}
					type="button"
					class="icon-btn icon-btn-sm more"
					aria-label="Show hidden folders"
					aria-haspopup="menu"
					aria-expanded={menu.anchor === moreEl}
					onclick={openHidden}
					use:tooltip={'Show hidden folders'}
				>
					<Icon name="more-vertical" />
				</button>
				{@render separator()}
			</li>
		{/if}
		{#each tail as c (c.path)}{@render link(c)}{/each}
		<li class="last" class:shrink={level === 2 || crumbs.length === 1}>
			<button
				bind:this={currentEl}
				type="button"
				class="crumb current"
				aria-current="page"
				aria-haspopup="menu"
				aria-expanded={menu.anchor === currentEl}
				title={current.name}
				onclick={openFolderMenu}
			>
				<span class="truncate">{current.name}</span>
				<Icon name="chevron-down" size={14} />
			</button>
		</li>
	</ol>
</nav>

<style>
	.breadcrumbs {
		flex: 1;
		min-width: 0;
		/* The first crumb's padding lines its text up with the content below. */
		margin-left: calc(-1 * var(--s-2));
	}

	ol {
		display: flex;
		align-items: center;
		min-width: 0;
		overflow: hidden;
		/* Room for focus rings inside the clipped row. */
		padding: var(--s-1);
		margin: calc(-1 * var(--s-1));
	}

	li {
		display: flex;
		flex: none;
		align-items: center;
		min-width: 0;
	}

	li.shrink {
		flex: 0 1 auto;
	}

	.crumb {
		display: block;
		max-width: 200px;
		padding: var(--s-1) var(--s-2);
		border-radius: var(--r-sm);
		color: var(--text-2);
		/* A path in a toolbar, not a page title. */
		font-size: var(--text-md);
		line-height: var(--leading-md);
		font-weight: 400;
	}

	.current {
		display: flex;
		align-items: center;
		gap: var(--s-1);
		max-width: 240px;
		min-width: 0;
		color: var(--text);
		font-weight: 600;
		text-align: left;
	}

	.current :global(svg) {
		color: var(--text-2);
	}

	.sep {
		display: inline-flex;
		flex: none;
		color: var(--text-3);
	}

	/* The set has no horizontal ellipsis; the vertical one, turned. */
	.more :global(svg) {
		transform: rotate(90deg);
	}

	.crumb:global([data-drop='true']) {
		background: var(--accent-container);
		color: var(--on-accent-container);
		outline: 2px solid var(--accent);
		outline-offset: -2px;
	}

	@media (hover: hover) and (pointer: fine) {
		.crumb:hover {
			background: var(--surface-2);
			color: var(--text);
			transition: background-color var(--dur-hover) var(--ease-out);
		}
	}

	@media (pointer: coarse) {
		.crumb {
			padding: var(--s-3) var(--s-2);
		}
	}
</style>
