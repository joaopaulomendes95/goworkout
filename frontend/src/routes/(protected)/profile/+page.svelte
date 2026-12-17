<script lang="ts">
	import { tick } from 'svelte';
	import type { PageProps } from './$types';
	import Field from '#lib/components/Field.svelte';
	import Notice from '#lib/components/Notice.svelte';
	import { focusFirstInvalid } from '#lib/validation';
	import { updateProfile } from '#lib/account.remote';

	let { data }: PageProps = $props();
	const allIssues = $derived(updateProfile.fields.allIssues() ?? []);
	const formIssues = $derived(allIssues.filter((issue) => issue.path.length === 0));
	let formEl = $state<HTMLFormElement | null>(null);
	let lastFieldIssues = '';

	$effect(() => {
		const key = allIssues
			.filter((issue) => issue.path.length > 0)
			.map((issue) => `${issue.path.join('.')}:${issue.message}`)
			.join('|');
		if (!key) {
			lastFieldIssues = '';
			return;
		}
		if (key === lastFieldIssues || !formEl) return;
		lastFieldIssues = key;
		tick().then(() => focusFirstInvalid(formEl));
	});

	// Seed the form fields from the load. This runs during SSR as well as on the client, so the
	// rendered inputs carry the values and a browser without JavaScript submits them. Reading
	// the load's value once at init is the point, hence the ignore.
	// svelte-ignore state_referenced_locally
	updateProfile.fields.username.set(data.profile.username);
	// svelte-ignore state_referenced_locally
	updateProfile.fields.email.set(data.profile.email);
	// svelte-ignore state_referenced_locally
	updateProfile.fields.bio.set(data.profile.bio ?? '');
</script>

<svelte:head>
	<title>Profile · GoWorkout</title>
</svelte:head>

<div class="mx-auto max-w-md space-y-4">
	<h1 class="text-2xl font-semibold">Profile</h1>

	{#each formIssues as issue, i (i)}
		<Notice kind="error">
			{issue.path.length > 0 ? `${issue.path.join('.')}: ` : ''}{issue.message}
		</Notice>
	{/each}

	<form bind:this={formEl} {...updateProfile} class="space-y-4 rounded-md bg-gray-800 p-4 shadow">
		<Field
			label="Username"
			for="username"
			error={updateProfile.fields.username.issues()?.[0]?.message}
		>
			<input
				{...updateProfile.fields.username.as('text')}
				id="username"
				required
				minlength="3"
				maxlength="20"
				autocomplete="username"
				autocapitalize="none"
				autocorrect="off"
				spellcheck="false"
				class="field-input"
			/>
		</Field>

		<Field label="Email" for="email" error={updateProfile.fields.email.issues()?.[0]?.message}>
			<input
				{...updateProfile.fields.email.as('email')}
				id="email"
				required
				autocomplete="email"
				autocapitalize="none"
				autocorrect="off"
				spellcheck="false"
				class="field-input"
			/>
		</Field>

		<Field label="Bio" for="bio" error={updateProfile.fields.bio.issues()?.[0]?.message}>
			<textarea
				{...updateProfile.fields.bio.as('text')}
				value={updateProfile.fields.bio.value() ?? ''}
				id="bio"
				rows="3"
				class="field-textarea"
				placeholder="Tell us a bit about yourself"></textarea>
		</Field>

		<button
			type="submit"
			disabled={updateProfile.pending > 0}
			aria-busy={updateProfile.pending > 0}
			class="rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-60"
		>
			{updateProfile.pending > 0 ? 'Saving…' : 'Save changes'}
		</button>
	</form>
</div>
