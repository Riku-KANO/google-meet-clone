export const API_BASE_URL = 'http://localhost:8080/api';

export interface CreateMeetingRequest {
	title: string;
	startsAt: string;
	endsAt: string;
}

export interface CreateMeetingResponse {
	meetingId: string;
	joinUrl: string;
	hostToken: string;
}

export interface GetMeetingResponse {
	meetingId: string;
	title: string;
	startsAt: string;
	endsAt: string;
	status: 'scheduled' | 'joinable' | 'ended';
}

export interface JoinMeetingRequest {
	displayName: string;
	hostToken?: string;
}

export interface JoinMeetingResponse {
	livekitToken: string;
	role: string;
	identity: string;
}

export async function createMeeting(req: CreateMeetingRequest): Promise<CreateMeetingResponse> {
	const res = await fetch(`${API_BASE_URL}/meetings`, {
		method: 'POST',
		headers: {
			'Content-Type': 'application/json'
		},
		body: JSON.stringify(req)
	});

	if (!res.ok) {
		const errorText = await res.text();
		throw new Error(`Failed to create meeting: ${res.status} ${errorText}`);
	}

	return res.json();
}

export async function getMeeting(meetingId: string): Promise<GetMeetingResponse> {
	const res = await fetch(`${API_BASE_URL}/meetings/${meetingId}`);

	if (!res.ok) {
		const errorText = await res.text();
		throw new Error(`Failed to get meeting: ${res.status} ${errorText}`);
	}

	return res.json();
}

export async function joinMeeting(
	meetingId: string,
	req: JoinMeetingRequest
): Promise<JoinMeetingResponse> {
	const res = await fetch(`${API_BASE_URL}/meetings/${meetingId}/join`, {
		method: 'POST',
		headers: {
			'Content-Type': 'application/json'
		},
		body: JSON.stringify(req)
	});

	if (!res.ok) {
		const errorText = await res.text();
		throw new Error(`Failed to join meeting: ${res.status} ${errorText}`);
	}

	return res.json();
}
