<script lang="ts">
	import { onDestroy, tick, type Snippet } from 'svelte';

	// The modal dialog shell (spec section 7): title, body, right-aligned actions.
	// Esc and a click on the backdrop call `onClose`; the parent then sets `open`
	// to false (or unmounts). Focus goes back to whatever opened it.

	let {
		open,
		title,
		width = 400,
		onClose,
		children,
		actions
	}: {
		open: boolean;
		title: string;
		/** Preferred width in px (400; the Move dialog uses 480). Shrinks to fit the viewport. */
		width?: number;
		onClose: () => void;
		children?: Snippet;
		/** Buttons: cancel (`.btn-text`) before confirm. */
		actions?: Snippet;
	} = $props();

	const uid = $props.id();
	let el = $state<HTMLDialogElement>();
	let opener: HTMLElement | null = null;
	let pressedBackdrop = false;

	function restoreFocus() {
		const target = opener;
		opener = null;
		if (target?.isConnected && document.activeElement !== target) target.focus({ preventScroll: true });
	}

	$effect(() => {
		const dialog = el;
		if (!dialog) return;
		if (open) {
			if (dialog.open) return;
			opener = document.activeElement instanceof HTMLElement ? document.activeElement : null;
			// Wait for the content, so showModal focuses the right element and measures the final size.
			void tick().then(() => {
				if (open && dialog.isConnected && !dialog.open) dialog.showModal();
			});
		} else if (dialog.open) {
			dialog.close();
			restoreFocus();
		}
	});

	// Unmounted while open (`{#if ui.dialog}`): the page behind must not stay inert.
	onDestroy(() => {
		if (el?.open) el.close();
		restoreFocus();
	});
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<dialog
	bind:this={el}
	class="dialog"
	aria-labelledby="{uid}-title"
	style:--dialog-w="{width}px"
	oncancel={(e) => {
		// Esc. Other cancel events (a file picker inside) bubble through here too.
		if (e.target !== el) return;
		e.preventDefault();
		onClose();
	}}
	onclose={(e) => {
		// Closed by the browser itself (a second Esc): keep the parent's state in step.
		if (e.target === el && open) onClose();
	}}
	onpointerdown={(e) => (pressedBackdrop = e.target === el)}
	onclick={(e) => {
		// Only a press that both starts and ends on the backdrop, not a text drag that ends there.
		if (e.target === el && pressedBackdrop) onClose();
		pressedBackdrop = false;
	}}
>
	<div class="panel">
		<h2 id="{uid}-title" class="title">{title}</h2>
		{#if children}<div class="body">{@render children()}</div>{/if}
		{#if actions}<div class="actions">{@render actions()}</div>{/if}
	</div>
</dialog>

<style>
	.dialog {
		width: min(var(--dialog-w), calc(100vw - 32px));
		max-height: calc(100dvh - 32px);
		overflow: visible;
		border-radius: var(--r-lg);
		/* Closed state: where the exit ends. */
		opacity: 0;
		transform: scale(var(--scale-in));
		transition:
			opacity var(--dur-dialog-out) var(--ease-out),
			transform var(--dur-dialog-out) var(--ease-out),
			overlay var(--dur-dialog-out) allow-discrete,
			display var(--dur-dialog-out) allow-discrete;
	}

	.dialog[open] {
		opacity: 1;
		transform: scale(1);
		transition:
			opacity var(--dur-dialog-in) var(--ease-out),
			transform var(--dur-dialog-in) var(--ease-out),
			overlay var(--dur-dialog-in) allow-discrete,
			display var(--dur-dialog-in) allow-discrete;
	}

	@starting-style {
		.dialog[open] {
			opacity: 0;
			transform: scale(var(--scale-in));
		}
	}

	.dialog::backdrop {
		background: var(--scrim);
		opacity: 0;
		transition:
			opacity var(--dur-dialog-out) var(--ease-out),
			overlay var(--dur-dialog-out) allow-discrete,
			display var(--dur-dialog-out) allow-discrete;
	}

	.dialog[open]::backdrop {
		opacity: 1;
		transition:
			opacity var(--dur-dialog-in) var(--ease-out),
			overlay var(--dur-dialog-in) allow-discrete,
			display var(--dur-dialog-in) allow-discrete;
	}

	@starting-style {
		.dialog[open]::backdrop {
			opacity: 0;
		}
	}

	.panel {
		display: flex;
		flex-direction: column;
		max-height: calc(100dvh - 32px);
		padding: var(--s-6);
		border: var(--float-border);
		border-radius: var(--r-lg);
		background: var(--surface);
		box-shadow: var(--shadow-3);
	}

	.title {
		flex: none;
		overflow-wrap: anywhere;
		color: var(--text);
		font-size: var(--text-2xl);
		line-height: var(--leading-2xl);
		font-weight: 500;
	}

	.body {
		min-height: 0;
		margin-top: var(--s-4);
		/* Room for focus rings on fields at the edge of the scroller. */
		margin-inline: calc(-1 * var(--s-1));
		padding-inline: var(--s-1);
		overflow-y: auto;
		overscroll-behavior: contain;
		color: var(--text-2);
		font-size: var(--text-md);
		line-height: var(--leading-md);
	}

	.actions {
		display: flex;
		flex: none;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: var(--s-2);
		margin-top: var(--s-6);
	}

	@media (forced-colors: active) {
		.panel {
			border: 1px solid CanvasText;
		}
	}
</style>
