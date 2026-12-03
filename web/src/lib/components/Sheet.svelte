<script lang="ts">
	import { onDestroy, tick, type Snippet } from 'svelte';

	// A modal panel that slides in from an edge: the nav drawer (left), the
	// tablet details sheet (right), the phone details and New sheets (bottom).
	// Esc, a tap on the scrim, and dragging it back towards its edge call `onClose`.

	let {
		open,
		side,
		label,
		onClose,
		children
	}: {
		open: boolean;
		side: 'left' | 'right' | 'bottom';
		/** Accessible name. */
		label: string;
		onClose: () => void;
		children?: Snippet;
	} = $props();

	/** Movement before a touch counts as a drag. */
	const SLOP = 10;
	/** Drag distance that dismisses: 80px for the bottom sheet, 60px for the side ones. */
	const DISMISS = { left: 60, right: 60, bottom: 80 } as const;
	/** Or a flick faster than this, in px/ms. */
	const FLICK = 0.5;

	let el = $state<HTMLDialogElement>();
	let dragging = $state(false);
	let opener: HTMLElement | null = null;
	let pressedBackdrop = false;

	function restoreFocus() {
		const target = opener;
		opener = null;
		if (target?.isConnected && document.activeElement !== target) target.focus({ preventScroll: true });
	}

	function setDrag(px: number) {
		el?.style.setProperty(side === 'bottom' ? '--drag-y' : '--drag-x', `${side === 'left' ? -px : px}px`);
	}

	function clearDrag() {
		el?.style.removeProperty('--drag-x');
		el?.style.removeProperty('--drag-y');
	}

	$effect(() => {
		const dialog = el;
		if (!dialog) return;
		if (open) {
			if (dialog.open) return;
			opener = document.activeElement instanceof HTMLElement ? document.activeElement : null;
			clearDrag();
			void tick().then(() => {
				if (open && dialog.isConnected && !dialog.open) dialog.showModal();
			});
		} else if (dialog.open) {
			dialog.close();
			restoreFocus();
		}
	});

	onDestroy(() => {
		if (el?.open) el.close();
		restoreFocus();
	});

	// Drag to dismiss. Touch events, not pointer events: the browser cancels a
	// pointer stream as soon as it decides the gesture is a scroll.
	$effect(() => {
		const dialog = el;
		if (!dialog) return;
		const edge = side;
		let start: { x: number; y: number } | null = null;
		let offset = 0;
		let lastOffset = 0;
		let lastTime = 0;
		let velocity = 0;

		/** A bottom sheet only drags when nothing under the finger is scrolled down. */
		const atTop = (target: EventTarget | null) => {
			for (let n = target instanceof Element ? target : null; n && n !== dialog; n = n.parentElement) {
				if (n.scrollTop > 0) return false;
			}
			return true;
		};

		const onStart = (e: TouchEvent) => {
			dragging = false;
			offset = 0;
			start = e.touches.length === 1 ? { x: e.touches[0].clientX, y: e.touches[0].clientY } : null;
		};
		const onMove = (e: TouchEvent) => {
			if (!start) return;
			const dx = e.touches[0].clientX - start.x;
			const dy = e.touches[0].clientY - start.y;
			const along = edge === 'bottom' ? dy : edge === 'left' ? -dx : dx;
			const across = Math.abs(edge === 'bottom' ? dx : dy);
			if (!dragging) {
				if (Math.abs(along) < SLOP && across < SLOP) return;
				// Decide once: towards the edge is a drag; anything else is a scroll or a tap.
				if (along <= across || (edge === 'bottom' && !atTop(e.target))) {
					start = null;
					return;
				}
				dragging = true;
				lastOffset = 0;
				lastTime = e.timeStamp;
			}
			if (e.cancelable) e.preventDefault();
			offset = Math.max(0, along);
			const dt = e.timeStamp - lastTime;
			if (dt > 0) velocity = (offset - lastOffset) / dt;
			lastOffset = offset;
			lastTime = e.timeStamp;
			setDrag(offset);
		};
		const onEnd = () => {
			if (!dragging) {
				start = null;
				return;
			}
			dragging = false;
			start = null;
			if (offset > DISMISS[edge] || (velocity > FLICK && offset > SLOP)) {
				// Stays where the finger left it; the closing transition carries on from there.
				onClose();
			} else {
				setDrag(0);
			}
		};

		dialog.addEventListener('touchstart', onStart, { passive: true });
		dialog.addEventListener('touchmove', onMove, { passive: false });
		dialog.addEventListener('touchend', onEnd);
		dialog.addEventListener('touchcancel', onEnd);
		return () => {
			dialog.removeEventListener('touchstart', onStart);
			dialog.removeEventListener('touchmove', onMove);
			dialog.removeEventListener('touchend', onEnd);
			dialog.removeEventListener('touchcancel', onEnd);
		};
	});
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<dialog
	bind:this={el}
	class="sheet {side}"
	class:dragging
	aria-label={label}
	oncancel={(e) => {
		if (e.target !== el) return;
		e.preventDefault();
		onClose();
	}}
	onclose={(e) => {
		if (e.target === el && open) onClose();
	}}
	onpointerdown={(e) => (pressedBackdrop = e.target === el)}
	onclick={(e) => {
		if (e.target === el && pressedBackdrop) onClose();
		pressedBackdrop = false;
	}}
