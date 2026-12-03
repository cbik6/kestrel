<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { pushState } from '$app/navigation';
	import { page } from '$app/state';
	import { rawUrl, thumbUrl } from '#lib/api.ts';
	import { previewOf } from '#lib/files.ts';
	import { formatCount } from '#lib/format.ts';
	import { menu } from '#lib/state/menu.svelte.ts';
	import { ui, type ViewerState } from '#lib/state/ui.svelte.ts';
	import Icon from './Icon.svelte';
	import { tooltip } from './Tooltip.svelte';
	import TypeIcon from './TypeIcon.svelte';
	import ViewerStage, { imageUrl, showsOriginal } from './ViewerStage.svelte';

	// The file viewer (spec section 8): a full-viewport modal over a dark scrim.
	// Mounted once by `Overlays` and driven by `ui.viewer`. It owns the shell:
	// top bar, previous/next, keyboard, swipe, the history entry and preloading.
	// `ViewerStage` draws the file.

	/** Longer than the exit fade: the last file stays drawn until the viewer has gone. */
	const EXIT_MS = 200;
	/** A horizontal swipe this long steps to the neighbouring file. */
	const SWIPE_PX = 60;
	/** Originals larger than this are not fetched ahead of time. */
	const PRELOAD_MAX_BYTES = 5 * 1024 * 1024;

	let dialog = $state<HTMLDialogElement>();
	let closeButton = $state<HTMLButtonElement>();
	/** The last thing shown, kept while the viewer fades out. */
	let last = $state.raw<ViewerState | null>(null);
	let exitTimer: ReturnType<typeof setTimeout> | undefined;
	/** This viewer session added a history entry that is still on the stack. */
	let inHistory = false;

	const view = $derived(ui.viewer ?? last);
	const entry = $derived(view ? view.items[view.index] : undefined);
	const count = $derived(view?.items.length ?? 0);
	const atStart = $derived(!view || view.index <= 0);
	const atEnd = $derived(!view || view.index >= count - 1);

	const viewerInState = () => (page.state as { viewer?: boolean }).viewer === true;

	$effect(() => {
		const v = ui.viewer;
		if (v) last = { items: v.items, index: v.index };
	});

	// Open and close the dialog with `ui.viewer`.
	$effect(() => {
		const open = ui.viewer !== null;
		const el = dialog;
		if (!el) return;
		untrack(() => {
			if (open) {
				clearTimeout(exitTimer);
				if (el.open) return;
				// Wait for the content, so there is a Close button to focus.
				void tick().then(() => {
					if (!ui.viewer || !el.isConnected) return;
					if (!el.open) el.showModal();
					closeButton?.focus({ preventScroll: true });
					// One history entry, so the browser's Back closes the viewer instead of leaving the folder.
					if (!inHistory) {
						try {
							pushState('', { ...page.state, viewer: true });
							inHistory = true;
						} catch {
							// The router isn't ready: the viewer still works, Back just isn't wired.
						}
					}
				});
			} else {
				if (el.open) el.close();
				clearTimeout(exitTimer);
				exitTimer = setTimeout(() => {
					if (!ui.viewer) last = null;
				}, EXIT_MS);
				// Closed from inside (Esc, Close, stage click): take the entry back off the stack.
				if (inHistory) {
					inHistory = false;
					if (viewerInState()) history.back();
				}
			}
		});
	});

	// Back (or any navigation) dropped our history entry: close.
	$effect(() => {
		const present = viewerInState();
		untrack(() => {
			if (present || !inHistory) return;
			inHistory = false;
			if (ui.viewer) ui.closeViewer();
		});
	});

	$effect(() => () => {
		clearTimeout(exitTimer);
		if (dialog?.open) dialog.close();
	});

	function close() {
		ui.closeViewer();
	}

	/** Previous / next. Instant: this is repeated often, so it never animates. */
	function step(delta: number) {
		const v = ui.viewer;
		if (!v) return;
		const i = v.index + delta;
		if (i < 0 || i >= v.items.length) return;
		v.index = i;
	}

	// On the window, not the dialog: it keeps working whichever control has focus,
	// including a nav button that has just become unavailable. Media and fields keep
	// their own arrow keys (seeking, the caret).
	function onKeydown(e: KeyboardEvent) {
		// A menu opened over the viewer has the keys while it is open.
		if (!ui.viewer || e.defaultPrevented || menu.isOpen) return;
		if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return;
		if (e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return;
		const target = e.target;
		if (
			target instanceof Element &&
			target.closest('video, audio, input, textarea, select, [contenteditable], [data-own-arrows]')
		) {
			return;
		}
		e.preventDefault();
		step(e.key === 'ArrowLeft' ? -1 : 1);
	}

	// Warm the cache for the next file, so stepping feels instant.
	$effect(() => {
		const v = ui.viewer;
		const next = v?.items[v.index + 1];
		if (!next) return;
		const kind = previewOf(next);
		if (kind === 'image' && showsOriginal(next)) {
			if (next.size <= PRELOAD_MAX_BYTES) new Image().src = imageUrl(next);
		} else if (next.thumb && (kind === 'image' || kind === 'thumb' || kind === 'video')) {
			new Image().src = thumbUrl(next, 'lg');
		}
	});

	// Swipe (touch only): one finger, mostly horizontal, on pictures and notices.
	let swipe: { id: number; x: number; y: number } | null = null;
	let touches = 0;
	let swiped = false;

	function onPointerDown(e: PointerEvent) {
		if (e.pointerType !== 'touch') return;
		touches++;
		// A second finger is a pinch, not a swipe.
		if (touches > 1) {
			swipe = null;
			return;
		}
		const target = e.target;
		if (target instanceof Element && target.closest('video, audio, iframe, a, button, .paper, [data-own-arrows]')) return;
		swipe = { id: e.pointerId, x: e.clientX, y: e.clientY };
	}

	function onPointerUp(e: PointerEvent) {
		if (e.pointerType !== 'touch') return;
		touches = Math.max(0, touches - 1);
		const s = swipe;
		if (!s || s.id !== e.pointerId) return;
		swipe = null;
		if (e.type !== 'pointerup') return;
		const dx = e.clientX - s.x;
		const dy = e.clientY - s.y;
		if (Math.abs(dx) < SWIPE_PX || Math.abs(dx) < Math.abs(dy) * 1.5) return;
		// The click that follows a swipe must not close the viewer.
		swiped = true;
		setTimeout(() => (swiped = false), 400);
		step(dx < 0 ? 1 : -1);
	}

	function onStageClick(e: MouseEvent) {
		if (swiped) {
			swiped = false;
			return;
		}
		const target = e.target;
		if (target === e.currentTarget || (target instanceof HTMLElement && target.hasAttribute('data-bare'))) close();
	}
</script>

<svelte:window onkeydown={onKeydown} />

{#snippet stepper(delta: -1 | 1, cls: string)}
	{@const off = delta < 0 ? atStart : atEnd}
	<!-- `aria-disabled`, not `disabled`: the button keeps focus at either end, so the keys keep working. -->
	<button
		class="round {cls}"
		type="button"
		aria-label={delta < 0 ? 'Previous file' : 'Next file'}
		aria-disabled={off ? 'true' : undefined}
		onclick={() => step(delta)}
	>
		<Icon name={delta < 0 ? 'chevron-left' : 'chevron-right'} size={24} />
	</button>
{/snippet}

<dialog
	bind:this={dialog}
	class="viewer"
	aria-label={entry?.name ?? 'File viewer'}
	oncancel={(e) => {
		// Esc. Other cancel events bubble through here too.
		if (e.target !== dialog) return;
		e.preventDefault();
		// Esc with a menu open closes the menu, not the viewer.
		if (menu.isOpen) menu.close();
		else close();
	}}
	onclose={(e) => {
		// Closed by the browser itself (a second Esc): keep the state in step.
		if (e.target === dialog && ui.viewer) close();
	}}
>
	{#if view && entry}
		<header class="bar">
			<button
				bind:this={closeButton}
				class="round"
				type="button"
				aria-label="Close"
				use:tooltip={'Close'}
				onclick={close}
			>
				<Icon name="x" size={24} />
			</button>
			<div class="title" aria-live="polite" aria-atomic="true">
				<span class="type"><TypeIcon {entry} /></span>
				<h2 class="name truncate" title={entry.name}>{entry.name}</h2>
				{#if count > 1}
					<span class="count tabular" aria-hidden="true">{formatCount(view.index + 1)} / {formatCount(count)}</span>
					<span class="visually-hidden">, file {view.index + 1} of {count}</span>
				{/if}
			</div>
			<a
				class="round"
				href={rawUrl(entry)}
				target="_blank"
				rel="noopener"
				aria-label="Open in new tab"
				use:tooltip={'Open in new tab'}
			>
				<Icon name="external" />
			</a>
			<a class="download" href={rawUrl(entry, true)} download={entry.name} aria-label="Download">
				<Icon name="download" /><span class="download-label">Download</span>
			</a>
		</header>

		<!-- Clicking the bare stage closes; Esc and the Close button do the same for the keyboard. -->
		<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
		<div
			class="stage"
			onclick={onStageClick}
			onpointerdown={onPointerDown}
			onpointerup={onPointerUp}
			onpointercancel={onPointerUp}
		>
			<!-- One stage per file: nothing carries over, and a file can never be drawn twice. -->
			{#key entry.path}
				<ViewerStage {entry} />
			{/key}
		</div>

		{#if count > 1}
			{@render stepper(-1, 'side prev')}
			{@render stepper(1, 'side next')}
			<div class="steps">
				{@render stepper(-1, '')}
				<span class="count tabular" aria-hidden="true">{formatCount(view.index + 1)} / {formatCount(count)}</span>
				{@render stepper(1, '')}
			</div>
		{/if}
	{/if}
</dialog>

<style>
	.viewer {
		inset: 0;
		width: 100dvw;
		height: 100dvh;
		margin: 0;
		overflow: hidden;
		background: var(--viewer-bg);
		color: var(--viewer-text);
		/* Dark in both themes: native media controls and scrollbars follow. */
		color-scheme: dark;
		scrollbar-color: var(--viewer-text-2) transparent;
		opacity: 0;
		transition:
			opacity var(--dur-viewer-out) var(--ease-out),
			overlay var(--dur-viewer-out) allow-discrete,
			display var(--dur-viewer-out) allow-discrete;
	}

	.viewer[open] {
		display: grid;
		grid-template-rows: auto minmax(0, 1fr) auto;
		opacity: 1;
		transition:
			opacity var(--dur-viewer-in) var(--ease-out),
			overlay var(--dur-viewer-in) allow-discrete,
			display var(--dur-viewer-in) allow-discrete;
	}

	@starting-style {
		.viewer[open] {
			opacity: 0;
		}
	}

	/* The dialog is its own scrim. */
	.viewer::backdrop {
		background: transparent;
	}

	/* The page's focus colour is tuned for light surfaces. */
	.viewer :global(:focus-visible) {
		outline-color: var(--viewer-accent);
	}

	.bar {
		display: flex;
		align-items: center;
		gap: var(--s-2);
		height: 64px;
		padding: 0 var(--s-4) 0 var(--s-2);
		padding-top: env(safe-area-inset-top);
		box-sizing: content-box;
	}

	.title {
		display: flex;
		flex: 1;
		align-items: center;
		min-width: 0;
		margin-inline-start: var(--s-1);
	}

	/* The viewer is dark in both themes; the type colours are tuned for the page. */
	.type {
		display: inline-flex;
		margin-inline-end: var(--s-3);
	}

	.type :global(.type-icon) {
		color: var(--viewer-text-2) !important;
	}

	.name {
		color: var(--viewer-text);
		font-size: var(--text-lg);
		line-height: var(--leading-lg);
		font-weight: 500;
	}

	.count {
		flex: none;
		margin-inline-start: var(--s-3);
		color: var(--viewer-text-2);
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
		white-space: nowrap;
	}

	.round,
	.download {
		display: inline-grid;
		flex: none;
		place-items: center;
		border: 1px solid transparent;
		border-radius: var(--r-full);
		color: var(--viewer-text);
		user-select: none;
		transition:
			background-color var(--dur-hover) var(--ease-out),
			transform var(--dur-press) var(--ease-out);
	}

	.round {
		width: 40px;
		height: 40px;
	}

	.download {
		grid-auto-flow: column;
		gap: var(--s-2);
		height: 40px;
		padding: 0 var(--s-5) 0 var(--s-4);
		background: var(--viewer-control);
		font-size: var(--text-md);
		line-height: var(--leading-md);
		font-weight: 500;
		white-space: nowrap;
	}

	.round:active:not([aria-disabled='true']),
	.download:active {
		background: var(--viewer-control-hover);
		transform: scale(var(--scale-press));
	}

	.stage {
		display: grid;
		grid-template: minmax(0, 1fr) / minmax(0, 1fr);
		place-items: center;
		min-height: 0;
		padding: 0 80px var(--s-6);
		/* Vertical panning and pinch stay with the browser; sideways is the swipe. */
		touch-action: pan-y pinch-zoom;
		transform: scale(1);
		transition: transform var(--dur-viewer-in) var(--ease-out);
	}

	@starting-style {
		.viewer[open] .stage {
			transform: scale(var(--scale-in-viewer));
		}
	}

	/* Previous / next at the sides. Stepping never animates; only hover does. */
	.side {
		position: absolute;
		top: 50%;
		width: 48px;
		height: 48px;
		margin-top: -24px;
		background: var(--viewer-control);
	}

	.side.prev {
		left: var(--s-4);
	}

	.side.next {
		right: var(--s-4);
	}

	/* At either end the button stays in the DOM (it may hold focus) but leaves the picture. */
	.side[aria-disabled='true'] {
		opacity: 0;
		pointer-events: none;
	}

	.side[aria-disabled='true']:focus-visible {
		opacity: var(--disabled-opacity);
	}

	.steps {
		display: none;
	}

	@media (hover: hover) and (pointer: fine) {
		.round:hover:not([aria-disabled='true'], :active),
		.download:hover:not(:active) {
			background: var(--viewer-control-hover);
		}
	}

	@media (pointer: coarse) {
		.round:not(.side) {
			width: 44px;
			height: 44px;
		}

		.download {
			height: 44px;
		}
	}

	/* Phones: a shorter bar, the file edge to edge, previous / next in a bottom bar. */
	@media (max-width: 767px) {
		.bar {
			height: 56px;
			gap: var(--s-1);
			padding-inline: var(--s-1) var(--s-2);
		}

		.bar .count {
			display: none;
		}

		.download {
			width: 44px;
			padding: 0;
			background: transparent;
		}

		.download-label {
			display: none;
		}

		.stage {
			padding: 0;
		}

		.side {
			display: none;
		}

		.steps {
			display: flex;
			align-items: center;
			justify-content: space-between;
			height: 56px;
			padding: 0 var(--s-2);
			padding-bottom: env(safe-area-inset-bottom);
			box-sizing: content-box;
		}

		.steps .count {
			margin: 0;
		}

		.steps [aria-disabled='true'] {
			opacity: var(--disabled-opacity);
		}
	}

	@media (forced-colors: active) {
		.round,
		.download {
			border-color: ButtonText;
		}
	}
</style>
