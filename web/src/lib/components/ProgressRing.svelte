<script lang="ts">
	// A 20px determinate ring (spec 6.4). The only place progress is exposed to
	// assistive tech: percentages are never announced.

	let {
		value,
		label
	}: {
		/** 0 to 1. */
		value: number;
		/** Accessible name, e.g. "Uploading report.pdf". */
		label: string;
	} = $props();

	const SIZE = 20;
	const STROKE = 2.5;
	const R = (SIZE - STROKE) / 2;
	const LENGTH = 2 * Math.PI * R;

	const clamped = $derived(Math.min(1, Math.max(0, Number.isFinite(value) ? value : 0)));
</script>

<svg
	class="ring"
	width={SIZE}
	height={SIZE}
	viewBox="0 0 {SIZE} {SIZE}"
	role="progressbar"
	aria-label={label}
	aria-valuemin="0"
	aria-valuemax="100"
	aria-valuenow={Math.round(clamped * 100)}
>
	<circle class="track" cx={SIZE / 2} cy={SIZE / 2} r={R} stroke-width={STROKE} />
	<circle
		class="fill"
		cx={SIZE / 2}
		cy={SIZE / 2}
		r={R}
		stroke-width={STROKE}
		stroke-dasharray={LENGTH}
		stroke-dashoffset={LENGTH * (1 - clamped)}
	/>
</svg>

<style>
	.ring {
		display: block;
		flex: none;
		/* Start at 12 o'clock. */
		transform: rotate(-90deg);
	}

	circle {
		fill: none;
	}

	.track {
		stroke: var(--surface-3);
	}

	.fill {
		stroke: var(--accent);
		stroke-linecap: round;
		/* Follows real progress (spec 11, exception 2). */
		transition: stroke-dashoffset var(--dur-ring) linear;
	}

	@media (forced-colors: active) {
		.track {
			stroke: GrayText;
		}

		.fill {
			stroke: Highlight;
		}
	}
</style>
