<script lang="ts">
	import { SvelteSet } from 'svelte/reactivity';
	import { rawUrl, thumbUrl } from '#lib/api.ts';
	import { familyKeys, familyNames, familyOf, type Family } from '#lib/files.ts';
	import { folderHref, formatBytes, formatCount, formatDate, parentOf } from '#lib/format.ts';
	import type { Entry } from '#lib/types.ts';
	import Icon from './Icon.svelte';
	import Plate from './Plate.svelte';

	let {
		entry,
		entries,
		title,
		readOnly,
		onOpen,
		onRename,
		onDelete,
		onClose
	}: {
		entry: Entry | null;
		/** Everything in the folder or result set, for the summary. */
		entries: Entry[];
		title: string;
		readOnly: boolean;
		onOpen: (e: Entry) => void;
		onRename: (e: Entry, name: string) => Promise<boolean>;
		onDelete: (e: Entry) => void;
		onClose: () => void;
	} = $props();

	const broken = new SvelteSet<string>();
	let editing = $state(false);
	let draft = $state('');
	let saving = $state(false);

	// Leaving a file cancels a rename in progress.
	$effect(() => {
		entry?.path;
		editing = false;
	});

	const family = $derived(entry ? familyOf(entry) : 'other');
	const showThumb = $derived(!!entry && !entry.isDir && !!entry.thumb && !broken.has(entry.path));

	// Page layers for the cross-fade: the outgoing page stays put until the
	// incoming one has loaded, then the two cross-fade.
	type Layer = { src: string; ready: boolean };
	let layers = $state<Layer[]>([]);
	$effect(() => {
		const src = showThumb && entry ? thumbUrl(entry, 'lg') : '';
		if (!src) {
			layers = [];
			return;
		}
		if (layers.at(-1)?.src === src) return;
		layers = [...layers.filter((l) => l.ready).slice(-1), { src, ready: false }];
	});

	let dropTimer: ReturnType<typeof setTimeout> | undefined;
	function onLayerLoad(layer: Layer) {
		layer.ready = true;
		clearTimeout(dropTimer);
		// Retire older pages once the fade has finished.
		dropTimer = setTimeout(() => {
			const at = layers.indexOf(layer);
			if (at > 0) layers = layers.slice(at);
		}, 220);
	}

	const breakdown = $derived.by(() => {
		const rows = new Map<Family, { count: number; bytes: number }>();
		for (const e of entries) {
			if (e.isDir) continue;
			const f = familyOf(e);
			const r = rows.get(f) ?? { count: 0, bytes: 0 };
			r.count++;
			r.bytes += e.size;
			rows.set(f, r);
		}
		const list = familyKeys
			.filter((k) => rows.has(k.id))
			.map((k) => ({ ...k, name: familyNames[k.id], ...rows.get(k.id)! }));
		const most = Math.max(1, ...list.map((r) => r.bytes));
		return list.map((r) => ({ ...r, share: r.bytes / most }));
	});
	const folders = $derived(entries.filter((e) => e.isDir).length);

	function startRename() {
		if (!entry) return;
		draft = entry.name;
		editing = true;
	}

	async function submitRename(event: SubmitEvent) {
		event.preventDefault();
		if (!entry) return;
		const name = draft.trim();
		if (!name || name === entry.name) {
			editing = false;
			return;
		}
		saving = true;
		if (await onRename(entry, name)) editing = false;
		saving = false;
	}

	function selectStem(node: HTMLInputElement) {
		node.focus();
		const dot = node.value.lastIndexOf('.');
		node.setSelectionRange(0, dot > 0 ? dot : node.value.length);
	}
</script>

