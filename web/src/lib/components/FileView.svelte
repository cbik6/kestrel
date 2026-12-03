<script lang="ts" module>
	export type SortKey = 'name' | 'size' | 'modified';
	export interface Sort {
		key: SortKey;
		desc: boolean;
	}
</script>

<script lang="ts">
	import { SvelteSet } from 'svelte/reactivity';
	import { thumbUrl } from '#lib/api.ts';
	import { folderHref, formatBytes, formatDate, formatDay, magnitude, parentOf } from '#lib/format.ts';
	import type { Entry } from '#lib/types.ts';
	import Icon from './Icon.svelte';
	import Plate from './Plate.svelte';
	import TypeMark from './TypeMark.svelte';

	let {
		entries,
		view,
		selected,
		sort,
		showLocation,
		onSort,
		onSelect,
		onOpen
	}: {
		entries: Entry[];
		view: 'list' | 'pages';
		selected: string | null;
		sort: Sort;
		showLocation: boolean;
		onSort: (key: SortKey) => void;
		onSelect: (e: Entry) => void;
		onOpen: (e: Entry) => void;
	} = $props();

	// Thumbnails that failed to load (an Office file saved without a preview,
	// say) fall back to a type plate.
	const broken = new SvelteSet<string>();
	const hasThumb = (e: Entry) => !e.isDir && e.thumb && !broken.has(e.path);

	let body = $state<HTMLElement>();

	// Up and down move through the rows; Enter opens; Home/End jump.
	function onKeydown(event: KeyboardEvent) {
		const keys = ['ArrowDown', 'ArrowUp', 'Home', 'End'];
		if (!keys.includes(event.key) || !body) return;
		const controls = [...body.querySelectorAll<HTMLElement>('[data-row]')];
		const at = controls.indexOf(document.activeElement as HTMLElement);
		let next = at;
		if (event.key === 'ArrowDown') next = Math.min(controls.length - 1, at + 1);
		if (event.key === 'ArrowUp') next = Math.max(0, at - 1);
		if (event.key === 'Home') next = 0;
		if (event.key === 'End') next = controls.length - 1;
		if (next < 0 || next === at) return;
		event.preventDefault();
		controls[next].focus();
		onSelect(entries[next]);
	}

	function onRowKeydown(event: KeyboardEvent, e: Entry) {
		if (event.key === 'Enter' && !e.isDir) {
			event.preventDefault();
			onOpen(e);
		}
	}

	const sortLabel = (key: SortKey) =>
		sort.key === key ? (sort.desc ? 'descending' : 'ascending') : 'none';
</script>

