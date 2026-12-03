<script lang="ts">
	import { MediaQuery } from 'svelte/reactivity';
	import { clearSelection } from '#lib/collection.ts';
	import { formatCount } from '#lib/format.ts';
	import { actions } from '#lib/state/actions.ts';
	import { menu, type MenuItem } from '#lib/state/menu.svelte.ts';
	import { selection } from '#lib/state/selection.svelte.ts';
	import { session } from '#lib/state/session.svelte.ts';
	import { ui } from '#lib/state/ui.svelte.ts';
	import Icon from './Icon.svelte';
	import { tooltip } from './Tooltip.svelte';

	const phone = new MediaQuery('max-width: 767px');

	const entries = $derived(selection.entries());
	const count = $derived(selection.count);
	const write = $derived(!session.readOnly);
	const downloadable = $derived(actions.can.download(entries));
	const renamable = $derived(actions.can.rename(entries));

	let bar = $state<HTMLElement>();
	let moreEl = $state<HTMLElement>();

	const rename = () => {
		if (renamable) ui.dialog = { kind: 'rename', entry: entries[0] };
	};
	const move = () => {
		if (actions.can.move(entries)) ui.dialog = { kind: 'move', entries };
	};
	const remove = () => {
		if (actions.can.remove(entries)) ui.dialog = { kind: 'delete', entries };
	};
	const download = () => {
		if (downloadable === true) actions.download(entries);
	};

	// Phones keep Download and Delete on the bar; the rest sits behind a kebab.
	function openMore() {
		if (!moreEl) return;
		const items: MenuItem[] = [];
		if (write) {
			items.push({
				kind: 'item',
				id: 'rename',
				label: 'Rename',
				icon: 'pencil',
				disabled: renamable ? undefined : 'Select one item to rename',
				run: rename
			});
			items.push({ kind: 'item', id: 'move', label: 'Move to…', icon: 'folder-move', run: move });
		}
		items.push({ kind: 'item', id: 'details', label: 'Details', icon: 'info', run: () => ui.showDetails() });
		menu.open(items, { anchor: moreEl, align: 'end' }, { label: 'More actions' });
	}

	// One tab stop; Left and Right move between the buttons.
	function onkeydown(e: KeyboardEvent) {
		if (!bar || (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight' && e.key !== 'Home' && e.key !== 'End')) return;
		const buttons = Array.from(bar.querySelectorAll<HTMLElement>('button'));
		const at = buttons.indexOf(document.activeElement as HTMLElement);
		if (at < 0) return;
		e.preventDefault();
		const n = buttons.length;
		const next =
			e.key === 'Home' ? 0 : e.key === 'End' ? n - 1 : (at + (e.key === 'ArrowRight' ? 1 : -1) + n) % n;
		for (const b of buttons) b.tabIndex = -1;
		buttons[next].tabIndex = 0;
		buttons[next].focus();
	}

	// Buttons come and go with the selection: keep exactly one of them in the tab order.
	$effect(() => {
		void count;
		void phone.current;
		void write;
		if (!bar) return;
		const buttons = Array.from(bar.querySelectorAll<HTMLElement>('button'));
		if (buttons.some((b) => b.tabIndex === 0)) return;
		if (buttons[0]) buttons[0].tabIndex = 0;
	});
</script>

<div class="slot">
	<div bind:this={bar} class="bar" role="toolbar" aria-label="Selection actions" tabindex="-1" {onkeydown}>
		<button
			type="button"
			class="icon-btn icon-btn-sm on-2"
			tabindex="-1"
			aria-label="Clear selection"
			onclick={clearSelection}
			use:tooltip={'Clear selection'}
		>
			<Icon name="x" />
		</button>
		<span class="count tabular">
			{formatCount(count)}<span class="word">&nbsp;selected</span>
		</span>

		<button
			type="button"
			class="icon-btn icon-btn-sm on-2"
			tabindex="-1"
			aria-label="Download"
			aria-disabled={downloadable !== true}
			onclick={download}
			use:tooltip={downloadable === true ? 'Download' : downloadable}
		>
			<Icon name="download" />
		</button>

		{#if write && !phone.current}
			<button
				type="button"
				class="icon-btn icon-btn-sm on-2"
				tabindex="-1"
				aria-label="Rename"
				aria-disabled={!renamable}
				onclick={rename}
				use:tooltip={renamable ? 'Rename' : 'Select one item to rename'}
			>
				<Icon name="pencil" />
			</button>
			<button
				type="button"
				class="icon-btn icon-btn-sm on-2"
				tabindex="-1"
				aria-label="Move"
				onclick={move}
				use:tooltip={'Move'}
			>
				<Icon name="folder-move" />
			</button>
		{/if}

		{#if write}
			<button
				type="button"
				class="icon-btn icon-btn-sm on-2"
				tabindex="-1"
				aria-label="Delete"
				onclick={remove}
				use:tooltip={'Delete'}
			>
				<Icon name="trash" />
			</button>
		{/if}

		{#if phone.current}
			<button
				bind:this={moreEl}
				type="button"
				class="icon-btn icon-btn-sm on-2"
				tabindex="-1"
				aria-label="More actions"
				aria-haspopup="menu"
				aria-expanded={menu.anchor === moreEl}
				onclick={openMore}
			>
				<Icon name="more-vertical" />
			</button>
		{:else}
			<button
				type="button"
				class="icon-btn icon-btn-sm on-2"
				tabindex="-1"
				aria-label="Details"
				onclick={() => ui.showDetails()}
				use:tooltip={'Details'}
			>
				<Icon name="info" />
			</button>
		{/if}
	</div>
</div>

<style>
	.slot {
		display: flex;
		flex: 1;
		align-items: center;
		min-width: 0;
		/* Lines the pill's edge up with the content edge. */
		margin-left: calc(-1 * var(--s-2));
	}

	.bar {
		display: flex;
		align-items: center;
		min-width: 0;
		height: 40px;
		padding: 0 var(--s-2) 0 var(--s-1);
		border-radius: var(--r-full);
		background: var(--surface-2);
		outline-offset: 2px;
	}

	.count {
		margin: 0 var(--s-2);
		color: var(--text);
		font-weight: 500;
		white-space: nowrap;
	}

	@media (max-width: 767px) {
		.word {
			display: none;
		}

		.count {
			margin: 0 var(--s-1);
		}
	}

	@media (pointer: coarse) {
		.bar {
			height: 44px;
			padding: 0;
		}
	}
</style>
