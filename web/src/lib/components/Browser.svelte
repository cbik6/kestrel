<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api, ApiError, errorMessage } from '#lib/api.ts';
	import { familyKeys, familyOf, type Family } from '#lib/files.ts';
	import { folderHref, formatBytes, formatCount, joinPath, parentOf } from '#lib/format.ts';
	import type { AuthStatus, Entry, SearchMode, Stats } from '#lib/types.ts';
	import FileView, { type Sort, type SortKey } from './FileView.svelte';
	import Icon from './Icon.svelte';
	import Preview from './Preview.svelte';
	import Rail from './Rail.svelte';
	import Viewer from './Viewer.svelte';

	let { status, onSignedOut }: { status: AuthStatus; onSignedOut: () => void } = $props();

	const path = $derived(page.url.searchParams.get('path') ?? '');
	const crumbs = $derived(
		path
			? path.split('/').map((name, i, parts) => ({ name, path: parts.slice(0, i + 1).join('/') }))
			: []
	);
	const folderName = $derived(crumbs.at(-1)?.name ?? 'Library');

	let entries = $state<Entry[]>([]);
	let rootFolders = $state<Entry[]>([]);
	let loading = $state(true);
	let error = $state('');
	let view = $state<'list' | 'pages'>(localStorage.getItem('kestrel.view') === 'pages' ? 'pages' : 'list');
	let sort = $state<Sort>({ key: 'name', desc: false });
	let filter = $state<Family | 'all'>('all');

	let query = $state('');
	let searchedFor = $state('');
	let mode = $state<SearchMode>('name');
	let results = $state<Entry[] | null>(null);
	let searching = $state(false);
	let searchInput = $state<HTMLInputElement>();

	let selectedPath = $state<string | null>(null);
	let viewing = $state(false);
	let viewerIndex = $state(0);
	let stats = $state<Stats | null>(null);
	let notice = $state('');
	let dragDepth = $state(0);
	let uploading = $state(0);
	let fileInput = $state<HTMLInputElement>();

	let creating = $state(false);
	let newName = $state('');
	let deleting = $state<Entry | null>(null);
	let confirmDialog = $state<HTMLDialogElement>();

	// Below 1100px the rail and the preview become sheets over the list.
	let narrow = $state(false);
	let railOpen = $state(false);
	let sheetOpen = $state(false);

	const readOnly = $derived(status.readOnly);
	const smartReady = $derived(status.mlEnabled && (stats?.mlAvailable ?? false));
	const source = $derived(results ?? entries);

	const collator = new Intl.Collator(undefined, { numeric: true, sensitivity: 'base' });
	const sorted = $derived.by(() => {
		const dir = sort.desc ? -1 : 1;
		return [...source].sort((a, b) => {
			if (a.isDir !== b.isDir) return a.isDir ? -1 : 1;
			let c = 0;
			if (sort.key === 'size') c = a.size - b.size;
			else if (sort.key === 'modified') c = Date.parse(a.modTime) - Date.parse(b.modTime);
			return (c || collator.compare(a.name, b.name)) * dir;
		});
	});

	// Type keys filter files; folders stay so you can keep walking the tree.
	const counts = $derived.by(() => {
		const m = new Map<Family, number>();
		for (const e of source) if (!e.isDir) m.set(familyOf(e), (m.get(familyOf(e)) ?? 0) + 1);
		return m;
	});
	const keys = $derived(familyKeys.filter((k) => counts.has(k.id)));
	const shown = $derived(
		filter === 'all' ? sorted : sorted.filter((e) => e.isDir || familyOf(e) === filter)
	);
	const files = $derived(shown.filter((e) => !e.isDir));
	const selected = $derived(source.find((e) => e.path === selectedPath) ?? null);
	const totalBytes = $derived(source.reduce((n, e) => n + (e.isDir ? 0 : e.size), 0));

	$effect(() => {
		localStorage.setItem('kestrel.view', view);
	});

	// A filter whose files are gone (new folder, new search) falls back to All.
	$effect(() => {
		if (filter !== 'all' && !counts.has(filter)) filter = 'all';
	});

	// Load the folder whenever the ?path= in the URL changes.
	$effect(() => {
		const p = path;
		untrack(() => {
			results = null;
			query = '';
			viewing = false;
			creating = false;
			selectedPath = null;
			sheetOpen = false;
			railOpen = false;
			load(p);
		});
	});

	onMount(() => {
		loadFolders();
		const mq = window.matchMedia('(max-width: 1099px)');
		const sync = () => {
			narrow = mq.matches;
			if (!narrow) railOpen = sheetOpen = false;
		};
		sync();
		mq.addEventListener('change', sync);
		return () => mq.removeEventListener('change', sync);
	});

	// Poll index progress: often while work is queued, rarely when idle.
	$effect(() => {
		let stopped = false;
		let timer: ReturnType<typeof setTimeout>;
		async function tick() {
			try {
				stats = await api.stats();
			} catch {
				// keep the last value
			}
			if (stopped) return;
			const busy = stats && (stats.scanning || stats.pendingThumbs > 0 || stats.pendingEmbeds > 0);
			timer = setTimeout(tick, busy ? 4000 : 30000);
		}
		tick();
		return () => {
			stopped = true;
			clearTimeout(timer);
		};
	});

	let loadSeq = 0;
	async function load(p: string) {
		const seq = ++loadSeq;
		loading = true;
		error = '';
		try {
			const res = await api.list(p);
			if (seq === loadSeq) entries = res.entries;
		} catch (e) {
			if (seq !== loadSeq) return;
			if (e instanceof ApiError && e.status === 401) onSignedOut();
			entries = [];
			error = errorMessage(e);
		} finally {
			if (seq === loadSeq) loading = false;
		}
	}

	async function loadFolders() {
		try {
			rootFolders = (await api.list('')).entries
				.filter((e) => e.isDir)
				.sort((a, b) => collator.compare(a.name, b.name));
		} catch {
			// the rail just stays as it was
		}
	}

	let noticeTimer: ReturnType<typeof setTimeout> | undefined;
	function flash(message: string) {
		notice = message;
		clearTimeout(noticeTimer);
		noticeTimer = setTimeout(() => (notice = ''), 4000);
	}

	function handleError(e: unknown) {
		if (e instanceof ApiError && e.status === 401) onSignedOut();
		else flash(errorMessage(e));
	}

	function select(e: Entry) {
		selectedPath = e.path;
		if (narrow && !e.isDir) sheetOpen = true;
	}

	function open(e: Entry) {
		if (e.isDir) {
			goto(folderHref(e.path));
			return;
		}
		selectedPath = e.path;
		viewerIndex = Math.max(0, files.findIndex((f) => f.path === e.path));
		viewing = true;
	}

	function closeViewer() {
		const at = files[viewerIndex];
		if (at) selectedPath = at.path;
		viewing = false;
	}

	function sortBy(key: SortKey) {
		sort = sort.key === key ? { key, desc: !sort.desc } : { key, desc: key !== 'name' };
	}

	async function runSearch(q: string) {
		searching = true;
		try {
			results = (await api.search(q, mode)).entries;
			searchedFor = q;
			selectedPath = null;
		} catch (e) {
			handleError(e);
		} finally {
			searching = false;
		}
	}

	function submitSearch(event: SubmitEvent) {
		event.preventDefault();
		const q = query.trim();
		if (q) runSearch(q);
		else clearSearch();
	}

	function clearSearch() {
		query = '';
		results = null;
		selectedPath = null;
	}

	async function refresh() {
		if (results) await runSearch(searchedFor);
		else await load(path);
		if (!path || results) loadFolders();
	}

	function validName(name: string): boolean {
		if (name.includes('/') || name.includes('\\') || name === '.' || name === '..') {
			flash('Names can’t contain slashes or be “.” or “..”.');
			return false;
		}
		return true;
	}

	async function createFolder(event: SubmitEvent) {
		event.preventDefault();
		const name = newName.trim();
		if (!name || !validName(name)) return;
		try {
			const made = await api.mkdir(joinPath(path, name));
			creating = false;
			newName = '';
			await refresh();
			selectedPath = made.path;
		} catch (e) {
			handleError(e);
		}
	}

	async function rename(e: Entry, name: string): Promise<boolean> {
		if (!validName(name)) return false;
		try {
			const moved = await api.rename(e.path, joinPath(parentOf(e.path), name));
			await refresh();
			selectedPath = moved.path;
			return true;
		} catch (err) {
			handleError(err);
			return false;
		}
	}

	function askDelete(e: Entry) {
		deleting = e;
		confirmDialog?.showModal();
	}

	async function confirmDelete(event: SubmitEvent) {
		event.preventDefault();
		const e = deleting;
		confirmDialog?.close();
		if (!e) return;
		try {
			await api.remove(e.path);
			if (selectedPath === e.path) selectedPath = null;
			sheetOpen = false;
			flash(`Deleted “${e.name}”`);
			await refresh();
		} catch (err) {
			handleError(err);
		}
	}

	async function upload(list: File[]) {
		if (list.length === 0 || readOnly || results) return;
		uploading = list.length;
		try {
			await api.upload(path, list);
			flash(`Uploaded ${list.length} file${list.length === 1 ? '' : 's'} to ${folderName}`);
			await load(path);
		} catch (e) {
			handleError(e);
		} finally {
			uploading = 0;
		}
	}

	function onPicked() {
		if (!fileInput) return;
		upload([...(fileInput.files ?? [])]);
		fileInput.value = '';
	}

	const draggingFiles = (e: DragEvent) => e.dataTransfer?.types.includes('Files') ?? false;
	function onDragEnter(e: DragEvent) {
		if (draggingFiles(e)) dragDepth++;
	}
	function onDragLeave(e: DragEvent) {
		if (draggingFiles(e)) dragDepth = Math.max(0, dragDepth - 1);
	}
	function onDragOver(e: DragEvent) {
		if (draggingFiles(e)) e.preventDefault();
	}
	function onDrop(e: DragEvent) {
		if (!draggingFiles(e)) return;
		e.preventDefault();
		dragDepth = 0;
		upload([...(e.dataTransfer?.files ?? [])]);
	}

	async function rescan() {
		try {
			await api.rescan();
			flash('Rescan started');
		} catch (e) {
			handleError(e);
		}
	}

	async function signOut() {
		try {
			await api.logout();
		} finally {
			onSignedOut();
		}
	}

	// "/" jumps to search; Escape backs out one level: sheet, selection, search.
	function onWindowKeydown(e: KeyboardEvent) {
		if (viewing || confirmDialog?.open || e.defaultPrevented) return;
		const typing = e.target instanceof HTMLElement && e.target.closest('input, textarea, select');
		if (e.key === '/' && !typing) {
			e.preventDefault();
			searchInput?.focus();
		} else if (e.key === 'Escape' && !typing) {
			if (railOpen) railOpen = false;
			else if (sheetOpen) sheetOpen = false;
			else if (creating) creating = false;
			else if (selectedPath) selectedPath = null;
			else if (results) clearSearch();
		}
	}
