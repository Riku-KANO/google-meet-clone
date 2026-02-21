<script lang="ts">
	import Header from '$lib/components/Header.svelte';
	import Button from '$lib/components/Button.svelte';
	import Modal from '$lib/components/Modal.svelte';
	import Input from '$lib/components/Input.svelte';
	import { createMeeting } from '$lib/api';
	import { goto } from '$app/navigation';
	import { Video, CalendarDays, Copy, Check } from 'lucide-svelte';
	import * as m from '$lib/paraglide/messages';
	import { SvelteDate } from 'svelte/reactivity';
	import { addMinutes, addHours, startOfHour, format } from 'date-fns';

	let showingModal = $state(false);
	let title = $state('');
	let startsAt = $state('');
	let endsAt = $state('');
	let isLoading = $state(false);
	let error = $state('');

	import type { CreateMeetingResponse } from '$lib/api';

	let result: CreateMeetingResponse | null = $state(null);
	let copiedUrl = $state(false);
	let copiedToken = $state(false);

	let meetingCode = $state('');

	function handleJoinSubmit(e: Event) {
		e.preventDefault();
		if (meetingCode.trim()) {
			void goto(`/m/${meetingCode.trim()}`);
		}
	}

	function setDefaultTimes() {
		const now = new SvelteDate();
		const currentMinutes = now.getMinutes();
		const baseHour = startOfHour(now);

		let startObj;
		if (currentMinutes > 30) {
			startObj = addHours(baseHour, 1);
		} else {
			startObj = addMinutes(baseHour, 30);
		}

		startsAt = format(startObj, "yyyy-MM-dd'T'HH:mm");
		endsAt = format(addHours(startObj, 1), "yyyy-MM-dd'T'HH:mm");
	}

	function openModal() {
		setDefaultTimes();
		showingModal = true;
		result = null;
		error = '';
	}

	async function handleSubmit() {
		isLoading = true;
		error = '';
		try {
			const startIso = new Date(startsAt).toISOString();
			const endIso = new Date(endsAt).toISOString();

			const response = await createMeeting({
				title,
				startsAt: startIso,
				endsAt: endIso
			});

			const joinUrlPath = response.joinUrl.startsWith('/')
				? response.joinUrl
				: `/${response.joinUrl}`;
			const fullJoinUrl =
				typeof window !== 'undefined'
					? `${window.location.origin}${joinUrlPath}`
					: response.joinUrl;

			result = {
				...response,
				joinUrl: fullJoinUrl
			};
		} catch (e: unknown) {
			if (e instanceof Error) {
				error = e.message;
			} else {
				error = String(e);
			}
		} finally {
			isLoading = false;
		}
	}

	function copyToClipboard(text: string, type: 'url' | 'token') {
		navigator.clipboard.writeText(text);
		if (type === 'url') copiedUrl = true;
		if (type === 'token') copiedToken = true;

		setTimeout(() => {
			copiedUrl = false;
			copiedToken = false;
		}, 2000);
	}
</script>

<svelte:head>
	<title>{m.home_head_title()}</title>
</svelte:head>

<div class="flex min-h-screen flex-col bg-gray-50">
	<Header />

	<main class="flex flex-grow items-center justify-center p-6">
		<div class="w-full max-w-md space-y-8 text-center">
			<div class="space-y-4">
				<h1 class="text-4xl font-extrabold tracking-tight text-gray-900 sm:text-5xl">
					<span data-testid="home-hero-title">{m.home_hero_title()}</span>
				</h1>
				<p class="text-lg text-gray-600">
					{m.home_hero_subtitle()}
				</p>
			</div>

			<div class="flex flex-col items-center justify-center gap-4 pt-8 sm:flex-row">
				<Button
					size="lg"
					onClick={openModal}
					className="w-full sm:w-auto gap-2 text-lg"
					data-testid="new-meeting-button"
				>
					<Video class="h-5 w-5" />
					{m.home_new_meeting()}
				</Button>

				<form class="relative flex w-full items-center gap-2 sm:w-auto" onsubmit={handleJoinSubmit}>
					<div class="relative w-full sm:w-72">
						<label for="meeting-code" class="sr-only">
							{m.home_enter_code_placeholder()}
						</label>
						<div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
							<CalendarDays class="h-5 w-5 text-gray-400" />
						</div>
						<input
							id="meeting-code"
							type="text"
							bind:value={meetingCode}
							placeholder={m.home_enter_code_placeholder()}
							aria-label={m.home_enter_code_placeholder()}
							class="block h-12 w-full rounded-md border border-gray-300 bg-white pl-10 text-gray-700 shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
						/>
					</div>
					<Button
						type="submit"
						variant="ghost"
						disabled={!meetingCode.trim()}
						className="h-12 text-indigo-600 disabled:text-gray-400"
					>
						Join
					</Button>
				</form>
			</div>
		</div>
	</main>
