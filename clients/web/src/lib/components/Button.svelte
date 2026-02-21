<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		type?: 'button' | 'submit' | 'reset';
		variant?: 'primary' | 'secondary' | 'danger' | 'ghost';
		size?: 'sm' | 'md' | 'lg';
		disabled?: boolean;
		className?: string;
		onClick?: () => void;
		children?: Snippet;
		[key: string]: any;
	}

	const {
		type = 'button',
		variant = 'primary',
		size = 'md',
		disabled = false,
		className = '',
		onClick,
		children,
		...rest
	}: Props = $props();

	const baseClasses =
		'inline-flex items-center justify-center rounded-md font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 disabled:pointer-events-none disabled:opacity-50';

	let variantClasses = $derived(
		{
			primary: 'bg-indigo-600 text-white hover:bg-indigo-700 shadow-sm',
			secondary: 'bg-white text-gray-900 border border-gray-300 hover:bg-gray-50 shadow-sm',
			danger: 'bg-red-600 text-white hover:bg-red-700 shadow-sm',
			ghost: 'hover:bg-gray-100 hover:text-gray-900 text-gray-600'
		}[variant]
	);

	let sizeClasses = $derived(
		{
			sm: 'h-8 px-3 text-xs',
			md: 'h-10 px-4 py-2 text-sm',
			lg: 'h-12 px-8 text-base'
		}[size]
	);
</script>

<button
	{type}
	class="{baseClasses} {variantClasses} {sizeClasses} {className}"
	{disabled}
	onclick={onClick}
	{...rest}
>
	{@render children?.()}
</button>
