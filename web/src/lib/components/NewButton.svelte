<script lang="ts">
	import { tick } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { listing } from '#lib/state/listing.svelte.ts';
	import { menu, type MenuItem } from '#lib/state/menu.svelte.ts';
	import { newMenu } from '#lib/state/menus.ts';
	import { ui } from '#lib/state/ui.svelte.ts';
	import Icon from './Icon.svelte';
	import Sheet from './Sheet.svelte';
	import { tooltip } from './Tooltip.svelte';

	// Adding to the current folder. In the content toolbar (>= 1024px) it is a
	// split button: "Upload" picks files straight away, and the chevron beside it
	// opens `newMenu()` (New folder, Upload files, Upload folder). On narrower
	// screens it is the floating New button, which offers the same menu: as the
	// shared menu, or as a bottom sheet on phones.

	let {
		variant = 'toolbar',
		lift = 0
	}: {
		variant?: 'toolbar' | 'fab';
		/** Floating button only: px to rise so it clears the upload panel. */
		lift?: number;
	} = $props();

	type Item = Extract<MenuItem, { kind: 'item' }>;

	const phone = new MediaQuery('(max-width: 767px)');
	const asSheet = $derived(variant === 'fab' && phone.current);

	let el = $state<HTMLButtonElement>();
	let sheetOpen = $state(false);
	let choices = $state.raw<Item[]>([]);

	function open() {
		if (!el) return;
		const items = newMenu();
		if (asSheet) {
			choices = items.filter((i): i is Item => i.kind === 'item');
			sheetOpen = choices.length > 0;
			return;
		}
		menu.open(items, { anchor: el, align: 'end' }, { label: 'New', width: 240 });
	}

	async function choose(item: Item) {
		sheetOpen = false;
		// Let the sheet close and hand focus back first, so a dialog opened by
		// `run` records a control on the page as its opener.
		await tick();
		item.run();
	}
</script>

{#if variant === 'toolbar'}
	<div class="split">
		<button class="main" type="button" onclick={() => ui.pickFiles(listing.targetDir)}>
			<Icon name="upload" size={16} />
			<span>Upload</span>
		</button>
		<button
			bind:this={el}
			class="more"
			type="button"
			aria-label="New folder and more upload options"
			aria-haspopup="menu"
			aria-expanded={menu.anchor === el}
			use:tooltip={'New folder, upload folder'}
			onclick={open}
		>
			<Icon name="chevron-down" size={16} />
		</button>
	</div>
{:else}
	<button
		bind:this={el}
		class="fab"
		type="button"
		aria-label="New"
		aria-haspopup={asSheet ? 'dialog' : 'menu'}
		aria-expanded={asSheet ? sheetOpen : menu.anchor === el}
		style:--lift="{-lift}px"
		onclick={open}
	>
		<Icon name="plus" size={24} />
	</button>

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
	/* The toolbar's one filled control: two halves of a single rectangle. */
	.split {
		display: inline-flex;
		flex: none;
		height: 32px;
	}

	.main,
	.more,
	.fab {
		display: inline-flex;
		flex: none;
		align-items: center;
		justify-content: center;
		border: 1px solid transparent;
		background: var(--accent);
		color: var(--on-accent);
		font-weight: 500;
		user-select: none;
		transition:
			background-color var(--dur-hover) var(--ease-out),
			scale var(--dur-press) var(--ease-out),
			translate var(--dur-layout) var(--ease-out);
	}

	.main {
		gap: var(--s-2);
		padding: 0 var(--s-3) 0 var(--s-2);
		border-radius: var(--r-md) 0 0 var(--r-md);
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
	}

	.more {
		width: 28px;
		border-left-color: color-mix(in srgb, var(--on-accent) 32%, transparent);
		border-radius: 0 var(--r-md) var(--r-md) 0;
	}

	/* Raised, so the focus ring isn't hidden by the other half. */
	.main:focus-visible,
	.more:focus-visible {
		position: relative;
	}

	/* Phones and tablets: a rounded square in the corner, not a circle. */
	.fab {
		position: fixed;
		right: calc(var(--s-4) + env(safe-area-inset-right));
		bottom: calc(var(--s-4) + env(safe-area-inset-bottom));
		z-index: var(--z-fab);
		width: 56px;
		height: 56px;
		border-radius: var(--r-lg);
		box-shadow: var(--shadow-2);
		translate: 0 var(--lift, 0px);
	}

	.main:active,
	.more:active,
	.more[aria-expanded='true'],
	.fab:active {
		background: var(--accent-press);
	}

	.fab:active {
		scale: var(--scale-press);
	}

	@media (hover: hover) and (pointer: fine) {
		.main:hover:not(:active),
		.more:hover:not(:active, [aria-expanded='true']),
		.fab:hover:not(:active) {
			background: var(--accent-hover);
		}
	}

	@media (pointer: coarse) {
		.split {
			height: 44px;
		}

		.more {
			width: 44px;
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
		.main,
		.more,
		.fab {
			border-color: ButtonText;
		}
	}
</style>
