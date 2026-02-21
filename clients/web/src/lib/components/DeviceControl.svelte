<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import { Mic, MicOff, Video, VideoOff, Settings } from 'lucide-svelte';
	import * as m from '$lib/paraglide/messages';

	let {
		micEnabled = $bindable(true),
		cameraEnabled = $bindable(true)
	}: {
		micEnabled?: boolean;
		cameraEnabled?: boolean;
	} = $props();

	const dispatch = createEventDispatcher();

	function toggleMic() {
		micEnabled = !micEnabled;
		dispatch('micToggle', micEnabled);
	}

	function toggleCamera() {
		cameraEnabled = !cameraEnabled;
		dispatch('cameraToggle', cameraEnabled);
	}
</script>

<div class="flex items-center justify-center gap-4 py-4">
	<button
		type="button"
		class="flex h-12 w-12 items-center justify-center rounded-full border border-gray-300 transition-colors {micEnabled
			? 'bg-white text-gray-700 hover:bg-gray-100'
			: 'border-red-500 bg-red-500 text-white hover:bg-red-600'}"
		onclick={toggleMic}
		aria-label={micEnabled ? m.mute_microphone() : m.unmute_microphone()}
	>
		{#if micEnabled}
			<Mic class="h-5 w-5" />
		{:else}
			<MicOff class="h-5 w-5" />
		{/if}
	</button>

	<button
		type="button"
		class="flex h-12 w-12 items-center justify-center rounded-full border border-gray-300 transition-colors {cameraEnabled
			? 'bg-white text-gray-700 hover:bg-gray-100'
			: 'border-red-500 bg-red-500 text-white hover:bg-red-600'}"
		onclick={toggleCamera}
		aria-label={cameraEnabled ? m.turn_off_camera() : m.turn_on_camera()}
	>
		{#if cameraEnabled}
			<Video class="h-5 w-5" />
		{:else}
			<VideoOff class="h-5 w-5" />
		{/if}
	</button>

	<button
		type="button"
		class="flex h-12 w-12 items-center justify-center rounded-full border border-gray-300 bg-white text-gray-700 transition-colors hover:bg-gray-100"
		aria-label={m.device_settings()}
	>
		<Settings class="h-5 w-5" />
	</button>
</div>
