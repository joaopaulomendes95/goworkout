<script lang="ts">
	import '../app.css';
	import { onNavigate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import SiteMenu from '#lib/components/SiteMenu.svelte';
	import { browser } from '$app/env';
	import { startValidation } from '#lib/validation';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();

	// Native validation state (aria-invalid, announcements) handled once for the whole app.
	$effect(() => {
		if (!browser) return;
		return startValidation();
	});

	// Cross-fade between pages when the browser supports view transitions and the user has
	// not asked for reduced motion.
	onNavigate((navigation) => {
		if (!document.startViewTransition) return;
		if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;

		return new Promise((resolve) => {
			document.startViewTransition(async () => {
				resolve();
				await navigation.complete;
			});
		});
	});
</script>

<a
	href="#main"
	class="sr-only rounded bg-blue-600 px-4 py-2 text-white focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:z-50"
>
	Skip to content
</a>

<div class="min-h-dvh bg-gray-900 text-white">
	<header class="bg-gray-800 shadow-md">
		<div class="container mx-auto flex flex-wrap items-center justify-between gap-x-4 px-4 py-2">
			<a
				href={resolve('/')}
				class="inline-flex min-h-12 items-center text-xl font-bold text-blue-400 hover:text-blue-300"
			>
				Go Workout
			</a>
			<SiteMenu authenticated={data.authenticated} />
		</div>
	</header>

	<main id="main" class="container mx-auto p-4">
		{@render children()}
	</main>

	<footer class="mt-8 border-t border-gray-700 py-4 text-center text-xs text-gray-600">
		GoWorkout App © {new Date().getFullYear()}
	</footer>
</div>
