<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { beforeNavigate } from '$app/navigation';
	import { menu, type MenuItem, type OpenMenu } from '#lib/state/menu.svelte.ts';
	import Icon from './Icon.svelte';
	import { tooltip } from './Tooltip.svelte';

	// The single menu host (spec section 5). Mounted once by AppShell; everything
	// opens it through `menu.open`.
	//
	// A modal <dialog> (drawer, sheet, viewer, any dialog) makes everything
	// outside its subtree inert, top-layer popovers included. So before showing,
	// the host element is moved into the modal dialog the menu was opened from.
	// It is still drawn in the top layer, placed against the viewport.

	const MARGIN = 8;
	const TRIGGER_GAP = 4;

	let el = $state<HTMLDivElement>();
	// What is drawn. Kept after closing so the exit transition has something to fade.
	let shown = $state.raw<MenuItem[]>([]);
	let label = $state('Menu');
	let returnTo: HTMLElement | null = null;
	let typed = '';
	let typedAt = 0;

	// One leading column for icons and radio checks, only when some item uses it.
	const lead = $derived(shown.some((i) => i.kind === 'item' && (i.icon !== undefined || i.checked !== undefined)));

	beforeNavigate(() => menu.close());

	$effect(() => {
		const current = menu.current;
		if (!el) return;
		untrack(() => {
			if (current) void show(current);
			else hide(true);
		});
	});

	// While open: anything that happens outside closes it.
	$effect(() => {
		if (!menu.isOpen) return;
		const outside = (e: Event) => !(e.target instanceof Node && el?.contains(e.target));
		const onPointerDown = (e: PointerEvent) => {
			if (!outside(e)) return;
			// A plain click outside only dismisses: it must not also press what is under it.
			// A right click is let through so it can open the next menu.
			if (e.button === 0 && !e.ctrlKey) swallowNextClick();
			menu.close();
		};
		const onScroll = (e: Event) => {
			if (outside(e)) menu.close();
		};
		const close = () => menu.close();
		// Esc closes only the menu. The keydown handler already stops it; this covers a
		// browser that still sends the close request to the dialog the menu sits in.
		const onCancel = (e: Event) => {
			if (!(e.target instanceof HTMLDialogElement)) return;
			e.preventDefault();
			e.stopImmediatePropagation();
			menu.close();
		};
		window.addEventListener('cancel', onCancel, true);
		window.addEventListener('pointerdown', onPointerDown, true);
		window.addEventListener('wheel', onScroll, { capture: true, passive: true });
		window.addEventListener('scroll', onScroll, { capture: true, passive: true });
		window.addEventListener('resize', close);
		window.addEventListener('blur', close);
		return () => {
			window.removeEventListener('cancel', onCancel, true);
			window.removeEventListener('pointerdown', onPointerDown, true);
			window.removeEventListener('wheel', onScroll, { capture: true });
			window.removeEventListener('scroll', onScroll, { capture: true });
			window.removeEventListener('resize', close);
			window.removeEventListener('blur', close);
		};
	});

	function swallowNextClick() {
		const stop = (e: Event) => {
			e.preventDefault();
			e.stopPropagation();
		};
		const done = () => {
			// The click, if there is one, follows pointerup in the same task.
			setTimeout(() => window.removeEventListener('click', stop, true));
			window.removeEventListener('pointerup', done, true);
			window.removeEventListener('pointercancel', done, true);
		};
		window.addEventListener('click', stop, { capture: true, once: true });
		window.addEventListener('pointerup', done, true);
		window.addEventListener('pointercancel', done, true);
	}

	/** The modal dialog the menu was opened from, if any: the menu must live inside it. */
	function hostFor(current: OpenMenu): HTMLElement {
		const from =
			'anchor' in current.at
				? current.at.anchor
				: (document.elementFromPoint(current.at.x, current.at.y) ?? current.returnFocus);
		const modal =
			from?.closest<HTMLElement>('dialog:modal') ??
			current.returnFocus?.closest<HTMLElement>('dialog:modal') ??
			// Opened from nowhere in particular: the dialog shown last is the one on top.
			Array.from(document.querySelectorAll<HTMLElement>('dialog:modal')).at(-1);
		return modal ?? document.body;
	}

	const itemEls = () => Array.from(el?.querySelectorAll<HTMLElement>('[data-menu-item]') ?? []);

	async function show(current: OpenMenu) {
		shown = current.items;
		label = current.label;
		returnTo = current.returnFocus;
		typed = '';
		await tick();
		// Closed or replaced while the items rendered.
		if (!el || menu.current !== current) return;
		// Moving the element closes it, which is right: it reopens at the new place.
		// It also brings it back after a dialog it sat in was removed from the page.
		const host = hostFor(current);
		if (el.parentElement !== host) host.append(el);
		el.style.width = current.width === null ? '' : `${current.width}px`;
		el.style.minWidth = current.width === null ? '' : '0';
		if (!el.matches(':popover-open')) el.showPopover();
		place(current);
		el.scrollTop = 0;
		// Keyboard: land on the first usable item. Pointer: nothing highlighted,
		// so the first Down arrow lands on item one.
		const first = current.keyboard ? itemEls().find((i) => i.getAttribute('aria-disabled') !== 'true') : undefined;
		(first ?? el).focus({ preventScroll: true });
	}

	/** Hide the popover; focus goes back to the trigger when it was inside the menu. */
	function hide(restoreFocus: boolean) {
		if (!el?.matches(':popover-open')) return;
		const had = el.contains(document.activeElement);
		el.hidePopover();
		if (restoreFocus && had && returnTo?.isConnected) returnTo.focus({ preventScroll: true });
	}

	/** Positions per 5.4. Uses offset sizes, which ignore the entry scale. */
	function place(current: OpenMenu) {
		if (!el) return;
		const vw = window.innerWidth;
		const vh = window.innerHeight;
		const w = el.offsetWidth;
		const h = el.offsetHeight;
		let x: number;
		let y: number;
		let originX: 'left' | 'right' = 'left';
		let originY: 'top' | 'bottom' = 'top';

		if ('anchor' in current.at) {
			// Below the trigger, left edges aligned; right-aligned for triggers in the
			// right half of the viewport; above when there is no room below.
			const r = current.at.anchor.getBoundingClientRect();
			const end = current.at.align ? current.at.align === 'end' : r.left + r.width / 2 > vw / 2;
			x = end ? r.right - w : r.left;
			originX = end ? 'right' : 'left';
			y = r.bottom + TRIGGER_GAP;
			if (y + h > vh - MARGIN && r.top - TRIGGER_GAP - h >= MARGIN) {
				y = r.top - TRIGGER_GAP - h;
				originY = 'bottom';
			}
		} else {
			// Top-left at the pointer, flipped to the other side of it at an edge.
			x = current.at.x;
			y = current.at.y;
			if (x + w > vw - MARGIN) {
				x -= w;
				originX = 'right';
			}
			if (y + h > vh - MARGIN) {
				y -= h;
				originY = 'bottom';
			}
		}
		x = Math.min(Math.max(MARGIN, x), Math.max(MARGIN, vw - w - MARGIN));
		y = Math.min(Math.max(MARGIN, y), Math.max(MARGIN, vh - h - MARGIN));
		el.style.left = `${Math.round(x)}px`;
		el.style.top = `${Math.round(y)}px`;
		el.style.transformOrigin = `${originX} ${originY}`;
	}

	function activate(item: MenuItem) {
		if (item.kind !== 'item' || item.disabled) return;
		// Close and hand focus back first, so whatever `run` opens records the trigger as its opener.
		hide(true);
		menu.close();
		item.run();
	}

	function move(from: HTMLElement | null, delta: 1 | -1) {
		const items = itemEls();
		if (items.length === 0) return;
		const at = from ? items.indexOf(from) : -1;
		const next = at < 0 ? (delta === 1 ? 0 : items.length - 1) : (at + delta + items.length) % items.length;
		items[next].focus();
	}

	function onKeydown(e: KeyboardEvent) {
		const target = e.target instanceof HTMLElement ? e.target : null;
		const current = target?.closest<HTMLElement>('[data-menu-item]') ?? null;
		// Keys pressed in the menu belong to the menu: page shortcuts must not fire behind it.
		e.stopPropagation();

		switch (e.key) {
			case 'ArrowDown':
				e.preventDefault();
				move(current, 1);
				return;
			case 'ArrowUp':
				e.preventDefault();
				move(current, -1);
				return;
			case 'Home':
			case 'PageUp':
				e.preventDefault();
				itemEls()[0]?.focus();
				return;
			case 'End':
			case 'PageDown':
				e.preventDefault();
				itemEls().at(-1)?.focus();
				return;
			case 'Enter':
			case ' ':
				e.preventDefault();
				if (current) {
					const item = shown[Number(current.dataset.menuItem)];
					if (item) activate(item);
				}
				return;
			case 'Escape':
				e.preventDefault();
				hide(true);
				menu.close();
				return;
			case 'Tab':
				// Close and let Tab carry on from the trigger.
				hide(true);
				menu.close();
				return;
		}

		// Type-ahead by first letters.
		if (e.key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey) {
			e.preventDefault();
			const now = performance.now();
			typed = now - typedAt > 500 ? e.key : typed + e.key;
			typedAt = now;
			const items = itemEls();
			const start = current ? items.indexOf(current) : -1;
			const prefix = typed.toLowerCase();
			// A repeated single letter cycles; a longer prefix may stay on the current item.
			const from = typed.length === 1 ? start + 1 : Math.max(start, 0);
			for (let i = 0; i < items.length; i++) {
				const candidate = items[(from + i) % items.length];
				if ((candidate.dataset.label ?? '').startsWith(prefix)) {
					candidate.focus();
					break;
				}
			}
		}
	}
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div
	bind:this={el}
	class="menu"
	popover="manual"
	role="menu"
	tabindex="-1"
	aria-label={label}
	onkeydown={onKeydown}
	oncontextmenu={(e) => e.preventDefault()}
