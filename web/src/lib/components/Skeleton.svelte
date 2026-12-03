<script lang="ts">
	let {
		width = '100%',
		height = 12,
		radius
	}: {
		/** A number is px; a string is any CSS length. */
		width?: number | string;
		height?: number | string;
		/** Defaults to `--r-sm`. */
		radius?: number | string;
	} = $props();

	const css = (v: number | string | undefined) => (typeof v === 'number' ? `${v}px` : v);
</script>

<span
	class="skeleton"
	style:width={css(width)}
	style:height={css(height)}
	style:border-radius={css(radius)}
	aria-hidden="true"
></span>
