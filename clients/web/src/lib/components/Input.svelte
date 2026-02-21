<script lang="ts">
	interface Props {
		id?: string;
		label?: string;
		type?: string;
		placeholder?: string;
		value?: string;
		disabled?: boolean;
		required?: boolean;
		className?: string;
	}

	let {
		id = '',
		label = '',
		type = 'text',
		placeholder = '',
		value = $bindable(''),
		disabled = false,
		required = false,
		className = ''
	}: Props = $props();

	const uniqueId = $derived(id || `input-${Math.random().toString(36).substring(2, 9)}`);
</script>

<div class="flex flex-col gap-1.5 {className}">
	{#if label}
		<label for={uniqueId} class="text-sm font-medium text-gray-700">
			{label}
			{#if required}
				<span class="text-red-500">*</span>
			{/if}
		</label>
	{/if}
	<input
		id={uniqueId}
		{type}
		aria-label={label || placeholder || 'input'}
		{placeholder}
		bind:value
		{disabled}
		{required}
		class="flex h-10 w-full rounded-md border border-gray-300 bg-white px-3 py-2 text-sm placeholder:text-gray-400 focus:border-indigo-500 focus:ring-2 focus:ring-indigo-500/20 focus:outline-none disabled:cursor-not-allowed disabled:bg-gray-50 disabled:opacity-50"
	/>
</div>
