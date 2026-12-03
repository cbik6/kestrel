<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { afterNavigate, goto } from '$app/navigation';
	import { folderHref } from '#lib/format.ts';
	import { listing } from '#lib/state/listing.svelte.ts';
	import { menu } from '#lib/state/menu.svelte.ts';
	import { lastInput } from '#lib/state/modality.ts';
	import { prefs } from '#lib/state/prefs.svelte.ts';
	import { selection } from '#lib/state/selection.svelte.ts';
	import { session } from '#lib/state/session.svelte.ts';
	import { toasts } from '#lib/state/toasts.svelte.ts';
	import { ui } from '#lib/state/ui.svelte.ts';
	import { uploads } from '#lib/state/uploads.svelte.ts';
	import Browser from './Browser.svelte';
	import DetailsPane from './DetailsPane.svelte';
	import LiveRegion from './LiveRegion.svelte';
	import Menu from './Menu.svelte';
	import NewButton from './NewButton.svelte';
	import Overlays from './Overlays.svelte';
	import Sheet from './Sheet.svelte';
	import SideNav from './SideNav.svelte';

	// The frame around everything: the nav column, the content area and the
	// details column, flush to the window and split by hairlines. It owns the
	// breakpoints, the page-level shortcuts and the tab title. There is no global
	// top bar: the brand sits at the top of the nav, and search and the view
	// controls are in the content toolbar (`Browser`).

	const desktop = new MediaQuery('(min-width: 1024px)');
	const wide = new MediaQuery('(min-width: 1280px)');
	const phone = new MediaQuery('(max-width: 767px)');

	/** How details is drawn at this width (spec 9.2). */
	const detailsMode = $derived<'inline' | 'overlay' | 'sheet'>(
		wide.current ? 'inline' : desktop.current ? 'overlay' : 'sheet'
	);
	// One flag per surface, used for both drawing it and deciding what Esc does.
	const paneOpen = $derived(
		detailsMode === 'inline' ? prefs.detailsOpen : detailsMode === 'overlay' && ui.detailsOverlayOpen
	);
	const sheetOpen = $derived(detailsMode === 'sheet' && ui.detailsSheetOpen);
	const drawerOpen = $derived(!desktop.current && ui.navOpen);
	/** A modal surface has the page: its own Esc handling applies, and no page shortcuts. */
	const modalOpen = $derived(ui.dialog !== null || ui.viewer !== null || drawerOpen || sheetOpen);

	onMount(() => session.startStatsPolling());

	// The drawer and the details sheet don't survive a navigation or a wider window.
	afterNavigate(() => {
		ui.navOpen = false;
		ui.detailsSheetOpen = false;
	});
	$effect(() => {
		if (desktop.current) {
			ui.navOpen = false;
			ui.detailsSheetOpen = false;
		}
		if (detailsMode !== 'overlay') ui.detailsOverlayOpen = false;
	});

	// Tab title (12.1).
	$effect(() => {
		if (listing.isSearch) document.title = `Search: ${listing.query} · Kestrel`;
		else if (listing.isRecent || listing.path) document.title = `${listing.folderName} · Kestrel`;
		else document.title = 'Kestrel';
		return () => {
			document.title = 'Kestrel';
		};
	});

	// The overlay pane keeps its content while it fades out, then drops it so a
	// closed pane never loads previews. Keyboard closes have no fade to wait for.
	let overlayLingers = $state(false);
	$effect(() => {
		if (paneOpen) overlayLingers = true;
		else if (lastInput() === 'keyboard') overlayLingers = false;
	});

	// The details sheet's content is created the first time it opens.
	let sheetSeen = $state(false);
	$effect(() => {
		if (sheetOpen) sheetSeen = true;
	});

	// Below 1024px the floating New button rises to clear the upload panel.
	// (From 1024px the same choices are the Upload button in the content toolbar.)
	let fabLift = $state(0);
	$effect(() => {
		if (desktop.current || uploads.items.length === 0) {
			fabLift = 0;
			return;
		}
		let observer: ResizeObserver | undefined;
		let stopped = false;
		// The panel is drawn by another component in the same update: look once that has run.
		void tick().then(() => {
			const panel = document.querySelector<HTMLElement>('[aria-label="Uploads"]');
			if (stopped || !panel) return;
			const measure = () => {
				// Layout values, so the panel's own entry transform doesn't skew this.
				const bottom = parseFloat(getComputedStyle(panel).bottom) || 0;
				fabLift = Math.max(0, Math.round(bottom + panel.offsetHeight + 8 - 16));
			};
			observer = new ResizeObserver(measure);
			observer.observe(panel);
			measure();
		});
		return () => {
			stopped = true;
			observer?.disconnect();
		};
	});

	const isEditable = (t: EventTarget | null) =>
		t instanceof HTMLElement && (t.isContentEditable || t.matches('input, textarea, select'));

	function focusSearch() {
		const input = document.getElementById('search-input');
		if (!(input instanceof HTMLInputElement)) return;
		input.focus();
		input.select();
	}

	function toggleDetails() {
		ui.toggleDetails();
	}

	/**
	 * Page-level shortcuts. Bubble phase: a control that handled the key itself
	 * (the collection, a menu, an input) has already prevented or stopped it.
	 */
	function onKeydown(e: KeyboardEvent) {
		if (e.defaultPrevented || e.isComposing) return;
		const inMenu = e.target instanceof Element && e.target.closest('[role="menu"]') !== null;
		// Any modal dialog counts, including ones this shell doesn't track (the phone New sheet).
		const modal = modalOpen || document.querySelector('dialog:modal') !== null;

		if (e.key === 'Escape') {
			// One level per press: menu > dialog or viewer > drawer or sheet > overlay
			// details > selection > search. The modal surfaces close themselves.
			if (menu.isOpen) {
				e.preventDefault();
				menu.close();
			} else if (inMenu || modal || isEditable(e.target)) {
				return;
			} else if (detailsMode === 'overlay' && paneOpen) {
				e.preventDefault();
				ui.detailsOverlayOpen = false;
			} else if (selection.count > 0) {
				e.preventDefault();
				selection.clear();
			} else if (listing.isSearch) {
				e.preventDefault();
				void goto(folderHref(listing.path));
			}
			return;
		}

		if (menu.isOpen || inMenu || modal || isEditable(e.target)) return;
		const mod = e.ctrlKey || e.metaKey;

		if (mod && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'z') {
			if (toasts.current?.action?.label === 'Undo') {
				e.preventDefault();
				toasts.runAction();
			}
			return;
		}
		if (mod || e.altKey) return;

		if (e.key === '/') {
			e.preventDefault();
			focusSearch();
		} else if (e.key === 'i' || e.key === 'I') {
			e.preventDefault();
			toggleDetails();
		}
	}

	/** "Skip to files": the collection's tab stop, else its scroll region, else the panel. */
	function skipToFiles(e: MouseEvent) {
		e.preventDefault();
		const main = document.getElementById('main');
		const target =
			main?.querySelector<HTMLElement>('[data-item-path][tabindex="0"]') ??
			main?.querySelector<HTMLElement>('[data-item-path]') ??
			document.getElementById('files') ??
			main;
		target?.focus();
	}
