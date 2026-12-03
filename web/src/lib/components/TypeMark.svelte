<script lang="ts">
	import type { Entry } from '#lib/types.ts';
	import { familyOf, markOf } from '#lib/files.ts';
	import Icon from './Icon.svelte';

	let { entry }: { entry: Entry } = $props();
	const family = $derived(familyOf(entry));
</script>

{#if family === 'folder'}
	<span class="mark folder" aria-hidden="true"><Icon name="folder" size={18} /></span>
{:else}
	<span class="mark" style:--c="var(--t-{family})" aria-hidden="true">{markOf(entry)}</span>
{/if}

<style>
	.mark {
		display: inline-grid;
		place-items: center;
		flex: none;
		width: 2.6rem;
		height: 1.3rem;
		border-radius: 3px;
		background: var(--c);
		color: #fff;
		font-size: 0.66rem;
		font-weight: 700;
		letter-spacing: 0.04em;
	}

	.folder {
		background: none;
		color: var(--t-folder);
	}

	@media (prefers-color-scheme: dark) {
		.mark:not(.folder) {
			color: #161615;
		}
	}
</style>
