<script lang="ts">
	import { onMount } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import { rawUrl, thumbUrl } from '#lib/api.ts';
	import { familyNames, familyOf, previewOf } from '#lib/files.ts';
	import { formatBytes, formatCount, formatDate } from '#lib/format.ts';
	import type { Entry } from '#lib/types.ts';
	import Icon from './Icon.svelte';
	import Plate from './Plate.svelte';
	import TypeMark from './TypeMark.svelte';

	let {
		items,
		index = $bindable(),
		onClose
	}: { items: Entry[]; index: number; onClose: () => void } = $props();

	const TEXT_LIMIT = 2 * 1024 * 1024;
	const ROW_LIMIT = 500;

	let dialog = $state<HTMLDialogElement>();
	const item = $derived(items[index]);
	// Thumbnails that fail (an Office file saved without a preview) fall back.
	const broken = new SvelteSet<string>();
	const kind = $derived.by(() => {
		if (!item) return 'none';
		const k = previewOf(item);
		return (k === 'thumb' || k === 'image') && broken.has(item.path) ? 'none' : k;
	});

	onMount(() => {
		dialog?.showModal();
		return () => dialog?.close();
	});

	function prev() {
		if (index > 0) index--;
	}
	function next() {
		if (index < items.length - 1) index++;
	}

	// Arrow keys step through the folder. No animation: it's repeated often.
	function onKeydown(e: KeyboardEvent) {
		if (e.key === 'ArrowLeft') prev();
		else if (e.key === 'ArrowRight') next();
	}

	// Text and CSV files are fetched and shown here; everything else is
	// handed to the browser (PDF, media) or shown as its thumbnail.
	let text = $state<{ path: string; body: string | null; error: string }>({ path: '', body: null, error: '' });
	$effect(() => {
		const e = item;
		if (!e || (kind !== 'text' && kind !== 'table') || e.size > TEXT_LIMIT) return;
		const ctrl = new AbortController();
		text = { path: e.path, body: null, error: '' };
		fetch(rawUrl(e), { signal: ctrl.signal, credentials: 'same-origin' })
			.then((r) => (r.ok ? r.text() : Promise.reject(new Error(r.statusText))))
			.then((body) => (text = { path: e.path, body, error: '' }))
			.catch((err) => {
				if (!ctrl.signal.aborted) text = { path: e.path, body: null, error: String(err.message ?? err) };
			});
		return () => ctrl.abort();
	});

	const rows = $derived(
		kind === 'table' && text.body !== null && text.path === item?.path
			? parseDelimited(text.body, item.name.toLowerCase().endsWith('.tsv') ? '\t' : ',')
			: []
	);

	function parseDelimited(src: string, sep: string): string[][] {
		const out: string[][] = [];
		let row: string[] = [];
		let cell = '';
		let quoted = false;
		for (let i = 0; i < src.length && out.length <= ROW_LIMIT; i++) {
			const c = src[i];
			if (quoted) {
				if (c === '"' && src[i + 1] === '"') {
					cell += '"';
					i++;
				} else if (c === '"') quoted = false;
				else cell += c;
			} else if (c === '"' && cell === '') quoted = true;
			else if (c === sep) {
				row.push(cell);
				cell = '';
			} else if (c === '\n' || c === '\r') {
				if (c === '\r' && src[i + 1] === '\n') i++;
				row.push(cell);
				out.push(row);
				row = [];
				cell = '';
			} else cell += c;
		}
		if (cell || row.length) {
			row.push(cell);
			out.push(row);
		}
		return out;
	}

	// Warm the cache for the next thumbnail so stepping through feels instant.
	$effect(() => {
		const n = items[index + 1];
		if (n?.thumb && previewOf(n) !== 'pdf') new Image().src = thumbUrl(n, 'lg');
	});
</script>

<dialog
	bind:this={dialog}
	class="viewer"
	aria-label={item?.name}
	oncancel={(e) => {
		e.preventDefault();
		onClose();
	}}
	onkeydown={onKeydown}
