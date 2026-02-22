import type { Action } from 'svelte/action';

/**
 * A Svelte action that prevents the default scrolling behavior of the body.
 * Useful for when a Modal or Sidebar is opened and background scrolling should be disabled.
 *
 * @example
 * ```svelte
 * <div use:scrollLock>
 *   <!-- Modal content -->
 * </div>
 * ```
 */
export const scrollLock: Action<HTMLElement> = (node) => {
	const originalOverflow = document.body.style.overflow;
	document.body.style.overflow = 'hidden';

	return {
		destroy() {
			document.body.style.overflow = originalOverflow;
		}
	};
};
