import type { AuthStatus, Entry, SearchMode, SearchResult, Stats, User } from './types.ts';

export class ApiError extends Error {
	constructor(
		public status: number,
		message: string
	) {
		super(message);
		this.name = 'ApiError';
	}
}

/**
 * The text to show for a failed response. `statusText` is empty over HTTP/2,
 * so there is always a fallback: a specific line for 413 and 507, else
 * "HTTP <status>".
 */
export function statusMessage(status: number, fromBody?: string | null): string {
	// Kestrel's own message says more (the 413 one names the limit); the fixed
	// lines cover a proxy answering with HTML or nothing.
	if (fromBody) return fromBody;
	if (status === 413) return 'File is too large for the server or proxy';
	if (status === 507) return 'Not enough free space on the server';
	if (status === 0) return 'Couldn’t connect to the server';
	return `HTTP ${status}`;
}

/** `{error}` from a JSON error body, or null when the body is something else. */
function bodyError(text: string, fileName?: string): string | null {
	try {
		const parsed: unknown = JSON.parse(text);
		if (parsed && typeof parsed === 'object' && 'error' in parsed) {
			const message = (parsed as { error: unknown }).error;
			// The server writes "not found", "permission denied": sentence-case them for display.
			// An upload error about one file reads "<name>: <message>"; the row already shows the name.
			if (typeof message === 'string' && fileName && message.startsWith(fileName + ': ')) {
				const rest = message.slice(fileName.length + 2);
				return rest.charAt(0).toUpperCase() + rest.slice(1);
			}
			if (typeof message === 'string' && message) return message.charAt(0).toUpperCase() + message.slice(1);
		}
	} catch {
		// not JSON (a proxy's HTML error page, for example)
	}
	return null;
}

async function request<T>(method: string, url: string, body?: unknown): Promise<T> {
	const init: RequestInit = { method, credentials: 'same-origin' };
	if (body instanceof FormData) {
		init.body = body;
	} else if (body !== undefined) {
		init.body = JSON.stringify(body);
		init.headers = { 'Content-Type': 'application/json' };
	}
	let res: Response;
	try {
		res = await fetch(url, init);
	} catch {
		throw new ApiError(0, statusMessage(0));
	}
	if (!res.ok) {
		const text = await res.text().catch(() => '');
		throw new ApiError(res.status, statusMessage(res.status, bodyError(text)));
	}
	if (res.status === 204 || res.status === 202) return undefined as T;
	return (await res.json()) as T;
}

const qs = (params: Record<string, string>) => new URLSearchParams(params).toString();

const baseName = (name: string) => name.slice(Math.max(name.lastIndexOf('/'), name.lastIndexOf('\\')) + 1);

export interface UploadOptions {
	/** Upload under this name instead of `file.name` ("Keep both"). */
	name?: string;
	overwrite?: boolean;
	onProgress?: (sent: number, total: number) => void;
	signal?: AbortSignal;
}

/**
 * Upload one file with progress (fetch has none for uploads).
 * Resolves the created entry. Rejects with an ApiError: status 409 when the
 * name is taken (the server reports that in `conflicts` with a 200), status 0
 * for a network failure. Rejects with an AbortError DOMException when
 * `opts.signal` aborts.
 */
