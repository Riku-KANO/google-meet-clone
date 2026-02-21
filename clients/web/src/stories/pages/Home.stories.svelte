<script module>
	import { defineMeta } from '@storybook/addon-svelte-csf';
	import Page from '../../routes/+page.svelte';

	const { Story } = defineMeta({
		title: 'Pages/Home',
		component: Page,
		tags: ['autodocs'],
		parameters: {
			layout: 'fullscreen'
		}
	});
</script>

<Story name="Default" />
