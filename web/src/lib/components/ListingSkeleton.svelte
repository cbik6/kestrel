<script lang="ts">
	import type { ViewMode } from '#lib/types.ts';
	import Skeleton from './Skeleton.svelte';

	// Stands in for FileGrid or FileList while the first answer loads: the same
	// columns, paddings and heights, so nothing moves when the items arrive.

	let { view }: { view: ViewMode } = $props();

	const items = Array.from({ length: 12 }, (_, i) => i);
</script>

{#if view === 'grid'}
	<div class="grid-skeleton" aria-hidden="true">
		{#each items as i (i)}
			<span class="tile">
				<span class="well"><Skeleton height="100%" radius="var(--r-md)" /></span>
				<span class="label">
					<Skeleton width="70%" height={12} />
					<Skeleton width="45%" height={10} />
				</span>
			</span>
		{/each}
	</div>
{:else}
	<div class="list-skeleton" aria-hidden="true">
		<div class="head">
			<span>Name</span>
			<span class="modified">Modified</span>
			<span class="size">Size</span>
		</div>
		{#each items as i (i)}
			<div class="row">
				<span class="name">
					<Skeleton width={18} height={18} />
					<Skeleton width="40%" height={12} />
				</span>
				<span class="modified"><Skeleton width={72} height={12} /></span>
				<span class="size"><Skeleton width={48} height={12} /></span>
			</div>
		{/each}
	</div>
{/if}

<style>
	.grid-skeleton {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(168px, 1fr));
		gap: var(--s-2);
		padding: var(--s-2) var(--s-4) var(--s-6);
	}

	.tile {
		display: flex;
		flex-direction: column;
		gap: var(--s-1);
		min-width: 0;
		padding: var(--s-1);
	}

	.well {
		display: block;
		aspect-ratio: 4 / 3;
	}

	.label {
		display: flex;
		flex-direction: column;
		justify-content: center;
		gap: var(--s-2);
		height: 44px;
		padding-left: var(--s-2);
	}

	.head,
	.row {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 152px 96px 48px;
		align-items: center;
		height: 36px;
		padding-left: var(--s-5);
		border-bottom: 1px solid var(--border);
	}

	.head {
		height: 32px;
		color: var(--text-3);
		font-size: var(--text-xs);
		line-height: var(--leading-xs);
		font-weight: 500;
	}

	.name {
		display: flex;
		align-items: center;
		gap: var(--s-3);
	}

	.size {
		justify-self: end;
		padding-right: var(--s-2);
	}

	@media (pointer: coarse) {
		.head,
		.row {
			height: 44px;
		}
	}

	@media (max-width: 1023px) {
		.head,
		.row {
			grid-template-columns: minmax(0, 1fr) 152px 48px;
		}

		.size {
			display: none;
		}
	}

	@media (max-width: 767px) {
		.grid-skeleton {
			grid-template-columns: repeat(auto-fill, minmax(144px, 1fr));
			gap: var(--s-1);
			padding: var(--s-1) var(--s-2) var(--s-6);
		}

		.head {
			display: none;
		}

		.row {
			grid-template-columns: minmax(0, 1fr) 48px;
			height: 52px;
			padding-left: var(--s-4);
		}

		.modified {
			display: none;
		}
	}
</style>
