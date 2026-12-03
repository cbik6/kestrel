<script lang="ts">
	import { onMount } from 'svelte';
	import { asset } from '$app/paths';
	import { api, ApiError, errorMessage } from '#lib/api.ts';

	// Sign in, or on first run create the admin account.

	let { setup, onDone }: { setup: boolean; onDone: () => void } = $props();

	const uid = $props.id();
	let username = $state('');
	let password = $state('');
	let busy = $state(false);
	let error = $state('');
	let first = $state<HTMLInputElement>();

	// `autofocus` does nothing once the page has loaded: focus by hand.
	onMount(() => first?.focus());

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (busy) return;
		busy = true;
		error = '';
		const creating = setup;
		try {
			if (creating) await api.setup(username, password);
			else await api.login(username, password);
			onDone();
		} catch (e) {
			if (creating && e instanceof ApiError && e.status === 409) {
				// The account was created somewhere else in the meantime. Read the
				// status again, which turns this form into the sign-in form.
				error = 'Kestrel has already been set up. Sign in with the admin account.';
				password = '';
				onDone();
			} else {
				error = errorMessage(e);
			}
		} finally {
			busy = false;
		}
	}
</script>

<main class="center">
	<form class="card" onsubmit={submit}>
		<img src={asset('favicon.svg')} alt="" width="40" height="40" />
		<p class="brand">Kestrel</p>
		<p class="tagline">A self-hosted file browser</p>

		<h1>{setup ? 'Create the admin account' : 'Sign in'}</h1>

		<label for="{uid}-user">Username</label>
		<input
			bind:this={first}
			bind:value={username}
			id="{uid}-user"
			class="field"
			name="username"
			autocomplete="username"
			autocapitalize="off"
			spellcheck="false"
			required
		/>

		<label for="{uid}-pass">Password</label>
		<input
			bind:value={password}
			id="{uid}-pass"
			class="field"
			type="password"
			name="password"
			autocomplete={setup ? 'new-password' : 'current-password'}
			minlength={setup ? 8 : undefined}
			aria-describedby={setup ? `${uid}-hint` : undefined}
			required
		/>
		{#if setup}<p class="hint" id="{uid}-hint">At least 8 characters.</p>{/if}

		{#if error}<p class="error" role="alert">{error}</p>{/if}

		<button class="btn btn-filled" type="submit" disabled={busy}>
			{busy ? 'One moment…' : setup ? 'Create account' : 'Sign in'}
		</button>
	</form>
</main>

<style>
	.card {
		display: flex;
		flex-direction: column;
		width: min(100%, 400px);
		padding: var(--s-8);
		border: 1px solid var(--border);
		border-radius: var(--r-lg);
		background: var(--surface);
		text-align: left;
	}

	.brand {
		margin-top: var(--s-4);
		color: var(--text);
		font-size: var(--text-2xl);
		line-height: var(--leading-2xl);
		font-weight: 600;
	}

	.tagline {
		color: var(--text-2);
	}

	h1 {
		margin-top: var(--s-8);
		color: var(--text);
		font-size: var(--text-lg);
		line-height: var(--leading-lg);
	}

	label {
		margin: var(--s-4) 0 var(--s-1);
		color: var(--text-2);
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
		font-weight: 500;
	}

	.field {
		height: 44px;
	}

	.hint {
		margin-top: var(--s-1);
		color: var(--text-3);
		font-size: var(--text-xs);
		line-height: var(--leading-xs);
	}

	.error {
		margin-top: var(--s-4);
		color: var(--danger);
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
	}

	.btn {
		align-self: flex-start;
		margin-top: var(--s-6);
	}

	@media (max-width: 767px) {
		.card {
			padding: var(--s-6);
		}

		.btn {
			align-self: stretch;
		}
	}

	@media (forced-colors: active) {
		.card {
			border: 1px solid CanvasText;
		}
	}
</style>
