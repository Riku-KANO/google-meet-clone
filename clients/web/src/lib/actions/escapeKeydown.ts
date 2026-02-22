import type { Action } from 'svelte/action';

/**
 * A Svelte action that triggers a callback when the Escape key is pressed globally.
 *
 * @param node - The HTML element the action is applied to (usually the container component).
 * @param callback - The function to execute when the Escape key is pressed.
 *
 * @example
 * ```svelte
 * <div use:escapeKeydown={closeModal}>
 *   <!-- Modal content -->
 * </div>
 * ```
 */
export const escapeKeydown: Action<HTMLElement, () => void> = (node, callback) => {
	function handleKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			callback();
		}
	}

	window.addEventListener('keydown', handleKeydown);

	return {
		update(newCallback) {
			callback = newCallback;
		},
		destroy() {
			window.removeEventListener('keydown', handleKeydown);
		}
	};
};
