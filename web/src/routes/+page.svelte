<script lang="ts">
	import { onMount } from 'svelte';
	import { errorMessage } from '#lib/api.ts';
	import AppShell from '#lib/components/AppShell.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import Login from '#lib/components/Login.svelte';
	import { session } from '#lib/state/session.svelte.ts';

	// Boot: read the session, then show the error screen, a spinner, Login or the app.

	let error = $state('');
	let busy = $state(false);

	async function boot() {
		if (busy) return;
		busy = true;
		try {
			await session.refresh();
			error = '';
		} catch (e) {
			error = errorMessage(e);
		} finally {
			busy = false;
		}
	}

	onMount(boot);
</script>

{#if error}
	<main class="center">
		<div class="unreachable">
			<span class="icon"><Icon name="alert" size={48} /></span>
			<h1>Couldn’t reach the Kestrel server</h1>
			<p role="alert">{error}</p>
			<button class="btn btn-tonal" type="button" disabled={busy} onclick={boot}>
				{busy ? 'Trying…' : 'Try again'}
			</button>
		</div>
	</main>
{:else if !session.status}
	<main class="center"><span class="spinner" role="status" aria-label="Loading"></span></main>
{:else if !session.status.user}
	<Login setup={session.status.setupRequired} onDone={boot} />
{:else}
	<AppShell />
{/if}

<style>
	.unreachable {
		display: grid;
		justify-items: center;
		max-width: 360px;
	}

	.icon {
		margin-bottom: var(--s-4);
		color: var(--danger);
	}

	h1 {
		color: var(--text);
		font-size: var(--text-2xl);
		line-height: var(--leading-2xl);
	}

	p {
		margin-top: var(--s-2);
		color: var(--text-2);
		overflow-wrap: anywhere;
	}

	.btn {
		margin-top: var(--s-6);
	}
</style>
