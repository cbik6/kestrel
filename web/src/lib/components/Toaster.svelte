<script lang="ts">
	import { untrack } from 'svelte';
	import { toasts, type Toast } from '#lib/state/toasts.svelte.ts';
	import Icon from './Icon.svelte';

	// Draws `toasts.current` and owns its timer (spec 10.4). One at a time; a
	// replacing toast swaps in place with no slide. Not a live region:
	// `toasts.show` has already announced the text. Ctrl/Cmd+Z for Undo is the
	// shell's shortcut, not bound here.

	const SHORT_MS = 5000;
	/** With an action, and for errors. */
	const LONG_MS = 8000;
	/** After a pause the toast stays at least this long, so it doesn't vanish under the pointer. */
	const RESUME_MIN_MS = 1500;
	/** Longer than the exit fade, in case `transitionend` never arrives. */
	const EXIT_FALLBACK_MS = 250;

	let el = $state<HTMLElement>();
	/** What is drawn: the current toast, or the last one while it fades out. */
	let shown = $state.raw<Toast | null>(null);
	let leaving = $state(false);
	let hovered = $state(false);
	let focused = $state(false);
	let tabHidden = $state(typeof document !== 'undefined' && document.hidden);
	let exitTimer: ReturnType<typeof setTimeout> | undefined;
	/** Where focus was before it came into the toast. */
	let returnTo: HTMLElement | null = null;
	/** Time left for one toast, kept across pauses. */
	let budget = { id: 0, ms: 0 };

	const paused = $derived(hovered || focused || tabHidden);

	function remove() {
		clearTimeout(exitTimer);
		if (toasts.current) return;
		shown = null;
		leaving = false;
		hovered = false;
		focused = false;
		returnTo = null;
	}

	$effect(() => {
		const t = toasts.current;
		untrack(() => {
			clearTimeout(exitTimer);
			if (t) {
				shown = t;
				leaving = false;
			} else if (shown) {
				leaving = true;
				hovered = false;
				focused = false;
				exitTimer = setTimeout(remove, EXIT_FALLBACK_MS);
			}
		});
	});

	// The countdown: runs only while nothing pauses it, and picks up where it stopped.
	$effect(() => {
		const t = toasts.current;
		if (!t || paused) return;
		const id = t.id;
		if (budget.id !== id) budget = { id, ms: t.action || t.kind === 'error' ? LONG_MS : SHORT_MS };
		else budget.ms = Math.max(budget.ms, RESUME_MIN_MS);
		const started = performance.now();
		const timer = setTimeout(() => {
			if (toasts.current?.id === id) toasts.dismiss();
		}, budget.ms);
		return () => {
			clearTimeout(timer);
			if (budget.id === id) budget.ms -= performance.now() - started;
		};
	});

	$effect(() => () => clearTimeout(exitTimer));

	function close() {
		const target = returnTo;
		toasts.dismiss();
		if (target?.isConnected) target.focus({ preventScroll: true });
	}
</script>

<svelte:document onvisibilitychange={() => (tabHidden = document.hidden)} />

{#if shown}
	<div
		bind:this={el}
		class="toast"
		class:leaving
		role="group"
		aria-label="Notification"
		inert={leaving}
		onpointerenter={(e) => {
			if (e.pointerType !== 'touch') hovered = true;
		}}
		onpointerleave={() => (hovered = false)}
		onfocusin={(e) => {
			if (!focused && e.relatedTarget instanceof HTMLElement && !el?.contains(e.relatedTarget)) returnTo = e.relatedTarget;
			focused = true;
		}}
		onfocusout={(e) => {
			if (!(e.relatedTarget instanceof Node) || !el?.contains(e.relatedTarget)) focused = false;
		}}
		ontransitionend={(e) => {
			if (leaving && e.target === el && e.propertyName === 'opacity') remove();
		}}
	>
		<p class="message">{shown.message}</p>
		{#if shown.action}
			<button class="action" type="button" onclick={() => toasts.runAction()}>{shown.action.label}</button>
		{/if}
		<button class="close" type="button" aria-label="Dismiss" onclick={close}>
			<Icon name="x" />
		</button>
	</div>
{/if}

<style>
	.toast {
		position: fixed;
		bottom: var(--s-6);
		left: var(--s-6);
		z-index: var(--z-toast);
		display: flex;
		align-items: center;
		gap: var(--s-1);
		min-width: 288px;
		/* Never under the upload panel (360px wide, 24px from the right edge). */
		max-width: min(480px, calc(100vw - 360px - 3 * var(--s-6)));
		min-height: 48px;
		padding: 0 var(--s-2) 0 var(--s-4);
		border-radius: var(--r-md);
		background: var(--inverse);
		color: var(--on-inverse);
		box-shadow: var(--shadow-2);
		font-size: var(--text-md);
		line-height: var(--leading-md);
		transition:
			opacity var(--dur-toast-in) var(--ease-out),
			transform var(--dur-toast-in) var(--ease-out);
	}

	@starting-style {
		.toast {
			opacity: 0;
			transform: translateY(calc(8px * var(--motion)));
		}
	}

	.toast.leaving {
		opacity: 0;
		transition: opacity var(--dur-toast-out) var(--ease-out);
	}

	.message {
		flex: 1;
		min-width: 0;
		padding: var(--s-3) var(--s-2) var(--s-3) 0;
		overflow-wrap: anywhere;
	}

	.action,
	.close {
		flex: none;
		border: 1px solid transparent;
		border-radius: var(--r-full);
		user-select: none;
		transition:
			background-color var(--dur-hover) var(--ease-out),
			transform var(--dur-press) var(--ease-out);
	}

	.action {
		height: 36px;
		padding: 0 var(--s-3);
		color: var(--inverse-accent);
		font-weight: 500;
		white-space: nowrap;
	}

	.close {
		display: grid;
		place-items: center;
		width: 32px;
		height: 32px;
		color: var(--on-inverse);
	}

	.action:active,
	.close:active {
		background: color-mix(in srgb, var(--on-inverse) 20%, transparent);
		transform: scale(var(--scale-press));
	}

	/* The page's focus colour is tuned for light surfaces; this one is for the inverse. */
	.action:focus-visible,
	.close:focus-visible {
		outline-color: var(--inverse-accent);
	}

	@media (hover: hover) and (pointer: fine) {
		.action:hover:not(:active),
		.close:hover:not(:active) {
			background: color-mix(in srgb, var(--on-inverse) 12%, transparent);
		}
	}

	@media (pointer: coarse) {
		.action {
			height: 44px;
		}

		.close {
			width: 44px;
			height: 44px;
		}
	}

	/* Phones: bottom centre, above the New button (56px tall, 16px from the edge, or
	   8px above the upload panel when that is showing; `UploadPanel` publishes its height). */
	@media (max-width: 767px) {
		.toast {
			right: var(--s-2);
			bottom: calc(80px + env(safe-area-inset-bottom) + var(--upload-panel-h, 0px));
			left: var(--s-2);
			min-width: 0;
			max-width: 480px;
			margin-inline: auto;
		}
	}

	@media (forced-colors: active) {
		.toast {
			border: 1px solid CanvasText;
		}

		.action,
		.close {
			border-color: ButtonText;
		}
	}
</style>
