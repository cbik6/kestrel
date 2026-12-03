<script lang="ts">
	import { glyphIcons, glyphOf } from '#lib/files.ts';
	import type { Entry } from '#lib/types.ts';
	import Icon from './Icon.svelte';

	let { entry, size = 20 }: { entry: Entry; size?: number } = $props();

	// Colour is on the icon only, never on text.
	const glyph = $derived(glyphIcons[glyphOf(entry)]);
</script>

<span class="type-icon" style:color="var(--t-{glyph.tone})">
	<Icon name={glyph.icon} {size} filled={glyph.icon === 'folder'} />
</span>

<style>
	.type-icon {
		display: inline-flex;
		flex: none;
	}

	@media (forced-colors: active) {
		.type-icon {
			color: CanvasText !important;
		}
	}
</style>
