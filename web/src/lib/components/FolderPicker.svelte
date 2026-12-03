<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { api, ApiError, errorMessage, isUnauthorized } from '#lib/api.ts';
	import { isUploadTemp } from '#lib/files.ts';
	import { compareNames, parentOf } from '#lib/format.ts';
	import { session } from '#lib/state/session.svelte.ts';
	import type { Entry } from '#lib/types.ts';
	import Icon from './Icon.svelte';

	// A small folder browser for the Move dialog (spec 7.3). It lists one
	// folder's sub-folders at a time. The destination is the highlighted
	// folder, or the folder being shown when nothing is highlighted.

	let {
		start,
		disabledPaths,
		onPick
	}: {
		/** The folder to show first. */
		start: string;
		/** Folders that can't be chosen or entered (the ones being moved). */
		disabledPaths: string[];
		/** Called with the destination whenever it changes, and once at the start. */
		onPick: (dir: string) => void;
	} = $props();

	/** Show the spinner only when the list takes longer than this. */
	const SPINNER_DELAY_MS = 150;

	const uid = $props.id();
	// The picker starts where it is told to, then goes its own way.
	// svelte-ignore state_referenced_locally
	let loc = $state(start);
	let folders = $state.raw<Entry[]>([]);
	let loading = $state(true);
	let slow = $state(false);
	let error = $state<string | null>(null);
	let highlight = $state<string | null>(null);
	let list = $state<HTMLElement>();
	let seq = 0;
	let slowTimer: ReturnType<typeof setTimeout> | undefined;

	const blocked = $derived(new Set(disabledPaths));
	const destination = $derived(highlight ?? loc);
	const activeIndex = $derived(highlight === null ? -1 : folders.findIndex((f) => f.path === highlight));

	const crumbs = $derived.by(() => {
		const out: { name: string; path: string }[] = [{ name: 'Library', path: '' }];
		let path = '';
		for (const part of loc.split('/').filter(Boolean)) {
			path = path ? `${path}/${part}` : part;
			out.push({ name: part, path });
		}
		return out;
	});
	/** Library, then the last two; the middle collapses. */
	const shownCrumbs = $derived(crumbs.length > 3 ? [crumbs[0], null, ...crumbs.slice(-2)] : crumbs);

	$effect(() => {
		onPick(destination);
	});

	async function load(path: string) {
		const mine = ++seq;
		loc = path;
		highlight = null;
		folders = [];
		error = null;
		loading = true;
		slow = false;
		clearTimeout(slowTimer);
		slowTimer = setTimeout(() => (slow = true), SPINNER_DELAY_MS);
		try {
			const res = await api.list(path);
			if (mine !== seq) return;
			folders = (res.entries ?? [])
				.filter((e) => e.isDir && !isUploadTemp(e.name))
				.sort((a, b) => compareNames(a.name, b.name));
		} catch (e) {
			if (mine !== seq) return;
			if (isUnauthorized(e)) {
				session.signedOut();
				return;
			}
			error = e instanceof ApiError && e.status === 404 ? 'This folder no longer exists.' : errorMessage(e);
		} finally {
			if (mine === seq) {
				clearTimeout(slowTimer);
				loading = false;
			}
		}
	}

	onMount(() => {
		void load(start);
		// The list, not the breadcrumb, is where the keyboard starts.
		void tick().then(() => {
			list?.focus();
			// The dialog opens a tick after mounting; make sure the list has focus then too.
			requestAnimationFrame(() => {
				if (document.activeElement !== list) list?.focus();
			});
		});
		return () => {
			seq++;
			clearTimeout(slowTimer);
		};
	});

	function enter(folder: Entry | undefined) {
		if (!folder || blocked.has(folder.path)) return;
		void load(folder.path);
	}

	function up() {
		if (loc) void load(parentOf(loc));
	}

	/** The next folder that can be chosen, from `from` in direction `step`. */
	function seek(from: number, step: 1 | -1): number {
		for (let i = from; i >= 0 && i < folders.length; i += step) {
			if (!blocked.has(folders[i].path)) return i;
		}
		return -1;
	}

	function moveTo(index: number) {
		if (index < 0) return;
		highlight = folders[index].path;
		void tick().then(() => document.getElementById(`${uid}-o${index}`)?.scrollIntoView({ block: 'nearest' }));
	}

	function onKeydown(e: KeyboardEvent) {
		if (e.altKey || e.ctrlKey || e.metaKey) return;
		switch (e.key) {
			case 'ArrowDown':
				moveTo(seek(activeIndex + 1, 1));
				break;
			case 'ArrowUp':
				moveTo(activeIndex < 0 ? seek(folders.length - 1, -1) : seek(activeIndex - 1, -1));
				break;
			case 'Home':
				moveTo(seek(0, 1));
				break;
			case 'End':
				moveTo(seek(folders.length - 1, -1));
				break;
			case 'ArrowRight':
			case 'Enter':
				if (activeIndex < 0) return;
				enter(folders[activeIndex]);
				break;
			case 'ArrowLeft':
			case 'Backspace':
				if (!loc) return;
				up();
				break;
			default:
				return;
		}
		e.preventDefault();
	}
</script>

