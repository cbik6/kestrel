<script lang="ts">
	import { rawUrl, thumbUrl } from '#lib/api.ts';
	import { formatBytes, formatDate } from '#lib/format.ts';
	import type { Entry } from '#lib/types.ts';
	import Icon from './Icon.svelte';

	let {
		items,
		index = $bindable(),
		onClose
	}: { items: Entry[]; index: number; onClose: () => void } = $props();

	const item = $derived(items[index]);
	const hasPrev = $derived(index > 0);
	const hasNext = $derived(index < items.length - 1);

	function prev() {
		if (hasPrev) index--;
	}
	function next() {
		if (hasNext) index++;
	}

	function onKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') onClose();
		else if (e.key === 'ArrowLeft') prev();
		else if (e.key === 'ArrowRight') next();
	}

	// Warm the cache for the next image so arrowing through feels instant.
	$effect(() => {
		const n = items[index + 1];
		if (n && n.kind === 'image') new Image().src = thumbUrl(n, 'lg');
	});
</script>

<svelte:window onkeydown={onKeydown} />

{#if item}
	<div class="viewer" role="dialog" aria-modal="true" aria-label={item.name}>
		<header>
			<div class="info">
				<strong title={item.name}>{item.name}</strong>
				<span class="muted">{formatBytes(item.size)} · {formatDate(item.modTime)}</span>
			</div>
			<a class="icon-btn" href={rawUrl(item, true)} title="Download" aria-label="Download">
				<Icon name="download" />
			</a>
			<button class="icon-btn" onclick={onClose} title="Close (Esc)" aria-label="Close">
				<Icon name="x" />
			</button>
		</header>

		<div class="stage">
			{#key item.path}
				{#if item.kind === 'video'}
					<!-- svelte-ignore a11y_media_has_caption -->
					<video src={rawUrl(item)} poster={thumbUrl(item, 'lg')} controls autoplay playsinline
					></video>
				{:else}
					<img src={thumbUrl(item, 'lg')} alt={item.name} />
				{/if}
			{/key}
		</div>

		{#if hasPrev}
			<button class="nav left icon-btn" onclick={prev} aria-label="Previous">
				<Icon name="chevron-left" size={26} />
			</button>
		{/if}
		{#if hasNext}
			<button class="nav right icon-btn" onclick={next} aria-label="Next">
				<Icon name="chevron-right" size={26} />
			</button>
		{/if}
	</div>
{/if}

<style>
	.viewer {
		position: fixed;
		inset: 0;
		z-index: 50;
		display: grid;
		grid-template-rows: auto minmax(0, 1fr);
		background: rgb(8 8 10 / 0.96);
		color: #e8e9eb;
	}

	header {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		padding: 0.75rem 1rem;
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
		font-weight: 600;
	}

	.info .muted {
		font-size: 0.85rem;
		color: #9a9ea7;
	}

	.viewer .icon-btn {
		color: #c9ccd2;
	}

	.viewer .icon-btn:hover {
		background: rgb(255 255 255 / 0.1);
		color: #fff;
	}

	.stage {
		display: grid;
		grid-template: minmax(0, 1fr) / minmax(0, 1fr);
		min-height: 0;
		padding: 0 4rem 2rem;
	}

	.stage img,
	.stage video {
		width: 100%;
		height: 100%;
		object-fit: contain;
	}

	.nav {
		position: absolute;
		top: 50%;
		width: 3rem;
		height: 3rem;
		border-radius: 50%;
		transform: translateY(-50%);
	}

	.nav.left {
		left: 0.75rem;
	}

	.nav.right {
		right: 0.75rem;
	}

	@media (max-width: 640px) {
		.stage {
			padding: 0 0 1rem;
		}
	}
</style>