<div class="preview">
	<button class="key icon quiet close" aria-label="Close preview" onclick={onClose}>
		<Icon name="x" />
	</button>

	{#if entry}
		<div class="stage" class:folder={entry.isDir}>
			{#if showThumb}
				{#each layers as layer, i (layer.src)}
					<img
						src={layer.src}
						alt=""
						class:ready={layer.ready && i === layers.length - 1}
						class:leaving={layer.ready && i < layers.length - 1 && layers.at(-1)?.ready}
						onload={() => onLayerLoad(layer)}
						onerror={() => broken.add(entry!.path)}
					/>
				{/each}
			{:else}
				{#key entry.path}
					<div class="plate-in"><Plate {entry} /></div>
				{/key}
			{/if}
		</div>

		{#if editing}
			<form class="rename" onsubmit={submitRename}>
				<label class="visually-hidden" for="rename-input">New name</label>
				<input
					id="rename-input"
					class="field"
					bind:value={draft}
					use:selectStem
					disabled={saving}
					onkeydown={(e) => e.key === 'Escape' && (editing = false)}
				/>
				<button class="key signal" type="submit" disabled={saving}>Save</button>
			</form>
		{:else}
			<h2 class="name">{entry.name}</h2>
		{/if}

		<dl class="facts">
			<dt>Kind</dt>
			<dd>{familyNames[family]}{entry.mime && !entry.isDir ? ` · ${entry.mime}` : ''}</dd>
			{#if !entry.isDir}
				<dt>Size</dt>
				<dd>{formatBytes(entry.size)} <span class="muted">({formatCount(entry.size)} bytes)</span></dd>
			{/if}
			<dt>Modified</dt>
			<dd>{formatDate(entry.modTime)}</dd>
			<dt>Folder</dt>
			<dd><a class="link" href={folderHref(parentOf(entry.path))}>/{parentOf(entry.path)}</a></dd>
		</dl>

		<div class="actions">
			{#if entry.isDir}
				<a class="key signal wide" href={folderHref(entry.path)}>Open folder</a>
			{:else}
				<button class="key signal wide" onclick={() => onOpen(entry!)}>
					<Icon name="open" size={16} /> Open
				</button>
				<a class="key" href={rawUrl(entry, true)} download>
					<Icon name="download" size={16} /> Download
				</a>
			{/if}
			{#if !readOnly}
				<button class="key icon" aria-label="Rename" title="Rename" onclick={startRename}>
					<Icon name="pencil" size={16} />
				</button>
				<button class="key icon danger" aria-label="Delete" title="Delete" onclick={() => onDelete(entry!)}>
					<Icon name="trash" size={16} />
				</button>
			{/if}
		</div>
	{:else}
		<h2 class="name">{title}</h2>
		<p class="muted">
			{formatCount(entries.length - folders)} file{entries.length - folders === 1 ? '' : 's'}{folders
				? `, ${formatCount(folders)} folder${folders === 1 ? '' : 's'}`
				: ''}
		</p>
		{#if breakdown.length}
			<table class="breakdown">
				<tbody>
					{#each breakdown as r (r.id)}
						<tr>
							<th scope="row"><i class="swatch" style:background="var(--t-{r.id})"></i>{r.name}</th>
							<td>{formatCount(r.count)}</td>
							<td>{formatBytes(r.bytes)}</td>
						</tr>
						<tr class="bar" aria-hidden="true">
							<td colspan="3"><i style:width="{Math.max(1.5, r.share * 100)}%" style:background="var(--t-{r.id})"></i></td>
						</tr>
					{/each}
				</tbody>
			</table>
		{/if}
		<p class="hint">Select a file to preview it.</p>
	{/if}
</div>

<style>
	.preview {
		position: relative;
		display: grid;
		align-content: start;
		gap: 1rem;
		padding: 1.25rem;
	}

	.close {
		position: absolute;
		top: 0.75rem;
		right: 0.75rem;
		z-index: 1;
		display: none;
	}

	/* One fixed stage: every document stands on the same baseline at the same scale. */
	.stage {
		display: grid;
		grid-template: minmax(0, 1fr) / minmax(0, 1fr);
		align-items: end;
		justify-items: center;
		height: min(25rem, 48dvh);
		padding: 0.5rem 1.25rem 0;
		border-bottom: 1px solid var(--rule);
	}

	/* Every layer shares one cell, so pages cross-fade in place. */
	.stage > * {
		grid-area: 1 / 1;
	}

	.stage img {
		max-width: 100%;
		max-height: 100%;
		object-fit: contain;
		background: var(--paper);
		box-shadow: var(--shadow-page);
		opacity: 0;
		transition: opacity 180ms var(--ease-out);
	}

	/* An outgoing page stays visible until its successor has loaded. */
	.stage img:not(.ready):not(:last-child):not(.leaving) {
		opacity: 1;
	}

	.stage img.ready {
		opacity: 1;
	}

	.plate-in {
		display: flex;
		align-items: flex-end;
		justify-content: center;
		width: 100%;
		height: 100%;
		transition: opacity 180ms var(--ease-out);
	}

	@starting-style {
		.plate-in {
			opacity: 0;
		}
	}

	.name {
		font-size: 1.15rem;
		font-weight: 650;
		line-height: 1.3;
		letter-spacing: -0.01em;
		overflow-wrap: anywhere;
		text-wrap: balance;
	}

	.rename {
		display: flex;
		gap: 0.5rem;
	}

	.rename .field {
		flex: 1;
		background: var(--paper);
		color: #2a2a28;
	}

	.facts {
		display: grid;
		grid-template-columns: auto 1fr;
		gap: 0.4rem 1rem;
		font-size: 0.9rem;
	}

	.facts dt {
		color: var(--ink-3);
	}

	.facts dd {
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.link {
		text-decoration: underline;
		text-decoration-color: var(--rule);
		text-underline-offset: 3px;
	}

	.link:hover {
		text-decoration-color: var(--signal);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}

	.wide {
		flex: 1;
	}

	.breakdown {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.9rem;
	}

	.breakdown th {
		padding: 0.5rem 0 0.2rem;
		text-align: left;
		font-weight: 500;
	}

	.breakdown td {
		padding: 0.5rem 0 0.2rem 1rem;
		text-align: right;
		color: var(--ink-2);
		white-space: nowrap;
	}

	.breakdown .bar td {
		padding: 0 0 0.35rem;
	}

	.bar i {
		display: block;
		height: 4px;
		border-radius: 2px;
	}

	.swatch {
		display: inline-block;
		width: 0.6rem;
		height: 0.6rem;
		margin-right: 0.55rem;
		border-radius: 2px;
	}

	.hint {
		color: var(--ink-3);
		font-size: 0.9rem;
	}

	@media (max-width: 719px) {
		.stage {
			height: min(18rem, 34dvh);
		}
	}

	@media (max-width: 1099px) {
		.close {
			display: inline-flex;
		}
		.preview {
			padding-top: 3.25rem;
		}
	}
</style>