<div class="picker">
	<nav class="crumbs" aria-label="Picker location">
		{#each shownCrumbs as crumb, i (crumb?.path ?? '…')}
			{#if i > 0}<span class="sep" aria-hidden="true"><Icon name="chevron-right" size={16} /></span>{/if}
			{#if crumb === null}
				<span class="gap" aria-hidden="true">…</span>
			{:else if crumb.path === loc}
				<span class="crumb here truncate" aria-current="location">{crumb.name}</span>
			{:else}
				<button class="crumb truncate" type="button" onclick={() => load(crumb.path)}>{crumb.name}</button>
			{/if}
		{/each}
	</nav>

	<!-- The list keeps focus; rows are reached with the arrow keys (aria-activedescendant). -->
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<div
		bind:this={list}
		class="list"
		role="listbox"
		tabindex="0"
		aria-label="Folders in {crumbs[crumbs.length - 1].name}"
		aria-busy={loading}
		aria-activedescendant={activeIndex >= 0 ? `${uid}-o${activeIndex}` : undefined}
		onkeydown={onKeydown}
		onmousedown={(e) => {
			// Rows don't take focus; the list does.
			if (e.target instanceof Element && e.target.closest('button.retry')) return;
			e.preventDefault();
			list?.focus();
		}}
		onclick={(e) => {
			// Empty space: back to "this folder".
			if (e.target === list) highlight = null;
		}}
	>
		{#if error !== null}
			<div class="note" role="alert">
				<p>Couldn’t load the folders. {error}</p>
				<button class="btn btn-text btn-sm retry" type="button" onclick={() => load(loc)}>Try again</button>
			</div>
		{:else if loading}
			{#if slow}<div class="note"><span class="spinner" role="status" aria-label="Loading folders"></span></div>{/if}
		{:else if folders.length === 0}
			<p class="note">No folders in here.</p>
		{:else}
			{#each folders as folder, i (folder.path)}
				{@const off = blocked.has(folder.path)}
				<div
					id="{uid}-o{i}"
					class="row"
					class:active={folder.path === highlight}
					role="option"
					tabindex="-1"
					aria-selected={folder.path === highlight}
					aria-disabled={off ? 'true' : undefined}
					title={off ? 'This folder is being moved' : undefined}
					onclick={() => {
						if (!off) highlight = highlight === folder.path ? null : folder.path;
					}}
					ondblclick={() => enter(folder)}
				>
					<span class="icon"><Icon name="folder" filled /></span>
					<span class="name truncate">{folder.name}</span>
					{#if !off}
						<button
							class="into"
							type="button"
							tabindex="-1"
							aria-hidden="true"
							onclick={(e) => {
								e.stopPropagation();
								enter(folder);
							}}
						>
							<Icon name="chevron-right" />
						</button>
					{/if}
				</div>
			{/each}
		{/if}
	</div>
</div>

<style>
	.picker {
		display: flex;
		flex-direction: column;
		height: 320px;
		max-height: 50dvh;
		overflow: hidden;
		border: 1px solid var(--border);
		border-radius: var(--r-md);
		color: var(--text);
	}

	.crumbs {
		display: flex;
		flex: none;
		align-items: center;
		min-height: 40px;
		padding: 0 var(--s-2);
		border-bottom: 1px solid var(--border);
		font-size: var(--text-md);
		line-height: var(--leading-md);
	}

	.crumb {
		flex: 0 1 auto;
		height: 32px;
		padding: 0 var(--s-2);
		border-radius: var(--r-sm);
		color: var(--text-2);
		line-height: 32px;
	}

	.crumb.here {
		color: var(--text);
		font-weight: 500;
	}

	.sep,
	.gap {
		flex: none;
		color: var(--text-3);
	}

	.gap {
		padding: 0 var(--s-1);
	}

	.list {
		flex: 1;
		min-height: 0;
		padding: var(--s-1) 0;
		overflow-y: auto;
		overscroll-behavior: contain;
	}

	.list:focus-visible {
		outline-offset: -2px;
		border-radius: 0 0 var(--r-md) var(--r-md);
	}

	/* The highlight follows the keyboard: it never animates (spec 11). */
	.row {
		display: flex;
		align-items: center;
		gap: var(--s-3);
		height: 40px;
		padding: 0 var(--s-1) 0 var(--s-3);
		cursor: default;
		user-select: none;
	}

	.row:focus {
		outline: none;
	}

	.icon {
		display: inline-flex;
		color: var(--t-folder);
	}

	.name {
		flex: 1;
	}

	.row.active {
		background: var(--accent-container);
		color: var(--on-accent-container);
	}

	.row[aria-disabled='true'] {
		opacity: var(--disabled-opacity);
	}

	.into {
		display: grid;
		flex: none;
		place-items: center;
		width: 32px;
		height: 32px;
		border-radius: var(--r-full);
		color: inherit;
	}

	.note {
		display: grid;
		justify-items: center;
		gap: var(--s-2);
		padding: var(--s-6) var(--s-4);
		color: var(--text-2);
		text-align: center;
	}

	@media (hover: hover) and (pointer: fine) {
		.crumb:not(.here):hover,
		.row:not(.active, [aria-disabled='true']):hover {
			background: var(--surface-2);
		}

		.into:hover {
			background: color-mix(in srgb, currentColor 12%, transparent);
		}
	}

	@media (pointer: coarse) {
		.row {
			height: 48px;
		}

		.into {
			width: 44px;
			height: 44px;
		}
	}

	@media (forced-colors: active) {
		.row.active {
			outline: 2px solid Highlight;
			outline-offset: -2px;
		}

		.row[aria-disabled='true'] {
			color: GrayText;
			opacity: 1;
		}
	}
</style>
