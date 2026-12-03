<script lang="ts">
	import { formatCount, isWithin, parentOf } from '#lib/format.ts';
	import { actions as fileActions } from '#lib/state/actions.ts';
	import type { Entry } from '#lib/types.ts';
	import Dialog from './Dialog.svelte';
	import FolderPicker from './FolderPicker.svelte';

	// Move (spec 7.3): pick a folder, then one rename per item. The result,
	// its Undo and any failures are reported by `actions.move`.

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

	// The dialog is mounted for one set of items; where they are now is read once.
	// svelte-ignore state_referenced_locally
	const start = entries.length ? parentOf(entries[0].path) : '';
	let dest = $state(start);
	let busy = false;

	const movedFolders = $derived(entries.filter((e) => e.isDir).map((e) => e.path));
	const title = $derived(
		entries.length === 1 ? `Move ${entries[0].name}` : `Move ${formatCount(entries.length)} items`
	);
	const destLabel = $derived(['Library', ...dest.split('/').filter(Boolean)].join(' / '));

	/** Why the items can't go to `dest`, or null when they can. */
	const blocked = $derived.by(() => {
		if (entries.length === 0) return 'Nothing to move';
		if (movedFolders.some((p) => isWithin(dest, p))) return 'A folder can’t be moved into itself';
		if (entries.every((e) => parentOf(e.path) === dest)) {
			return entries.length === 1 ? 'It’s already in this folder' : 'They’re already in this folder';
		}
		return null;
	});

	function confirm() {
		if (busy || blocked) return;
		busy = true;
		// Close first: the action moves focus in the listing when it finishes, which it
		// can't do while a modal dialog holds the page inert. It reports by toast.
		onClose();
		void fileActions.move(entries, dest);
	}
</script>

<Dialog {open} {title} width={480} {onClose}>
	<FolderPicker {start} disabledPaths={movedFolders} onPick={(dir) => (dest = dir)} />
	<p class="dest" aria-live="polite">
		<span class="to">Move to: <strong>{destLabel}</strong></span>
		{#if blocked}<span class="why">{blocked}</span>{/if}
	</p>

	{#snippet actions()}
		<button class="btn btn-text" type="button" onclick={onClose}>Cancel</button>
		<button class="btn btn-filled" type="button" disabled={blocked !== null} onclick={confirm}>Move here</button>
	{/snippet}
</Dialog>

<style>
	.dest {
		display: grid;
		gap: 2px;
		min-height: calc(var(--leading-md) + var(--leading-xs) + 2px);
		margin-top: var(--s-3);
	}

	.to {
		overflow-wrap: anywhere;
	}

	.to strong {
		color: var(--text);
		font-weight: 500;
	}

	.why {
		color: var(--text-3);
		font-size: var(--text-xs);
		line-height: var(--leading-xs);
	}
</style>
