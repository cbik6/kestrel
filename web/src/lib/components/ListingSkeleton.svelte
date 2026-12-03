<script lang="ts">
	import type { ViewMode } from '#lib/types.ts';
	import Skeleton from './Skeleton.svelte';

	let { view }: { view: ViewMode } = $props();

	const chips = Array.from({ length: 6 }, (_, i) => i);
	const cards = Array.from({ length: 12 }, (_, i) => i);
</script>

{#if view === 'grid'}
	<div class="grid-skeleton" aria-hidden="true">
		<div class="heading"><Skeleton width={64} height={12} /></div>
		<div class="chips">
			{#each chips as i (i)}<Skeleton height={48} radius="var(--r-lg)" />{/each}
		</div>
		<div class="heading"><Skeleton width={64} height={12} /></div>
		<div class="cards">
			{#each cards as i (i)}<span class="card"><Skeleton height="100%" radius="var(--r-lg)" /></span>{/each}
		</div>
	</div>
{:else}
	<div class="list-skeleton" aria-hidden="true">
		<div class="head">
			<span>Name</span>
			<span class="modified">Modified</span>
			<span class="size">Size</span>
		</div>
		{#each cards as i (i)}
			<div class="row">
				<span class="name">
					<Skeleton width={20} height={20} radius="var(--r-full)" />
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
		padding: 0 var(--s-5) var(--s-6);
	}

	.heading {
		display: flex;
		align-items: center;
		height: 40px;
	}

	.chips,
	.cards {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
		gap: var(--s-3);
	}

	.cards {
		gap: var(--s-4);
	}

	.card {
		display: block;
		aspect-ratio: 220 / 221;
	}

	.list-skeleton {
		padding: 0 var(--s-3) var(--s-6);
	}

	.head,
	.row {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 168px 104px 48px;
		align-items: center;
		height: 48px;
		padding-left: var(--s-3);
		border-bottom: 1px solid var(--border);
	}

	.head {
		height: 40px;
		color: var(--text-2);
		font-size: var(--text-sm);
		font-weight: 500;
	}

	.name {
		display: flex;
		align-items: center;
		gap: var(--s-4);
	}

	.size {
		justify-self: end;
	}

	.head .size {
		justify-self: end;
	}

	@media (max-width: 1023px) {
		.head,
		.row {
			grid-template-columns: minmax(0, 1fr) 168px 48px;
		}

		.size {
			display: none;
		}
	}

	@media (max-width: 767px) {
		.grid-skeleton {
			padding: 0 var(--s-3) var(--s-6);
		}

		.chips,
		.cards {
			grid-template-columns: repeat(2, minmax(0, 1fr));
			gap: var(--s-2);
		}

		.head {
			display: none;
		}

		.row {
			grid-template-columns: minmax(0, 1fr) 48px;
			height: 56px;
		}

		.modified {
			display: none;
		}
	}
</style>
