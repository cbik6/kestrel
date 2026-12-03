<script lang="ts">
	import { tick } from 'svelte';
	import { beforeNavigate } from '$app/navigation';
	import { formatBytes } from '#lib/format.ts';
	import { actions } from '#lib/state/actions.ts';
	import { menu } from '#lib/state/menu.svelte.ts';
	import { lastInput } from '#lib/state/modality.ts';
	import { prefs } from '#lib/state/prefs.svelte.ts';
	import { session } from '#lib/state/session.svelte.ts';
	import type { Theme } from '#lib/types.ts';
	import Icon from './Icon.svelte';
	import { tooltip } from './Tooltip.svelte';

	// The account row at the foot of the nav (initial, username, a one-line
	// storage caption) and the menu it opens. This menu has a row the shared menu
	// host can't draw (the three theme buttons, which keep the menu open), so it
	// is its own popover with the same look, motion and keyboard model.

	const MARGIN = 8;
	const TRIGGER_GAP = 4;

	const themes: { id: Theme; label: string; icon: string }[] = [
		{ id: 'system', label: 'System', icon: 'monitor' },
		{ id: 'light', label: 'Light', icon: 'sun' },
		{ id: 'dark', label: 'Dark', icon: 'moon' }
	];

	const user = $derived(session.status?.user ?? null);
	const initial = $derived((user?.username.trim()[0] ?? '?').toUpperCase());

	/** "4.2 GB · 1.2 TB free": what the library holds and what the disk has left. */
	const storage = $derived.by(() => {
		const stats = session.stats;
		if (!stats) return '';
		const held = formatBytes(stats.bytes ?? 0);
		return stats.diskTotal > 0 ? `${held} · ${formatBytes(stats.diskFree)} free` : `${held} in library`;
	});

	let trigger = $state<HTMLButtonElement>();
	let pop = $state<HTMLDivElement>();
	let open = $state(false);

	beforeNavigate(() => close(false));

	// One menu at a time: the shared menu opening closes this one.
	$effect(() => {
		if (menu.isOpen) close(false);
	});

	// While open: anything that happens outside closes it.
	$effect(() => {
		if (!open) return;
		const onPointerDown = (e: PointerEvent) => {
			const t = e.target;
			if (t instanceof Node && (pop?.contains(t) || trigger?.contains(t))) return;
			close(false);
		};
		const dismiss = () => close(false);
		window.addEventListener('pointerdown', onPointerDown, true);
		window.addEventListener('resize', dismiss);
		window.addEventListener('blur', dismiss);
		return () => {
			window.removeEventListener('pointerdown', onPointerDown, true);
			window.removeEventListener('resize', dismiss);
			window.removeEventListener('blur', dismiss);
		};
	});

	/** The Up/Down stops: Rescan, the chosen theme, Sign out. */
	const rows = () => Array.from(pop?.querySelectorAll<HTMLElement>('[data-row]') ?? []);

	async function show() {
		if (!pop || !trigger) return;
		menu.close();
		const keyboard = lastInput() === 'keyboard';
		open = true;
		await tick();
		if (!open || !pop || !trigger) return;
		if (!pop.matches(':popover-open')) pop.showPopover();
		// Rises from the row's top-left corner.
		const r = trigger.getBoundingClientRect();
		const w = pop.offsetWidth;
		const h = pop.offsetHeight;
		const x = Math.min(Math.max(MARGIN, r.left), Math.max(MARGIN, window.innerWidth - w - MARGIN));
		const y = Math.max(MARGIN, r.top - TRIGGER_GAP - h);
		pop.style.left = `${Math.round(x)}px`;
		pop.style.top = `${Math.round(y)}px`;
		// Keyboard: land on the first item. Pointer: nothing highlighted.
		((keyboard ? rows()[0] : undefined) ?? pop).focus({ preventScroll: true });
	}

	function close(restoreFocus: boolean) {
		if (!open) return;
		open = false;
		const had = !!pop?.contains(document.activeElement);
		if (pop?.matches(':popover-open')) pop.hidePopover();
		if (restoreFocus && had) trigger?.focus({ preventScroll: true });
	}

	function toggle() {
		if (open) close(true);
		else void show();
	}

	function run(action: () => unknown) {
		close(true);
		action();
	}

	function move(delta: 1 | -1) {
		const list = rows();
		if (list.length === 0) return;
		const active = document.activeElement;
		const at = list.findIndex((r) => r === active);
		const next = at < 0 ? (delta === 1 ? 0 : list.length - 1) : (at + delta + list.length) % list.length;
		list[next].focus();
	}

	/** Left/Right inside the theme row: the choice follows focus, as in any radio group. */
	async function stepTheme(delta: 1 | -1) {
		const at = themes.findIndex((t) => t.id === prefs.theme);
		const next = themes[(at + delta + themes.length) % themes.length];
		prefs.theme = next.id;
		await tick();
		pop?.querySelector<HTMLElement>(`[data-theme-option="${next.id}"]`)?.focus();
	}

	function onKeydown(e: KeyboardEvent) {
		// Keys pressed in the menu belong to the menu.
		e.stopPropagation();
		const inThemes = e.target instanceof HTMLElement && e.target.dataset.themeOption !== undefined;
		switch (e.key) {
			case 'ArrowDown':
				e.preventDefault();
				move(1);
				return;
			case 'ArrowUp':
				e.preventDefault();
				move(-1);
				return;
			case 'ArrowRight':
			case 'ArrowLeft':
				if (!inThemes) return;
				e.preventDefault();
				void stepTheme(e.key === 'ArrowRight' ? 1 : -1);
				return;
			case 'Home':
				e.preventDefault();
				rows()[0]?.focus();
				return;
			case 'End':
				e.preventDefault();
				rows().at(-1)?.focus();
				return;
			case 'Escape':
				e.preventDefault();
				close(true);
				return;
			case 'Tab':
				// Close and let Tab carry on from the button.
				close(true);
				return;
		}
	}
