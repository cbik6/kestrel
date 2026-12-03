<script lang="ts">
	import Dialog from './Dialog.svelte';

	// What went wrong, item by item, after a move or delete loop only partly
	// worked (spec 4.3). Opened from the toast's "Details" action.

	let {
		title,
		rows,
		open = true,
		onClose
	}: {
		title: string;
		rows: { name: string; message: string }[];
		/** False while the dialog plays its exit; `Overlays` unmounts it afterwards. */
		open?: boolean;
		onClose: () => void;
	} = $props();
</script>

<Dialog {open} {title} width={480} {onClose}>
	<ul class="rows">
		{#each rows as row, i (i)}
			<li class="row">
				<span class="name">{row.name}</span>
				<span class="message">{row.message}</span>
			</li>
		{/each}
	</ul>

	{#snippet actions()}
		<button class="btn btn-filled" type="button" onclick={onClose}>Done</button>
	{/snippet}
</Dialog>

<style>
	.row {
		display: grid;
		gap: 2px;
		padding: var(--s-3) 0;
		border-top: 1px solid var(--border);
	}

	.row:first-child {
		padding-top: 0;
		border-top: 0;
	}

	.row:last-child {
		padding-bottom: 0;
	}

	.name {
		overflow-wrap: anywhere;
		color: var(--text);
		font-weight: 500;
	}

	.message {
		overflow-wrap: anywhere;
		color: var(--text-2);
	}
</style>