</script>

<svelte:window onkeydown={onKeydown} />

<a class="skip" href="#files" onclick={skipToFiles}>Skip to files</a>

<div class="shell">
	{#if desktop.current}
		<div class="side"><SideNav /></div>
	{/if}

	<div class="stage">
		<main id="main" tabindex="-1">
			<Browser />
		</main>
		{#if detailsMode === 'overlay'}
			<aside
				id="details"
				class="details overlay"
				class:open={paneOpen}
				aria-label="Details"
				inert={!paneOpen}
				ontransitionend={(e) => {
					if (e.target === e.currentTarget && !paneOpen) overlayLingers = false;
				}}
			>
				{#if paneOpen || overlayLingers}
					<DetailsPane onClose={() => (ui.detailsOverlayOpen = false)} />
				{/if}
			</aside>
		{/if}
	</div>

	{#if detailsMode === 'inline' && paneOpen}
		<aside id="details" class="details inline" aria-label="Details">
			<DetailsPane onClose={() => (prefs.detailsOpen = false)} />
		</aside>
	{/if}
</div>

{#if !desktop.current}
	<Sheet open={drawerOpen} side="left" label="Navigation" onClose={() => (ui.navOpen = false)}>
		<SideNav inDrawer />
	</Sheet>

	<Sheet
		open={sheetOpen}
		side={phone.current ? 'bottom' : 'right'}
		label="Details"
		onClose={() => (ui.detailsSheetOpen = false)}
	>
		{#if sheetSeen}
			<DetailsPane modal onClose={() => (ui.detailsSheetOpen = false)} />
		{/if}
	</Sheet>

	{#if !session.readOnly && !ui.viewer && !drawerOpen && !sheetOpen}
		<NewButton variant="fab" lift={fabLift} />
	{/if}
{/if}

<Overlays />
<Menu />
<LiveRegion />

<style>
	.shell {
		display: grid;
		grid-template-rows: minmax(0, 1fr);
		grid-template-columns: minmax(0, 1fr);
		height: 100dvh;
		overflow: hidden;
		background: var(--surface);
	}

	/* The nav column: full height, on the tinted canvas, a hairline on its right. */
	.side {
		min-height: 0;
		border-right: 1px solid var(--border);
		background: var(--bg);
	}

	/* The cell the content sits in; the overlay details pane is docked inside it. */
	.stage {
		position: relative;
		display: flex;
		min-width: 0;
		min-height: 0;
	}

	/* The content area, flush to every edge: Browser's parts are its flex children. */
	main {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
		min-height: 0;
		overflow: hidden;
		background: var(--surface);
		outline: none;
	}

	.details {
		overflow: hidden;
		border-left: 1px solid var(--border);
		background: var(--surface);
	}

	@media (min-width: 1024px) {
		.shell {
			grid-template-columns: var(--nav-w) minmax(0, 1fr) auto;
		}

		/* Docked to the right edge under the toolbar, down to the bottom; the
		   content does not resize. */
		.overlay {
			position: absolute;
			top: var(--toolbar-h);
			right: 0;
			bottom: 0;
			width: min(var(--details-w), 100%);
			box-shadow: var(--shadow-3);
			/* Closed: where the exit ends. */
			visibility: hidden;
			opacity: 0;
			transform: translateX(calc(var(--s-6) * var(--motion)));
			transition:
				opacity var(--dur-panel-out) var(--ease-out),
				transform var(--dur-panel-out) var(--ease-out),
				visibility var(--dur-panel-out);
		}

		.overlay.open {
			visibility: visible;
			opacity: 1;
			transform: none;
			transition:
				opacity var(--dur-panel-in) var(--ease-out),
				transform var(--dur-panel-in) var(--ease-out),
				visibility var(--dur-panel-in);
		}

		/* Toggled with `i` or Esc: no animation on keyboard-driven actions. */
		:global(:root[data-modality='keyboard']) .overlay {
			transition: none;
		}
	}

	@media (min-width: 1280px) {
		/* A docked column: opening it narrows the content. Never animated. */
		.inline {
			width: var(--details-w);
		}
	}

	.skip {
		position: fixed;
		top: var(--s-2);
		left: var(--s-2);
		z-index: var(--z-toast);
		display: inline-flex;
		align-items: center;
		height: 36px;
		padding: 0 var(--s-4);
		border: var(--float-border);
		border-radius: var(--r-md);
		background: var(--surface);
		box-shadow: var(--shadow-2);
		color: var(--accent);
		font-weight: 500;
	}

	.skip:not(:focus-visible) {
		width: 1px;
		height: 1px;
		margin: -1px;
		padding: 0;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
		border: 0;
	}

	@media (forced-colors: active) {
		.side {
			border-right-color: CanvasText;
		}

		.details {
			border-left-color: CanvasText;
		}
	}
</style>
