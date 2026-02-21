<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		show?: boolean;
		title?: string;
		onClose: () => void;
		closeLabel?: string;
		children?: Snippet;
	}

	let { show = false, title = '', onClose, closeLabel = 'Close', children }: Props = $props();
	let dialog = $state<HTMLDivElement | null>(null);
	const titleId = `modal-title-${Math.random().toString(36).slice(2, 10)}`;

	function handleBackdropClick(e: MouseEvent) {
		if (e.target === e.currentTarget) {
			onClose();
		}
	}

	function handleWindowKeydown(e: KeyboardEvent) {
		if (show && e.key === 'Escape') {
			onClose();
		}
	}

	function getFocusableElements(container: HTMLElement) {
		const selector = 'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])';
		return Array.from(container.querySelectorAll<HTMLElement>(selector)).filter(
			(el) => !el.hasAttribute('disabled')
		);
	}

	function handleDialogKeydown(event: KeyboardEvent) {
		if (event.key !== 'Tab' || !dialog) return;

		const focusables = getFocusableElements(dialog);
		if (focusables.length === 0) {
			event.preventDefault();
			dialog.focus();
			return;
		}

		const first = focusables[0];
		const last = focusables[focusables.length - 1];
		const active = document.activeElement;

		if (event.shiftKey) {
			if (active === first || active === dialog) {
				event.preventDefault();
				last.focus();
			}
		} else if (active === last) {
			event.preventDefault();
			first.focus();
		}
	}

	$effect(() => {
		if (!show || typeof document === 'undefined') return;
		const previousActive = document.activeElement as HTMLElement | null;
		const originalOverflow = document.body.style.overflow;
		document.body.style.overflow = 'hidden';

		queueMicrotask(() => {
			if (!dialog) return;
			const focusables = getFocusableElements(dialog);
			(focusables[0] ?? dialog).focus();
		});

		return () => {
			document.body.style.overflow = originalOverflow;
			previousActive?.focus();
		};
	});
</script>

<svelte:window onkeydown={handleWindowKeydown} />

{#if show}
	<div
		class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm transition-opacity"
		onclick={handleBackdropClick}
		role="presentation"
	>
		<div
			bind:this={dialog}
			class="relative w-full max-w-lg scale-100 rounded-xl bg-white p-6 opacity-100 shadow-2xl transition-all"
			role="dialog"
			aria-modal="true"
			aria-labelledby={titleId}
			tabindex="-1"
			onkeydown={handleDialogKeydown}
		>
			<div class="mb-4 flex items-center justify-between">
				<h2 id={titleId} class="text-xl font-semibold text-gray-900" data-testid="modal-title">
					{title}
				</h2>
				<button
					type="button"
					class="rounded-full p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-600"
					onclick={onClose}
					aria-label={closeLabel}
				>
					<svg
						xmlns="http://www.w3.org/2000/svg"
						width="24"
						height="24"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						stroke-linecap="round"
						stroke-linejoin="round"
						class="h-5 w-5"
					>
						<line x1="18" y1="6" x2="6" y2="18"></line>
						<line x1="6" y1="6" x2="18" y2="18"></line>
					</svg>
				</button>
			</div>

			<div class="mt-2">
				{@render children?.()}
			</div>
		</div>
	</div>
{/if}
