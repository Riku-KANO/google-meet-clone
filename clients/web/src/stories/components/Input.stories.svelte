<script module>
	import { defineMeta } from '@storybook/addon-svelte-csf';
	import Input from '../../lib/components/Input.svelte';

	const { Story } = defineMeta({
		title: 'Components/Input',
		component: Input,
		tags: ['autodocs']
	});
</script>

<Story name="Default" args={{ placeholder: 'Enter some text...' }} />

<Story name="With Label" args={{ label: 'Email Address', placeholder: 'name@example.com' }} />

<Story name="Required" args={{ label: 'Target', required: true }} />

<Story name="Disabled" args={{ value: 'Read-only content', disabled: true }} />
