<script lang="ts">
	import { untrack } from 'svelte';
	import { formatCount } from '#lib/format.ts';
	import { actions as fileActions } from '#lib/state/actions.ts';
	import { ui, type DialogState } from '#lib/state/ui.svelte.ts';
	import { uploads } from '#lib/state/uploads.svelte.ts';
	import DeleteDialog from './DeleteDialog.svelte';
	import Dialog from './Dialog.svelte';
	import FailuresDialog from './FailuresDialog.svelte';
	import MoveDialog from './MoveDialog.svelte';
	import NewFolderDialog from './NewFolderDialog.svelte';
	import RenameDialog from './RenameDialog.svelte';
	import Toaster from './Toaster.svelte';
	import UploadPanel from './UploadPanel.svelte';
	import Viewer from './Viewer.svelte';

	// Everything that sits on top of the page: the viewer, the dialog named by
	// `ui.dialog`, the upload panel and the toast. Other streams open these
	// through `ui`, `uploads` and `toasts`, never by importing them.

	/** Longer than the dialog's exit, after which a closed dialog is unmounted. */
	const EXIT_MS = 250;

	/** The dialog that is drawn: `ui.dialog`, or the last one while it plays its exit. */
	let shown = $state.raw<DialogState>(null);
	let open = $state(false);
	let exitTimer: ReturnType<typeof setTimeout> | undefined;

	$effect(() => {
		const next = ui.dialog;
		untrack(() => {
			clearTimeout(exitTimer);
			if (next) {
				shown = next;
				open = true;
			} else if (shown) {
				open = false;
				exitTimer = setTimeout(() => (shown = null), EXIT_MS);
			}
		});
	});

	$effect(() => () => clearTimeout(exitTimer));

	// Nothing left to cancel: the question answers itself.
	$effect(() => {
		if (ui.dialog?.kind === 'cancelUploads' && uploads.active === 0) ui.dialog = null;
	});

	function close() {
		ui.dialog = null;
	}

	function cancelUploads() {
		const thenSignOut = ui.dialog?.kind === 'cancelUploads' && ui.dialog.signOut === true;
		uploads.cancelAll();
		uploads.clear();
		close();
		if (thenSignOut) void fileActions.signOut(true);
	}

	/** The cancel question was asked by Sign out. */
	const signingOut = $derived(shown?.kind === 'cancelUploads' && shown.signOut === true);

	/** The count the question was asked about, so the title doesn't tick down as files finish. */
	let asked = $state(0);
	$effect(() => {
		if (ui.dialog?.kind === 'cancelUploads') asked = untrack(() => uploads.active);
	});
</script>

<Viewer />

{#if shown}
	{#key shown}
		{#if shown.kind === 'rename'}
			<RenameDialog entry={shown.entry} {open} onClose={close} />
		{:else if shown.kind === 'newFolder'}
			<NewFolderDialog dir={shown.dir} {open} onClose={close} />
		{:else if shown.kind === 'delete'}
			<DeleteDialog entries={shown.entries} {open} onClose={close} />
		{:else if shown.kind === 'move'}
			<MoveDialog entries={shown.entries} {open} onClose={close} />
		{:else if shown.kind === 'failures'}
			<FailuresDialog title={shown.title} rows={shown.rows} {open} onClose={close} />
		{:else if shown.kind === 'cancelUploads'}
			<Dialog
				{open}
				title={shown.signOut
					? `Sign out and cancel ${formatCount(asked)} ${asked === 1 ? 'upload' : 'uploads'}?`
					: `Cancel ${formatCount(asked)} ${asked === 1 ? 'upload' : 'uploads'}?`}
				onClose={close}
			>
				<p>Files that have already finished stay on the server.</p>
				{#snippet actions()}
					<button class="btn btn-text" type="button" onclick={close}>Keep uploading</button>
					<button class="btn btn-danger" type="button" onclick={cancelUploads}>
						{signingOut ? 'Cancel and sign out' : 'Cancel uploads'}
					</button>
				{/snippet}
			</Dialog>
		{/if}
	{/key}
{/if}

<UploadPanel />
<Toaster />
