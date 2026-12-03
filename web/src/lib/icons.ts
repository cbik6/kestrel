/** 24x24 stroke icons: stroke 1.75, round caps and joins. Drawn by `Icon.svelte`. */
const circle = 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z';
const folder = 'M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z';
const sheetOfPaper = 'M6 3h8l4 4v14H6z M14 3v4h4';
const dot = (y: number) => `M12 ${y - 0.5}a.5.5 0 1 1 0 1 .5.5 0 0 1 0-1z`;
const external = 'M14 4h6v6 M20 4l-9 9 M18 14v6H4V6h6';

const paths = {
	folder,
	image: 'M4 5h16v14H4z M4 16l5-5 4 4 2-2 5 5 M15.5 9.5h.01',
	video: 'M4 6h11v12H4z M15 10l5-3v10l-5-3',
	audio: 'M9 18V6l11-2v12 M9 18a3 3 0 1 1-6 0 3 3 0 0 1 6 0z M20 16a3 3 0 1 1-6 0 3 3 0 0 1 6 0z',
	document: `${sheetOfPaper} M9 12h6 M9 16h6`,
	pdf: `${sheetOfPaper} M9 12h6v5H9z`,
	sheet: 'M4 5h16v14H4z M4 10h16 M4 14.5h16 M10 5v14',
	slides: 'M4 5h16v11H4z M2.5 5h19 M12 16v2.5 M8.5 21l3.5-2.5 3.5 2.5',
	archive: 'M4 4h16v4H4z M5 8v12h14V8 M10 12h4',
	other: sheetOfPaper,
	search: 'M11 18a7 7 0 1 0 0-14 7 7 0 0 0 0 14z M20 20l-4-4',
	sparkle:
		'M12 3l1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8z M19 16l.7 1.8 1.8.7-1.8.7L19 21l-.7-1.8-1.8-.7 1.8-.7z',
	grid: 'M4 4h7v7H4z M13 4h7v7h-7z M4 13h7v7H4z M13 13h7v7h-7z',
	list: 'M8 6h12 M8 12h12 M8 18h12 M4 6h.01 M4 12h.01 M4 18h.01',
	upload: 'M12 16V4 M7 9l5-5 5 5 M4 16v4h16v-4',
	'folder-plus': `${folder} M12 10v6 M9 13h6`,
	'folder-upload': `${folder} M12 16.5v-6 M9.5 13l2.5-2.5 2.5 2.5`,
	'folder-move': `${folder} M8.5 13h7 M13 10.5l2.5 2.5-2.5 2.5`,
	'file-upload': `${sheetOfPaper} M12 18v-6 M9.5 14.5L12 12l2.5 2.5`,
	pencil: 'M4 20h4L19 9l-4-4L4 16z M14 6l4 4',
	trash: 'M4 7h16 M10 11v6 M14 11v6 M6 7l1 13h10l1-13 M9 7V4h6v3',
	download: 'M12 4v12 M7 11l5 5 5-5 M4 20h16',
	x: 'M6 6l12 12 M18 6L6 18',
	plus: 'M12 5v14 M5 12h14',
	check: 'M5 12.5l4.5 4.5L19 7.5',
	'check-circle': `${circle} M8 12.5l2.8 2.8L16 9.5`,
	info: `${circle} M12 11v5.5 M12 7.75h.01`,
	alert: 'M12 4l9.5 16h-19z M12 10v4.5 M12 17.25h.01',
	clock: `${circle} M12 7v5l3.5 2`,
	'more-vertical': `${dot(5)} ${dot(12)} ${dot(19)}`,
	'arrow-up': 'M12 19V5 M6 11l6-6 6 6',
	'arrow-down': 'M12 5v14 M6 13l6 6 6-6',
	'arrow-left': 'M19 12H5 M11 6l-6 6 6 6',
	'chevron-left': 'M15 6l-6 6 6 6',
	'chevron-right': 'M9 6l6 6-6 6',
	'chevron-up': 'M6 15l6-6 6 6',
	'chevron-down': 'M6 9l6 6 6-6',
	play: 'M8 5.5l11 6.5-11 6.5z',
	eye: 'M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z M12 14.75a2.75 2.75 0 1 0 0-5.5 2.75 2.75 0 0 0 0 5.5z',
	sun: 'M12 16a4 4 0 1 0 0-8 4 4 0 0 0 0 8z M12 3v2 M12 19v2 M3 12h2 M19 12h2 M5.6 5.6L7 7 M17 17l1.4 1.4 M5.6 18.4L7 17 M17 7l1.4-1.4',
	moon: 'M20 14.5A8 8 0 0 1 9.5 4 8 8 0 1 0 20 14.5z',
	monitor: 'M3 5h18v12H3z M8 21h8 M12 17v4',
	user: 'M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8z M4.5 20.5a7.5 7.5 0 0 1 15 0',
	filter: 'M4 6h16 M7 12h10 M10 18h4',
	logout: 'M15 4h4v16h-4 M10 8l-4 4 4 4 M6 12h11',
	refresh: 'M20 11a8 8 0 1 0-2.3 5.7 M20 4v7h-7',
	home: 'M4 11l8-7 8 7 M6 9.5V20h12V9.5',
	menu: 'M4 7h16 M4 12h16 M4 17h16',
	external,
	/** Old name of `external`; kept while anything still asks for it. */
	open: external,
	library: 'M4 4h4v16H4z M10 4h4v16h-4z M16 5l3.5-.8 2.5 15.6-3.5.8z'
} satisfies Record<string, string>;

export type IconName = keyof typeof paths;

/** The path data for an icon, for the rare place that draws one outside Svelte. */
export function iconPath(name: string): string {
	return (paths as Record<string, string>)[name] ?? paths.other;
}
