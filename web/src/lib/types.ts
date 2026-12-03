export type Kind = 'folder' | 'image' | 'video' | 'audio' | 'document' | 'archive' | 'other';

export interface Entry {
	name: string;
	path: string;
	isDir: boolean;
	size: number;
	modTime: string;
	kind: Kind;
	mime?: string;
	/** The server may be able to make a thumbnail (images, video, PDF, Office previews). */
	thumb?: boolean;
	/** Smart (photo) search only: how well the entry matches, 0 to 1. */
	score?: number;
}

export interface User {
	id: number;
	username: string;
	isAdmin: boolean;
}

export interface AuthStatus {
	setupRequired: boolean;
	user: User | null;
	readOnly: boolean;
	mlEnabled: boolean;
}

export type MlState = 'off' | 'loading' | 'down' | 'ok';

export interface Stats {
	files: number;
	folders: number;
	embedded: number;
	pendingThumbs: number;
	/** 0 unless `mlState === 'ok'`. */
	pendingEmbeds: number;
	scanning: boolean;
	mlAvailable: boolean;
	/** Sum of the indexed file sizes. */
	bytes: number;
	/** Size of the disk the library is on; 0 when unknown. */
	diskTotal: number;
	/** Free space on that disk; 0 when unknown. */
	diskFree: number;
	mlState: MlState;
}

export type SearchMode = 'name' | 'smart';

export interface SearchResult {
	entries: Entry[];
	/** The server stopped at its cap; there are more matches than these. */
	truncated: boolean;
}

export type SortKey = 'name' | 'modified' | 'size' | 'relevance';

export interface Sort {
	key: SortKey;
	desc: boolean;
}

export type ViewMode = 'grid' | 'list';

export type Theme = 'system' | 'light' | 'dark';