>
	{#if item}
		<header>
			<TypeMark entry={item} />
			<div class="info">
				<strong title={item.name}>{item.name}</strong>
				<span>{familyNames[familyOf(item)]} · {formatBytes(item.size)} · {formatDate(item.modTime)}</span>
			</div>
			<span class="count" aria-label="File {index + 1} of {items.length}">
				{formatCount(index + 1)} / {formatCount(items.length)}
			</span>
			<div class="nav">
				<button class="key icon" onclick={prev} disabled={index === 0} aria-label="Previous file">
					<Icon name="chevron-left" />
				</button>
				<button class="key icon" onclick={next} disabled={index >= items.length - 1} aria-label="Next file">
					<Icon name="chevron-right" />
				</button>
			</div>
			<a class="key" href={rawUrl(item)} target="_blank" rel="noopener">
				<Icon name="open" size={16} /><span class="wide-only">New tab</span>
			</a>
			<a class="key" href={rawUrl(item, true)} download>
				<Icon name="download" size={16} /><span class="wide-only">Download</span>
			</a>
			<!-- svelte-ignore a11y_autofocus -->
			<button class="key icon signal" onclick={onClose} aria-label="Close" autofocus>
				<Icon name="x" />
			</button>
		</header>

		<div class="stage" class:paper={kind === 'text' || kind === 'table'}>
			{#key item.path}
				{#if kind === 'pdf'}
					<iframe src={rawUrl(item)} title={item.name}></iframe>
				{:else if kind === 'image'}
					<img
						class="media"
						src={thumbUrl(item, 'lg')}
						alt={item.name}
						onerror={() => broken.add(item.path)}
					/>
				{:else if kind === 'video'}
					<!-- svelte-ignore a11y_media_has_caption -->
					<video class="media" src={rawUrl(item)} poster={item.thumb ? thumbUrl(item, 'lg') : undefined} controls
						playsinline></video>
				{:else if kind === 'audio'}
					<audio src={rawUrl(item)} controls></audio>
				{:else if (kind === 'text' || kind === 'table') && item.size > TEXT_LIMIT}
					{@render fallback(item, 'This file is too large to preview here.')}
				{:else if kind === 'text' || kind === 'table'}
					{#if text.path !== item.path || (text.body === null && !text.error)}
						<span class="spinner" aria-label="Loading"></span>
					{:else if text.error}
						{@render fallback(item, `Couldn’t load the file: ${text.error}`)}
					{:else if kind === 'text'}
						<pre>{text.body}</pre>
					{:else}
						<div class="sheet">
							<table>
								<tbody>
									{#each rows.slice(0, ROW_LIMIT) as row, r (r)}
										<tr>
											<th scope="row">{r + 1}</th>
											{#each row as cell, c (c)}<td>{cell}</td>{/each}
										</tr>
									{/each}
								</tbody>
							</table>
							{#if rows.length > ROW_LIMIT}
								<p class="more">Showing the first {formatCount(ROW_LIMIT)} rows. Download the file to see the rest.</p>
							{/if}
						</div>
					{/if}
				{:else if kind === 'thumb'}
					<figure>
						<img
							class="media page"
							src={thumbUrl(item, 'lg')}
							alt="Preview of {item.name}"
							onerror={() => broken.add(item.path)}
						/>
						<figcaption>The preview saved inside this file. Download it to open the full document.</figcaption>
					</figure>
				{:else}
					{@render fallback(
						item,
						item.thumb
							? 'This file was saved without a preview picture. Download it to open it in its app.'
							: 'Kestrel can’t preview this kind of file yet.'
					)}
				{/if}
			{/key}
		</div>
	{/if}
</dialog>

{#snippet fallback(entry: Entry, message: string)}
	<div class="fallback">
		<div class="plate"><Plate {entry} /></div>
		<p>{message}</p>
		<a class="key signal" href={rawUrl(entry, true)} download><Icon name="download" size={16} /> Download</a>
	</div>
{/snippet}

<style>
	.viewer {
		width: 100vw;
		max-width: none;
		height: 100dvh;
		max-height: none;
		margin: 0;
		padding: 0;
		border: 0;
		background: var(--housing);
		color: var(--ink);
		opacity: 1;
		transform: scale(1);
		transition:
			opacity 200ms var(--ease-out),
			transform 200ms var(--ease-out);
	}

	.viewer[open] {
		display: grid;
		grid-template-rows: auto minmax(0, 1fr);
	}

	@starting-style {
		.viewer[open] {
			opacity: 0;
			transform: scale(0.985);
		}
	}

	.viewer::backdrop {
		background: rgb(20 20 18 / 0.4);
	}

	header {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		padding: 0.75rem 1rem;
		border-bottom: 1px solid var(--rule);
	}

	.info {
		display: grid;
		flex: 1;
		min-width: 0;
	}

	.info strong {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-weight: 650;
	}

	.info span,
	.count {
		color: var(--ink-3);
		font-size: 0.85rem;
		white-space: nowrap;
	}

	.info span {
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.nav {
		display: flex;
		gap: 0.35rem;
	}

	.stage {
		display: grid;
		grid-template: minmax(0, 1fr) / minmax(0, 1fr);
		place-items: center;
		min-height: 0;
		padding: 1.5rem;
		overflow: auto;
	}

	.stage.paper {
		place-items: start center;
	}

	iframe {
		width: 100%;
		height: 100%;
		border: 0;
		background: var(--paper);
		box-shadow: var(--shadow-page);
	}

	.media {
		width: 100%;
		height: 100%;
		object-fit: contain;
	}

	figure {
		display: grid;
		grid-template-rows: minmax(0, 1fr) auto;
		justify-items: center;
		gap: 0.75rem;
		width: 100%;
		height: 100%;
		margin: 0;
	}

	.page {
		width: auto;
		max-width: 100%;
		background: var(--paper);
		box-shadow: var(--shadow-page);
	}

	figcaption,
	.more {
		color: var(--ink-3);
		font-size: 0.85rem;
	}

	pre,
	.sheet {
		width: min(100%, 60rem);
		margin: 0;
		background: var(--paper);
		color: #2a2a28;
		box-shadow: var(--shadow-page);
	}

	pre {
		padding: 2rem 2.25rem;
		font: 0.85rem/1.6 ui-monospace, 'SF Mono', Menlo, Consolas, monospace;
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}

	.sheet {
		width: auto;
		max-width: 100%;
		overflow: auto;
	}

	.sheet table {
		border-collapse: collapse;
		font-size: 0.85rem;
	}

	.sheet th,
	.sheet td {
		padding: 0.35rem 0.75rem;
		border: 1px solid #e2e0da;
		white-space: nowrap;
		text-align: left;
	}

	.sheet th {
		position: sticky;
		left: 0;
		background: #f1efea;
		color: #75726a;
		font-weight: 500;
		text-align: right;
	}

	.sheet tr:first-child td {
		font-weight: 650;
	}

	.more {
		padding: 0.75rem;
	}

	.fallback {
		display: grid;
		justify-items: center;
		gap: 1rem;
		text-align: center;
	}

	.fallback .plate {
		display: flex;
		align-items: flex-end;
		justify-content: center;
		width: 12rem;
		height: 14rem;
	}

	@media (max-width: 719px) {
		.wide-only,
		.count {
			display: none;
		}
		header {
			flex-wrap: wrap;
		}
		.stage {
			padding: 0.75rem;
		}
	}
</style>
