<script lang="ts">
	import { onDestroy } from 'svelte';
	import { afterNavigate, goto } from '$app/navigation';
	import { page } from '$app/state';
	import { folderHref, searchHref } from '#lib/format.ts';
	import { listing } from '#lib/state/listing.svelte.ts';
	import { session } from '#lib/state/session.svelte.ts';
	import type { SearchMode } from '#lib/types.ts';
	import Icon from './Icon.svelte';
	import { tooltip } from './Tooltip.svelte';

	// The search field. The URL holds the search (`?path=&q=&mode=`) and
	// `listing` loads whatever the URL names, discarding stale responses; this
	// component only decides when the URL changes.

	/** Names search runs this long after the last keystroke… */
	const LIVE_MS = 250;
	/** …once there are this many characters. Enter searches any length. */
	const LIVE_MIN = 2;

	const modes: { id: SearchMode; label: string }[] = [
		{ id: 'name', label: 'Names' },
		{ id: 'smart', label: 'Photos' }
	];

	let root = $state<HTMLElement>();
	let input = $state<HTMLInputElement>();
	let text = $state(listing.query);
	let mode = $state<SearchMode>(listing.isSearch ? listing.mode : 'name');
	let focused = $state(false);

	let timer: ReturnType<typeof setTimeout> | undefined;
	/** The URL this box last asked for, until that navigation lands. */
	let asked: string | null = null;

	const hasModes = $derived(session.mlState !== 'off');
	/** Without ML there is only names search, whatever an old URL says. */
	const effMode = $derived<SearchMode>(hasModes ? mode : 'name');
	/** Why Photos can't be chosen right now, or null when it can. */
	const photosBlocked = $derived.by(() => {
		if (session.smartReady) return null;
		if (session.mlState === 'loading') return 'Photo search is starting up';
		if (session.mlState === 'down') return 'Photo search is unavailable right now';
		return 'Photo search is still getting ready';
	});

	// Any navigation that didn't start here (a folder link, Back, Clear search
	// elsewhere) drops a pending search and puts the URL's query in the field.
	afterNavigate(() => {
		const here = page.url.pathname + page.url.search;
		if (asked !== null && here === asked) {
			asked = null;
			return;
		}
		asked = null;
		clearTimeout(timer);
		text = listing.query;
		if (listing.isSearch) mode = listing.mode;
	});

	onDestroy(() => clearTimeout(timer));

	function navigate(href: string, replace: boolean) {
		asked = href;
		// `reset: false` leaves focus in the field while results change under it.
		void goto(href, { replace, reset: false });
	}

	/** Back to the folder the search started from. */
	function leave() {
		clearTimeout(timer);
		if (listing.isSearch) navigate(folderHref(listing.path), false);
		// A search this box asked for hasn't landed yet: stay where we are instead.
		else if (asked !== null) navigate(page.url.pathname + page.url.search, true);
	}

	/**
	 * Put the field's text in the URL. The first search from a folder adds a
	 * history entry; refinements replace it. `again` (Enter) re-runs a search
	 * that is already showing.
	 */
	function search(again: boolean) {
		clearTimeout(timer);
		const q = text.trim();
		if (!q) {
			leave();
			return;
		}
		if (listing.isSearch && q === listing.query && effMode === listing.mode) {
			if (again) void listing.refresh();
			return;
		}
		navigate(searchHref(listing.path, q, effMode), listing.isSearch);
	}

	function onInput(e: Event & { currentTarget: HTMLInputElement }) {
		clearTimeout(timer);
		text = e.currentTarget.value;
		const q = text.trim();
		if (!q) {
			leave();
			return;
		}
		// Photos costs an embedding per query: Enter only. Short text doesn't start
		// a search, but a search already showing follows the field.
		if (effMode !== 'name' || (q.length < LIVE_MIN && !listing.isSearch)) return;
		timer = setTimeout(() => search(false), LIVE_MS);
	}

	function clear() {
		text = '';
		leave();
		input?.focus();
	}

	function onInputKeydown(e: KeyboardEvent) {
		if (e.isComposing) return;
		if (e.key === 'Enter') {
			e.preventDefault();
			search(true);
		} else if (e.key === 'Escape') {
			e.preventDefault();
			// With text: clear it and leave the search. Empty: step out of the field.
			if (text) {
				text = '';
				leave();
			} else {
				input?.blur();
			}
		}
	}

	function setMode(next: SearchMode) {
		if (next === mode) return;
		if (next === 'smart' && photosBlocked) return;
		mode = next;
		// A query that is already there runs again in the new mode.
		if (text.trim()) search(false);
	}

	function onModesKeydown(e: KeyboardEvent) {
		const delta = e.key === 'ArrowRight' || e.key === 'ArrowDown' ? 1 : e.key === 'ArrowLeft' || e.key === 'ArrowUp' ? -1 : 0;
		if (!delta) return;
		e.preventDefault();
		const next = modes[(modes.findIndex((m) => m.id === mode) + delta + modes.length) % modes.length];
		// Focus lands on Photos even when it can't be chosen, so its tooltip can say why.
		root?.querySelector<HTMLElement>(`[data-mode="${next.id}"]`)?.focus();
		setMode(next.id);
	}
