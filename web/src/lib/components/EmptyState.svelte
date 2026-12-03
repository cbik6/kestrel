<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from './Icon.svelte';

	let {
		icon,
		heading,
		body,
		tone = 'neutral',
		children
	}: {
		icon: string;
		heading: string;
		body?: string;
		tone?: 'neutral' | 'danger';
		/** The actions. Put `data-empty-action` on the primary one. */
		children?: Snippet;
	} = $props();
</script>

<div class="empty" class:danger={tone === 'danger'} role={tone === 'danger' ? 'alert' : undefined}>
	<span class="icon"><Icon name={icon} size={48} /></span>
	<h2>{heading}</h2>
	{#if body}<p>{body}</p>{/if}
	{#if children}<div class="actions">{@render children()}</div>{/if}
</div>

<style>
	.empty {
		display: flex;
		flex-direction: column;
		align-items: center;
		width: 100%;
		max-width: 360px;
		margin: auto;
		padding: var(--s-8) 0;
		text-align: center;
	}

	.icon {
		color: var(--text-3);
		margin-bottom: var(--s-4);
	}

	.danger .icon {
		color: var(--danger);
	}

	h2 {
		color: var(--text);
		font-size: var(--text-2xl);
		line-height: var(--leading-2xl);
		font-weight: 500;
		overflow-wrap: anywhere;
	}

	p {
		margin-top: var(--s-2);
		color: var(--text-2);
		text-wrap: pretty;
		overflow-wrap: anywhere;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--s-2);
		margin-top: var(--s-6);
	}
</style>
