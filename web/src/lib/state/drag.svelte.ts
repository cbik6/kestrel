/** Reactive drag state. Import it from `dnd.ts`, which re-exports it. */

/** A drag of files from the operating system is over the window. */
export const fileDrag = $state({
	active: false,
	/** The folder under the pointer that would take the drop, or null. */
	overDir: null as string | null
});

/** Items being dragged inside Kestrel (they draw at 40% opacity). */
export const itemDrag = $state({ paths: [] as string[] });
