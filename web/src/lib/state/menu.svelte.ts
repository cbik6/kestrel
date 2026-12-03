import { lastInput } from './modality.ts';

export type MenuItem =
	| {
			kind: 'item';
			id: string;
			label: string;
			/** An `Icon` name. */
			icon?: string;
			shortcut?: string;
			danger?: boolean;
			/** The reason it can't be used. The item stays visible at 38% opacity. */
			disabled?: string;
			/** Set (true or false) to make this a `menuitemradio`. */
			checked?: boolean;
			run: () => void;
	  }
	| { kind: 'divider' }
	| { kind: 'header'; label: string; sublabel?: string };

export type MenuAt = { x: number; y: number } | { anchor: HTMLElement; align?: 'start' | 'end' };

export interface MenuOptions {
	/** Where focus goes when the menu closes. Defaults to the anchor, else whatever had focus. */
	returnFocus?: HTMLElement;
	/** Accessible name of the menu. */
	label?: string;
	/** Fixed width in px (the New menu is 240). Default: sized to its content, 220 to 320. */
	width?: number;
}

export interface OpenMenu {
	items: MenuItem[];
	at: MenuAt;
	returnFocus: HTMLElement | null;
	label: string;
	width: number | null;
	/** Opened with the keyboard: no transition, first item focused. */
	keyboard: boolean;
}

/**
 * The one menu (spec section 5): right click, kebabs, Shift+F10 and every
 * dropdown in the shell open it through here. `Menu.svelte`, mounted once,
 * draws it. Opening while one is open replaces it.
 */
class MenuState {
	/** What `Menu.svelte` renders. Null when closed. */
	current = $state.raw<OpenMenu | null>(null);

	open(items: MenuItem[], at: MenuAt, opts?: MenuOptions): void {
		if (!items.some((i) => i.kind === 'item')) return;
		const anchor = 'anchor' in at ? at.anchor : null;
		const active = document.activeElement instanceof HTMLElement ? document.activeElement : null;
		this.current = {
			items,
			at,
			returnFocus: opts?.returnFocus ?? anchor ?? active,
			label: opts?.label ?? 'Menu',
			width: opts?.width ?? null,
			keyboard: lastInput() === 'keyboard'
		};
	}

	close(): void {
		if (this.current) this.current = null;
	}

	get isOpen(): boolean {
		return this.current !== null;
	}

	/** The trigger the open menu hangs from, for `aria-expanded={menu.anchor === el}`. */
	get anchor(): HTMLElement | null {
		const at = this.current?.at;
		return at && 'anchor' in at ? at.anchor : null;
	}
}

export const menu = new MenuState();
