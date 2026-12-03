<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { validateName } from '#lib/format.ts';
	import { actions as fileActions } from '#lib/state/actions.ts';
	import Dialog from './Dialog.svelte';

	// New folder (spec 7.4): prefilled and selected, checked as typed, server
	// refusals shown under the field.

	let {
		dir,
		open = true,
		onClose
	}: {
		/** The folder the new one is created in. Captured by the opener, not re-read here. */
		dir: string;
		/** False while the dialog plays its exit; `Overlays` unmounts it afterwards. */
		open?: boolean;
		onClose: () => void;
	} = $props();

	const uid = $props.id();
	let name = $state('Untitled folder');
	let serverError = $state('');
	let busy = $state(false);
	let input = $state<HTMLInputElement>();

	const invalid = $derived(validateName(name));
	const error = $derived(invalid ?? serverError);

	// Focus explicitly: `autofocus` does nothing when a button already has focus.
	onMount(async () => {
		await tick();
		const select = () => {
			input?.focus();
			input?.select();
		};
		select();
		// The dialog opens a tick after mounting; make sure the field has it then too.
		requestAnimationFrame(() => {
			if (document.activeElement !== input) select();
		});
	});

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		// One request, however many times Enter is pressed.
		if (busy || invalid) return;
		busy = true;
		serverError = '';
		try {
			const made = await fileActions.mkdir(dir, name, { onError: (message) => (serverError = message) });
			if (made) onClose();
			else input?.focus();
		} finally {
			busy = false;
		}
	}

	function cancel() {
		if (!busy) onClose();
	}
</script>

<Dialog {open} title="New folder" onClose={cancel}>
	<form id="{uid}-form" onsubmit={submit} novalidate>
		<label class="visually-hidden" for="{uid}-name">Folder name</label>
		<input
			bind:this={input}
			bind:value={name}
			id="{uid}-name"
			class="field"
			type="text"
			autocomplete="off"
			autocapitalize="off"
			spellcheck="false"
			enterkeyhint="done"
			aria-invalid={error ? 'true' : undefined}
			aria-describedby={error ? `${uid}-error` : undefined}
			oninput={() => (serverError = '')}
		/>
		<p id="{uid}-error" class="field-error" role="alert">{error}</p>
	</form>

	{#snippet actions()}
		<button class="btn btn-text" type="button" onclick={cancel}>Cancel</button>
		<button class="btn btn-filled" type="submit" form="{uid}-form" disabled={busy || invalid !== null}>
			{busy ? 'Creating…' : 'Create'}
		</button>
	{/snippet}
</Dialog>

<style>
	/* Holds its line whether or not there is an error, so the dialog doesn't jump. */
	.field-error {
		min-height: var(--leading-xs);
	}
</style>
