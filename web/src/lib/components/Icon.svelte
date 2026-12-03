<script lang="ts" module>
	import { iconPath } from '#lib/icons.ts';

	export { iconPath, type IconName } from '#lib/icons.ts';
</script>

<script lang="ts">
	let {
		name,
		size = 20,
		filled = false
	}: {
		/** An `IconName`. Unknown names draw the plain file icon. */
		name: string;
		size?: number;
		/** Fill the shape with the stroke colour (the folder in chips and rows). */
		filled?: boolean;
	} = $props();
</script>

<svg
	width={size}
	height={size}
	viewBox="0 0 24 24"
	fill={filled ? 'currentColor' : 'none'}
	stroke="currentColor"
	stroke-width="1.75"
	stroke-linecap="round"
	stroke-linejoin="round"
	aria-hidden="true"
>
	<path d={iconPath(name)} />
</svg>
