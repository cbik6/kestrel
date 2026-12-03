<script lang="ts" module>
	// 24x24 stroke icons.
	const paths: Record<string, string> = {
		folder: 'M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z',
		image: 'M4 5h16v14H4z M4 16l5-5 4 4 2-2 5 5 M15.5 9.5h.01',
		video: 'M4 6h11v12H4z M15 10l5-3v10l-5-3',
		audio: 'M9 18V6l11-2v12 M9 18a3 3 0 1 1-6 0 3 3 0 0 1 6 0z M20 16a3 3 0 1 1-6 0 3 3 0 0 1 6 0z',
		document: 'M6 3h8l4 4v14H6z M14 3v4h4 M9 12h6 M9 16h6',
		archive: 'M4 4h16v4H4z M5 8v12h14V8 M10 12h4',
		other: 'M6 3h8l4 4v14H6z M14 3v4h4',
		search: 'M11 18a7 7 0 1 0 0-14 7 7 0 0 0 0 14z M20 20l-4-4',
		sparkle: 'M12 3l1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8z M19 16l.7 1.8 1.8.7-1.8.7L19 21l-.7-1.8-1.8-.7 1.8-.7z',
		grid: 'M4 4h7v7H4z M13 4h7v7h-7z M4 13h7v7H4z M13 13h7v7h-7z',
		list: 'M8 6h12 M8 12h12 M8 18h12 M4 6h.01 M4 12h.01 M4 18h.01',
		upload: 'M12 16V4 M7 9l5-5 5 5 M4 16v4h16v-4',
		'folder-plus': 'M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z M12 10v6 M9 13h6',
		pencil: 'M4 20h4L19 9l-4-4L4 16z M14 6l4 4',
		trash: 'M4 7h16 M10 11v6 M14 11v6 M6 7l1 13h10l1-13 M9 7V4h6v3',
		download: 'M12 4v12 M7 11l5 5 5-5 M4 20h16',
		x: 'M6 6l12 12 M18 6L6 18',
		'chevron-left': 'M15 6l-6 6 6 6',
		'chevron-right': 'M9 6l6 6-6 6',
		logout: 'M15 4h4v16h-4 M10 8l-4 4 4 4 M6 12h11',
		refresh: 'M20 11a8 8 0 1 0-2.3 5.7 M20 4v7h-7',
		home: 'M4 11l8-7 8 7 M6 9.5V20h12V9.5',
		menu: 'M4 7h16 M4 12h16 M4 17h16',
		open: 'M14 4h6v6 M20 4l-9 9 M18 14v6H4V6h6',
		'chevron-up': 'M6 15l6-6 6 6',
		'chevron-down': 'M6 9l6 6 6-6',
		'arrow-left': 'M19 12H5 M11 6l-6 6 6 6',
		library: 'M4 4h4v16H4z M10 4h4v16h-4z M16 5l3.5-.8 2.5 15.6-3.5.8z'
	};
</script>

<script lang="ts">
	let { name, size = 18 }: { name: string; size?: number } = $props();
</script>

<svg
	width={size}
	height={size}
	viewBox="0 0 24 24"
	fill="none"
	stroke="currentColor"
	stroke-width="1.75"
	stroke-linecap="round"
	stroke-linejoin="round"
	aria-hidden="true"
>
	<path d={paths[name] ?? paths.other} />
</svg>