</script>

<svelte:window onkeydown={onWindowKeydown} />

<div
	class="app"
	class:rail-open={railOpen}
	class:sheet-open={sheetOpen && selected}
	role="presentation"
	ondragenter={onDragEnter}
	ondragleave={onDragLeave}
	ondragover={onDragOver}
	ondrop={onDrop}
>
	<aside class="rail-wrap" inert={narrow && !railOpen}>
		<Rail {path} folders={rootFolders} {stats} {status} onRescan={rescan} onSignOut={signOut} />
	</aside>

	<button
		class="scrim"
		aria-label="Close"
		tabindex="-1"
		onclick={() => (railOpen = sheetOpen = false)}
	></button>

	<section class="main" inert={narrow && (railOpen || sheetOpen)}>
		<header class="top">
			<button class="key icon quiet menu" aria-label="Open folders" onclick={() => (railOpen = true)}>
				<Icon name="menu" />
			</button>
			<form class="search" role="search" onsubmit={submitSearch}>
				<Icon name={mode === 'smart' ? 'sparkle' : 'search'} size={17} />
				<input
					bind:this={searchInput}
					bind:value={query}
					type="search"
					aria-label="Search"
					placeholder={mode === 'smart' ? 'Describe a photo or video' : 'Search file and folder names'}
				/>
				{#if status.mlEnabled}
					<div class="modes" role="group" aria-label="Search mode">
						<button type="button" aria-pressed={mode === 'name'} onclick={() => (mode = 'name')}>Names</button>
						<button
							type="button"
							aria-pressed={mode === 'smart'}
							disabled={!smartReady}
							title={smartReady
								? 'Search photos and videos by what’s in them'
								: 'The ML service is starting or unavailable'}
							onclick={() => (mode = 'smart')}>Photos</button
						>
					</div>
				{/if}
				<kbd aria-hidden="true">/</kbd>
			</form>
			{#if !readOnly && !results}
				<button class="key wide-only" onclick={() => (creating = true)}>
					<Icon name="folder-plus" size={16} /> New folder
				</button>
				<button
					class="key signal"
					onclick={() => fileInput?.click()}
					disabled={uploading > 0}
					aria-label={uploading ? `Uploading ${uploading} files` : 'Upload'}
				>
					<Icon name="upload" size={16} />
					<span class="wide-only">{uploading ? `Uploading ${formatCount(uploading)}…` : 'Upload'}</span>
				</button>
				<input type="file" multiple hidden bind:this={fileInput} onchange={onPicked} />
			{/if}
		</header>

		<div class="head">
			<div class="where">
				{#if results}
					<div class="query">
						<h1>“{searchedFor}”</h1>
						<button class="key quiet clear" onclick={clearSearch}>
							<Icon name="x" size={15} /> Clear search
						</button>
					</div>
				{:else}
					<nav class="crumbs" aria-label="Folder path">
						<a href="/">Library</a>
						{#each crumbs.slice(0, -1) as c (c.path)}
							<span aria-hidden="true">/</span>
							<a href={folderHref(c.path)}>{c.name}</a>
						{/each}
						{#if crumbs.length}<span aria-hidden="true">/</span>{/if}
					</nav>
					<h1>{folderName}</h1>
				{/if}
			</div>
			<p class="totals">
				<span>
					{formatCount(source.length)} {results ? 'result' : 'item'}{source.length === 1 ? '' : 's'}{results
						? ` · ${mode === 'smart' ? 'photo search' : 'names'}`
						: ''}
				</span>
				<span>{formatBytes(totalBytes)}</span>
			</p>
		</div>

		<div class="controls">
			<div class="keys" role="group" aria-label="Show file types">
				<button class="key type" aria-pressed={filter === 'all'} onclick={() => (filter = 'all')}>
					<span>All</span><small>{formatCount(source.length)}</small>
				</button>
				{#each keys as k (k.id)}
					<button
						class="key type"
						style:--c="var(--t-{k.id})"
						aria-pressed={filter === k.id}
						onclick={() => (filter = filter === k.id ? 'all' : k.id)}
					>
						<i aria-hidden="true"></i><span>{k.label}</span><small>{formatCount(counts.get(k.id) ?? 0)}</small>
					</button>
				{/each}
			</div>
			<div class="views" role="group" aria-label="View">
				<button class="key icon" aria-pressed={view === 'list'} aria-label="List" title="List" onclick={() => (view = 'list')}>
					<Icon name="list" size={16} />
				</button>
				<button class="key icon" aria-pressed={view === 'pages'} aria-label="Pages" title="Pages" onclick={() => (view = 'pages')}>
					<Icon name="grid" size={16} />
				</button>
			</div>
		</div>

		<div class="content" class:busy={searching || (loading && entries.length > 0)}>
			{#if creating}
				<form class="new-folder" onsubmit={createFolder}>
					<Icon name="folder-plus" size={18} />
					<label class="visually-hidden" for="new-folder">Folder name</label>
					<!-- svelte-ignore a11y_autofocus -->
					<input id="new-folder" class="field" bind:value={newName} placeholder="Folder name" autofocus />
					<button class="key signal" type="submit">Create</button>
					<button class="key quiet" type="button" onclick={() => (creating = false)}>Cancel</button>
				</form>
			{/if}

			{#if !results && loading && entries.length === 0}
				<div class="state"><span class="spinner" aria-label="Loading"></span></div>
			{:else if !results && error}
				<div class="state">
					<p class="error">{error}</p>
					<a class="key" href="/">Back to Library</a>
				</div>
			{:else if shown.length === 0}
				<div class="state">
					{#if results}
						<p>Nothing matches “{searchedFor}”.</p>
						<p class="muted">
							{mode === 'name'
								? 'Name search looks at file and folder names.'
								: 'Photo search looks at what photos and videos show, not document text.'}
						</p>
					{:else}
						<p>This folder is empty.</p>
						{#if !readOnly}<p class="muted">Drop files here, or use Upload.</p>{/if}
					{/if}
				</div>
			{:else}
				<FileView
					entries={shown}
					{view}
					{sort}
					selected={selectedPath}
					showLocation={results !== null}
					onSort={sortBy}
					onSelect={select}
					onOpen={open}
				/>
			{/if}
		</div>
	</section>

	<aside class="panel" aria-label="Preview" inert={narrow && !(sheetOpen && selected)}>
		<Preview
			entry={selected}
			entries={source}
			title={results ? `Results for “${searchedFor}”` : folderName}
			{readOnly}
			onOpen={open}
			onRename={rename}
			onDelete={askDelete}
			onClose={() => (sheetOpen = false)}
		/>
	</aside>
</div>

{#if dragDepth > 0 && !readOnly && !results}
	<div class="drop" aria-hidden="true">
		<div>
			<Icon name="upload" size={28} />
			<p>Drop to upload to <strong>{folderName}</strong></p>
		</div>
	</div>
{/if}

<dialog class="confirm" bind:this={confirmDialog} onclose={() => (deleting = null)}>
	{#if deleting}
		<form onsubmit={confirmDelete}>
			<h2>Delete “{deleting.name}”?</h2>
			<p class="muted">
				{deleting.isDir
					? 'The folder and everything in it will be deleted from the disk.'
					: 'The file will be deleted from the disk.'} This can’t be undone.
			</p>
			<div class="buttons">
				<button class="key" type="button" onclick={() => confirmDialog?.close()}>Cancel</button>
				<button class="key signal" type="submit">Delete</button>
			</div>
		</form>
	{/if}
</dialog>

{#if notice}
	<div class="toast" role="status">{notice}</div>
{/if}

{#if viewing}
	<Viewer items={files} bind:index={viewerIndex} onClose={closeViewer} />
{/if}

<style>
	.app {
		display: grid;
		grid-template-columns: var(--rail) minmax(0, 1fr) var(--preview);
		height: 100dvh;
		overflow: hidden;
	}

	.rail-wrap {
		border-right: 1px solid var(--rule);
		min-height: 0;
	}

	.panel {
		min-height: 0;
		overflow-y: auto;
		border-left: 1px solid var(--rule);
		background: var(--panel);
	}

	.scrim {
		display: none;
	}

	.main {
		display: flex;
		flex-direction: column;
		min-width: 0;
		min-height: 0;
	}

	/* ---------- Search well and keys ---------- */
	.top {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		padding: 1rem 1.5rem;
		border-bottom: 1px solid var(--rule);
	}

	.menu {
		display: none;
	}

	.search {
		display: flex;
		flex: 1;
		align-items: center;
		gap: 0.6rem;
		min-width: 0;
		height: 2.5rem;
		padding: 0 0.4rem 0 0.85rem;
		border-radius: var(--radius);
		background: var(--panel);
		box-shadow: inset 0 1px 2px rgb(0 0 0 / 0.1);
		color: var(--ink-3);
	}

	.search:focus-within {
		box-shadow:
			inset 0 1px 2px rgb(0 0 0 / 0.1),
			0 0 0 2px var(--signal);
	}

	.search input {
		flex: 1;
		min-width: 0;
		height: 100%;
		border: 0;
		background: none;
		color: var(--ink);
		outline: none;
	}

	.search input::placeholder {
		color: var(--ink-3);
	}

	kbd {
		display: grid;
		place-items: center;
		width: 1.4rem;
		height: 1.4rem;
		border: 1px solid var(--rule);
		border-radius: 4px;
		font: inherit;
		font-size: 0.75rem;
	}

	.search:focus-within kbd {
		display: none;
	}

	.modes {
		display: flex;
		padding: 2px;
		border-radius: 5px;
		background: var(--well);
	}

	.modes button {
		height: 1.75rem;
		padding: 0 0.6rem;
		border: 0;
		border-radius: 4px;
		background: none;
		color: var(--ink-2);
		font-size: 0.82rem;
		font-weight: 600;
		transition: background-color 120ms ease;
	}

	.modes button[aria-pressed='true'] {
		background: var(--key-face);
		box-shadow: 0 1px 0 var(--key-skirt);
		color: var(--ink);
	}

	.modes button:disabled {
		opacity: 0.45;
		cursor: default;
	}

	/* ---------- Folder head ---------- */
	.head {
		display: flex;
		align-items: flex-end;
		justify-content: space-between;
		gap: 1.5rem;
		padding: 1.5rem 1.5rem 1rem;
	}

	.where {
		min-width: 0;
	}

	.crumbs {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.35rem;
		margin-bottom: 0.3rem;
		color: var(--ink-3);
		font-size: 0.85rem;
	}

	.crumbs a:hover {
		color: var(--ink);
		text-decoration: underline;
		text-underline-offset: 3px;
	}

	.query {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		min-width: 0;
	}

	.clear {
		flex: none;
		height: 2rem;
		padding: 0 0.6rem;
	}

	h1 {
		overflow: hidden;
		font-size: clamp(1.6rem, 1.1rem + 1.4vw, 2.1rem);
		font-weight: 700;
		line-height: 1.1;
		letter-spacing: -0.025em;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.totals {
		display: grid;
		flex: none;
		justify-items: end;
		color: var(--ink-2);
		font-size: 0.85rem;
		line-height: 1.55;
	}

	/* ---------- Type keys: the keypad ---------- */
	.controls {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 1rem;
		padding: 0 1.5rem 1rem;
	}

	.keys {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}

	.type {
		display: grid;
		grid-template-columns: auto 1fr;
		grid-template-rows: auto auto;
		align-items: center;
		justify-items: start;
		column-gap: 0.4rem;
		width: 5.1rem;
		height: 3.4rem;
		padding: 0.45rem 0.6rem;
		font-size: 0.8rem;
	}

	.type i {
		width: 0.85rem;
		height: 0.3rem;
		border-radius: 2px;
		background: var(--c);
		transform-origin: left center;
		transition: transform 180ms var(--ease-out);
	}

	/* A pressed type key lights up in its colour, and its bar runs out. */
	.type[aria-pressed='true'] {
		background: color-mix(in srgb, var(--c, var(--ink)) 15%, var(--key-pressed));
		box-shadow:
			inset 0 0 0 1.5px var(--c, var(--ink)),
			inset 0 1px 3px rgb(0 0 0 / 0.16);
	}

	.type[aria-pressed='true'] i {
		transform: scaleX(4.6);
	}

	.type span {
		grid-column: 1 / -1;
		grid-row: 2;
	}

	.type small {
		grid-column: 2;
		grid-row: 1;
		justify-self: end;
		color: var(--ink-3);
		font-weight: 500;
	}

	.type:first-child small {
		grid-column: 1 / -1;
	}

	.views {
		display: flex;
		flex: none;
		gap: 0.4rem;
	}

	/* ---------- Content ---------- */
	.content {
		flex: 1;
		min-height: 0;
		padding: 0 1.5rem 2rem;
		overflow-y: auto;
		transition: opacity 150ms ease;
	}

	.content.busy {
		opacity: 0.55;
	}

	.new-folder {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		padding: 0.6rem 0.75rem;
		border-bottom: 1px solid var(--rule);
		background: var(--panel);
	}

	.new-folder .field {
		flex: 1;
		max-width: 24rem;
		background: var(--housing);
	}

	.state {
		display: grid;
		place-items: center;
		align-content: center;
		gap: 0.4rem;
		min-height: 16rem;
		text-align: center;
	}

	/* ---------- Drop, toast, confirm ---------- */
	.drop {
		position: fixed;
		inset: 0;
		z-index: 40;
		display: grid;
		place-items: center;
		padding: 1rem;
		background: color-mix(in srgb, var(--housing) 72%, transparent);
		pointer-events: none;
		transition: opacity 150ms var(--ease-out);
	}

	@starting-style {
		.drop {
			opacity: 0;
		}
	}

	.drop > div {
		display: grid;
		place-items: center;
		gap: 0.6rem;
		width: min(100%, 26rem);
		padding: 2.75rem 2rem;
		border: 2px dashed var(--signal);
		border-radius: 10px;
		background: var(--panel);
		box-shadow: var(--shadow-float);
		color: var(--signal);
		text-align: center;
	}

	.drop p {
		color: var(--ink);
	}

	.toast {
		position: fixed;
		bottom: 1.25rem;
		left: 50%;
		z-index: 60;
		max-width: calc(100% - 2rem);
		padding: 0.7rem 1.1rem;
		border-radius: var(--radius);
		background: var(--ink);
		box-shadow: var(--shadow-float);
		color: var(--housing);
		font-weight: 500;
		transform: translateX(-50%);
		transition:
			transform 240ms var(--ease-out),
			opacity 240ms var(--ease-out);
	}

	@starting-style {
		.toast {
			opacity: 0;
			transform: translate(-50%, 100%);
		}
	}

	.confirm {
		width: min(calc(100% - 2rem), 26rem);
		padding: 1.5rem;
		border: 0;
		border-radius: 10px;
		background: var(--panel);
		box-shadow: var(--shadow-float);
		color: var(--ink);
		transition:
			opacity 180ms var(--ease-out),
			transform 180ms var(--ease-out);
	}

	@starting-style {
		.confirm[open] {
			opacity: 0;
			transform: scale(0.97);
		}
	}

	.confirm::backdrop {
		background: rgb(20 20 18 / 0.35);
	}

	.confirm h2 {
		margin-bottom: 0.5rem;
		font-size: 1.1rem;
		overflow-wrap: anywhere;
	}

	.buttons {
		display: flex;
		justify-content: flex-end;
		gap: 0.5rem;
		margin-top: 1.25rem;
	}

	/* ---------- Narrower screens: rail and preview become sheets ---------- */
	@media (max-width: 1099px) {
		.app {
			grid-template-columns: minmax(0, 1fr);
		}

		.menu {
			display: inline-flex;
		}

		.rail-wrap,
		.panel {
			position: fixed;
			top: 0;
			bottom: 0;
			z-index: 30;
			background: var(--housing);
			box-shadow: var(--shadow-float);
			transition: transform 280ms var(--ease-drawer);
		}

		.rail-wrap {
			left: 0;
			width: min(19rem, 85vw);
			transform: translateX(-105%);
		}

		.panel {
			right: 0;
			width: min(26rem, 100vw);
			background: var(--panel);
			transform: translateX(105%);
		}

		.rail-open .rail-wrap,
		.sheet-open .panel {
			transform: none;
		}

		.scrim {
			position: fixed;
			inset: 0;
			z-index: 20;
			display: block;
			border: 0;
			background: rgb(20 20 18 / 0.3);
			opacity: 0;
			pointer-events: none;
			transition: opacity 200ms ease;
		}

		.rail-open .scrim,
		.sheet-open .scrim {
			opacity: 1;
			pointer-events: auto;
		}
	}

	@media (max-width: 719px) {
		.wide-only {
			display: none;
		}

		.top {
			padding: 0.75rem 0.75rem;
			gap: 0.4rem;
		}

		.search kbd {
			display: none;
		}

		.head {
			padding: 1rem 0.75rem 0.75rem;
		}

		.controls {
			padding: 0 0 0.75rem 0.75rem;
		}

		.keys {
			flex-wrap: nowrap;
			overflow-x: auto;
			padding: 0 0.75rem 4px 0;
			scrollbar-width: none;
		}

		.type {
			flex: none;
			width: 4.6rem;
			height: 3.1rem;
		}

		.views {
			display: none;
		}

		.content {
			padding: 0 0.75rem 2rem;
		}

		/* The preview rises from the bottom on a phone. */
		.panel {
			top: auto;
			width: 100%;
			max-height: 88dvh;
			border-left: 0;
			border-radius: 12px 12px 0 0;
			transform: translateY(105%);
		}
	}
</style>
