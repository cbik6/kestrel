<script lang="ts" module>
	import { tick } from 'svelte';
	import type { Action } from 'svelte/action';
	import { lastInput } from '#lib/state/modality.ts';

	/** Hover delay before the first tooltip. */
	const DELAY_MS = 500;
	/** Moving to a neighbouring control within this long shows the next at once. */
	const WARM_MS = 300;
	const GAP = 8;
	const MARGIN = 8;

	const tip = $state({ text: '', side: 'bottom' as 'top' | 'bottom', instant: false });
	let host: HTMLElement | null = null;
	let owner: HTMLElement | null = null;
	let timer: ReturnType<typeof setTimeout> | undefined;
	let hiddenAt = 0;

	function place(node: HTMLElement) {
		if (!host) return;
		const r = node.getBoundingClientRect();
		const w = host.offsetWidth;
		const h = host.offsetHeight;
		const below = r.bottom + GAP + h <= window.innerHeight - MARGIN || r.top - GAP - h < MARGIN;
		tip.side = below ? 'bottom' : 'top';
		const x = Math.min(Math.max(MARGIN, r.left + r.width / 2 - w / 2), Math.max(MARGIN, window.innerWidth - w - MARGIN));
		host.style.left = `${Math.round(x)}px`;
		host.style.top = `${Math.round(below ? r.bottom + GAP : r.top - GAP - h)}px`;
	}

	async function show(node: HTMLElement, text: string) {
		clearTimeout(timer);
		if (!host || !text || !node.isConnected) return;
		// Straight from one tooltip to the next: no delay and no animation.
		tip.instant = owner !== null || performance.now() - hiddenAt < WARM_MS;
		owner = node;
		tip.text = text;
		await tick();
		if (owner !== node || !host) return;
		if (!host.matches(':popover-open')) host.showPopover();
		place(node);
		window.addEventListener('scroll', hide, { capture: true, passive: true, once: true });
	}

	function hide() {
		clearTimeout(timer);
		if (!owner) return;
		owner = null;
		hiddenAt = performance.now();
		if (host?.matches(':popover-open')) host.hidePopover();
	}

	/**
	 * `use:tooltip={text}`: a label that appears after 500ms of hover, or at
	 * once on keyboard focus. Never on touch. Pass null or '' for no tooltip.
	 * It does not name the control: icon buttons still need `aria-label`.
	 */
	export const tooltip: Action<HTMLElement, string | null | undefined> = (node, initial) => {
		let text = initial ?? '';

		const enter = (e: PointerEvent) => {
			if (e.pointerType === 'touch' || !text) return;
			clearTimeout(timer);
			if (owner !== null || performance.now() - hiddenAt < WARM_MS) void show(node, text);
			else timer = setTimeout(() => void show(node, text), DELAY_MS);
		};
		const leave = () => {
			clearTimeout(timer);
			if (owner === node) hide();
		};
		const focus = () => {
			if (text && lastInput() === 'keyboard' && node.matches(':focus-visible')) void show(node, text);
		};
		const key = (e: KeyboardEvent) => {
			if (e.key === 'Escape' && owner === node) hide();
		};

		node.addEventListener('pointerenter', enter);
		node.addEventListener('pointerleave', leave);
		node.addEventListener('pointerdown', leave);
		node.addEventListener('focus', focus);
		node.addEventListener('blur', leave);
		node.addEventListener('keydown', key);

		return {
			update(next) {
				text = next ?? '';
				if (owner !== node) return;
				if (!text) hide();
				else {
					tip.text = text;
					void tick().then(() => owner === node && place(node));
				}
			},
			destroy() {
				leave();
				node.removeEventListener('pointerenter', enter);
				node.removeEventListener('pointerleave', leave);
				node.removeEventListener('pointerdown', leave);
				node.removeEventListener('focus', focus);
				node.removeEventListener('blur', leave);
				node.removeEventListener('keydown', key);
			}
		};
	};
</script>

<script lang="ts">
	import { onMount } from 'svelte';

	let el = $state<HTMLElement>();

	// The one shared tooltip element. The root layout mounts it; a second copy stays idle.
	onMount(() => {
		if (host) return;
		host = el!;
		return () => {
			hide();
			host = null;
		};
	});
</script>

<div
	bind:this={el}
	class="tooltip"
	class:instant={tip.instant}
	data-side={tip.side}
	popover="manual"
	role="tooltip"
	aria-hidden="true"
>
	{tip.text}
</div>

<style>
	.tooltip {
		max-width: min(280px, calc(100vw - 16px));
		padding: var(--s-1) var(--s-2);
		border-radius: var(--r-sm);
		background: var(--inverse);
		color: var(--on-inverse);
		font-size: var(--text-xs);
		line-height: var(--leading-xs);
		pointer-events: none;
		user-select: none;
		/* Closed: the exit is a plain fade. */
		opacity: 0;
		transform-origin: center top;
		transition:
			opacity var(--dur-tip-out) var(--ease-out),
			overlay var(--dur-tip-out) allow-discrete,
			display var(--dur-tip-out) allow-discrete;
	}

	.tooltip[data-side='top'] {
		transform-origin: center bottom;
	}

	.tooltip:popover-open {
		opacity: 1;
		transform: scale(1);
		transition:
			opacity var(--dur-tip-in) var(--ease-out),
			transform var(--dur-tip-in) var(--ease-out),
			overlay var(--dur-tip-in) allow-discrete,
			display var(--dur-tip-in) allow-discrete;
	}

	@starting-style {
		.tooltip:popover-open {
			opacity: 0;
			transform: scale(var(--scale-in));
		}
	}

	.tooltip.instant,
	.tooltip.instant:popover-open {
		transition: none;
	}

	@media (forced-colors: active) {
		.tooltip {
			border: 1px solid CanvasText;
		}
	}
</style>
