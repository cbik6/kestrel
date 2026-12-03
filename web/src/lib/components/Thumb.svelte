<script lang="ts" module>
	import { SvelteSet } from 'svelte/reactivity';

	// Thumbnails that failed (404 unsupported, 422 couldn't be made), remembered
	// for the session. Keyed by the URL, which carries the path and the file's
	// modification time, so a replaced file gets another try.
	const broken = new SvelteSet<string>();
</script>

<script lang="ts">
	import { thumbUrl } from '#lib/api.ts';
	import { familyOf } from '#lib/files.ts';
	import type { Entry } from '#lib/types.ts';
	import Icon from './Icon.svelte';
	import TypeIcon from './TypeIcon.svelte';

	let {
		entry,
		size = 'sm',
		fit = 'cover',
		iconSize = 48
	}: {
		entry: Entry;
		size?: 'sm' | 'lg';
		fit?: 'cover' | 'contain';
		/** Size of the type icon shown when there is no thumbnail. */
		iconSize?: number;
	} = $props();

	const src = $derived(thumbUrl(entry, size));
	const usable = $derived(entry.thumb === true && !entry.isDir && !broken.has(src));
	// Documents show the top of their first page; pictures are centred.
	const paper = $derived(['pdf', 'doc', 'sheet', 'slides'].includes(familyOf(entry)));

	let loaded = $state<string | null>(null);

	// Each handler is bound to the URL it was rendered for: a late event from an
	// earlier image can never mark the current one.
	const failed = (url: string) => () => broken.add(url);
	const done = (url: string) => () => (loaded = url);
</script>

<span class="thumb" class:pending={usable && loaded !== src}>
	{#if usable}
		{#key src}
			<img
				{src}
				alt=""
				loading="lazy"
				decoding="async"
				draggable="false"
				class:loaded={loaded === src}
				class:contain={fit === 'contain'}
				class:paper
				onload={done(src)}
				onerror={failed(src)}
			/>
		{/key}
		{#if entry.kind === 'video' && loaded === src}
			<span class="badge"><Icon name="play" size={14} filled /></span>
		{/if}
	{:else}
		<TypeIcon {entry} size={iconSize} />
	{/if}
</span>

<style>
	.thumb {
		position: relative;
		display: grid;
		place-items: center;
		width: 100%;
		height: 100%;
		overflow: hidden;
		border-radius: inherit;
	}

	.thumb.pending {
		background: var(--surface-3);
	}

	img {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		object-fit: cover;
		object-position: center;
		opacity: 0;
		transition: opacity var(--dur-fade) var(--ease-out);
		user-select: none;
		-webkit-user-drag: none;
	}

	img.paper {
		object-position: top center;
	}

	img.contain {
		object-fit: contain;
		object-position: center;
	}

	img.loaded {
		opacity: 1;
	}

	.badge {
		position: absolute;
		left: var(--s-2);
		bottom: var(--s-2);
		display: grid;
		place-items: center;
		width: 28px;
		height: 28px;
		border-radius: var(--r-full);
		background: var(--viewer-bg);
		color: var(--viewer-text);
		pointer-events: none;
	}
</style>
