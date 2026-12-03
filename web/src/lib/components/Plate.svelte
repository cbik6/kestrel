<script lang="ts">
	// A type plate stands in for a file with no thumbnail: a blank page (or
	// slide, or sheet) of the file's shape, stamped with its type.
	import type { Entry } from '#lib/types.ts';
	import { familyOf, markOf, pageShape } from '#lib/files.ts';
	import Icon from './Icon.svelte';

	let { entry }: { entry: Entry } = $props();
	const family = $derived(familyOf(entry));
	const shape = $derived(pageShape(family));
</script>

<div class="plate {shape}" class:folder={family === 'folder'} style:--c="var(--t-{family})" aria-hidden="true">
	{#if family === 'folder'}
		<Icon name="folder" size={40} />
	{:else}
		<span class="stamp">{markOf(entry)}</span>
		<span class="lines"><i></i><i></i><i></i></span>
	{/if}
</div>

<style>
	.plate {
		position: relative;
		display: grid;
		align-content: space-between;
		max-width: 100%;
		max-height: 100%;
		padding: 12%;
		background: var(--paper);
		box-shadow: var(--shadow-page);
		color: var(--c);
	}

	.portrait {
		height: 100%;
		aspect-ratio: 8.5 / 11;
	}
	.landscape {
		width: 100%;
		aspect-ratio: 16 / 10;
	}
	.square {
		height: 88%;
		aspect-ratio: 1;
	}

	.folder {
		place-items: center;
		background: none;
		box-shadow: none;
		color: var(--ink-3);
	}

	.stamp {
		justify-self: start;
		padding: 0.15em 0.45em;
		border-radius: 3px;
		background: var(--c);
		color: #fff;
		font-size: 0.72rem;
		font-weight: 700;
		letter-spacing: 0.06em;
	}

	.lines {
		display: grid;
		gap: 7px;
	}
	.lines i {
		height: 4px;
		border-radius: 2px;
		background: #e7e5e0;
	}
	.lines i:nth-child(2) {
		width: 80%;
	}
	.lines i:nth-child(3) {
		width: 55%;
	}
</style>
