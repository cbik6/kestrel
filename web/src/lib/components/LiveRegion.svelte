<script lang="ts">
	import { onMount } from 'svelte';
	import { registerLiveRegions } from '#lib/state/announce.ts';

	let polite = $state<HTMLElement>();
	let assertive = $state<HTMLElement>();

	onMount(() => registerLiveRegions(polite!, assertive!));
</script>

<!-- Both exist from first paint, empty, so readers are already listening when `announce` writes. -->
<div bind:this={polite} class="visually-hidden" role="status" aria-live="polite" aria-atomic="true"></div>
<div bind:this={assertive} class="visually-hidden" role="alert" aria-live="assertive" aria-atomic="true"></div>
