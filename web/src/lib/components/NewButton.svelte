<script lang="ts">
	import { tick } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { menu, type MenuItem } from '#lib/state/menu.svelte.ts';
	import { newMenu } from '#lib/state/menus.ts';
	import { ui } from '#lib/state/ui.svelte.ts';
	import Icon from './Icon.svelte';
	import Sheet from './Sheet.svelte';

	// "New": the labelled button in the nav, or the floating button on narrow
	// screens. Both offer `newMenu()`: as the shared menu, as a bottom sheet
	// (the floating button on phones), or as rows under the button (`inline`).

	let {
		variant = 'nav',
		inline = false,
		lift = 0
	}: {
		variant?: 'nav' | 'fab';
		/**
		 * Inside the nav drawer. The drawer is modal, which makes the shared menu
		 * (drawn outside it) inert, so the choices open in place instead.
		 */
		inline?: boolean;
		/** Floating button only: px to rise so it clears the upload panel. */
		lift?: number;
	} = $props();

	type Item = Extract<MenuItem, { kind: 'item' }>;

	const phone = new MediaQuery('(max-width: 767px)');
	const asSheet = $derived(variant === 'fab' && phone.current);

	let el = $state<HTMLButtonElement>();
	let sheetOpen = $state(false);
	let expanded = $state(false);
	let choices = $state.raw<Item[]>([]);

	function open() {
		if (!el) return;
		const items = newMenu();
		if (asSheet || inline) {
			choices = items.filter((i): i is Item => i.kind === 'item');
			if (inline) expanded = !expanded && choices.length > 0;
			else sheetOpen = choices.length > 0;
			return;
		}
		menu.open(items, { anchor: el, align: variant === 'fab' ? 'end' : 'start' }, { label: 'New', width: 240 });
	}

	async function choose(item: Item) {
		sheetOpen = false;
		expanded = false;
		if (inline) ui.navOpen = false;
		// Let the sheet or drawer close and hand focus back first, so a dialog
		// opened by `run` records a control on the page as its opener.
		await tick();
		item.run();
	}
</script>

<button
	bind:this={el}
	class={variant}
	type="button"
	aria-label={variant === 'fab' ? 'New' : undefined}
	aria-haspopup={inline ? undefined : asSheet ? 'dialog' : 'menu'}
	aria-expanded={inline ? expanded : asSheet ? sheetOpen : menu.anchor === el}
	style:--lift={variant === 'fab' ? `${-lift}px` : undefined}
	onclick={open}
>
	<Icon name="plus" size={24} />
	{#if variant === 'nav'}<span>New</span>{/if}
</button>

{#if inline && expanded}
	<ul class="inline">
		{#each choices as item (item.id)}
			<li>
				<button class="choice" type="button" onclick={() => choose(item)}>
					{#if item.icon}<Icon name={item.icon} />{/if}
					<span>{item.label}</span>
				</button>
			</li>
		{/each}
	</ul>
{/if}

{#if variant === 'fab'}
	<Sheet open={sheetOpen && asSheet} side="bottom" label="New" onClose={() => (sheetOpen = false)}>
		<ul class="rows">
			{#each choices as item (item.id)}
				<li>
					<button class="row" type="button" onclick={() => choose(item)}>
						{#if item.icon}<Icon name={item.icon} size={24} />{/if}
						<span>{item.label}</span>
					</button>
				</li>
			{/each}
		</ul>
	</Sheet>
{/if}

<style>
	.nav,
	.fab {
		display: inline-flex;
		flex: none;
		align-items: center;
		border: 1px solid transparent;
		border-radius: var(--r-xl);
		background: var(--accent);
		color: var(--on-accent);
		font-weight: 500;
		user-select: none;
		transition:
			background-color var(--dur-hover) var(--ease-out),
			scale var(--dur-press) var(--ease-out),
			translate var(--dur-layout) var(--ease-out);
	}

	.nav {
		align-self: flex-start;
		gap: var(--s-3);
		height: 56px;
		margin: var(--s-2) 0 var(--s-4) var(--s-1);
		padding: 0 var(--s-5) 0 var(--s-4);
		box-shadow: var(--shadow-1);
	}

	.fab {
		position: fixed;
		right: calc(var(--s-4) + env(safe-area-inset-right));
		bottom: calc(var(--s-4) + env(safe-area-inset-bottom));
		z-index: var(--z-fab);
		justify-content: center;
		width: 56px;
		height: 56px;
		box-shadow: var(--shadow-3);
		translate: 0 var(--lift, 0px);
	}

	.nav:active,
	.fab:active {
		background: var(--accent-press);
		scale: var(--scale-press);
	}

	@media (hover: hover) and (pointer: fine) {
		.nav:hover:not(:active),
		.fab:hover:not(:active) {
			background: var(--accent-hover);
		}
	}

	/* The drawer's choices: nav rows, right under the button. */
	.inline {
		flex: none;
		margin: calc(-1 * var(--s-2)) 0 var(--s-2);
	}

	.choice {
		display: flex;
		align-items: center;
		gap: var(--s-3);
		width: 100%;
		height: 44px;
		padding: 0 var(--s-4) 0 var(--s-3);
		border-radius: var(--r-full);
		color: var(--text-2);
		font-weight: 500;
		text-align: left;
		outline-offset: -2px;
	}

	.choice:active {
		background: var(--surface-3);
	}

	@media (hover: hover) and (pointer: fine) {
		.choice:hover {
			background: var(--surface-3);
		}
	}

	.rows {
		padding: 0 0 var(--s-2);
	}

	.row {
		display: flex;
		align-items: center;
		gap: var(--s-4);
		width: 100%;
		height: 56px;
		padding: 0 var(--s-6);
		color: var(--text);
		font-size: var(--text-lg);
		line-height: var(--leading-lg);
		text-align: left;
		outline-offset: -2px;
	}

	.row :global(svg) {
		color: var(--text-2);
	}

	.row:active {
		background: var(--surface-3);
	}

	@media (hover: hover) and (pointer: fine) {
		.row:hover:not(:active) {
			background: var(--surface-2);
		}
	}

	@media (forced-colors: active) {
		.nav,
		.fab {
			border-color: ButtonText;
		}
	}
</style>
