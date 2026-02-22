<script lang="ts">
	import { page } from '$app/state';
	import * as m from '$lib/paraglide/messages';
	import { TriangleAlert, WifiOff, ShieldAlert, SearchX } from 'lucide-svelte';
	import Button from '$lib/components/Button.svelte';

	interface Props {
		status?: number;
		errorContext?: any;
	}
	let { status: propStatus, errorContext: propError }: Props = $props();

	// The $page.status determines the HTTP error code
	let status = $derived(propStatus ?? page.status);
	// The $page.error holds the message/context of the error
	let errorContext = $derived(propError ?? page.error);

	// Determine which state to show based on the status code
	let isNotFound = $derived(status === 404);
	let isForbidden = $derived(status === 403);
	let isNetwork = $derived(
		errorContext?.message?.toLowerCase().includes('network') ||
			errorContext?.message?.toLowerCase().includes('fetch')
	);

	let title = $derived.by(() => {
		if (isNotFound) return m.error_404_title();
		if (isForbidden) return m.error_403_title();
		if (isNetwork) return m.error_network_title();
		return m.error_500_title();
	});

	let description = $derived.by(() => {
		if (isNotFound) return m.error_404_desc();
		if (isForbidden) return m.error_403_desc();
		if (isNetwork) return m.error_network_desc();
		return m.error_500_desc();
	});
</script>

<svelte:head>
	<title>{title} - {m.app_name()}</title>
</svelte:head>

<div
	class="flex min-h-[calc(100vh-4rem)] items-center justify-center bg-gray-50 px-4 py-12 sm:px-6 lg:px-8"
>
	<div
		class="w-full max-w-md space-y-8 rounded-2xl bg-white p-8 text-center shadow-xl ring-1 ring-gray-900/5 sm:p-10"
	>
		<div class="mx-auto flex h-24 w-24 items-center justify-center rounded-full bg-indigo-50">
			{#if isNotFound}
				<SearchX class="h-12 w-12 text-indigo-600" aria-hidden="true" />
			{:else if isForbidden}
				<ShieldAlert class="h-12 w-12 text-rose-600" aria-hidden="true" />
			{:else if isNetwork}
				<WifiOff class="h-12 w-12 text-orange-600" aria-hidden="true" />
			{:else}
				<TriangleAlert class="h-12 w-12 text-rose-600" aria-hidden="true" />
			{/if}
		</div>

		<div class="mt-6 text-center">
			<h1 class="text-3xl font-bold tracking-tight text-gray-900 sm:text-4xl">{status}</h1>
			<p class="mt-2 text-xl font-semibold text-gray-800">{title}</p>
			<p class="mt-4 text-base text-gray-500">
				{description}
				{#if !isNotFound && !isForbidden && !isNetwork && errorContext?.message}
					<br />
					<span class="mt-2 block font-mono text-xs text-gray-400">{errorContext.message}</span>
				{/if}
			</p>
		</div>

		<div class="mt-10 flex justify-center">
			<Button variant="primary" onclick={() => (window.location.href = '/')}>
				{m.return_home()}
			</Button>
		</div>
	</div>
</div>
