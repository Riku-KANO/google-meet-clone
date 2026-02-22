import type { Action } from 'svelte/action';

/**
 * A Svelte action that traps keyboard focus within the specified container element.
 * Useful for accessibility in modals or dialogs to ensure the user cannot tab outside of the active component.
 * Upon destruction, the focus is returned to the element that was active before the trap was initialized.
 *
 * @example
 * ```svelte
 * <div role="dialog" use:focusTrap>
 *   <input type="text" />
 *   <button>Submit</button>
 * </div>
 * ```
 */
export const focusTrap: Action<HTMLElement> = (node) => {
	const previousActive = document.activeElement as HTMLElement | null;

	function getFocusableElements(container: HTMLElement) {
		const selector = 'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])';
		return Array.from(container.querySelectorAll<HTMLElement>(selector)).filter(
			(el) => !el.hasAttribute('disabled')
		);
	}

	function handleKeydown(event: KeyboardEvent) {
		if (event.key !== 'Tab') return;

		const focusables = getFocusableElements(node);
		if (focusables.length === 0) {
			event.preventDefault();
			node.focus();
			return;
		}

		const first = focusables[0];
		const last = focusables[focusables.length - 1];
		const active = document.activeElement;

		if (event.shiftKey) {
			if (active === first || active === node) {
				event.preventDefault();
				last.focus();
			}
		} else if (active === last) {
			event.preventDefault();
			first.focus();
		}
	}

	queueMicrotask(() => {
		const focusables = getFocusableElements(node);
		(focusables[0] ?? node).focus();
	});

	node.addEventListener('keydown', handleKeydown);

	return {
		destroy() {
			node.removeEventListener('keydown', handleKeydown);
			previousActive?.focus();
		}
	};
};
