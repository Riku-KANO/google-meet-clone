<script module>
	import { defineMeta } from '@storybook/addon-svelte-csf';
	import Button from '../../lib/components/Button.svelte';
	import { fn } from 'storybook/test';

	const { Story } = defineMeta({
		title: 'Components/Button',
		component: Button,
		tags: ['autodocs'],
		args: {
			onClick: fn()
		}
	});
</script>

<Story name="Primary" args={{ variant: 'primary' }}>Primary Button</Story>

<Story name="Secondary" args={{ variant: 'secondary' }}>Secondary Button</Story>

<Story name="Danger" args={{ variant: 'danger' }}>Danger Button</Story>

<Story name="Ghost" args={{ variant: 'ghost' }}>Ghost Button</Story>

<Story name="Small" args={{ size: 'sm' }}>Small Button</Story>

<Story name="Medium" args={{ size: 'md' }}>Medium Button</Story>

<Story name="Large" args={{ size: 'lg' }}>Large Button</Story>

<Story name="Disabled" args={{ disabled: true }}>Disabled Button</Story>
