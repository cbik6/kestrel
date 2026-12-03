/**
 * Tracks how the person last drove the UI, and mirrors it on
 * <html data-modality="keyboard" | "pointer"> so CSS can drop transitions
 * for keyboard-driven actions (spec section 11). Touch counts as "pointer"
 * for CSS; `lastInput()` still tells them apart.
 */
export type InputKind = 'keyboard' | 'pointer' | 'touch';

let last: InputKind = 'pointer';

export function lastInput(): InputKind {
	return last;
}

const modifierKeys = new Set(['Shift', 'Control', 'Alt', 'Meta', 'AltGraph', 'CapsLock', 'OS']);

function set(kind: InputKind) {
	last = kind;
	const attr = kind === 'keyboard' ? 'keyboard' : 'pointer';
	const root = document.documentElement;
	if (root.dataset.modality !== attr) root.dataset.modality = attr;
}

/** Start listening. Called once from the root layout; returns a stop function. */
export function startModality(): () => void {
	const onKey = (e: KeyboardEvent) => {
		if (!modifierKeys.has(e.key)) set('keyboard');
	};
	const onPointer = (e: PointerEvent) => set(e.pointerType === 'touch' ? 'touch' : 'pointer');
	set(last);
	window.addEventListener('keydown', onKey, true);
	window.addEventListener('pointerdown', onPointer, true);
	return () => {
		window.removeEventListener('keydown', onKey, true);
		window.removeEventListener('pointerdown', onPointer, true);
	};
}
