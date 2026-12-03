<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { goto, pushState } from '$app/navigation';
	import { page } from '$app/state';
	import { takeEnterNav } from '#lib/collection.ts';
	import { familyKeys } from '#lib/files.ts';
	import { folderHref, formatCount, nameOf, searchHref } from '#lib/format.ts';
	import { dropTarget, fileDrag, itemDrag } from '#lib/state/dnd.ts';
	import { listing } from '#lib/state/listing.svelte.ts';
	import { menu } from '#lib/state/menu.svelte.ts';
	import { emptyMenu } from '#lib/state/menus.ts';
	import { lastInput } from '#lib/state/modality.ts';
	import { prefs } from '#lib/state/prefs.svelte.ts';
	import { selection } from '#lib/state/selection.svelte.ts';
	import { session } from '#lib/state/session.svelte.ts';
	import { ui } from '#lib/state/ui.svelte.ts';
	import type { Entry } from '#lib/types.ts';
	import Breadcrumbs from './Breadcrumbs.svelte';
	import EmptyState from './EmptyState.svelte';
	import FileGrid from './FileGrid.svelte';
	import FileList from './FileList.svelte';
	import FilterChips from './FilterChips.svelte';
	import Icon from './Icon.svelte';
	import ListingSkeleton from './ListingSkeleton.svelte';
	import NewButton from './NewButton.svelte';
	import ResultsTitle from './ResultsTitle.svelte';
	import SearchBox from './SearchBox.svelte';
	import SelectionBar from './SelectionBar.svelte';
	import { tooltip } from './Tooltip.svelte';
	import ViewControls from './ViewControls.svelte';

	// The content area: the toolbar (path on the left; Upload, search and the
	// view controls on the right), the filter tabs, and the scroll region with
	// the collection or whatever stands in for it. `listing` does the fetching.

	const SKELETON_DELAY_MS = 150;

	// From 1024px the Upload button is in the toolbar; below, the shell floats a New button.
	const desktop = new MediaQuery('(min-width: 1024px)');

	let scroller = $state<HTMLElement>();
	let showSkeleton = $state(false);

	/** Keyed lists must never see a path twice, whatever the server sends. */
	function unique(entries: Entry[]): Entry[] {
		const seen = new Set<string>();
		const out = entries.filter((e) => !seen.has(e.path) && seen.add(e.path));
		return out.length === entries.length ? entries : out;
	}

	const folders = $derived(unique(listing.folders));
	const files = $derived(unique(listing.files));
	const visible = $derived(unique(listing.visible));
	const total = $derived(visible.length);

	const isSearch = $derived(listing.isSearch);
	const smart = $derived(isSearch && listing.mode === 'smart');
	const error = $derived(listing.error);
	const pending = $derived(listing.loading && listing.raw.length === 0 && !error);
	const hasTitle = $derived(isSearch || listing.isRecent);
	const viewName = $derived(
		isSearch ? (smart ? `Photos like “${listing.query}”` : `Results for “${listing.query}”`) : listing.folderName
	);
	// A new place gets a fresh view (scroll position, rendered count); refining a search does not.
	const viewKey = $derived(isSearch ? `search:${listing.mode}` : listing.isRecent ? 'recent' : `folder:${listing.path}`);
	const filterLabel = $derived(familyKeys.find((k) => k.id === listing.filter)?.label ?? '');
	const canWrite = $derived(!session.readOnly);

	// Skeletons only once the request has run for 150ms.
	$effect(() => {
		if (!pending) return;
		const timer = setTimeout(() => (showSkeleton = true), SKELETON_DELAY_MS);
		return () => {
			clearTimeout(timer);
			showSkeleton = false;
		};
	});

	$effect(() => {
		void viewKey;
		if (!scroller) return;
		scroller.scrollTop = 0;
	});

	// A folder opened with Enter hands focus to the first item of the new listing,
	// or to the empty state's action. Opening by pointer leaves focus alone.
	let wasLoading = false;
	$effect(() => {
		const loading = listing.loading;
		untrack(() => {
			if (wasLoading && !loading && takeEnterNav()) {
				const first = listing.visible[0];
				if (first) ui.focusItem(first.path);
				else void tick().then(() => scroller?.querySelector<HTMLElement>('[data-empty-action]')?.focus());
			}
			wasLoading = loading;
		});
	});

	// Touch: entering selection mode pushes a history entry, so the system Back
	// button leaves it; clearing the selection any other way pops that entry.
	type SelectState = { selecting?: boolean };
	let pushedAt = '';
	let wasSelecting = false;
	$effect(() => {
		const count = selection.count;
		const touchSelecting = selection.selecting;
		const selecting = (page.state as SelectState).selecting === true;
		untrack(() => {
			if (wasSelecting && !selecting) {
				// Back was pressed.
				if (count > 0) selection.clear();
			} else if (touchSelecting && !selecting) {
				const state: SelectState = { ...page.state, selecting: true };
				pushState('', state);
				pushedAt = location.href;
			} else if (count === 0 && selecting && location.href === pushedAt) {
				history.back();
			}
			wasSelecting = selecting;
		});
	});

	const inItem = (e: Event) => e.target instanceof Element && e.target.closest('[data-item-path], button, a, input') !== null;

	// Empty space and section headings clear the selection.
	function onClick(e: MouseEvent) {
		if (inItem(e) || selection.count === 0) return;
		selection.clear();
	}

	function onContextMenu(e: MouseEvent) {
		// Items open their own menu; Shift asks for the browser's; touch has the kebabs.
		if (e.defaultPrevented || e.shiftKey || inItem(e) || lastInput() === 'touch') return;
		e.preventDefault();
		selection.clear();
		const keyboard = lastInput() === 'keyboard';
		const r = scroller?.getBoundingClientRect();
		menu.open(emptyMenu(), keyboard && r ? { x: r.left + 8, y: r.top + 8 } : { x: e.clientX, y: e.clientY }, {
			label: 'Folder actions'
		});
	}

	// The skip link lands on the scroll region: hand focus to the collection's tab stop.
	function onFocus(e: FocusEvent) {
		if (e.target !== scroller || lastInput() !== 'keyboard') return;
		scroller
			?.querySelector<HTMLElement>('[data-item-path][tabindex="0"], [data-empty-action]')
			?.focus({ preventScroll: true });
	}

	// File drags from the operating system: the outline and the pill.
	const dragOn = $derived(fileDrag.active && canWrite);
	const pillBlocked = $derived(isSearch && fileDrag.overDir === null);
	const pillText = $derived.by(() => {
		if (pillBlocked) return 'Open a folder to upload here';
		const dir = fileDrag.overDir ?? listing.targetDir;
		return `Drop to upload to ${dir ? nameOf(dir) : 'Library'}`;
	});

	const clearSearch = () => goto(folderHref(listing.path));
	const searchNames = () => goto(searchHref(listing.path, listing.query, 'name'));
	const retry = () => void listing.refresh();
	const upload = () => ui.pickFiles(listing.targetDir);
	const newFolder = () => (ui.dialog = { kind: 'newFolder', dir: listing.targetDir });
