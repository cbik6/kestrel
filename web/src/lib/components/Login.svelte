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
	<form class="unit" onsubmit={submit}>
		<h1><i class="dot" aria-hidden="true"></i>Kestrel</h1>
		<p class="muted">
			{setup
				? 'Create the admin account to finish setting up your file browser.'
				: 'Sign in to your file browser.'}
		</p>
		<label>
			<span class="label">Username</span>
			<input class="field" bind:value={username} autocomplete="username" required />
		</label>
		<label>
			<span class="label">Password</span>
			<input
				class="field"
				type="password"
				bind:value={password}
				autocomplete={setup ? 'new-password' : 'current-password'}
				minlength={setup ? 8 : undefined}
				required
			/>
			{#if setup}<span class="hint">At least 8 characters.</span>{/if}
		</label>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<button class="key signal" type="submit" disabled={busy}>
			{busy ? 'One moment…' : setup ? 'Create account' : 'Sign in'}
		</button>
	</form>
</main>

<style>
	.unit {
		display: grid;
		gap: 1.1rem;
		width: min(100%, 23rem);
		padding: 2.25rem 2rem 2rem;
		border-radius: 12px;
		background: var(--panel);
		box-shadow:
			0 1px 0 var(--key-light) inset,
			0 2px 0 var(--key-skirt),
			var(--shadow-page);
	}

	h1 {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		font-size: 1.6rem;
		font-weight: 700;
		letter-spacing: -0.02em;
	}

	.dot {
		width: 0.85rem;
		height: 0.85rem;
		border-radius: 50%;
		background: var(--signal);
	}

	label {
		display: grid;
		gap: 0.4rem;
	}

	.field {
		background: var(--housing);
	}

	.hint {
		color: var(--ink-3);
		font-size: 0.82rem;
	}

	.key {
		height: 2.6rem;
		margin-top: 0.4rem;
	}
</style>
