<script lang="ts">
	import { untrack } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api, ApiError, errorMessage, rawUrl } from '#lib/api.ts';
	import { folderHref, formatCount, joinPath, parentOf, sortEntries } from '#lib/format.ts';
	import type { AuthStatus, Entry, SearchMode, Stats } from '#lib/types.ts';
	import FileView from './FileView.svelte';
	import Icon from './Icon.svelte';
	import Viewer from './Viewer.svelte';

	let { status, onSignedOut }: { status: AuthStatus; onSignedOut: () => void } = $props();

	const path = $derived(page.url.searchParams.get('path') ?? '');
	const crumbs = $derived(
		path
			? path.split('/').map((name, i, parts) => ({ name, path: parts.slice(0, i + 1).join('/') }))
			: []
	);

	let entries = $state<Entry[]>([]);
	let loading = $state(true);
	let error = $state('');
	let view = $state<'grid' | 'list'>(localStorage.getItem('kestrel.view') === 'list' ? 'list' : 'grid');

	let query = $state('');
	let searchedFor = $state('');
	let mode = $state<SearchMode>('name');
	let results = $state<Entry[] | null>(null);
	let searching = $state(false);

	let viewing = $state(false);
	let viewerIndex = $state(0);
	let stats = $state<Stats | null>(null);
	let notice = $state('');
	let dragDepth = $state(0);
	let uploading = $state(0);
	let fileInput = $state<HTMLInputElement>();

	const readOnly = $derived(status.readOnly);
	const shown = $derived(results ?? sortEntries(entries));
	const media = $derived(shown.filter((e) => e.kind === 'image' || e.kind === 'video'));
	const smartReady = $derived(status.mlEnabled && (stats?.mlAvailable ?? false));

	$effect(() => {
		localStorage.setItem('kestrel.view', view);
	});

	// Load the folder whenever the ?path= in the URL changes.
	$effect(() => {
		const p = path;
		untrack(() => {
			results = null;
			query = '';
			viewing = false;
			entries = [];
			load(p);
		});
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

	function open(e: Entry) {
		if (e.isDir) {
			goto(folderHref(e.path));
			return;
		}
		const i = media.findIndex((m) => m.path === e.path);
		if (i >= 0) {
			viewerIndex = i;
			viewing = true;
		} else {
			window.open(rawUrl(e), '_blank', 'noopener');
		}
	}

	async function runSearch(q: string) {
		searching = true;
		try {
			results = (await api.search(q, mode)).entries;
			searchedFor = q;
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
	}

	async function refresh() {
		if (results) await runSearch(searchedFor);
		else await load(path);
	}

	function validName(name: string): boolean {
		if (name.includes('/') || name.includes('\\') || name === '.' || name === '..') {
			flash('Names can’t contain slashes or be "." or "..".');
			return false;
		}
		return true;
	}

	async function newFolder() {
		const name = prompt('New folder name')?.trim();
		if (!name || !validName(name)) return;
		try {
			await api.mkdir(joinPath(path, name));
			await load(path);
		} catch (e) {
			handleError(e);
		}
	}

	async function rename(e: Entry) {
		const name = prompt(`Rename “${e.name}” to`, e.name)?.trim();
		if (!name || name === e.name || !validName(name)) return;
		try {
			await api.rename(e.path, joinPath(parentOf(e.path), name));
			await refresh();
		} catch (err) {
			handleError(err);
		}
	}

	async function remove(e: Entry) {
		const what = e.isDir ? `the folder “${e.name}” and everything in it` : `“${e.name}”`;
		if (!confirm(`Delete ${what}? This can’t be undone.`)) return;
		try {
			await api.remove(e.path);
			await refresh();
		} catch (err) {
			handleError(err);
		}
	}

	async function upload(files: File[]) {
		if (files.length === 0 || readOnly || results) return;
		uploading = files.length;
		try {
			await api.upload(path, files);
			flash(`Uploaded ${files.length} file${files.length === 1 ? '' : 's'}`);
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
</script>

<div
	class="app"
	role="presentation"
	ondragenter={onDragEnter}
	ondragleave={onDragLeave}
	ondragover={onDragOver}
	ondrop={onDrop}
>
	<header class="top">
		<a class="brand" href="/" aria-label="Kestrel home">
			<img src="/favicon.svg" alt="" width="28" height="28" />
			<span>Kestrel</span>
		</a>

		<form class="search" role="search" onsubmit={submitSearch}>
			<span class="search-icon"><Icon name={mode === 'smart' ? 'sparkle' : 'search'} size={17} /></span>
			<input
				bind:value={query}
				type="search"
				aria-label="Search"
				placeholder={mode === 'smart' ? 'Describe what’s in the photo…' : 'Search by name…'}
			/>
			{#if status.mlEnabled}
				<div class="modes" role="group" aria-label="Search mode">
					<button type="button" class:active={mode === 'name'} onclick={() => (mode = 'name')}>
						Name
					</button>
					<button
						type="button"
						class:active={mode === 'smart'}
						disabled={!smartReady}
						title={smartReady
							? 'Search photos and videos by what’s in them'
							: 'The ML service is starting or unavailable'}
						onclick={() => (mode = 'smart')}
					>
						Smart
					</button>
				</div>
			{/if}
		</form>

		<div class="user">
			{#if status.user?.isAdmin}
				<button class="icon-btn" title="Rescan library" aria-label="Rescan library" onclick={rescan}>
					<Icon name="refresh" />
				</button>
			{/if}
			<button
				class="icon-btn"
				title="Sign out {status.user?.username}"
				aria-label="Sign out"
				onclick={signOut}
			>
				<Icon name="logout" />
			</button>
		</div>
	</header>

	<div class="bar">
		{#if results}
			<div class="crumbs">
				<strong>{formatCount(results.length)} result{results.length === 1 ? '' : 's'}</strong>
				<span class="muted">for “{searchedFor}”</span>
				<button class="btn" onclick={clearSearch}>Clear</button>
			</div>
		{:else}
			<nav class="crumbs" aria-label="Folder path">
				<a href="/" class:current={!path}><Icon name="home" size={16} /> Home</a>
				{#each crumbs as c (c.path)}
					<span class="sep" aria-hidden="true">/</span>
					<a href={folderHref(c.path)} class:current={c.path === path}>{c.name}</a>
				{/each}
			</nav>
		{/if}

		<div class="tools">
			{#if !readOnly && !results}
				<button class="btn" onclick={newFolder}>
					<Icon name="folder-plus" size={16} /> New folder
				</button>
				<button class="btn primary" onclick={() => fileInput?.click()} disabled={uploading > 0}>
					<Icon name="upload" size={16} />
					{uploading ? `Uploading ${uploading}…` : 'Upload'}
				</button>
				<input type="file" multiple hidden bind:this={fileInput} onchange={onPicked} />
			{/if}
			<div class="seg" role="group" aria-label="View">
				<button
					class="icon-btn"
					class:active={view === 'grid'}
					aria-label="Grid view"
					aria-pressed={view === 'grid'}
					onclick={() => (view = 'grid')}
				>
					<Icon name="grid" size={16} />
				</button>
				<button
					class="icon-btn"
					class:active={view === 'list'}
					aria-label="List view"
					aria-pressed={view === 'list'}
					onclick={() => (view = 'list')}
				>
					<Icon name="list" size={16} />
				</button>
			</div>
		</div>
	</div>

	<main class:busy={searching || (loading && entries.length > 0)}>
		{#if !results && loading && entries.length === 0}
			<div class="state"><span class="spinner" aria-label="Loading"></span></div>
		{:else if !results && error}
			<div class="state">
				<p class="error">{error}</p>
				<a class="btn" href="/">Go home</a>
			</div>
		{:else if shown.length === 0}
			<div class="state muted">
				{#if results}
					No matches.
				{:else}
					<Icon name="folder" size={40} />
					<p>This folder is empty.{readOnly ? '' : ' Drop files here to upload them.'}</p>
				{/if}
			</div>
		{:else}
			<FileView
				entries={shown}
				{view}
				{readOnly}
				showLocation={results !== null}
				onOpen={open}
				onRename={rename}
				onDelete={remove}
			/>
		{/if}
	</main>

	{#if stats}
		<footer class="muted">
			<span>{formatCount(stats.files)} files · {formatCount(stats.folders)} folders</span>
			{#if stats.scanning}<span>· Scanning…</span>{/if}
			{#if stats.pendingThumbs > 0}<span>· {formatCount(stats.pendingThumbs)} thumbnails queued</span>{/if}
			{#if status.mlEnabled}
				{#if !stats.mlAvailable}
					<span>· ML service offline</span>
				{:else if stats.pendingEmbeds > 0}
					<span>· {formatCount(stats.pendingEmbeds)} waiting for smart search</span>
				{:else}
					<span>· {formatCount(stats.embedded)} ready for smart search</span>
				{/if}
			{/if}
		</footer>
	{/if}
</div>

{#if dragDepth > 0 && !readOnly && !results}
	<div class="drop" aria-hidden="true">
		<div><Icon name="upload" size={32} /><p>Drop to upload to {path || 'Home'}</p></div>
	</div>
{/if}

{#if notice}
	<div class="toast" role="status">{notice}</div>
{/if}

{#if viewing}
	<Viewer items={media} bind:index={viewerIndex} onClose={() => (viewing = false)} />
{/if}

<style>
	.app {
		display: grid;
		grid-template-rows: auto auto 1fr auto;
		min-height: 100dvh;
	}

	.top {
		position: sticky;
		top: 0;
		z-index: 10;
		display: flex;
		align-items: center;
		gap: 1rem;
		padding: 0.65rem 1.25rem;
		border-bottom: 1px solid var(--border);
		background: color-mix(in srgb, var(--bg) 88%, transparent);
		backdrop-filter: blur(12px);
	}

	.brand {
		display: flex;
		align-items: center;
		gap: 0.55rem;
		font-weight: 650;
		letter-spacing: -0.01em;
	}

	.search {
		display: flex;
		align-items: center;
		flex: 1;
		max-width: 40rem;
		height: 2.4rem;
		margin: 0 auto;
		padding: 0 0.3rem 0 0.75rem;
		border: 1px solid var(--border);
		border-radius: 10px;
		background: var(--panel);
	}

	.search:focus-within {
		border-color: var(--accent);
	}

	.search-icon {
		display: grid;
		color: var(--faint);
	}

	.search input {
		flex: 1;
		min-width: 0;
		height: 100%;
		padding: 0 0.6rem;
		border: 0;
		background: transparent;
		outline: none;
	}

	.modes {
		display: flex;
		padding: 2px;
		border-radius: 7px;
		background: var(--tile);
	}

	.modes button {
		height: 1.8rem;
		padding: 0 0.65rem;
		border: 0;
		border-radius: 6px;
		background: transparent;
		color: var(--muted);
		font-size: 0.85rem;
	}

	.modes button.active {
		background: var(--panel);
		color: var(--text);
		box-shadow: 0 1px 2px rgb(0 0 0 / 0.25);
	}

	.modes button:disabled {
		opacity: 0.45;
		cursor: default;
	}

	.user {
		display: flex;
		gap: 0.25rem;
	}

	.bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
		padding: 1rem 1.25rem 0.5rem;
	}

	.crumbs {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.4rem;
		min-width: 0;
		font-size: 0.95rem;
	}

	.crumbs a {
		display: inline-flex;
		align-items: center;
		gap: 0.35rem;
		padding: 0.2rem 0.4rem;
		border-radius: 6px;
		color: var(--muted);
	}

	.crumbs a:hover {
		background: var(--tile);
		color: var(--text);
	}

	.crumbs a.current {
		color: var(--text);
		font-weight: 600;
	}

	.sep {
		color: var(--faint);
	}

	.tools {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}

	.seg {
		display: flex;
		padding: 2px;
		border: 1px solid var(--border);
		border-radius: 9px;
	}

	.seg .icon-btn.active {
		background: var(--tile);
		color: var(--text);
	}

	main {
		padding: 0.75rem 1.25rem 2rem;
		transition: opacity 150ms ease;
	}

	main.busy {
		opacity: 0.6;
	}

	.state {
		display: grid;
		place-items: center;
		gap: 0.75rem;
		padding: 5rem 1rem;
		text-align: center;
	}

	.state p {
		margin: 0;
	}

	footer {
		display: flex;
		flex-wrap: wrap;
		gap: 0.35rem;
		padding: 0.75rem 1.25rem;
		border-top: 1px solid var(--border);
		font-size: 0.82rem;
	}

	.drop {
		position: fixed;
		inset: 0;
		z-index: 40;
		display: grid;
		place-items: center;
		padding: 1rem;
		background: color-mix(in srgb, var(--bg) 70%, transparent);
		pointer-events: none;
	}

	.drop > div {
		display: grid;
		place-items: center;
		gap: 0.5rem;
		width: min(100%, 28rem);
		padding: 3rem 2rem;
		border: 2px dashed var(--accent);
		border-radius: 16px;
		background: var(--panel);
		color: var(--accent);
		text-align: center;
	}

	.drop p {
		margin: 0;
		color: var(--text);
	}

	.toast {
		position: fixed;
		bottom: 1.25rem;
		left: 50%;
		z-index: 60;
		max-width: calc(100% - 2rem);
		padding: 0.65rem 1rem;
		border: 1px solid var(--border);
		border-radius: 10px;
		background: var(--panel);
		box-shadow: var(--shadow);
		transform: translateX(-50%);
	}

	@media (max-width: 640px) {
		.brand span {
			display: none;
		}
		.top,
		.bar,
		main,
		footer {
			padding-left: 0.75rem;
			padding-right: 0.75rem;
		}
	}
</style>
