<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { formatCount } from '#lib/format.ts';
	import { actions as fileActions } from '#lib/state/actions.ts';
	import type { Entry } from '#lib/types.ts';
	import Dialog from './Dialog.svelte';

	// Delete (spec 7.5). There is no trash: always confirm, never offer undo,
	// and start on Cancel.

	let {
		entries,
		open = true,
		onClose
	}: {
		entries: Entry[];
		/** False while the dialog plays its exit; `Overlays` unmounts it afterwards. */
		open?: boolean;
		onClose: () => void;
	} = $props();

	let cancelButton = $state<HTMLButtonElement>();
	let busy = false;

	const one = $derived(entries.length === 1 ? entries[0] : null);
	const folders = $derived(entries.reduce((n, e) => n + (e.isDir ? 1 : 0), 0));
	const title = $derived(one ? `Delete “${one.name}”?` : `Delete ${formatCount(entries.length)} items?`);

	onMount(async () => {
		await tick();
		cancelButton?.focus();
		requestAnimationFrame(() => {
			if (document.activeElement !== cancelButton) cancelButton?.focus();
		});
	});

	function confirm() {
		if (busy) return;
		busy = true;
		// Close first: the action moves focus to a neighbouring item when it finishes,
		// which it can't do while a modal dialog holds the page inert. It reports by toast.
		onClose();
		void fileActions.remove(entries);
	}
</script>

<Dialog {open} {title} onClose={onClose}>
	<p>
		This permanently deletes {one ? 'it' : 'them'} from the server’s disk. It can’t be undone.
	</p>
	{#if folders > 0}
		<p class="extra">
			{#if one}
				The folder and everything inside it will be deleted.
			{:else if folders === 1}
				One of them is a folder: everything inside it will be deleted too.
			{:else}
				{formatCount(folders)} of them are folders: everything inside them will be deleted too.
			{/if}
		</p>
	{/if}

	{#snippet actions()}
		<button bind:this={cancelButton} class="btn btn-text" type="button" onclick={onClose}>Cancel</button>
		<button class="btn btn-danger" type="button" onclick={confirm}>Delete</button>
	{/snippet}
</Dialog>

<style>
	.extra {
		margin-top: var(--s-2);
	}
</style>