</script>

<div
	bind:this={root}
	class="search"
	class:show-row={focused || listing.isSearch}
	role="search"
	onfocusin={() => (focused = true)}
	onfocusout={(e) => {
		if (!(e.relatedTarget instanceof Node) || !root?.contains(e.relatedTarget)) focused = false;
	}}
>
	<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
	<div
		class="field"
		onclick={(e) => {
			// The whole pill is the field: a click on its padding goes to the input.
			if (e.target === e.currentTarget) input?.focus();
		}}
	>
		<span class="glass"><Icon name="search" /></span>
		<input
			bind:this={input}
			bind:value={text}
			id="search-input"
			type="search"
			aria-label="Search"
			placeholder={effMode === 'smart' ? 'Describe a photo' : 'Search file names'}
			autocomplete="off"
			autocapitalize="off"
			spellcheck="false"
			enterkeyhint="search"
			oninput={onInput}
			onkeydown={onInputKeydown}
		/>
		{#if text}
			<button
				class="icon-btn icon-btn-sm on-2 clear"
				type="button"
				aria-label="Clear search"
				use:tooltip={'Clear search'}
				onclick={clear}
			>
				<Icon name="x" />
			</button>
		{/if}
		{#if hasModes}
			<!-- Pressing a segment must not take focus from the input (and close the phone keyboard). -->
			<div
				class="modes"
				role="radiogroup"
				tabindex="-1"
				aria-label="Search in"
				onkeydown={onModesKeydown}
				onmousedown={(e) => e.preventDefault()}
			>
				{#each modes as m (m.id)}
					{@const blocked = m.id === 'smart' ? photosBlocked : null}
					<button
						class="segment"
						type="button"
						role="radio"
						aria-checked={mode === m.id}
						aria-disabled={blocked ? 'true' : undefined}
						tabindex={mode === m.id ? 0 : -1}
						data-mode={m.id}
						use:tooltip={blocked}
						onclick={() => setMode(m.id)}
					>
						{m.label}{#if blocked}<span class="visually-hidden">, unavailable: {blocked}</span>{/if}
					</button>
				{/each}
			</div>
		{/if}
	</div>
</div>

<style>
	.search {
		flex: 1;
		min-width: 0;
		max-width: 720px;
		margin: 0 auto;
	}

	.field {
		display: flex;
		align-items: center;
		height: 48px;
		padding: 0 var(--s-1) 0 var(--s-4);
		border: 1px solid transparent;
		border-radius: var(--r-full);
		background: var(--surface-2);
		cursor: text;
		transition:
			background-color var(--dur-hover) var(--ease-out),
			box-shadow var(--dur-hover) var(--ease-out);
	}

	/* The ring is drawn on the pill, not on the bare input. */
	.field:has(input:focus) {
		background: var(--surface);
		box-shadow: var(--shadow-1);
		outline: 2px solid var(--focus);
		outline-offset: 0;
	}

	.glass {
		display: inline-flex;
		flex: none;
		color: var(--text-2);
		pointer-events: none;
	}

	input {
		flex: 1;
		min-width: 0;
		height: 100%;
		padding: 0 var(--s-3);
		border: 0;
		background: none;
		color: var(--text);
		font-size: var(--text-lg);
		line-height: var(--leading-lg);
		outline: none;
		appearance: none;
	}

	.clear {
		margin-right: var(--s-1);
	}

	.modes {
		display: flex;
		flex: none;
		align-items: center;
		height: 40px;
		padding: 0 var(--s-1);
		border-radius: var(--r-full);
		background: var(--surface-3);
		cursor: default;
		outline: none;
	}

	.segment {
		position: relative;
		flex: 1;
		height: 32px;
		padding: 0 var(--s-3);
		border: 1px solid transparent;
		border-radius: var(--r-full);
		color: var(--text-2);
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
		font-weight: 500;
		white-space: nowrap;
		user-select: none;
	}

	.segment[aria-checked='true'] {
		background: var(--surface);
		box-shadow: var(--shadow-1);
		color: var(--text);
	}

	.segment[aria-disabled='true'] {
		opacity: var(--disabled-opacity);
	}

	/* Phones: the switch leaves the pill for a row of its own under the top bar,
	   while the field has focus or a search is showing. The top bar makes room. */
	@media (max-width: 767px) {
		.field {
			height: 40px;
			padding-left: var(--s-3);
		}

		.modes {
			display: none;
		}

		.show-row .modes {
			position: absolute;
			right: calc(var(--s-3) + env(safe-area-inset-right));
			bottom: 0;
			left: calc(var(--s-3) + env(safe-area-inset-left));
			display: flex;
			height: 40px;
			margin-bottom: var(--s-1);
		}

		.show-row .segment {
			height: 32px;
		}

		/* A 44px target inside the 44px row. */
		.show-row .segment::after {
			content: '';
			position: absolute;
			inset: -6px 0;
		}
	}

	@media (forced-colors: active) {
		.field,
		.modes {
			border: 1px solid CanvasText;
		}

		.segment[aria-checked='true'] {
			border-color: Highlight;
			outline: 2px solid Highlight;
			outline-offset: -2px;
		}
	}
</style>
