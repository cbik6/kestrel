<script lang="ts">
	import { familyKeys, type Family } from '#lib/files.ts';
	import { formatCount } from '#lib/format.ts';
	import { listing } from '#lib/state/listing.svelte.ts';
	import Icon from './Icon.svelte';

	// The type filter row: one chip per family that has files in the current
	// set. Single select. `listing` clears the selection and announces the
	// change; this only sets `listing.filter`. Renders nothing when there are
	// no files.

	const chips = $derived(
		familyKeys.filter((k) => listing.counts.has(k.id)).map((k) => ({ ...k, count: listing.counts.get(k.id) ?? 0 }))
	);

	// A toolbar is one tab stop; Left/Right move inside it.
	let focusedId = $state<Family | null>(null);
	const stop = $derived(
		chips.some((c) => c.id === focusedId) ? focusedId : (chips.find((c) => c.id === listing.filter)?.id ?? chips[0]?.id)
	);

	function onKeydown(e: KeyboardEvent & { currentTarget: HTMLElement }) {
		let delta = 0;
		if (e.key === 'ArrowRight') delta = 1;
		else if (e.key === 'ArrowLeft') delta = -1;
		else if (e.key !== 'Home' && e.key !== 'End') return;
		const buttons = Array.from(e.currentTarget.querySelectorAll<HTMLElement>('button'));
		if (buttons.length === 0) return;
		e.preventDefault();
		const at = buttons.indexOf(document.activeElement as HTMLElement);
		const next =
			e.key === 'Home' ? 0 : e.key === 'End' ? buttons.length - 1 : Math.min(buttons.length - 1, Math.max(0, at + delta));
		buttons[next].focus();
		buttons[next].scrollIntoView({ block: 'nearest', inline: 'nearest' });
	}
</script>

{#if chips.length > 0}
	<div class="chips" role="toolbar" tabindex="-1" aria-label="Filter by type" onkeydown={onKeydown}>
		{#each chips as chip (chip.id)}
			{@const on = listing.filter === chip.id}
			<button
				class="chip"
				type="button"
				aria-pressed={on}
				tabindex={stop === chip.id ? 0 : -1}
				onfocus={() => (focusedId = chip.id)}
				onclick={() => (listing.filter = on ? null : chip.id)}
			>
				{#if on}<Icon name="check" size={16} />{/if}
				<span>{chip.label}</span>
				<span class="count tabular">{formatCount(chip.count)}</span>
			</button>
		{/each}
	</div>
{/if}

<style>
	.chips {
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--s-2);
		height: 48px;
		padding: 0 var(--s-6) 0 var(--s-5);
		overflow-x: auto;
		overscroll-behavior-x: contain;
		scrollbar-width: none;
		outline: none;
		/* The trailing edge fades, so a cut-off chip reads as "more this way". */
		mask-image: linear-gradient(to left, transparent, black var(--s-6));
	}

	.chips::-webkit-scrollbar {
		display: none;
	}

	.chip {
		position: relative;
	}

	.count {
		color: var(--text-3);
		font-weight: 400;
	}

	.chip[aria-pressed='true'] .count {
		color: inherit;
	}

	@media (pointer: coarse) {
		/* The chip stays 32px tall; the target is 44px. */
		.chip::after {
			content: '';
			position: absolute;
			inset: -6px 0;
		}
	}

	@media (forced-colors: active) {
		.chips {
			mask-image: none;
		}
	}
</style>
