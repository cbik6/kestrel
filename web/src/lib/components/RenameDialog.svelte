<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { validateName } from '#lib/format.ts';
	import { actions as fileActions } from '#lib/state/actions.ts';
	import type { Entry } from '#lib/types.ts';
	import Dialog from './Dialog.svelte';

	// Rename (spec 7.2). The name is checked as it is typed; a server refusal
	// (409 and anything else) is shown under the field and the dialog stays.

	let {
		entry,
		open = true,
		onClose
	}: {
		entry: Entry;
		/** False while the dialog plays its exit; `Overlays` unmounts it afterwards. */
		open?: boolean;
		onClose: () => void;
	} = $props();

	const uid = $props.id();
	// The dialog is mounted for one entry: its name seeds the field once.
	// svelte-ignore state_referenced_locally
	let name = $state(entry.name);
	let serverError = $state('');
	let busy = $state(false);
	let input = $state<HTMLInputElement>();

	const invalid = $derived(validateName(name));
	const error = $derived(invalid ?? serverError);

	// Focus explicitly: `autofocus` does nothing when a button already has focus.
	onMount(async () => {
		await tick();
		const select = () => {
			const el = input;
			if (!el) return;
			el.focus();
			// Files: select the stem, so typing keeps the extension. Folders: everything.
			const dot = entry.isDir ? -1 : el.value.lastIndexOf('.');
			el.setSelectionRange(0, dot > 0 ? dot : el.value.length);
		};
		select();
		// The dialog opens a tick after mounting; make sure the field has it then too.
		requestAnimationFrame(() => {
			if (document.activeElement !== input) select();
		});
	});

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (busy || invalid) return;
		if (name.trim() === entry.name) {
			onClose();
			return;
		}
		busy = true;
		serverError = '';
		try {
			const ok = await fileActions.rename(entry, name, { onError: (message) => (serverError = message) });
			if (ok) onClose();
			else input?.focus();
		} finally {
			busy = false;
		}
	}

	function cancel() {
		if (!busy) onClose();
	}
</script>

<Dialog {open} title="Rename" onClose={cancel}>
	<form id="{uid}-form" onsubmit={submit} novalidate>
		<label class="visually-hidden" for="{uid}-name">Name</label>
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
			{busy ? 'Renaming…' : 'Rename'}
		</button>
	{/snippet}
</Dialog>

<style>
	/* Holds its line whether or not there is an error, so the dialog doesn't jump. */
	.field-error {
		min-height: var(--leading-xs);
	}
</style>
