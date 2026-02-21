<script lang="ts">
	// Lucide icons would normally be used here, but we'll use SVGs for exactness if not installed properly.
	import { Video } from 'lucide-svelte';
	import * as m from '$lib/paraglide/messages';
	import { baseLocale, getLocale } from '$lib/paraglide/runtime';
	import { onDestroy } from 'svelte';

	import { format } from 'date-fns';
	import { enUS, ja } from 'date-fns/locale';

	let locale = baseLocale;
	let now = $state(new Date());

	try {
		locale = getLocale();
	} catch {
		locale = baseLocale;
	}

	const dfnsLocale = $derived(locale === 'ja' ? ja : enUS);

	const timer = setInterval(() => {
		now = new Date();
	}, 60_000);

	onDestroy(() => {
		clearInterval(timer);
	});

	let formattedTime = $derived(format(now, 'EEE, MMM d HH:mm', { locale: dfnsLocale }));
</script>

<header class="sticky top-0 z-40 border-b border-gray-200 bg-white shadow-sm">
	<div class="mx-auto flex h-16 max-w-7xl items-center justify-between px-4 sm:px-6 lg:px-8">
		<a
			href="/"
			class="flex items-center gap-2 rounded-lg transition-opacity hover:opacity-80 focus-visible:ring-2 focus-visible:ring-indigo-500 focus-visible:outline-none"
		>
			<div class="flex h-8 w-8 items-center justify-center rounded-lg bg-indigo-600 text-white">
				<Video class="h-5 w-5" />
			</div>
			<span class="text-xl font-bold tracking-tight text-gray-900">{m.app_name()}</span>
		</a>

		<div class="flex items-center gap-4">
			<span class="text-sm font-medium text-gray-500">{formattedTime}</span>
			<div
				class="flex h-8 w-8 items-center justify-center overflow-hidden rounded-full bg-indigo-100"
			>
				<span class="text-sm font-semibold text-indigo-700">{m.guest_initial()}</span>
			</div>
		</div>
	</div>
</header>
