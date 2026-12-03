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

/** A file's short type label: "PDF", "XLSX", "JPG". */
export function markOf(e: Entry): string {
	const ext = extOf(e.name);
	if (!ext || ext.length > 4) return 'FILE';
	return ext === 'jpeg' ? 'JPG' : ext.toUpperCase();
}

/** The type filters, in the order the chips are drawn. */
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

/** The glyph `TypeIcon` draws: families, with media split into video and audio. */
export type TypeGlyph = 'folder' | 'pdf' | 'doc' | 'sheet' | 'slides' | 'image' | 'video' | 'audio' | 'archive' | 'other';

export function glyphOf(e: Entry): TypeGlyph {
	const family = familyOf(e);
	if (family === 'media') return e.kind === 'audio' ? 'audio' : 'video';
	return family;
}

/** OS litter that folder uploads skip. */
export const junkNames = new Set(['.DS_Store', 'Thumbs.db', 'desktop.ini']);

/** A half-written upload: never shown as a file. */
export const isUploadTemp = (name: string) => /^\..+\.kestrel-upload$/.test(name);

/** The `Icon` each glyph draws and the `--t-*` colour it takes. */
export const glyphIcons: Record<TypeGlyph, { icon: string; tone: string }> = {
	folder: { icon: 'folder', tone: 'folder' },
	pdf: { icon: 'pdf', tone: 'pdf' },
	doc: { icon: 'document', tone: 'doc' },
	sheet: { icon: 'sheet', tone: 'sheet' },
	slides: { icon: 'slides', tone: 'slides' },
	image: { icon: 'image', tone: 'image' },
	video: { icon: 'video', tone: 'media' },
	audio: { icon: 'audio', tone: 'media' },
	archive: { icon: 'archive', tone: 'archive' },
	other: { icon: 'other', tone: 'other' }
};
