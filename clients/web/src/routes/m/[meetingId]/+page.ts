import { getMeeting } from '$lib/api';
import type { PageLoad } from './$types';

export const ssr = false;

export const load: PageLoad = async ({ params }) => {
	try {
		const meeting = await getMeeting(params.meetingId);
		return {
			meeting,
			meetingId: params.meetingId
		};
	} catch (e: unknown) {
		// eslint-disable-next-line no-console
		console.error('Failed to load meeting:', e);
		return {
			error: e instanceof Error ? e.message : 'Failed to load meeting details',
			meetingId: params.meetingId
		};
	}
};
