<script lang="ts">
	import { asset } from '$app/paths';
	import { ui } from '#lib/state/ui.svelte.ts';
	import AccountMenu from './AccountMenu.svelte';
	import Icon from './Icon.svelte';
	import SearchBox from './SearchBox.svelte';
	import { tooltip } from './Tooltip.svelte';

	// The top bar: menu button (below 1024px), brand, search, account.
	// Which parts show at which width is CSS only, so nothing jumps on load.
</script>

<header class="topbar">
	<button
		class="icon-btn menu-btn"
		type="button"
		aria-label="Open navigation"
		aria-expanded={ui.navOpen}
		use:tooltip={'Open navigation'}
		onclick={() => (ui.navOpen = true)}
	>
		<Icon name="menu" />
	</button>
	<a class="brand" href="/" aria-label="Kestrel, go to Library">
		<img src={asset('favicon.svg')} alt="" width="28" height="28" />
		<span class="word">Kestrel</span>
	</a>
	<SearchBox />
	<AccountMenu />
</header>

<style>
	.topbar {
		position: relative;
		display: flex;
		align-items: center;
		gap: var(--s-4);
		box-sizing: content-box;
		height: var(--topbar-h);
		padding: env(safe-area-inset-top) calc(var(--s-4) + env(safe-area-inset-right)) 0
			calc(var(--s-5) + env(safe-area-inset-left));
		background: var(--bg);
	}

	.menu-btn {
		display: none;
	}

	/* The brand fills the nav's column, so the search starts where the panel does. */
	.brand {
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--s-3);
		width: calc(var(--nav-w) - var(--s-5) - var(--s-4));
		color: var(--text);
		font-size: var(--text-2xl);
		line-height: var(--leading-2xl);
		font-weight: 600;
		border-radius: var(--r-md);
	}

	/* Tablet: menu button, mark only. */
	@media (max-width: 1023px) {
		.topbar {
			gap: var(--s-3);
			padding-left: calc(var(--s-2) + env(safe-area-inset-left));
		}

		.menu-btn {
			display: inline-grid;
		}

		.brand {
			width: auto;
		}

		.word {
			display: none;
		}
	}

	/* Phone: 56px, no brand. The search mode row, when it shows, hangs under the bar. */
	@media (max-width: 767px) {
		.topbar {
			gap: var(--s-2);
			height: 56px;
			padding-right: calc(var(--s-3) + env(safe-area-inset-right));
			padding-left: calc(var(--s-1) + env(safe-area-inset-left));
		}

		.brand {
			display: none;
		}

		.topbar:has(:global(.show-row [role='radiogroup'])) {
			padding-bottom: 44px;
		}
	}
</style>