</script>

<div
	class="browser"
	class:dragover={dragOn}
	use:dropTarget={{
		dir: listing.targetDir,
		// Search results are not a place; and in Recent a dragged item has no "here" to land in.
		disabled: isSearch || (listing.isRecent && itemDrag.paths.length > 0)
	}}
>
	<div class="head">
		<div class="bar">
			<!-- Below 1024px the nav is a drawer. -->
			<button
				class="icon-btn menu-btn"
				type="button"
				aria-label="Open navigation"
				aria-haspopup="dialog"
				aria-expanded={ui.navOpen}
				use:tooltip={'Open navigation'}
				onclick={() => (ui.navOpen = true)}
			>
				<Icon name="menu" />
			</button>
			<div class="path">
				{#if selection.count > 0}
					<h1 class="visually-hidden">{viewName}</h1>
					<SelectionBar />
				{:else if hasTitle}
					<ResultsTitle />
				{:else}
					<h1 class="visually-hidden">{viewName}</h1>
					<Breadcrumbs />
				{/if}
			</div>
			{#if canWrite && desktop.current}
				<NewButton variant="toolbar" />
			{/if}
			<SearchBox />
			<ViewControls />
		</div>
		<FilterChips />
		{#if isSearch && listing.loading}
			<span class="bar-indeterminate progress" role="progressbar" aria-label="Searching"></span>
		{/if}
	</div>

	<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
	<div
		bind:this={scroller}
		id="files"
		class="scroll"
		class:list={prefs.view === 'list'}
		tabindex="-1"
		data-scroll-root
		aria-busy={listing.loading}
		onclick={onClick}
		onfocus={onFocus}
		oncontextmenu={onContextMenu}
	>
		{#if error}
			{#if isSearch && smart && error.status === 503}
				<EmptyState
					icon="alert"
					tone="danger"
					heading="Photo search isn’t available right now"
					body="The ML service isn’t responding."
				>
					<button type="button" class="btn btn-tonal" data-empty-action onclick={searchNames}>Search names instead</button>
				</EmptyState>
			{:else if isSearch}
				<EmptyState icon="alert" tone="danger" heading="Search failed" body={error.message}>
					<button type="button" class="btn btn-tonal" data-empty-action onclick={retry}>Try again</button>
					{#if smart}
						<button type="button" class="btn btn-text" onclick={searchNames}>Search names instead</button>
					{/if}
					<button type="button" class="btn btn-text" onclick={clearSearch}>Clear search</button>
				</EmptyState>
			{:else if error.status === 404}
				<EmptyState
					icon="alert"
					tone="danger"
					heading="This folder doesn’t exist"
					body="It may have been moved, renamed or deleted."
				>
					<a class="btn btn-tonal" data-empty-action href="/">Go to Library</a>
				</EmptyState>
			{:else if error.status === 403}
				<EmptyState
					icon="alert"
					tone="danger"
					heading="Kestrel can’t open this folder"
					body="The server doesn’t have permission to read it."
				>
					<a class="btn btn-tonal" data-empty-action href="/">Go to Library</a>
				</EmptyState>
			{:else if error.status === 400}
				<EmptyState icon="alert" tone="danger" heading="That’s a file, not a folder">
					<a class="btn btn-tonal" data-empty-action href="/">Go to Library</a>
				</EmptyState>
			{:else}
				<EmptyState
					icon="alert"
					tone="danger"
					heading={listing.isRecent ? 'Couldn’t load recent files' : 'Couldn’t load this folder'}
					body={error.message}
				>
					<button type="button" class="btn btn-tonal" data-empty-action aria-disabled={listing.loading} onclick={retry}>
						Try again
					</button>
				</EmptyState>
			{/if}
		{:else if pending}
			{#if showSkeleton}<ListingSkeleton view={prefs.view} />{/if}
		{:else if total === 0}
			{#if listing.filter !== null && listing.raw.length > 0}
				<EmptyState icon="filter" heading="No {filterLabel} here">
					<button type="button" class="btn btn-text" data-empty-action onclick={() => (listing.filter = null)}>
						Clear filter
					</button>
				</EmptyState>
			{:else if smart && !session.smartReady}
				<EmptyState
					icon="image"
					heading="Photo search is still getting ready"
					body="{formatCount(session.stats?.pendingEmbeds ?? 0)} photos left to process."
				>
					<button type="button" class="btn btn-tonal" data-empty-action onclick={searchNames}>Search names instead</button>
				</EmptyState>
			{:else if smart}
				<EmptyState
					icon="image"
					heading="No photos match “{listing.query}”"
					body="Try describing what’s in the picture another way, or search file names."
				>
					<button type="button" class="btn btn-tonal" data-empty-action onclick={searchNames}>Search names instead</button>
					<button type="button" class="btn btn-text" onclick={clearSearch}>Clear search</button>
				</EmptyState>
			{:else if isSearch}
				<EmptyState
					icon="search"
					heading="No files named “{listing.query}”"
					body="Kestrel searches file and folder names. Check the spelling or try fewer words."
				>
					<button type="button" class="btn btn-text" data-empty-action onclick={clearSearch}>Clear search</button>
				</EmptyState>
			{:else if listing.isRecent}
				<EmptyState icon="clock" heading="Nothing here yet" body="Files you add or change will show up here." />
			{:else if listing.path === ''}
				<EmptyState
					icon="library"
					heading="Your library is empty"
					body="Kestrel shows the folder it was pointed at when it was set up. Add files to that folder on the server, or upload some here."
				>
					{#if canWrite}
						<button type="button" class="btn btn-filled" data-empty-action onclick={upload}>Upload files</button>
						<button type="button" class="btn btn-text" onclick={newFolder}>New folder</button>
					{/if}
				</EmptyState>
			{:else}
				<EmptyState
					icon="folder"
					heading="This folder is empty"
					body={canWrite ? 'Drop files here, or upload some.' : undefined}
				>
					{#if canWrite}
						<button type="button" class="btn btn-tonal" data-empty-action onclick={upload}>Upload files</button>
						<button type="button" class="btn btn-text" onclick={newFolder}>New folder</button>
					{/if}
				</EmptyState>
			{/if}
		{:else}
			<div class="content" class:stale={isSearch && listing.loading}>
				{#key viewKey}
					{#if prefs.view === 'grid'}
						<FileGrid {folders} {files} showLocation={listing.showLocation} label={viewName} />
					{:else}
						<FileList entries={visible} showLocation={listing.showLocation} label={viewName} />
					{/if}
				{/key}
				{#if isSearch && listing.truncated}
					<p class="cap">
						Showing the first {formatCount(listing.raw.length)} matches. Try a more specific search.
					</p>
				{/if}
			</div>
		{/if}
	</div>

	<div class="pill" class:show={dragOn} class:blocked={pillBlocked} aria-hidden="true">
		{#if !pillBlocked}<Icon name="file-upload" />{/if}
		<span class="truncate">{pillText}</span>
	</div>
</div>

<style>
	.browser {
		position: relative;
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
		min-height: 0;
		height: 100%;
		overflow: hidden;
	}

	/* Header block: the toolbar, then the filter tabs when there are any. */

	.head {
		position: relative;
		flex: none;
	}

	/* The tab row is closed off by a hairline of its own; the toolbar's is permanent. */
	.head:has(> :global(.tabs)) {
		border-bottom: 1px solid var(--border);
	}

	/* The toolbar: --toolbar-h tall including its hairline, which the nav's
	   brand row and the details header line up with. */
	.bar {
		display: flex;
		align-items: center;
		gap: var(--s-2);
		box-sizing: content-box;
		height: calc(var(--toolbar-h) - 1px);
		padding: env(safe-area-inset-top) calc(var(--s-3) + env(safe-area-inset-right)) 0 var(--s-5);
		border-bottom: 1px solid var(--border);
	}

	.path {
		display: flex;
		flex: 1;
		align-items: center;
		min-width: 0;
	}

	.menu-btn {
		display: none;
	}

	.progress {
		position: absolute;
		inset: auto 0 -1px;
		border-radius: 0;
	}

	/* Scroll region */

	.scroll {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-height: 0;
		overflow-x: hidden;
		overflow-y: auto;
		overscroll-behavior: contain;
		padding-bottom: var(--s-6);
		outline: none;
	}

	/* List rows run edge to edge. */
	.scroll.list {
		padding-inline: 0;
	}

	.scroll > :global(.empty) {
		padding-inline: var(--s-5);
	}

	.content {
		flex: none;
	}

	/* A search being refined: the previous results wait, dimmed. */
	.content.stale {
		opacity: 0.6;
	}

	.cap {
		padding: var(--s-4) var(--s-5) 0;
		color: var(--text-3);
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
	}

	/* File drag from the operating system */

	.browser.dragover::after {
		content: '';
		position: absolute;
		inset: 0;
		outline: 2px dashed var(--accent);
		outline-offset: -4px;
		pointer-events: none;
	}

	.pill {
		position: absolute;
		left: 50%;
		bottom: var(--s-6);
		display: flex;
		align-items: center;
		gap: var(--s-2);
		max-width: calc(100% - var(--s-8));
		height: 36px;
		padding: 0 var(--s-4) 0 var(--s-3);
		border-radius: var(--r-md);
		background: var(--accent);
		color: var(--on-accent);
		box-shadow: var(--shadow-2);
		font-weight: 500;
		pointer-events: none;
		opacity: 0;
		visibility: hidden;
		transform: translate(-50%, calc(var(--s-2) * var(--motion)));
		transition:
			opacity var(--dur-pill-out) var(--ease-out),
			transform var(--dur-pill-out) var(--ease-out),
			visibility 0s linear var(--dur-pill-out);
	}

	.pill.show {
		opacity: 1;
		visibility: visible;
		transform: translate(-50%, 0);
		transition:
			opacity var(--dur-pill-in) var(--ease-out),
			transform var(--dur-pill-in) var(--ease-out);
	}

	.pill.blocked {
		padding-left: var(--s-4);
		background: var(--inverse);
		color: var(--on-inverse);
	}

	/* Room for the New button that floats over the corner below 1024px. */
	@media (max-width: 1023px) {
		.scroll {
			padding-bottom: calc(var(--s-12) * 2);
		}

		.bar {
			padding-left: calc(var(--s-5) + env(safe-area-inset-left));
		}

		.menu-btn {
			display: inline-grid;
			/* Its icon, not its box, sits on the content inset. */
			margin-left: calc(-1 * var(--s-2));
		}
	}

	/* Phones: two rows. Menu button and search, then the path and the view controls. */
	@media (max-width: 767px) {
		.bar {
			display: grid;
			grid-template-columns: auto minmax(0, 1fr) auto;
			grid-template-areas:
				'menu search search'
				'path path controls';
			gap: var(--s-1) var(--s-2);
			height: auto;
			padding: calc(var(--s-1) + env(safe-area-inset-top)) calc(var(--s-2) + env(safe-area-inset-right)) var(--s-1)
				calc(var(--s-4) + env(safe-area-inset-left));
		}

		.menu-btn {
			grid-area: menu;
			align-self: start;
		}

		.bar > :global([role='search']) {
			grid-area: search;
			/* The box grows a second line for the search modes; the button stays on the first. */
			align-self: start;
		}

		.path {
			grid-area: path;
			min-height: 44px;
		}

		.bar > :global(.controls) {
			grid-area: controls;
		}

		.scroll > :global(.empty) {
			padding-inline: var(--s-4);
		}

		.cap {
			padding-inline: var(--s-3);
		}
	}

	@media (forced-colors: active) {
		.browser.dragover::after {
			outline-color: Highlight;
		}

		.pill {
			border: 1px solid CanvasText;
		}
	}
</style>
