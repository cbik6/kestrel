<script lang="ts" module>
	import { rawUrl, thumbUrl } from '#lib/api.ts';
	import { extOf, previewOf } from '#lib/files.ts';
	import type { Entry } from '#lib/types.ts';

	/** Text and CSV files above this are not fetched into the page. */
	const TEXT_LIMIT = 2 * 1024 * 1024;
	const ROW_LIMIT = 500;
	/** Show the spinner only when loading takes longer than this. */
	const SPINNER_DELAY_MS = 150;

	// Formats every current browser draws itself. These are shown as the original
	// file (GIFs animate, small pictures stay small); the rest (HEIC, TIFF, raw
	// camera files) go through the server's 1600px JPEG.
	const nativeImages = new Set(['jpg', 'jpeg', 'jfif', 'png', 'apng', 'gif', 'webp', 'avif', 'bmp', 'ico', 'svg']);

	export function showsOriginal(e: Entry): boolean {
		return e.kind === 'image' && nativeImages.has(extOf(e.name));
	}

	/** The picture the viewer shows for an image file. */
	export function imageUrl(e: Entry): string {
		return showsOriginal(e) ? rawUrl(e) : thumbUrl(e, 'lg');
	}

	/** RFC 4180-style parser: quoted cells, doubled quotes, CR/LF. Stops after `ROW_LIMIT` + 1 rows. */
	export function parseDelimited(src: string, sep: string): string[][] {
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
</script>

<script lang="ts">
	import { untrack } from 'svelte';
	import { formatCount } from '#lib/format.ts';
	import { session } from '#lib/state/session.svelte.ts';
	import Icon from './Icon.svelte';
	import TypeIcon from './TypeIcon.svelte';

	// The per-kind renderers of spec section 8. `Viewer` keys this component by
	// path, so one instance shows one file for its whole life: nothing here can
	// mark the wrong file as broken when a late `error` event arrives.

	let { entry }: { entry: Entry } = $props();

	type View = 'pdf' | 'pdf-page' | 'image' | 'video' | 'audio' | 'text' | 'table' | 'thumb' | 'too-big' | 'none' | 'error';

	// Most phones can't show a PDF inside a page: they get the first page and a way to open it.
	const pdfInline = typeof navigator !== 'undefined' && navigator.pdfViewerEnabled === true;

	/** The original picture didn't decode here; fall back to the server's JPEG. */
	let originalFailed = $state(false);
	/** The thumbnail request failed (a file saved without a preview, for example). */
	let noThumb = $state(false);
	/** The browser refused to play it. */
	let unplayable = $state(false);
	/** A request failed: show the error layout, never a spinner. */
	let failed = $state(false);
	let attempt = $state(0);
	let pictureReady = $state(false);
	let slow = $state(false);
	let body = $state.raw<string | null>(null);

	const base = $derived(previewOf(entry));
	const hasThumb = $derived(entry.thumb === true && !noThumb);

	const view = $derived.by((): View => {
		if (failed) return 'error';
		switch (base) {
			case 'pdf':
				return pdfInline ? 'pdf' : hasThumb ? 'pdf-page' : 'none';
			case 'image':
				return showsOriginal(entry) || entry.thumb ? 'image' : 'none';
			case 'video':
				return !unplayable ? 'video' : hasThumb ? 'thumb' : 'none';
			case 'audio':
				return unplayable ? 'none' : 'audio';
			case 'text':
			case 'table':
				return entry.size > TEXT_LIMIT ? 'too-big' : base;
			case 'thumb':
				return hasThumb ? 'thumb' : 'none';
			default:
				return 'none';
		}
	});

	const useOriginal = $derived(showsOriginal(entry) && !originalFailed);
	const pictureSrc = $derived(view === 'image' && useOriginal ? rawUrl(entry) : thumbUrl(entry, 'lg'));
	const vector = $derived(useOriginal && extOf(entry.name) === 'svg');

	const pending = $derived(
		view === 'image' || view === 'thumb' || view === 'pdf-page'
			? !pictureReady
			: (view === 'text' || view === 'table') && body === null
	);

	const rows = $derived(
		view === 'table' && body !== null ? parseDelimited(body, extOf(entry.name) === 'tsv' ? '\t' : ',') : []
	);

	const noPreviewMessage = $derived.by(() => {
		if (base === 'pdf') return 'This device can’t show PDFs inside the page.';
		if (entry.kind === 'video') return 'This browser can’t play this kind of video.';
		if (entry.kind === 'audio') return 'This browser can’t play this kind of audio.';
		if (entry.thumb) return 'This file was saved without a preview.';
		return 'Kestrel can’t preview this kind of file yet.';
	});

	// The spinner waits 150ms, so fast loads never flash one.
	$effect(() => {
		void attempt;
		slow = false;
		const timer = setTimeout(() => (slow = true), SPINNER_DELAY_MS);
		return () => clearTimeout(timer);
	});

	// Text and CSV are fetched and drawn here; everything else is the browser's job.
	$effect(() => {
		if (view !== 'text' && view !== 'table') return;
		void attempt;
		const url = untrack(() => rawUrl(entry));
		const ctrl = new AbortController();
		body = null;
		fetch(url, { signal: ctrl.signal, credentials: 'same-origin' })
			.then(async (res) => {
				if (res.status === 401) {
					session.signedOut();
					return;
				}
				// `statusText` is empty over HTTP/2: go by `ok` alone.
				if (!res.ok) throw new Error(`HTTP ${res.status}`);
				const text = await res.text();
				if (!ctrl.signal.aborted) body = text;
			})
			.catch(() => {
				if (!ctrl.signal.aborted) failed = true;
			});
		return () => ctrl.abort();
	});

	function onPictureError() {
		// The original may be a format this browser lacks (AVIF on an old one): try the JPEG.
		if (view === 'image' && useOriginal && entry.thumb) {
			originalFailed = true;
			return;
		}
		// A missing saved preview is an answer, not a failure.
		if (view === 'thumb' || view === 'pdf-page') {
			noThumb = true;
			return;
		}
		failed = true;
	}

	function retry() {
		originalFailed = false;
		noThumb = false;
		unplayable = false;
		pictureReady = false;
		failed = false;
		attempt++;
	}
</script>

{#snippet download()}
	<a class="btn cta" href={rawUrl(entry, true)} download={entry.name}>
		<Icon name="download" />Download
	</a>
{/snippet}

{#snippet notice(heading: string, message: string, tryAgain: boolean)}
	<div class="notice">
		<span class="big-icon"><TypeIcon {entry} size={64} /></span>
		<h3 class="heading">{heading}</h3>
		<p class="message">{message}</p>
		<div class="notice-actions">
			{#if tryAgain}
				<button class="btn quiet" type="button" onclick={retry}><Icon name="refresh" />Try again</button>
			{:else if base === 'pdf'}
				<a class="btn quiet" href={rawUrl(entry)} target="_blank" rel="noopener"><Icon name="external" />Open PDF</a>
			{/if}
			{@render download()}
		</div>
	</div>
{/snippet}

<!-- `data-bare` marks empty space: `Viewer` closes when it is clicked. -->
<div class="fit" class:with-caption={view === 'thumb' || view === 'pdf-page'} data-bare>
	{#if pending && slow}
		<span class="spinner wait" role="status" aria-label="Loading"></span>
	{/if}

	{#key attempt}
		{#if view === 'pdf'}
			<iframe class="pdf" src={rawUrl(entry)} title={entry.name}></iframe>
		{:else if view === 'image'}
			<img
				class="picture"
				class:vector
				src={pictureSrc}
				alt={entry.name}
				draggable="false"
				onload={() => (pictureReady = true)}
				onerror={onPictureError}
			/>
		{:else if view === 'thumb' || view === 'pdf-page'}
			<img
				class="picture page"
				src={pictureSrc}
				alt="Preview of {entry.name}"
				draggable="false"
				onload={() => (pictureReady = true)}
				onerror={onPictureError}
			/>
			<div class="caption">
				{#if view === 'pdf-page'}
					<p>First page only on this device.</p>
					<a class="btn quiet" href={rawUrl(entry)} target="_blank" rel="noopener"><Icon name="external" />Open PDF</a>
				{:else if entry.kind === 'video'}
					<p>This browser can’t play this video. Download it to watch it.</p>
				{:else}
					<p>This is the preview saved inside the file. Download it to open the full document.</p>
				{/if}
			</div>
		{:else if view === 'video'}
			<!-- Never autoplays. Leaving the file destroys the element, which stops it. -->
			<!-- svelte-ignore a11y_media_has_caption -->
			<video
				class="video"
				src={rawUrl(entry)}
				poster={entry.thumb ? thumbUrl(entry, 'lg') : undefined}
				controls
				playsinline
				preload="metadata"
				onerror={() => (unplayable = true)}
			></video>
		{:else if view === 'audio'}
			<div class="audio-card">
				<span class="big-icon"><TypeIcon {entry} size={64} /></span>
				<p class="audio-name">{entry.name}</p>
				<audio src={rawUrl(entry)} controls preload="metadata" onerror={() => (unplayable = true)}></audio>
			</div>
		{:else if view === 'text'}
			{#if body !== null}
				<!-- Focusable so the keyboard can scroll it. -->
				<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
				<div class="paper text" tabindex="0" role="document" aria-label="Contents of {entry.name}">
					{#if body === ''}
						<p class="empty">This file is empty.</p>
					{:else}
						<pre>{body}</pre>
					{/if}
				</div>
			{/if}
		{:else if view === 'table'}
			{#if body !== null}
				<!-- `data-own-arrows`: Left and Right scroll the sheet instead of changing file. -->
				<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
				<div class="paper sheet" tabindex="0" role="document" aria-label="Contents of {entry.name}" data-own-arrows>
					{#if rows.length === 0}
						<p class="empty">This file is empty.</p>
					{:else}
						<table>
							<thead>
								<tr>
									<th class="n" scope="row">1</th>
									{#each rows[0] as cell, c (c)}<th scope="col">{cell}</th>{/each}
								</tr>
							</thead>
							<tbody>
								{#each rows.slice(1, ROW_LIMIT) as row, r (r)}
									<tr>
										<th class="n" scope="row">{r + 2}</th>
										{#each row as cell, c (c)}<td>{cell}</td>{/each}
									</tr>
								{/each}
							</tbody>
						</table>
						{#if rows.length > ROW_LIMIT}
							<p class="more">
								Showing the first {formatCount(ROW_LIMIT)} rows. Download the file to see the rest.
							</p>
						{/if}
					{/if}
				</div>
			{/if}
		{:else if view === 'too-big'}
			{@render notice('Too large to preview', 'Text files over 2 MB aren’t shown here. Download it to read it.', false)}
		{:else if view === 'error'}
			{@render notice('Couldn’t load this file', 'Check the connection to the server, then try again.', true)}
		{:else}
			{@render notice('No preview available', noPreviewMessage, false)}
		{/if}
	{/key}
</div>

<style>
	.fit {
		position: relative;
		isolation: isolate;
		display: grid;
		grid-template: minmax(0, 1fr) / minmax(0, 1fr);
		place-items: center;
		width: 100%;
		height: 100%;
		min-width: 0;
		min-height: 0;
	}

	.fit.with-caption {
		grid-template-rows: minmax(0, 1fr) auto;
		row-gap: var(--s-3);
	}

	/* Behind the picture, which paints over it as it arrives. */
	.wait {
		position: absolute;
		inset: 0;
		z-index: -1;
		margin: auto;
		color: var(--viewer-text-2);
		pointer-events: none;
	}

	/* Originals at their own size, shrunk to fit: never enlarged. */
	.picture {
		width: auto;
		max-width: 100%;
		height: auto;
		max-height: 100%;
		object-fit: contain;
		user-select: none;
		-webkit-touch-callout: none;
	}

	/* An SVG has no pixels to protect, and often no size of its own. */
	.picture.vector {
		width: 100%;
		height: 100%;
	}

	.picture.page {
		border-radius: var(--r-sm);
		background: var(--paper);
	}

	.caption {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: center;
		gap: var(--s-2) var(--s-4);
		max-width: 60ch;
		color: var(--viewer-text-2);
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
		text-align: center;
	}

	.pdf {
		width: min(1100px, 100%);
		height: 100%;
		border: 0;
		border-radius: var(--r-md);
		background: var(--paper);
	}

	.video {
		max-width: 100%;
		max-height: 100%;
		border-radius: var(--r-md);
	}

	.audio-card {
		display: grid;
		justify-items: center;
		gap: var(--s-4);
		width: min(480px, 100%);
		padding: var(--s-8);
		border-radius: var(--r-xl);
		background: var(--viewer-bar);
	}

	.audio-name {
		max-width: 100%;
		overflow-wrap: anywhere;
		color: var(--viewer-text);
		font-size: var(--text-lg);
		line-height: var(--leading-lg);
		font-weight: 500;
		text-align: center;
	}

	audio {
		width: 100%;
	}

	/* The viewer is dark in both themes; the type colours are tuned for the page. */
	.big-icon {
		display: inline-flex;
	}

	.big-icon :global(.type-icon) {
		color: var(--viewer-text-2) !important;
	}

	/* Paper: light in both themes. */
	.paper {
		align-self: stretch;
		height: 100%;
		overflow: auto;
		overscroll-behavior: contain;
		border-radius: var(--r-md);
		background: var(--paper);
		color: var(--paper-text);
		color-scheme: light;
		scrollbar-color: var(--paper-text-3) transparent;
		touch-action: auto;
	}

	.paper::selection,
	.paper ::selection {
		background: var(--paper-head);
		color: var(--paper-text);
	}

	.paper.text {
		width: min(880px, 100%);
		padding: var(--s-8);
	}

	pre {
		margin: 0;
		font-family: var(--font-mono);
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
		white-space: pre-wrap;
		overflow-wrap: anywhere;
		tab-size: 4;
	}

	.paper.sheet {
		width: min(1100px, 100%);
	}

	table {
		border-spacing: 0;
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
		font-variant-numeric: tabular-nums;
	}

	th,
	td {
		padding: 6px var(--s-3);
		border-right: 1px solid var(--paper-rule);
		border-bottom: 1px solid var(--paper-rule);
		background: var(--paper);
		font-weight: 400;
		text-align: start;
		white-space: nowrap;
	}

	thead th {
		position: sticky;
		top: 0;
		z-index: 1;
		background: var(--paper-head);
		font-weight: 500;
	}

	.n {
		position: sticky;
		left: 0;
		z-index: 1;
		min-width: 48px;
		background: var(--paper-head);
		color: var(--paper-text-3);
		font-weight: 400;
		text-align: end;
	}

	thead .n {
		z-index: 2;
	}

	.more,
	.empty {
		color: var(--paper-text-3);
		font-family: var(--font-ui);
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
	}

	.more {
		position: sticky;
		left: 0;
		padding: var(--s-3);
	}

	.sheet .empty {
		padding: var(--s-8);
	}

	.notice {
		display: grid;
		justify-items: center;
		max-width: 44ch;
		text-align: center;
	}

	.heading {
		margin-top: var(--s-4);
		color: var(--viewer-text);
		font-size: var(--text-lg);
		line-height: var(--leading-lg);
		font-weight: 500;
	}

	.message {
		margin-top: var(--s-1);
		color: var(--viewer-text-2);
		font-size: var(--text-md);
		line-height: var(--leading-md);
		text-wrap: pretty;
	}

	.notice-actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--s-2);
		margin-top: var(--s-6);
	}

	.cta {
		background: var(--viewer-accent);
		color: var(--viewer-on-accent);
	}

	.quiet {
		background: var(--viewer-control);
		color: var(--viewer-text);
	}

	.cta:active {
		background: color-mix(in srgb, var(--viewer-accent) 84%, var(--viewer-on-accent));
	}

	.quiet:active {
		background: var(--viewer-control-hover);
	}

	@media (hover: hover) and (pointer: fine) {
		.cta:hover:not(:active) {
			background: color-mix(in srgb, var(--viewer-accent) 88%, var(--viewer-text));
		}

		.quiet:hover {
			background: var(--viewer-control-hover);
		}
	}

	@media (max-width: 767px) {
		.pdf,
		.paper,
		.video {
			border-radius: 0;
		}

		.paper.text {
			padding: var(--s-4);
		}

		.caption,
		.notice {
			padding-inline: var(--s-4);
		}

		.fit.with-caption {
			padding-bottom: var(--s-3);
		}
	}

	@media (forced-colors: active) {
		.audio-card,
		.paper {
			border: 1px solid CanvasText;
		}
	}
</style>
