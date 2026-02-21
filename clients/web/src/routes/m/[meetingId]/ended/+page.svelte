<script lang="ts">
	import Header from '$lib/components/Header.svelte';
	import Button from '$lib/components/Button.svelte';
	import { goto } from '$app/navigation';
	import * as m from '$lib/paraglide/messages';
</script>

<svelte:head>
	<title>{m.meeting_left_title()} - {m.app_name()}</title>
</svelte:head>

<div class="flex min-h-screen flex-col bg-gray-50">
	<Header />

	<main class="flex flex-grow items-center justify-center p-6">
		<div
			class="w-full max-w-md space-y-6 rounded-2xl border border-gray-100 bg-white p-8 text-center shadow-sm"
		>
			<h1 class="text-3xl font-normal text-gray-900">{m.meeting_left_title()}</h1>

			<p class="text-gray-600">{m.meeting_left_description()}</p>

			<div class="flex justify-center gap-4 pt-6">
				<Button variant="secondary" onClick={() => window.history.back()}>
					{m.rejoin()}
				</Button>
				<Button onClick={() => void goto('/')}>{m.return_home()}</Button>
			</div>
		</div>
	</main>
</div>
