<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
</script>

<svelte:head>
	<title>{page.status} · GoWorkout</title>
</svelte:head>

<div class="mx-auto max-w-md space-y-4 py-16 text-center">
	<h1 class="text-3xl font-bold">{page.status}</h1>
	<p class="text-gray-300">{page.error?.message ?? 'Something went wrong.'}</p>
	<a href={resolve('/')} class="inline-block text-blue-400 hover:text-blue-300">Go back</a>
</div>
