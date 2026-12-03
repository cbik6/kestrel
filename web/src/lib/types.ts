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

export interface Stats {
	files: number;
	folders: number;
	embedded: number;
	pendingThumbs: number;
	pendingEmbeds: number;
	scanning: boolean;
	mlAvailable: boolean;
}

export type SearchMode = 'name' | 'smart';
