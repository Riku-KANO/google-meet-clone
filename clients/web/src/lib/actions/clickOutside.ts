import type { Action } from 'svelte/action';

/**
 * A Svelte action that fires a callback when clicking outside of the element it's applied to.
 *
 * @param node - The HTML element the action is applied to.
 * @param callback - The function to execute when a click outside the element occurs.
 *
 * @example
 * ```svelte
 * <div use:clickOutside={() => console.log('Clicked outside!')}>
 *   <!-- Menu content -->
 * </div>
 * ```
 */
export const clickOutside: Action<HTMLElement, () => void> = (node, callback) => {
	function handleClick(event: MouseEvent) {
		if (node && !node.contains(event.target as Node) && !event.defaultPrevented) {
			callback();
		}
	}

	setTimeout(() => {
		document.addEventListener('click', handleClick, true);
	}, 0);

	return {
		update(newCallback) {
			callback = newCallback;
		},
		destroy() {
			document.removeEventListener('click', handleClick, true);
		}
	};
};
