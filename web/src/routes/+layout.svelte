<script lang="ts">
	import '@fontsource-variable/inter';
	import '../app.css';
	import { onMount } from 'svelte';
	import Tooltip from '#lib/components/Tooltip.svelte';
	import { trackFileDrags } from '#lib/state/dnd.ts';
	import { startModality } from '#lib/state/modality.ts';

	let { children } = $props();

	onMount(() => {
		const stops = [startModality(), trackFileDrags()];
		return () => stops.forEach((stop) => stop());
	});
</script>

{@render children()}
<Tooltip />