</div>

<Modal
	title={result ? m.modal_meeting_ready_title() : m.modal_schedule_meeting_title()}
	show={showingModal}
	onClose={() => (showingModal = false)}
	closeLabel={m.cancel()}
>
	{#if result}
		<div class="space-y-6">
			<div
				class="flex items-start gap-4 rounded-lg bg-green-50 p-4 text-green-800"
				data-testid="meeting-ready"
			>
				<div class="flex-1">
					<p class="text-sm font-medium">{m.meeting_created_title()}</p>
					<p class="mt-1 text-sm">{m.meeting_created_share()}</p>
				</div>
			</div>

			<div class="space-y-4">
				<div>
					<label for="joinUrl" class="mb-1 block text-sm font-medium text-gray-700"
						>{m.meeting_link_label()}</label
					>
					<div class="flex gap-2">
						<input
							id="joinUrl"
							type="text"
							readonly
							value={result.joinUrl}
							class="flex-1 rounded-md border border-gray-300 bg-gray-50 px-3 py-2 text-sm text-gray-600"
						/>
						<Button
							variant="secondary"
							onClick={() => copyToClipboard(result!.joinUrl, 'url')}
							className="w-24 border-gray-300"
						>
							{#if copiedUrl}
								<Check class="mr-1 h-4 w-4 text-green-600" /> {m.copied()}
							{:else}
								<Copy class="mr-1 h-4 w-4 text-gray-600" /> {m.copy()}
							{/if}
						</Button>
					</div>
				</div>

				<div class="mt-4 border-t border-gray-200 pt-4">
					<label
						for="hostToken"
						class="mb-1 block flex items-center gap-2 text-sm font-medium text-red-700"
					>
						{m.host_token_label()}
						<span
							class="rounded-full bg-red-100 px-2 py-0.5 text-[10px] font-bold tracking-wider text-red-800 uppercase"
							>{m.host_token_secret_badge()}</span
						>
					</label>
					<p class="mb-3 text-xs text-gray-500">
						{m.host_token_warning()}
					</p>
					<div class="flex gap-2">
						<input
							id="hostToken"
							type="text"
							readonly
							value={result.hostToken}
							class="flex-1 rounded-md border border-red-300 bg-red-50 px-3 py-2 font-mono text-sm text-red-900 focus:outline-none"
						/>
						<Button
							variant="secondary"
							onClick={() => copyToClipboard(result!.hostToken, 'token')}
							className="w-24 text-red-700 border-red-300 hover:bg-red-50 focus:ring-red-500"
						>
							{#if copiedToken}
								<Check class="mr-1 h-4 w-4" /> {m.copied()}
							{:else}
								<Copy class="mr-1 h-4 w-4" /> {m.copy()}
							{/if}
						</Button>
					</div>
				</div>
			</div>

			<div class="flex justify-end pt-6">
				<Button onClick={() => (showingModal = false)}>{m.done()}</Button>
			</div>
		</div>
	{:else}
		<form
			onsubmit={(event) => {
				event.preventDefault();
				void handleSubmit();
			}}
			class="space-y-4"
		>
			{#if error}
				<div class="rounded-md border border-red-200 bg-red-50 p-3 text-sm text-red-600">
					{error}
				</div>
			{/if}

			<Input
				id="title"
				label={m.meeting_title_label()}
				placeholder={m.meeting_title_placeholder()}
				bind:value={title}
			/>

			<div class="grid grid-cols-2 gap-4">
				<Input
					id="startsAt"
					label={m.starts_at_label()}
					type="datetime-local"
					required
					bind:value={startsAt}
				/>
				<Input
					id="endsAt"
					label={m.ends_at_label()}
					type="datetime-local"
					required
					bind:value={endsAt}
				/>
			</div>

			<div class="mt-6 flex justify-end gap-3 border-t border-gray-100 pt-6">
				<Button variant="ghost" onClick={() => (showingModal = false)}>{m.cancel()}</Button>
				<Button type="submit" disabled={isLoading}>
					{isLoading ? m.creating() : m.create_meeting()}
				</Button>
			</div>
		</form>
	{/if}
</Modal>
