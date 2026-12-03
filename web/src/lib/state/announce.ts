/**
 * Screen-reader announcements (spec 12.4). `LiveRegion.svelte` renders the
 * two regions and registers them here; `announce` clears the region and sets
 * the text on the next frame so a repeated message is read again.
 */
export type Politeness = 'polite' | 'assertive';

const regions: Record<Politeness, HTMLElement | null> = { polite: null, assertive: null };
const frames: Record<Politeness, number> = { polite: 0, assertive: 0 };

export function registerLiveRegions(polite: HTMLElement, assertive: HTMLElement): () => void {
	regions.polite = polite;
	regions.assertive = assertive;
	return () => {
		if (regions.polite === polite) regions.polite = null;
		if (regions.assertive === assertive) regions.assertive = null;
	};
}

export function announce(message: string, politeness: Politeness = 'polite'): void {
	const el = regions[politeness];
	if (!el) return;
	el.textContent = '';
	cancelAnimationFrame(frames[politeness]);
	frames[politeness] = requestAnimationFrame(() => {
		el.textContent = message;
	});
}
