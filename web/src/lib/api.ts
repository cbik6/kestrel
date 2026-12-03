import type { AuthStatus, Entry, SearchMode, Stats, User } from './types';

export class ApiError extends Error {
	constructor(
		public status: number,
		message: string
	) {
		super(message);
	}
}

async function request<T>(method: string, url: string, body?: unknown): Promise<T> {
	const init: RequestInit = { method, credentials: 'same-origin' };
	if (body instanceof FormData) {
		init.body = body;
	} else if (body !== undefined) {
		init.body = JSON.stringify(body);
		init.headers = { 'Content-Type': 'application/json' };
	}
	const res = await fetch(url, init);
	if (!res.ok) {
		let message = res.statusText;
		try {
			message = (await res.json()).error ?? message;
		} catch {
			// not JSON; keep the status text
		}
		throw new ApiError(res.status, message);
	}
	if (res.status === 204 || res.status === 202) return undefined as T;
	return (await res.json()) as T;
}

const qs = (params: Record<string, string>) => new URLSearchParams(params).toString();

export const api = {
	status: () => request<AuthStatus>('GET', '/api/auth/status'),
	setup: (username: string, password: string) =>
		request<User>('POST', '/api/auth/setup', { username, password }),
	login: (username: string, password: string) =>
		request<User>('POST', '/api/auth/login', { username, password }),
	logout: () => request<void>('POST', '/api/auth/logout'),

	list: (path: string) => request<{ path: string; entries: Entry[] }>('GET', `/api/files?${qs({ path })}`),
	search: (q: string, mode: SearchMode) =>
		request<{ entries: Entry[] }>('GET', `/api/search?${qs({ q, mode })}`),
	stats: () => request<Stats>('GET', '/api/stats'),
	rescan: () => request<void>('POST', '/api/index/rescan'),

	mkdir: (path: string) => request<Entry>('POST', '/api/files/mkdir', { path }),
	rename: (from: string, to: string) => request<Entry>('POST', '/api/files/rename', { from, to }),
	remove: (path: string) => request<void>('DELETE', `/api/files?${qs({ path })}`),
	upload: (dir: string, files: File[]) => {
		const form = new FormData();
		for (const f of files) form.append('file', f, f.name);
		return request<{ files: Entry[] }>('POST', `/api/files/upload?${qs({ dir })}`, form);
	}
};

export function rawUrl(e: Entry, download = false): string {
	return `/api/files/raw?${qs(download ? { path: e.path, download: '1' } : { path: e.path })}`;
}

/** Thumbnail URL. The modification time makes the URL change when the file does. */
export function thumbUrl(e: Entry, size: 'sm' | 'lg' = 'sm'): string {
	return `/api/files/thumb?${qs({ path: e.path, size, v: String(Date.parse(e.modTime)) })}`;
}

export function errorMessage(e: unknown): string {
	return e instanceof Error ? e.message : String(e);
}
