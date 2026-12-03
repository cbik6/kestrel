<script lang="ts">
	import { api, errorMessage } from '#lib/api.ts';

	let { setup, onDone }: { setup: boolean; onDone: () => void } = $props();

	let username = $state('');
	let password = $state('');
	let busy = $state(false);
	let error = $state('');

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		error = '';
		try {
			if (setup) await api.setup(username, password);
			else await api.login(username, password);
			onDone();
		} catch (e) {
			error = errorMessage(e);
		} finally {
			busy = false;
		}
	}
</script>

<main class="center">
	<form class="card" onsubmit={submit}>
		<div class="brand">
			<img src="/favicon.svg" alt="" width="36" height="36" />
			<h1>Kestrel</h1>
		</div>
		{#if setup}
			<p class="muted">Create the admin account to finish setting up.</p>
		{/if}
		<label>
			<span>Username</span>
			<input class="input" bind:value={username} autocomplete="username" required />
		</label>
		<label>
			<span>Password</span>
			<input
				class="input"
				type="password"
				bind:value={password}
				autocomplete={setup ? 'new-password' : 'current-password'}
				minlength={setup ? 8 : undefined}
				required
			/>
		</label>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<button class="btn primary" type="submit" disabled={busy}>
			{setup ? 'Create account' : 'Sign in'}
		</button>
	</form>
</main>

<style>
	.card {
		display: grid;
		gap: 1rem;
		width: min(100%, 22rem);
		padding: 2rem;
		border: 1px solid var(--border);
		border-radius: 14px;
		background: var(--panel);
		box-shadow: var(--shadow);
	}

	.brand {
		display: flex;
		align-items: center;
		gap: 0.75rem;
	}

	h1 {
		margin: 0;
		font-size: 1.4rem;
		letter-spacing: -0.01em;
	}

	p {
		margin: 0;
	}

	label {
		display: grid;
		gap: 0.35rem;
		font-size: 0.875rem;
		color: var(--muted);
	}

	label .input {
		color: var(--text);
	}

	.btn {
		justify-content: center;
		margin-top: 0.25rem;
	}
</style>
