<script lang="ts">
	import { page } from '$app/state';
	import { asset } from '$app/paths';
	import { folderHref, recentHref } from '#lib/format.ts';
	import { dropTarget } from '#lib/state/dnd.ts';
	import { listing } from '#lib/state/listing.svelte.ts';
	import { session } from '#lib/state/session.svelte.ts';
	import { ui } from '#lib/state/ui.svelte.ts';
	import AccountMenu from './AccountMenu.svelte';
	import Icon from './Icon.svelte';
	import StatusReadout from './StatusReadout.svelte';

	// The left nav: the brand, Library, Recent, the library's top-level folders,
	// then the status readout and the account row at the foot. Drawn as a column
	// at >= 1024px and inside the drawer below.

	let { inDrawer = false }: { inDrawer?: boolean } = $props();

	const uid = $props.id();

	const browsing = $derived(!listing.isSearch && !listing.isRecent);
	const atRoot = $derived(browsing && listing.path === '');
	// A folder stays lit while anything inside it is open.
	const topSegment = $derived(browsing ? listing.path.split('/')[0] : '');

	/** A link to what is already on screen reloads it (and closes the drawer) instead of doing nothing. */
	function reloadIfCurrent(href: string) {
		if (page.url.pathname + page.url.search !== href) return;
		ui.navOpen = false;
		void listing.refresh();
	}
</script>

<nav class="nav" class:drawer={inDrawer} aria-label="Folders">
	<div class="head">
		<a class="brand" href="/" aria-label="Kestrel, go to Library" onclick={() => reloadIfCurrent('/')}>
			<img src={asset('favicon.svg')} alt="" width="20" height="20" />
			<span>Kestrel</span>
		</a>
	</div>

	<a
		class="item"
		href="/"
		aria-current={atRoot ? 'page' : undefined}
		use:dropTarget={{ dir: '' }}
		onclick={() => reloadIfCurrent('/')}
	>
		<Icon name="library" size={18} />
		<span class="truncate">Library</span>
	</a>
	<a
		class="item"
		href={recentHref}
		aria-current={listing.isRecent ? 'page' : undefined}
		onclick={() => reloadIfCurrent(recentHref)}
	>
		<Icon name="clock" size={18} />
		<span class="truncate">Recent</span>
	</a>

	{#if session.rootFolders.length > 0}
		<div class="label" id="{uid}-folders">Folders</div>
		<ul class="folders" aria-labelledby="{uid}-folders">
			{#each session.rootFolders as folder (folder.path)}
				{@const href = folderHref(folder.path)}
				<li>
					<a
						class="item"
						{href}
						title={folder.name}
						aria-current={topSegment === folder.name ? 'page' : undefined}
						use:dropTarget={{ dir: folder.path }}
						onclick={() => reloadIfCurrent(href)}
					>
						<Icon name="folder" size={18} filled={topSegment === folder.name} />
						<span class="truncate">{folder.name}</span>
					</a>
				</li>
			{/each}
		</ul>
	{/if}

	<div class="foot">
		<StatusReadout />
		<AccountMenu />
	</div>
</nav>

<style>
	.nav {
		display: flex;
		flex-direction: column;
		height: 100%;
		min-height: 0;
		padding: 0 var(--s-2);
	}

	.nav.drawer {
		padding-bottom: env(safe-area-inset-bottom);
	}

	/* As tall as the content toolbar beside it, so the two top rows line up. */
	.head {
		display: flex;
		flex: none;
		align-items: center;
		height: var(--toolbar-h);
		margin-bottom: var(--s-2);
		padding-top: env(safe-area-inset-top);
		box-sizing: content-box;
	}

	.brand {
		display: inline-flex;
		align-items: center;
		gap: var(--s-2);
		padding: var(--s-1) var(--s-2);
		border-radius: var(--r-sm);
		color: var(--text);
		font-size: var(--text-lg);
		line-height: var(--leading-lg);
		font-weight: 600;
		letter-spacing: -0.01em;
	}

	.item {
		position: relative;
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--s-2);
		height: 32px;
		padding: 0 var(--s-3);
		border-radius: var(--r-sm);
		color: var(--text-2);
		font-size: var(--text-sm);
		line-height: var(--leading-sm);
		font-weight: 500;
		outline-offset: -2px;
		transition: background-color var(--dur-hover) var(--ease-out);
	}

	/* Where you are: a neutral fill and an accent bar on the left edge. */
	.item[aria-current='page'] {
		background: var(--surface-3);
		color: var(--text);
	}

	.item[aria-current='page']::before {
		content: '';
		position: absolute;
		top: var(--s-2);
		bottom: var(--s-2);
		left: 0;
		width: 2px;
		border-radius: var(--r-sm);
		background: var(--accent);
	}

	.item:active:not([aria-current='page']) {
		background: var(--surface-3);
	}

	@media (hover: hover) and (pointer: fine) {
		.item:hover:not([aria-current='page']) {
			background: var(--surface-2);
		}
	}

	/* A drag is over it: files upload here, items move here. Never animated. */
	.item:global([data-drop='true']) {
		background: var(--accent-container);
		color: var(--on-accent-container);
		outline: 2px solid var(--accent);
		outline-offset: -2px;
		transition: none;
	}

	.label {
		flex: none;
		padding: var(--s-4) var(--s-3) var(--s-1);
		color: var(--text-3);
		font-size: var(--text-xs);
		line-height: var(--leading-xs);
		font-weight: 500;
	}

	/* The only part of the nav that scrolls. */
	.folders {
		flex: 0 1 auto;
		min-height: 0;
		margin: 0 calc(-1 * var(--s-2));
		padding: 0 var(--s-2) var(--s-2);
		overflow-y: auto;
		overscroll-behavior: contain;
		scrollbar-width: thin;
	}

	/* Status and account, pinned to the bottom under a full-width hairline. */
	.foot {
		flex: none;
		margin: auto calc(-1 * var(--s-2)) 0;
		padding: 0 var(--s-2) var(--s-2);
		border-top: 1px solid var(--border);
	}

	@media (pointer: coarse) {
		.item {
			height: 44px;
			font-size: var(--text-md);
			line-height: var(--leading-md);
		}
	}

	@media (forced-colors: active) {
		.item[aria-current='page'] {
			outline: 2px solid Highlight;
		}

		.item[aria-current='page']::before {
			background: Highlight;
		}
	}
</style>
