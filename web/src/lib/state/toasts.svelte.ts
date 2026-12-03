import { announce } from './announce.ts';

export interface ToastAction {
	label: string;
	run: () => void;
}

export interface Toast {
	/** Changes with every `show`, so a replacing toast can be told from the old one. */
	id: number;
	message: string;
	kind: 'info' | 'error';
	action?: ToastAction;
}

/**
 * One toast at a time; a new one replaces the current one immediately
 * (spec 10.4). `Toaster.svelte` draws it and owns the timers. `show` also
 * announces the text, so the toast element itself is not a live region.
 */
class Toasts {
	current = $state.raw<Toast | null>(null);
	#seq = 0;

	show(t: { message: string; kind?: 'info' | 'error'; action?: ToastAction }): void {
		const kind = t.kind ?? 'info';
		this.current = { id: ++this.#seq, message: t.message, kind, action: t.action };
		const undo = t.action?.label === 'Undo' ? ', Undo available, press Control Z' : '';
		announce(t.message + undo, kind === 'error' ? 'assertive' : 'polite');
	}

	dismiss(): void {
		this.current = null;
	}

	/** Run the current toast's action (its button, or Ctrl/Cmd+Z for Undo) and dismiss it. */
	runAction(): boolean {
		const action = this.current?.action;
		if (!action) return false;
		this.current = null;
		action.run();
		return true;
	}
}

export const toasts = new Toasts();
