<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorMessage } from '#lib/api.ts';
	import type { AuthStatus } from '#lib/types.ts';
	import Login from '#lib/components/Login.svelte';
	import Browser from '#lib/components/Browser.svelte';

	let status = $state<AuthStatus | null>(null);
	let error = $state('');

	async function refresh() {
		try {
			status = await api.status();
			error = '';
		} catch (e) {
			error = errorMessage(e);
		}
	}

	onMount(refresh);
</script>

{#if error}
	<main class="center">
		<div>
			<p class="error">Couldn’t reach the Kestrel server: {error}</p>
			<button class="key" onclick={refresh}>Try again</button>
		</div>
	</main>
{:else if !status}
	<main class="center"><span class="spinner" aria-label="Loading"></span></main>
{:else if !status.user}
	<Login setup={status.setupRequired} onDone={refresh} />
{:else}
	<Browser {status} onSignedOut={refresh} />
{/if}
