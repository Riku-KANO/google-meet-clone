<script module>
	import { defineMeta } from '@storybook/addon-svelte-csf';
	import Page from '../../routes/m/[meetingId]/+page.svelte';

	const { Story } = defineMeta({
		title: 'Pages/Meeting',
		component: Page,
		tags: ['autodocs'],
		parameters: {
			layout: 'fullscreen'
		}
	});

	const mockDataScheduled = {
		meetingId: 'test-room',
		meeting: {
			id: 'test-room',
			title: 'Design Sync',
			status: 'scheduled',
			startsAt: new Date(Date.now() + 86400000).toISOString(),
			endsAt: new Date(Date.now() + 90000000).toISOString()
		}
	};

	const mockDataJoinable = {
		meetingId: 'test-room',
		meeting: {
			id: 'test-room',
			title: 'Weekly Standup',
			status: 'joinable',
			startsAt: new Date(Date.now() - 3600000).toISOString(),
			endsAt: new Date(Date.now() + 3600000).toISOString()
		}
	};

	const mockDataError = {
		meetingId: 'test-room',
		error: 'Meeting not found or you do not have permission.'
	};
</script>

<Story name="Scheduled" args={{ data: mockDataScheduled }} />
<Story name="Joinable (Pre-Join)" args={{ data: mockDataJoinable }} />
<Story name="Error" args={{ data: mockDataError }} />
