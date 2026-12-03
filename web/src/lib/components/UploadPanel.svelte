<script lang="ts">
	import { formatCount } from '#lib/format.ts';
	import { ui } from '#lib/state/ui.svelte.ts';
	import { uploads } from '#lib/state/uploads.svelte.ts';
	import Icon from './Icon.svelte';
	import { tooltip } from './Tooltip.svelte';
	import UploadRow from './UploadRow.svelte';

	// The upload tray (spec 6.4): appears with the first queued file, never
	// collapses or closes by itself. Fixed bottom-right; the shell finds it by its
	// label and reads its `bottom` and height to lift the phone New button above it.

	/** Longer than the exit fade, in case `transitionend` never arrives (hidden tab). */
	const EXIT_FALLBACK_MS = 300;

	const uid = $props.id();
	let el = $state<HTMLElement>();
	let leaving = $state(false);
	let exitTimer: ReturnType<typeof setTimeout> | undefined;

	const shown = $derived(uploads.items.length > 0);
	/** Cancelled files don't count towards "of {total}". */
	const total = $derived(uploads.items.reduce((n, it) => n + (it.state === 'cancelled' ? 0 : 1), 0));

	const title = $derived.by(() => {
		const done = uploads.done;
		if (uploads.active > 0) return `Uploading ${formatCount(done)} of ${formatCount(total)}`;
		if (uploads.failed > 0) {
			// Name clashes wait for a choice; they haven't failed.
			const clashes = uploads.items.filter((it) => it.state === 'conflict').length;
			if (clashes === uploads.failed) {
				return clashes === 1 ? '1 file already exists' : `${formatCount(clashes)} files already exist`;
			}
			return `${formatCount(uploads.failed)} of ${formatCount(total)} ${total === 1 ? 'upload' : 'uploads'} failed`;
		}
		if (done === 0) return 'Uploads cancelled';
		return `${formatCount(done)} ${done === 1 ? 'upload' : 'uploads'} complete`;
	});

	function close() {
		if (uploads.active > 0) {
			ui.dialog = { kind: 'cancelUploads' };
			return;
		}
		if (leaving) return;
		// Fade out, then drop the queue.
		leaving = true;
		clearTimeout(exitTimer);
		exitTimer = setTimeout(finishClose, EXIT_FALLBACK_MS);
	}

	function finishClose() {
		clearTimeout(exitTimer);
		if (!leaving) return;
		leaving = false;
		if (uploads.active === 0) uploads.clear();
	}

	// Files queued during the fade keep the panel.
	$effect(() => {
		if (uploads.active > 0 && leaving) {
			clearTimeout(exitTimer);
			leaving = false;
		}
	});

	// The toast sits above the panel on phones: tell it how tall the panel is.
	$effect(() => {
		const node = el;
		if (!node) return;
		const root = document.documentElement;
		const publish = () => root.style.setProperty('--upload-panel-h', `${node.offsetHeight}px`);
		const observer = new ResizeObserver(publish);
		observer.observe(node);
		publish();
		return () => {
			observer.disconnect();
			root.style.removeProperty('--upload-panel-h');
		};
	});

	$effect(() => () => clearTimeout(exitTimer));
</script>

{#if shown}
	<section
		bind:this={el}
		class="panel"
		class:leaving
		aria-label="Uploads"
		inert={leaving}
		ontransitionend={(e) => {
			if (leaving && e.target === el && e.propertyName === 'opacity') finishClose();
		}}
	>
		<header class="head">
			<h2 class="title truncate tabular">{title}</h2>
			<button
				class="icon-btn on-2"
				type="button"
				aria-expanded={!uploads.collapsed}
				aria-controls="{uid}-list"
				aria-label={uploads.collapsed ? 'Expand' : 'Collapse'}
				use:tooltip={uploads.collapsed ? 'Expand' : 'Collapse'}
				onclick={() => (uploads.collapsed = !uploads.collapsed)}
			>
				<Icon name={uploads.collapsed ? 'chevron-up' : 'chevron-down'} />
			</button>
			<button class="icon-btn on-2" type="button" aria-label="Close" use:tooltip={'Close'} onclick={close}>
				<Icon name="x" />
			</button>
			{#if uploads.active > 0}
				<span class="bar" aria-hidden="true">
					<span class="bar-fill" style:transform="scaleX({uploads.progress})"></span>
				</span>
			{/if}
		</header>

		<div class="fold" class:collapsed={uploads.collapsed} inert={uploads.collapsed}>
			<div class="clip">
				<ul class="list" id="{uid}-list">
					{#each uploads.items as item (item.id)}
						<UploadRow {item} />
					{/each}
				</ul>
			</div>
		</div>
	</section>
{/if}

<style>
	.panel {
		position: fixed;
		right: var(--s-6);
		bottom: var(--s-6);
		z-index: var(--z-uploads);
		width: 360px;
		max-width: calc(100vw - 2 * var(--s-6));
		overflow: hidden;
		border: var(--float-border);
		border-radius: var(--r-md);
		background: var(--surface);
		box-shadow: var(--shadow-3);
		transition:
			opacity var(--dur-panel-in) var(--ease-out),
			transform var(--dur-panel-in) var(--ease-out);
	}

	@starting-style {
		.panel {
			opacity: 0;
			transform: translateY(calc(16px * var(--motion)));
		}
	}

	.panel.leaving {
		opacity: 0;
		transition: opacity var(--dur-panel-out) var(--ease-out);
	}

	.head {
		position: relative;
		display: flex;
		align-items: center;
		height: 48px;
		padding: 0 var(--s-1) 0 var(--s-4);
		background: var(--surface-2);
	}

	.title {
		flex: 1;
		color: var(--text);
		font-size: var(--text-md);
		line-height: var(--leading-md);
		font-weight: 500;
	}

	/* Overall progress along the header's bottom edge. */
	.bar {
		position: absolute;
		inset: auto 0 0;
		height: 2px;
		overflow: hidden;
	}

	.bar-fill {
		display: block;
		height: 100%;
		background: var(--accent);
		transform-origin: left center;
		transition: transform var(--dur-ring) linear;
	}

	/* Spec 11, exception 1: one layout property, on one small fixed element. */
	.fold {
		display: grid;
		grid-template-rows: 1fr;
		transition: grid-template-rows var(--dur-layout) var(--ease-out);
	}

	.fold.collapsed {
		grid-template-rows: 0fr;
	}

	.clip {
		min-height: 0;
		overflow: hidden;
	}

	.list {
		max-height: 280px;
		overflow-y: auto;
		overscroll-behavior: contain;
		scrollbar-width: thin;
	}

	@media (max-width: 767px) {
		.panel {
			right: var(--s-2);
			bottom: calc(var(--s-2) + env(safe-area-inset-bottom));
			left: var(--s-2);
			width: auto;
			max-width: none;
		}
	}

	@media (forced-colors: active) {
		.panel {
			border: 1px solid CanvasText;
		}

		.bar-fill {
			background: Highlight;
		}
	}
</style>