>
	<div class="panel">
		{#if side === 'bottom'}<div class="handle" aria-hidden="true"></div>{/if}
		{@render children?.()}
	</div>
</dialog>

<style>
	.sheet {
		--in: var(--dur-sheet-in);
		--out: var(--dur-sheet-out);
		margin: 0;
		overflow: visible;
		transition:
			opacity var(--out) var(--ease-out),
			transform var(--out) var(--ease-out),
			overlay var(--out) allow-discrete,
			display var(--out) allow-discrete;
	}

	.sheet[open] {
		opacity: 1;
		transform: translate(var(--drag-x, 0px), var(--drag-y, 0px));
		transition:
			opacity var(--in) var(--ease-out),
			transform var(--in) var(--ease-out),
			overlay var(--in) allow-discrete,
			display var(--in) allow-discrete;
	}

	/* Following the finger: no easing between the finger and the sheet. */
	.sheet.dragging[open] {
		transition: none;
	}

	/* Closed states double as the entry start. Under reduced motion --motion is 0:
	   the sheet appears in place. */
	.left {
		--in: var(--dur-drawer-in);
		--out: var(--dur-drawer-out);
		inset: 0 auto 0 0;
		width: min(280px, calc(100vw - 56px));
		height: 100dvh;
		transform: translateX(calc(-100% * var(--motion)));
		touch-action: pan-y;
	}

	.right {
		--in: var(--dur-panel-in);
		--out: var(--dur-panel-out);
		inset: 0 0 0 auto;
		width: min(var(--details-w), 100vw);
		height: 100dvh;
		opacity: 0;
		transform: translateX(calc(24px * var(--motion)));
		touch-action: pan-y;
	}

	.bottom {
		inset: auto 0 0 0;
		width: 100%;
		max-height: 85dvh;
		transform: translateY(calc(100% * var(--motion)));
	}

	@starting-style {
		.left[open] {
			transform: translateX(calc(-100% * var(--motion)));
		}

		.right[open] {
			opacity: 0;
			transform: translateX(calc(24px * var(--motion)));
		}

		.bottom[open] {
			transform: translateY(calc(100% * var(--motion)));
		}
	}

	.sheet::backdrop {
		background: var(--scrim);
		opacity: 0;
		transition:
			opacity var(--out) var(--ease-out),
			overlay var(--out) allow-discrete,
			display var(--out) allow-discrete;
	}

	.sheet[open]::backdrop {
		opacity: 1;
		transition:
			opacity var(--in) var(--ease-out),
			overlay var(--in) allow-discrete,
			display var(--in) allow-discrete;
	}

	@starting-style {
		.sheet[open]::backdrop {
			opacity: 0;
		}
	}

	.panel {
		display: flex;
		flex-direction: column;
		width: 100%;
		height: 100%;
		min-height: 0;
		overflow-y: auto;
		overscroll-behavior: contain;
		border: var(--float-border);
		background: var(--surface);
		box-shadow: var(--shadow-3);
	}

	.left .panel {
		padding-left: env(safe-area-inset-left);
		/* Docked to the edge: square, with a hairline on the open side. */
		border-right: 1px solid var(--border);
		background: var(--bg);
	}

	.right .panel {
		padding-right: env(safe-area-inset-right);
		border-left: 1px solid var(--border);
	}

	.bottom .panel {
		max-height: 85dvh;
		padding-bottom: env(safe-area-inset-bottom);
		border-radius: var(--r-lg) var(--r-lg) 0 0;
	}

	.handle {
		flex: none;
		width: 32px;
		height: 4px;
		margin: var(--s-2) auto;
		border-radius: var(--r-sm);
		background: var(--border-strong);
	}

	@media (forced-colors: active) {
		.panel {
			border: 1px solid CanvasText;
		}
	}
</style>