>
	{#each shown as item, i (i)}
		{#if item.kind === 'divider'}
			<div class="divider" role="separator"></div>
		{:else if item.kind === 'header'}
			<div class="header" role="presentation">
				<span class="header-label">{item.label}</span>
				{#if item.sublabel}<span class="header-sub">{item.sublabel}</span>{/if}
			</div>
		{:else}
			<!-- svelte-ignore a11y_click_events_have_key_events -->
			<div
				class="item"
				class:danger={item.danger}
				role={item.checked === undefined ? 'menuitem' : 'menuitemradio'}
				aria-checked={item.checked}
				aria-disabled={item.disabled ? 'true' : undefined}
				tabindex="-1"
				data-menu-item={i}
				data-label={item.label.toLowerCase()}
				use:tooltip={item.disabled}
				onclick={() => activate(item)}
				onpointermove={(e) => {
					// Hover and keyboard share one highlight: the focused item.
					if (e.pointerType !== 'touch' && document.activeElement !== e.currentTarget) {
						e.currentTarget.focus({ preventScroll: true });
					}
				}}
			>
				{#if lead}
					<span class="lead">
						{#if item.checked}
							<Icon name="check" />
						{:else if item.icon && item.checked === undefined}
							<Icon name={item.icon} />
						{/if}
					</span>
				{/if}
				<span class="label">
					{item.label}{#if item.disabled}<span class="visually-hidden">, unavailable: {item.disabled}</span>{/if}
				</span>
				{#if item.shortcut}<span class="shortcut" aria-hidden="true">{item.shortcut}</span>{/if}
			</div>
		{/if}
	{/each}
</div>

<style>
	.menu {
		min-width: 220px;
		max-width: min(320px, calc(100vw - 16px));
		max-height: calc(100dvh - 16px);
		padding: var(--s-2) 0;
		overflow-y: auto;
		overscroll-behavior: contain;
		border: var(--float-border);
		border-radius: var(--r-lg);
		background: var(--surface);
		box-shadow: var(--shadow-2);
		outline: none;
		user-select: none;
		/* Closed state: where the exit ends. It grows from the corner it hangs from. */
		opacity: 0;
		transform: scale(var(--scale-in));
		transition:
			opacity var(--dur-menu-out) var(--ease-out),
			transform var(--dur-menu-out) var(--ease-out),
			overlay var(--dur-menu-out) allow-discrete,
			display var(--dur-menu-out) allow-discrete;
	}

	.menu:popover-open {
		opacity: 1;
		transform: scale(1);
		transition:
			opacity var(--dur-menu-in) var(--ease-out),
			transform var(--dur-menu-in) var(--ease-out),
			overlay var(--dur-menu-in) allow-discrete,
			display var(--dur-menu-in) allow-discrete;
	}

	@starting-style {
		.menu:popover-open {
			opacity: 0;
			transform: scale(var(--scale-in));
		}
	}

	/* Opened or closed from the keyboard: full size at once. */
	:global(:root[data-modality='keyboard']) .menu,
	:global(:root[data-modality='keyboard']) .menu:popover-open {
		transition: none;
	}

	.item {
		display: flex;
		align-items: center;
		gap: var(--s-3);
		min-height: 36px;
		padding: 0 var(--s-4) 0 var(--s-3);
		color: var(--text);
		font-size: var(--text-md);
		line-height: var(--leading-md);
		cursor: pointer;
		outline-offset: -2px;
	}

	/* Hover moves focus, so this one rule is both highlights. */
	.item:focus {
		background: var(--surface-2);
	}

	.item:focus:not(:focus-visible) {
		outline: none;
	}

	.lead {
		display: inline-flex;
		flex: none;
		width: 20px;
		height: 20px;
		color: var(--text-2);
	}

	.label {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.shortcut {
		flex: none;
		margin-left: var(--s-4);
		color: var(--text-3);
		font-size: var(--text-sm);
	}

	.item.danger,
	.item.danger .lead {
		color: var(--danger);
	}

	.item[aria-disabled='true'] {
		opacity: var(--disabled-opacity);
		cursor: default;
	}

	.divider {
		height: 1px;
		margin: var(--s-2) 0;
		background: var(--border);
	}

	.header {
		display: grid;
		padding: var(--s-1) var(--s-4) var(--s-2);
	}

	.header-label {
		overflow: hidden;
		color: var(--text);
		font-weight: 500;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.header-sub {
		color: var(--text-3);
		font-size: var(--text-xs);
		line-height: var(--leading-xs);
	}

	@media (pointer: coarse) {
		.item {
			min-height: 44px;
		}
	}

	@media (forced-colors: active) {
		.menu {
			border: 1px solid CanvasText;
		}

		.item:focus {
			outline: 2px solid Highlight;
		}
	}
</style>
