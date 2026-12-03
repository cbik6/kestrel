import type { Entry } from './types.ts';

/** File families: what a person thinks of a file as, and its colour in the UI. */
export type Family =
	| 'folder'
	| 'pdf'
	| 'doc'
	| 'sheet'
	| 'slides'
	| 'image'
	| 'media'
	| 'archive'
	| 'other';

const familyByExt: Record<string, Family> = {};
const groups: [Family, string[]][] = [
	['pdf', ['pdf']],
	['doc', ['doc', 'docx', 'docm', 'odt', 'rtf', 'txt', 'md', 'pages', 'epub', 'log']],
	['sheet', ['xls', 'xlsx', 'xlsm', 'ods', 'csv', 'tsv', 'numbers']],
	['slides', ['ppt', 'pptx', 'pptm', 'ppsx', 'odp', 'key']]
];
for (const [family, exts] of groups) for (const ext of exts) familyByExt[ext] = family;

export function extOf(name: string): string {
	const i = name.lastIndexOf('.');
	return i > 0 ? name.slice(i + 1).toLowerCase() : '';
}

export function familyOf(e: Entry): Family {
	if (e.isDir) return 'folder';
	const f = familyByExt[extOf(e.name)];
	if (f) return f;
	switch (e.kind) {
		case 'image':
			return 'image';
		case 'video':
		case 'audio':
			return 'media';
		case 'archive':
			return 'archive';
	}
	return 'other';
}

/** The short label printed on a file's type mark: "PDF", "XLSX", "JPG". */
export function markOf(e: Entry): string {
	const ext = extOf(e.name);
	if (!ext || ext.length > 4) return 'FILE';
	return ext === 'jpeg' ? 'JPG' : ext.toUpperCase();
}

/** The type keys, in keypad order. */
export const familyKeys: { id: Family; label: string }[] = [
	{ id: 'pdf', label: 'PDF' },
	{ id: 'doc', label: 'Docs' },
	{ id: 'sheet', label: 'Sheets' },
	{ id: 'slides', label: 'Slides' },
	{ id: 'image', label: 'Images' },
	{ id: 'media', label: 'Media' },
	{ id: 'archive', label: 'Archives' },
	{ id: 'other', label: 'Other' }
];

export const familyNames: Record<Family, string> = {
	folder: 'Folder',
	pdf: 'PDF document',
	doc: 'Document',
	sheet: 'Spreadsheet',
	slides: 'Presentation',
	image: 'Image',
	media: 'Audio or video',
	archive: 'Archive',
	other: 'File'
};

/** How the viewer shows a file. */
export type Preview = 'pdf' | 'image' | 'video' | 'audio' | 'text' | 'table' | 'thumb' | 'none';

const textExts = new Set(['txt', 'md', 'log', 'json', 'xml', 'yaml', 'yml', 'ini', 'conf', 'toml']);
const tableExts = new Set(['csv', 'tsv']);
// Formats browsers play natively; others fall back to the thumbnail.
const playable = new Set(['mp4', 'm4v', 'webm', 'mov', 'mp3', 'm4a', 'aac', 'ogg', 'opus', 'wav', 'flac']);

export function previewOf(e: Entry): Preview {
	const ext = extOf(e.name);
	if (ext === 'pdf') return 'pdf';
	if (tableExts.has(ext)) return 'table';
	if (textExts.has(ext)) return 'text';
	if (e.kind === 'image') return 'image';
	if (e.kind === 'video') return playable.has(ext) ? 'video' : e.thumb ? 'thumb' : 'none';
	if (e.kind === 'audio') return playable.has(ext) ? 'audio' : 'none';
	return e.thumb ? 'thumb' : 'none';
}

/** Page shape for type plates, so previews sit at one scale on one baseline. */
export function pageShape(f: Family): 'portrait' | 'landscape' | 'square' {
	if (f === 'slides' || f === 'sheet' || f === 'media') return 'landscape';
	if (f === 'pdf' || f === 'doc' || f === 'other') return 'portrait';
	return 'square';
}
