<script lang="ts">
	import type { PageData } from './$types';
	import { joinMeeting } from '$lib/api';
	import Button from '$lib/components/Button.svelte';
	import Header from '$lib/components/Header.svelte';
	import DeviceControl from '$lib/components/DeviceControl.svelte';
	import { Room, RoomEvent } from 'livekit-client';
	import { onMount, onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import * as m from '$lib/paraglide/messages';
	import { baseLocale, getLocale } from '$lib/paraglide/runtime';
	import { format } from 'date-fns';
	import { enUS, ja } from 'date-fns/locale';

	interface Props {
		data: PageData;
	}

	let { data }: Props = $props();

	const LIVEKIT_URL = 'ws://127.0.0.1:7880';

	// Pre-Join State
	let stream: MediaStream | null = $state(null);
	let videoElement: HTMLVideoElement | null = $state(null);
	let micEnabled = $state(true);
	let cameraEnabled = $state(true);

	let displayName = $state('');
	let hostToken = $state('');
	let showHostTokenInput = $state(false);

	// In-Room State
	let joined = $state(false);
	let livekitToken = $state('');
	let isConnecting = $state(false);
	let joinError = $state('');
	let room: Room | null = $state(null);
	let localVideoContainer: HTMLDivElement | null = $state(null);
	let remoteVideoContainer: HTMLDivElement | null = $state(null);
	let remoteAudioContainer: HTMLDivElement | null = $state(null);

	let locale = $state(baseLocale);

	let isJoinable = $derived(data.meeting && data.meeting.status === 'joinable');
	let isEnded = $derived(data.meeting && data.meeting.status === 'ended');
	let isScheduled = $derived(data.meeting && data.meeting.status === 'scheduled');
	let meetingTitle = $derived(data.meeting?.title || m.meeting_default_title());
	let pageTitle = $derived(m.meeting_page_title({ title: meetingTitle, appName: m.app_name() }));
	try {
		locale = getLocale();
	} catch {
		locale = baseLocale;
	}

	const dfnsLocale = $derived(locale === 'ja' ? ja : enUS);

	let scheduledDate = $derived(
		data.meeting?.startsAt
			? format(new Date(data.meeting.startsAt), 'PP p', { locale: dfnsLocale })
			: ''
	);

	onMount(async () => {
		if (data.error || isEnded) {
			// Redirect or wait depending on UX. If ended, we can show a special screen or redirect to /ended
			if (isEnded) void goto(`/m/${data.meetingId}/ended`);
			return;
		}

		if (isJoinable && !joined) {
			await initLocalMedia();
		}
	});

	onDestroy(() => {
		stopLocalMedia();
	});

	async function initLocalMedia() {
		try {
			stream = await navigator.mediaDevices.getUserMedia({
				video: cameraEnabled,
				audio: micEnabled
			});
			if (videoElement) {
				videoElement.srcObject = stream;
			}
		} catch (err) {
			// eslint-disable-next-line no-console
			console.error('Failed to get media devices', err);
			// Mute both if permission denied
			micEnabled = false;
			cameraEnabled = false;
		}
	}

	function stopLocalMedia() {
		if (stream) {
			stream.getTracks().forEach((track) => track.stop());
			stream = null;
		}
	}

	async function handleMicToggle(enabled: boolean) {
		micEnabled = enabled;
		if (joined) return; // handled by LiveKit SDK once joined

		if (stream) {
			const audioTracks = stream.getAudioTracks();
			if (audioTracks.length > 0) {
				audioTracks.forEach((t) => (t.enabled = micEnabled));
			} else if (micEnabled) {
				stopLocalMedia();
				await initLocalMedia();
			}
		} else if (micEnabled) {
			await initLocalMedia();
		}
	}

	async function handleCameraToggle(enabled: boolean) {
		cameraEnabled = enabled;
		if (joined) return;

		if (stream) {
			const videoTracks = stream.getVideoTracks();
			if (videoTracks.length > 0) {
				videoTracks.forEach((t) => (t.enabled = cameraEnabled));
			} else if (cameraEnabled) {
				stopLocalMedia();
				await initLocalMedia();
			}
		} else if (cameraEnabled) {
			await initLocalMedia();
		}
	}

	async function handleJoinRoom() {
		isConnecting = true;
		joinError = '';
		try {
			const res = await joinMeeting(data.meetingId, {
				displayName: displayName.trim(),
				hostToken: hostToken.trim() || undefined
			});

			livekitToken = res.livekitToken;
			stopLocalMedia(); // Release camera for LiveKit SDK

			// Connect to LiveKit Room explicitly
			room = new Room({
				adaptiveStream: true,
				dynacast: true
			});

			room.on(RoomEvent.TrackSubscribed, (track) => {
				if (track.kind === 'video') {
					if (remoteVideoContainer) {
						const el = track.attach();
						// eslint-disable-next-line svelte/no-dom-manipulating
						remoteVideoContainer.appendChild(el);
					}
				} else if (track.kind === 'audio') {
					if (remoteAudioContainer) {
						const el = track.attach();
						// eslint-disable-next-line svelte/no-dom-manipulating
						remoteAudioContainer.appendChild(el);
					}
				}
			});

			await room.connect(LIVEKIT_URL, livekitToken);
			await room.localParticipant.enableCameraAndMicrophone();

			// Attach local video track
			if (room.localParticipant.videoTrackPublications.size > 0) {
				room.localParticipant.videoTrackPublications.forEach((publication) => {
					if (publication.track && localVideoContainer) {
						const el = publication.track.attach();
						// eslint-disable-next-line svelte/no-dom-manipulating
						localVideoContainer.appendChild(el);
					}
				});
			}

			room.on(RoomEvent.LocalTrackPublished, (publication) => {
				if (publication.track?.kind === 'video' && localVideoContainer) {
					const el = publication.track.attach();
					// eslint-disable-next-line svelte/no-dom-manipulating
					localVideoContainer.appendChild(el);
				}
			});

			room.on(RoomEvent.Disconnected, () => {
				handleDisconnect();
			});

			joined = true;
		} catch (e: unknown) {
			if (e instanceof Error) {
				joinError = e.message;
			} else {
				joinError = String(e);
			}
		} finally {
			isConnecting = false;
		}
	}

	function handleDisconnect() {
		if (room) {
			room.disconnect();
			room = null;
		}
		joined = false;
		void goto(`/m/${data.meetingId}/ended`);
	}
</script>

<svelte:head>
	<title>{pageTitle}</title>
</svelte:head>

<div class="flex h-screen flex-col bg-[#202124] text-white">
	{#if !joined}
		<Header />
	{/if}

	<main class="relative flex flex-grow items-center justify-center p-4">
		{#if data.error}
			<div
				class="w-full max-w-md rounded-2xl border border-red-500 bg-[#3c4043] p-8 text-center"
				role="alert"
			>
				<h2 class="mb-4 text-2xl font-bold text-red-400">{m.error_title()}</h2>
				<p class="text-gray-300">{data.error}</p>
				<Button className="mt-6" onClick={() => void goto('/')}>{m.go_home()}</Button>
			</div>
		{:else if isEnded}
			<!-- Redirect happens in onMount, but just in case -->
			<div class="text-center">{m.redirecting()}</div>
		{:else if isScheduled}
			<div class="w-full max-w-md rounded-2xl bg-[#3c4043] p-8 text-center">
				<h2 class="mb-4 text-2xl font-bold">{m.meeting_not_started()}</h2>
				<p class="text-gray-300">{m.meeting_scheduled_for({ date: scheduledDate })}</p>
				<p class="mt-4 text-sm text-gray-400">{m.meeting_join_window()}</p>
				<Button className="mt-6" onClick={() => void goto('/')}>{m.go_home()}</Button>
			</div>
		{:else if !joined}
			<!-- Pre-Join Screen -->
			<div
				class="mx-auto grid h-full w-full max-w-6xl grid-cols-1 items-center gap-8 lg:grid-cols-[1fr,400px]"
			>
				<!-- Video Preview Area -->
				<div
					class="relative flex aspect-video max-h-[70vh] flex-col items-center justify-center overflow-hidden rounded-xl bg-[#3c4043] shadow-2xl"
				>
					<video
						bind:this={videoElement}
						class="h-full w-full scale-x-[-1] transform object-cover {cameraEnabled
							? ''
							: 'hidden'}"
						autoPlay
						playsInline
						muted
					></video>
					{#if !cameraEnabled}
						<div
							class="absolute flex h-32 w-32 items-center justify-center rounded-full bg-indigo-500 text-4xl font-semibold shadow-inner"
						>
							{displayName ? displayName.charAt(0).toUpperCase() : m.guest_initial()}
						</div>
					{/if}

					<div class="absolute bottom-6 left-1/2 -translate-x-1/2 transform">
						<DeviceControl
							bind:micEnabled
							bind:cameraEnabled
							onMicToggle={handleMicToggle}
							onCameraToggle={handleCameraToggle}
						/>
					</div>
				</div>

				<!-- Join Form Area -->
				<div
					class="flex flex-col items-center justify-center text-center lg:items-start lg:text-left"
				>
					<h1 class="mb-8 text-3xl font-normal" data-testid="meeting-title">
						{data.meeting?.title || m.ready_to_join()}
					</h1>

					<div class="w-full max-w-sm space-y-6">
						{#if joinError}
							<div
								class="rounded-lg border border-red-800 bg-red-900/50 p-3 text-sm text-red-200"
								role="alert"
								aria-live="polite"
							>
								{joinError}
							</div>
						{/if}

						<div class="space-y-4">
							<div class="relative">
								<label for="displayName" class="sr-only">
									{m.your_name_placeholder()}
								</label>
								<input
									type="text"
									id="displayName"
									bind:value={displayName}
									placeholder={m.your_name_placeholder()}
									aria-label={m.your_name_placeholder()}
									data-testid="display-name-input"
									class="w-full border-b-2 border-gray-500 bg-transparent px-1 py-2 text-lg placeholder-gray-500 transition-colors outline-none focus:border-indigo-400"
								/>
							</div>

							{#if showHostTokenInput}
								<div class="animate-in slide-in-from-top-2 relative">
									<label for="hostToken" class="sr-only">
										{m.host_token_label()}
									</label>
									<input
										type="text"
										id="hostToken"
										bind:value={hostToken}
										placeholder={m.host_token_placeholder()}
										aria-label={m.host_token_label()}
										class="w-full rounded-md border border-gray-600 bg-[#3c4043] px-3 py-2 font-mono text-sm text-red-200 placeholder-gray-500 transition-colors outline-none focus:border-indigo-400 focus:ring-1 focus:ring-indigo-400"
									/>
								</div>
							{:else}
								<button
									type="button"
									class="text-sm font-medium text-indigo-400 hover:text-indigo-300"
									onclick={() => (showHostTokenInput = true)}
								>
									{m.join_as_host()}
								</button>
							{/if}
						</div>

						<div class="flex items-center gap-4 pt-4">
							<Button
								size="lg"
								className="flex-1 rounded-full text-base font-semibold"
								onClick={handleJoinRoom}
								disabled={isConnecting}
								data-testid="ask-to-join-button"
							>
								{isConnecting ? m.joining() : m.ask_to_join()}
							</Button>
							<Button
								variant="ghost"
								size="lg"
								className="hidden lg:flex"
								onClick={() => {
									stopLocalMedia();
									void goto('/');
								}}
								type="button"
							>
								{m.cancel()}
							</Button>
						</div>
					</div>
				</div>
			</div>
		{:else}
			<div class="absolute inset-0 flex h-full w-full flex-col bg-black text-white">
				<div class="grid flex-grow grid-cols-2 gap-4 p-4">
					<div
						bind:this={localVideoContainer}
						class="flex h-full w-full flex-col items-center justify-center overflow-hidden rounded-xl border border-gray-600 bg-gray-800"
					>
						<!-- Local Video Attached Here -->
						{#if !cameraEnabled}
							<div
								class="flex h-32 w-32 items-center justify-center rounded-full bg-indigo-500 text-4xl font-semibold shadow-inner"
							>
								{displayName ? displayName.charAt(0).toUpperCase() : m.guest_initial()}
							</div>
						{/if}
						<div class="absolute bottom-4 rounded bg-black/50 px-2 py-1 text-sm text-white">
							You
						</div>
					</div>
					<div
						bind:this={remoteVideoContainer}
						class="flex h-full w-full flex-col items-center justify-center overflow-hidden rounded-xl border border-gray-600 bg-gray-800"
					>
						<!-- Remote Videos Attached Here -->
						<p class="absolute text-sm text-gray-500">{m.remote_participants()}</p>
					</div>
					<div bind:this={remoteAudioContainer} class="hidden"></div>
				</div>
				<div class="flex justify-center border-t border-gray-800 bg-gray-900 p-4">
					<Button
						variant="ghost"
						className="text-red-400 hover:text-red-300"
						onClick={handleDisconnect}>{m.leave_room()}</Button
					>
				</div>
			</div>
		{/if}
	</main>
</div>

<style>
	:global(.lk-room-container) {
		background-color: #202124 !important;
	}
</style>