function uploadFile(dir: string, file: File, opts: UploadOptions = {}): Promise<Entry> {
	const name = opts.name ?? file.name;
	return new Promise<Entry>((resolve, reject) => {
		const aborted = () => new DOMException('Upload cancelled', 'AbortError');
		if (opts.signal?.aborted) {
			reject(aborted());
			return;
		}

		const form = new FormData();
		form.append('file', file, name);
		const params: Record<string, string> = { dir };
		if (opts.overwrite) params.overwrite = '1';

		const xhr = new XMLHttpRequest();
		xhr.open('POST', `/api/files/upload?${qs(params)}`);
		xhr.withCredentials = true;

		const onAbort = () => xhr.abort();
		opts.signal?.addEventListener('abort', onAbort, { once: true });
		const done = () => opts.signal?.removeEventListener('abort', onAbort);

		xhr.upload.onprogress = (e) => {
			if (e.lengthComputable) opts.onProgress?.(e.loaded, e.total);
		};
		xhr.onabort = () => {
			done();
			reject(aborted());
		};
		xhr.onerror = xhr.ontimeout = () => {
			done();
			reject(new ApiError(0, statusMessage(0)));
		};
		xhr.onload = () => {
			done();
			const text = typeof xhr.responseText === 'string' ? xhr.responseText : '';
			if (xhr.status < 200 || xhr.status >= 300) {
				reject(new ApiError(xhr.status, statusMessage(xhr.status, bodyError(text, baseName(name)))));
				return;
			}
			let res: { files?: Entry[]; conflicts?: string[] } = {};
			try {
				res = JSON.parse(text);
			} catch {
				// handled below: no entry came back
			}
			// The server flattens names to their base name before comparing.
			const sent = baseName(name);
			if (res.conflicts?.some((c) => c === sent || c === name)) {
				reject(new ApiError(409, 'A file with this name already exists'));
				return;
			}
			const entry = res.files?.find((f) => f.name === sent) ?? res.files?.[0];
			if (!entry) {
				reject(new ApiError(xhr.status, 'The server didn’t confirm the upload'));
				return;
			}
			opts.onProgress?.(file.size, file.size);
			resolve(entry);
		};
		xhr.send(form);
	});
}

const rename = (from: string, to: string) => request<Entry>('POST', '/api/files/rename', { from, to });

export const api = {
	status: () => request<AuthStatus>('GET', '/api/auth/status'),
	setup: (username: string, password: string) =>
		request<User>('POST', '/api/auth/setup', { username, password }),
	login: (username: string, password: string) =>
		request<User>('POST', '/api/auth/login', { username, password }),
	logout: () => request<void>('POST', '/api/auth/logout'),

	list: (path: string) => request<{ path: string; entries: Entry[] }>('GET', `/api/files?${qs({ path })}`),
	/** Smart mode: entries carry `score` and arrive in relevance order. */
	search: (q: string, mode: SearchMode) => request<SearchResult>('GET', `/api/search?${qs({ q, mode })}`),
	/** Files only, newest modified first. */
	recent: (limit = 50) => request<{ entries: Entry[] }>('GET', `/api/recent?${qs({ limit: String(limit) })}`),
	stats: () => request<Stats>('GET', '/api/stats'),
	rescan: () => request<void>('POST', '/api/index/rescan'),

	mkdir: (path: string) => request<Entry>('POST', '/api/files/mkdir', { path }),
	rename,
	/** Move is a rename whose destination is in another folder. */
	move: rename,
	remove: (path: string) => request<void>('DELETE', `/api/files?${qs({ path })}`),
	uploadFile,
	/** Kept for compatibility; the UI uploads one file per request with `uploadFile`. */
	upload: (dir: string, files: File[]) => {
		const form = new FormData();
		for (const f of files) form.append('file', f, f.name);
		return request<{ files: Entry[]; conflicts?: string[] }>('POST', `/api/files/upload?${qs({ dir })}`, form);
	}
};

export function rawUrl(e: Entry, download = false): string {
	return `/api/files/raw?${qs(download ? { path: e.path, download: '1' } : { path: e.path })}`;
}

/** Thumbnail URL. The modification time makes the URL change when the file does. */
export function thumbUrl(e: Entry, size: 'sm' | 'lg' = 'sm'): string {
	return `/api/files/thumb?${qs({ path: e.path, size, v: String(Date.parse(e.modTime)) })}`;
}

/** Never empty: an ApiError without text falls back to "HTTP <status>". */
export function errorMessage(e: unknown): string {
	if (e instanceof ApiError) return e.message || statusMessage(e.status);
	if (e instanceof Error) return e.message || 'Something went wrong';
	return String(e) || 'Something went wrong';
}

export function isUnauthorized(e: unknown): boolean {
	return e instanceof ApiError && e.status === 401;
}
