<script module>
	import { defineMeta } from '@storybook/addon-svelte-csf';
	import Page from '../../routes/m/[meetingId]/ended/+page.svelte';

	const { Story } = defineMeta({
		title: 'Pages/MeetingEnded',
		component: Page,
		tags: ['autodocs'],
		parameters: {
			layout: 'fullscreen'
		}
	});
</script>

<Story name="Default" />
