<script lang="ts">
	import { goto } from '$app/navigation';
	import { folderHref, formatCount } from '#lib/format.ts';
	import { listing } from '#lib/state/listing.svelte.ts';

	// The heading shown in place of the breadcrumbs: search results, or Recent.
	const n = $derived(listing.visible.length);
	const title = $derived(
		listing.isRecent
			? 'Recent'
			: listing.mode === 'smart'
				? `Photos like “${listing.query}”`
				: `Results for “${listing.query}”`
	);
	const count = $derived(
		listing.truncated
			? `Showing the first ${formatCount(listing.raw.length)} results`
			: `${formatCount(n)} ${n === 1 ? 'item' : 'items'}`
	);
	// Nothing to count until the first answer is in.
	const counted = $derived(!listing.error && !(listing.loading && listing.raw.length === 0));
</script>

<div class="results">
	<h1 class="truncate" title={title}>{title}</h1>
	{#if counted}<span class="count tabular">{count}</span>{/if}
	{#if listing.isSearch}
		<button type="button" class="btn btn-text btn-sm clear" onclick={() => goto(folderHref(listing.path))}>
			Clear search
		</button>
	{/if}
</div>

<style>
	.results {
		display: flex;
		flex: 1;
		align-items: center;
		gap: var(--s-3);
		min-width: 0;
	}

	h1 {
		color: var(--text);
		font-size: var(--text-md);
		line-height: var(--leading-md);
		font-weight: 600;
		text-wrap: nowrap;
	}

	.count {
		flex: none;
		color: var(--text-3);
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
		white-space: nowrap;
	}

	.clear {
		margin-left: calc(-1 * var(--s-1));
	}

	@media (max-width: 767px) {
		.results {
			gap: var(--s-2);
		}

		/* The title keeps the room: the live region speaks the count, and the
		   search field's own clear button sits right above. */
		.count,
		.clear {
			display: none;
		}
	}
</style>
