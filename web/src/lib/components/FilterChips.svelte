<script lang="ts">
	import { familyKeys, type Family } from '#lib/files.ts';
	import { formatCount } from '#lib/format.ts';
	import { listing } from '#lib/state/listing.svelte.ts';

	// The type filter row: a line of text tabs, "All" and then one per family
	// that has files in the current set. Single select. `listing` clears the
	// selection and announces the change; this only sets `listing.filter`.
	// Renders nothing when there are no files.

	type TabId = Family | 'all';

	const families = $derived(
		familyKeys.filter((k) => listing.counts.has(k.id)).map((k) => ({ ...k, count: listing.counts.get(k.id) ?? 0 }))
	);
	const tabs = $derived<{ id: TabId; label: string; count: number }[]>([
		{ id: 'all', label: 'All', count: families.reduce((sum, f) => sum + f.count, 0) },
		...families
	]);
	const current = $derived<TabId>(listing.filter ?? 'all');

	// A toolbar is one tab stop; Left/Right move inside it.
	let focusedId = $state<TabId | null>(null);
	const stop = $derived(
		tabs.some((t) => t.id === focusedId) ? focusedId : tabs.some((t) => t.id === current) ? current : 'all'
	);

	function pick(id: TabId) {
		// "All", or the active tab again, clears the filter.
		listing.filter = id === 'all' || id === listing.filter ? null : id;
	}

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

{#if families.length > 0}
	<div class="tabs" role="toolbar" tabindex="-1" aria-label="Filter by type" onkeydown={onKeydown}>
		{#each tabs as tab (tab.id)}
			<button
				class="tab"
				type="button"
				aria-pressed={current === tab.id}
				tabindex={stop === tab.id ? 0 : -1}
				onfocus={() => (focusedId = tab.id)}
				onclick={() => pick(tab.id)}
			>
				<span>{tab.label}</span>
				<span class="count tabular">{formatCount(tab.count)}</span>
			</button>
		{/each}
	</div>
{/if}

<style>
	.tabs {
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--s-5);
		height: 36px;
		padding: 0 var(--s-6) 0 var(--s-5);
		overflow-x: auto;
		overscroll-behavior-x: contain;
		scrollbar-width: none;
		outline: none;
		/* The trailing edge fades, so a cut-off tab reads as "more this way". */
		mask-image: linear-gradient(to left, transparent, black var(--s-6));
	}

	.tabs::-webkit-scrollbar {
		display: none;
	}

	/* Plain text; the active tab is darker and underlined in the accent. The
	   transparent top border keeps the text centred over the 2px underline. */
	.tab {
		position: relative;
		display: inline-flex;
		flex: none;
		align-items: center;
		gap: var(--s-1);
		height: 28px;
		border-block: 2px solid transparent;
		color: var(--text-2);
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
		font-weight: 500;
		white-space: nowrap;
		user-select: none;
		transition: color var(--dur-hover) var(--ease-out);
	}

	.tab:focus-visible {
		border-radius: var(--r-sm);
	}

	.tab[aria-pressed='true'] {
		border-bottom-color: var(--accent);
		color: var(--text);
	}

	.count {
		color: var(--text-3);
		font-size: var(--text-xs);
		font-weight: 400;
	}

	@media (hover: hover) and (pointer: fine) {
		.tab:hover {
			color: var(--text);
		}

		.tab:hover:not([aria-pressed='true']) {
			border-bottom-color: var(--border-strong);
		}
	}

	@media (pointer: coarse) {
		/* The tab stays 28px tall; the target is 44px, and reaches into the gaps. */
		.tab::after {
			content: '';
			position: absolute;
			inset: -10px calc(-1 * var(--s-2));
		}
	}

	@media (max-width: 767px) {
		.tabs {
			padding: 0 var(--s-6) 0 var(--s-4);
		}
	}

	@media (forced-colors: active) {
		.tabs {
			mask-image: none;
		}

		.tab[aria-pressed='true'] {
			border-bottom-color: Highlight;
		}
	}
</style>
