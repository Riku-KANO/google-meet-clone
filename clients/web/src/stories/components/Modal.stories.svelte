<script module>
	import { defineMeta } from '@storybook/addon-svelte-csf';
	import Modal from '../../lib/components/Modal.svelte';
	import { fn } from 'storybook/test';

	const { Story } = defineMeta({
		title: 'Components/Modal',
		component: Modal,
		tags: ['autodocs'],
		args: {
			onClose: fn()
		}
	});
</script>

<Story name="Default" args={{ show: true, title: 'Example Modal' }}>
	<p class="text-gray-600">This is the content inside the modal dialogue.</p>
</Story>

<Story name="With Custom Action" args={{ show: true, title: 'Attention Required' }}>
	<div class="space-y-4">
		<p class="text-gray-600">Please review the details below before proceeding.</p>
		<p class="text-sm font-medium">Warning: This action cannot be undone.</p>
	</div>
</Story>