</script>

{#if user}
	<button
		bind:this={trigger}
		class="account"
		type="button"
		aria-label="Account: {user.username}{storage ? `, ${storage}` : ''}"
		aria-haspopup="menu"
		aria-expanded={open}
		onclick={toggle}
		onkeydown={(e) => {
			if ((e.key === 'ArrowDown' || e.key === 'ArrowUp') && !open) {
				e.preventDefault();
				void show();
			}
		}}
	>
		<span class="avatar" aria-hidden="true">{initial}</span>
		<span class="text">
			<span class="username truncate">{user.username}</span>
			{#if storage}<span class="caption truncate tabular">{storage}</span>{/if}
		</span>
		<span class="chev" aria-hidden="true"><Icon name="chevron-up" size={16} /></span>
	</button>

	<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
	<div
		bind:this={pop}
		class="menu"
		popover="manual"
		role="menu"
		tabindex="-1"
		aria-label="Account"
		onkeydown={onKeydown}
		oncontextmenu={(e) => e.preventDefault()}
	>
		<div class="who" role="presentation">
			<span class="name">{user.username}</span>
			{#if user.isAdmin}<span class="role">Administrator</span>{/if}
		</div>
		<div class="divider" role="separator"></div>

		{#if user.isAdmin}
			<button class="item" type="button" role="menuitem" tabindex="-1" data-row onclick={() => run(actions.rescan)}>
				<Icon name="refresh" />
				<span>Rescan library</span>
			</button>
		{/if}

		<div class="theme" role="group" aria-labelledby="account-theme-label">
			<span id="account-theme-label">Theme</span>
			<span class="options">
				{#each themes as t (t.id)}
					{@const on = prefs.theme === t.id}
					<button
						class="icon-btn icon-btn-sm"
						type="button"
						role="menuitemradio"
						aria-checked={on}
						aria-label={t.label}
						tabindex="-1"
						data-theme-option={t.id}
						data-row={on ? '' : undefined}
						use:tooltip={t.label}
						onclick={() => (prefs.theme = t.id)}
					>
						<Icon name={t.icon} />
					</button>
				{/each}
			</span>
		</div>

		<div class="divider" role="separator"></div>
		<button class="item" type="button" role="menuitem" tabindex="-1" data-row onclick={() => run(actions.signOut)}>
			<Icon name="logout" />
			<span>Sign out</span>
		</button>
	</div>
{/if}

<style>
	/* One quiet row across the foot of the nav. */
	.account {
		display: flex;
		align-items: center;
		gap: var(--s-2);
		width: 100%;
		min-height: 44px;
		padding: var(--s-1) var(--s-2);
		border: 1px solid transparent;
		border-radius: var(--r-sm);
		color: var(--text);
		text-align: left;
		user-select: none;
		outline-offset: -2px;
		transition: background-color var(--dur-hover) var(--ease-out);
	}

	.avatar {
		display: inline-grid;
		flex: none;
		place-items: center;
		width: 28px;
		height: 28px;
		border-radius: var(--r-sm);
		background: var(--surface-3);
		color: var(--text);
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
		font-weight: 600;
	}

	.text {
		display: grid;
		flex: 1;
		min-width: 0;
	}

	.username {
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
		font-weight: 500;
	}

	.caption {
		color: var(--text-3);
		font-size: var(--text-xs);
		line-height: var(--leading-xs);
	}

	.chev {
		display: inline-flex;
		flex: none;
		color: var(--text-3);
	}

	.account:active,
	.account[aria-expanded='true'] {
		background: var(--surface-3);
	}

	@media (hover: hover) and (pointer: fine) {
		.account:hover:not(:active, [aria-expanded='true']) {
			background: var(--surface-2);
		}
	}

	.menu {
		width: 240px;
		max-width: calc(100vw - 16px);
		max-height: calc(100dvh - 16px);
		padding: var(--s-1) 0;
		overflow-y: auto;
		overscroll-behavior: contain;
		border: var(--float-border);
		border-radius: var(--r-md);
		background: var(--surface);
		box-shadow: var(--shadow-2);
		outline: none;
		user-select: none;
		/* Closed state: where the exit ends. It grows from the row's corner. */
		opacity: 0;
		transform: scale(var(--scale-in));
		transform-origin: left bottom;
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

	.who {
		display: grid;
		padding: var(--s-2) var(--s-4) var(--s-1);
	}

	.name {
		overflow: hidden;
		font-weight: 500;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.role {
		color: var(--text-3);
		font-size: var(--text-xs);
		line-height: var(--leading-xs);
	}

	.divider {
		height: 1px;
		margin: var(--s-1) 0;
		background: var(--border);
	}

	.item {
		display: flex;
		align-items: center;
		gap: var(--s-3);
		width: 100%;
		min-height: 32px;
		padding: 0 var(--s-4) 0 var(--s-3);
		color: var(--text);
		text-align: left;
		outline-offset: -2px;
	}

	.item :global(svg) {
		color: var(--text-2);
	}

	.item:focus-visible,
	.item:active {
		background: var(--surface-2);
	}

	@media (hover: hover) and (pointer: fine) {
		.item:hover {
			background: var(--surface-2);
		}
	}

	.theme {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--s-3);
		min-height: 40px;
		padding: 0 var(--s-2) 0 var(--s-4);
		color: var(--text);
	}

	.options {
		display: inline-flex;
		gap: var(--s-1);
	}

	@media (pointer: coarse) {
		.item {
			min-height: 44px;
		}
	}

	@media (forced-colors: active) {
		.account {
			border-color: ButtonText;
		}

		.avatar {
			border: 1px solid ButtonText;
		}

		.menu {
			border: 1px solid CanvasText;
		}
	}
</style>