{#snippet sorter(key: SortKey, label: string)}
	<button class="sorter" class:on={sort.key === key} onclick={() => onSort(key)}>
		{label}
		{#if sort.key === key}
			<Icon name={sort.desc ? 'chevron-down' : 'chevron-up'} size={13} />
		{/if}
	</button>
{/snippet}

{#snippet name(e: Entry)}
	{#if e.isDir}
		<a href={folderHref(e.path)} class="name" data-row onfocus={() => onSelect(e)}>
			<span class="title">{e.name}</span>
			{#if showLocation}<span class="where">{parentOf(e.path) || 'Library'}</span>{/if}
		</a>
	{:else}
		<button
			class="name"
			data-row
			aria-pressed={selected === e.path}
			onclick={() => onSelect(e)}
			ondblclick={() => onOpen(e)}
			onkeydown={(ev) => onRowKeydown(ev, e)}
		>
			<span class="title">{e.name}</span>
			{#if showLocation}<span class="where">{parentOf(e.path) || 'Library'}</span>{/if}
			<span class="meta-inline">{formatBytes(e.size)} · {formatDay(e.modTime)}</span>
		</button>
	{/if}
{/snippet}

{#if view === 'list'}
	<table class="list">
		<thead>
			<tr>
				<th class="c-mark"><span class="visually-hidden">Type</span></th>
				<th aria-sort={sortLabel('name')}>{@render sorter('name', 'Name')}</th>
				<th class="c-size" aria-sort={sortLabel('size')}>{@render sorter('size', 'Size')}</th>
				<th class="c-date" aria-sort={sortLabel('modified')}>{@render sorter('modified', 'Modified')}</th>
			</tr>
		</thead>
		<!-- Arrow keys bubble up from the focusable row controls. -->
		<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
		<tbody bind:this={body} onkeydown={onKeydown}>
			{#each entries as e (e.path)}
				<tr class:sel={selected === e.path}>
					<td class="c-mark"><TypeMark entry={e} /></td>
					<td class="c-name">{@render name(e)}</td>
					<td class="c-size">
						{#if e.isDir}
							<span class="faint">—</span>
						{:else}
							{formatBytes(e.size)}<i class="mag" style:width="{magnitude(e.size)}px"></i>
						{/if}
					</td>
					<td class="c-date" title={formatDate(e.modTime)}>{formatDay(e.modTime)}</td>
				</tr>
			{/each}
		</tbody>
	</table>
{:else}
	<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
	<ul class="pages" bind:this={body} onkeydown={onKeydown}>
		{#each entries as e (e.path)}
			<li class:sel={selected === e.path}>
				<div class="stage">
					{#if hasThumb(e)}
						<img
							src={thumbUrl(e)}
							alt=""
							loading="lazy"
							decoding="async"
							onerror={() => broken.add(e.path)}
						/>
					{:else}
						<Plate entry={e} />
					{/if}
				</div>
				<div class="caption">
					<TypeMark entry={e} />
					{@render name(e)}
				</div>
			</li>
		{/each}
	</ul>
{/if}

<style>
	/* ---------- List ---------- */
	.list {
		width: 100%;
		border-collapse: collapse;
		table-layout: fixed;
	}

	th {
		position: sticky;
		top: 0;
		z-index: 1;
		height: 2.25rem;
		padding: 0 0.75rem;
		border-bottom: 1px solid var(--rule);
		background: var(--housing);
		text-align: left;
		font-weight: 400;
	}

	.sorter {
		display: inline-flex;
		align-items: center;
		gap: 0.2rem;
		padding: 0;
		border: 0;
		background: none;
		color: var(--ink-3);
		font-size: 0.72rem;
		font-weight: 600;
		letter-spacing: 0.1em;
		text-transform: uppercase;
	}

	.sorter.on,
	.sorter:hover {
		color: var(--ink);
	}

	td {
		height: 2.75rem;
		padding: 0 0.75rem;
		border-bottom: 1px solid var(--rule-soft);
		white-space: nowrap;
	}

	tr.sel td {
		background: var(--panel);
	}

	.c-mark {
		width: 3.9rem;
		padding-right: 0;
	}

	.c-size {
		width: 10.5rem;
		text-align: right;
	}

	th.c-size .sorter {
		flex-direction: row-reverse;
	}

	.c-date {
		width: 8.5rem;
		text-align: right;
		color: var(--ink-2);
	}

	.mag {
		display: inline-block;
		height: 5px;
		margin-left: 0.55rem;
		border-radius: 3px;
		background: var(--ink);
		opacity: 0.7;
		vertical-align: 0.1em;
	}

	.faint {
		color: var(--ink-3);
	}

	.name {
		display: grid;
		width: 100%;
		min-width: 0;
		padding: 0.35rem 0;
		border: 0;
		background: none;
		text-align: left;
		font-weight: 500;
	}

	.name:focus-visible {
		outline-offset: -2px;
	}

	.title {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.where,
	.meta-inline {
		overflow: hidden;
		text-overflow: ellipsis;
		color: var(--ink-3);
		font-size: 0.82rem;
		font-weight: 400;
	}

	.meta-inline {
		display: none;
	}

	@media (hover: hover) and (pointer: fine) {
		tbody tr:not(.sel):hover td {
			background: color-mix(in srgb, var(--panel) 55%, transparent);
		}
		td {
			transition: background-color 120ms ease;
		}
	}

	/* ---------- Pages: previews at one scale, standing on one baseline ---------- */
	.pages {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(10.5rem, 1fr));
		gap: 1.75rem 1.25rem;
		margin: 0;
		padding: 1.25rem 0 0;
		list-style: none;
	}

	.stage {
		display: flex;
		align-items: flex-end;
		justify-content: center;
		height: 11rem;
		padding: 0 0.5rem;
		border-bottom: 1px solid var(--rule);
	}

	.stage img {
		max-width: 100%;
		max-height: 100%;
		object-fit: contain;
		object-position: center bottom;
		box-shadow: var(--shadow-page);
		background: var(--paper);
	}

	.pages li.sel .stage {
		border-bottom: 2px solid var(--signal);
	}

	.caption {
		display: flex;
		align-items: flex-start;
		gap: 0.5rem;
		padding-top: 0.5rem;
	}

	.caption :global(.mark) {
		margin-top: 0.4rem;
	}

	.caption .name {
		padding-top: 0.25rem;
	}

	.caption .title {
		display: -webkit-box;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		white-space: normal;
		overflow-wrap: anywhere;
	}

	.caption .meta-inline {
		display: block;
	}

	@media (max-width: 719px) {
		.c-size,
		.c-date {
			display: none;
		}
		.list .meta-inline {
			display: block;
		}
		.list td {
			height: 3.25rem;
		}
		.pages {
			grid-template-columns: repeat(auto-fill, minmax(8.5rem, 1fr));
		}
		.stage {
			height: 8.5rem;
		}
	}
</style>
