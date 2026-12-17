<script lang="ts">
	import { tick } from 'svelte';
	import { resolve } from '$app/paths';
	import Field from '#lib/components/Field.svelte';
	import Notice from '#lib/components/Notice.svelte';
	import PasswordField from '#lib/components/PasswordField.svelte';
	import { focusFirstInvalid } from '#lib/validation';
	import { register } from '#lib/session.remote';

	const allIssues = $derived(register.fields.allIssues() ?? []);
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
</script>

<svelte:head>
	<title>Create account · GoWorkout</title>
</svelte:head>

<div class="mx-auto mt-10 w-full max-w-md space-y-8 rounded-lg bg-gray-800 p-8 shadow-xl">
	<div class="text-center">
		<h1 class="text-3xl font-bold tracking-tight">Create Account</h1>
		<p class="mt-2 text-sm text-gray-400">Join GoWorkout today!</p>
	</div>

	{#each formIssues as issue, i (i)}
		<Notice kind="error">
			<strong class="font-bold">Registration Failed:</strong>
			<span class="block sm:inline"> {issue.message}</span>
		</Notice>
	{/each}

	<form bind:this={formEl} {...register} class="space-y-6">
		<Field
			label="Username"
			for="username"
			hint="3 to 20 characters."
			error={register.fields.username.issues()?.[0]?.message}
		>
			<input
				{...register.fields.username.as('text')}
				id="username"
				required
				minlength="3"
				maxlength="20"
				autocomplete="username"
				autocapitalize="none"
				autocorrect="off"
				spellcheck="false"
				aria-describedby="username-hint"
				class="field-input"
				placeholder="Choose a username"
			/>
		</Field>

		<Field label="Email" for="email" error={register.fields.email.issues()?.[0]?.message}>
			<input
				{...register.fields.email.as('email')}
				id="email"
				required
				autocomplete="email"
				autocapitalize="none"
				autocorrect="off"
				spellcheck="false"
				class="field-input"
				placeholder="you@example.com"
			/>
		</Field>

		<PasswordField
			id="password"
			label="Password"
			hint="At least 8 characters."
			error={register.fields.password.issues()?.[0]?.message}
			fieldProps={register.fields.password.as('password')}
		/>

		<Field
			label="Bio"
			for="bio"
			hint="Optional."
			error={register.fields.bio.issues()?.[0]?.message}
		>
			<textarea
				{...register.fields.bio.as('text')}
				id="bio"
				rows="3"
				aria-describedby="bio-hint"
				class="field-textarea"
				placeholder="Tell us a bit about yourself"></textarea>
		</Field>

		<button
			type="submit"
			disabled={register.pending > 0}
			aria-busy={register.pending > 0}
			class="flex w-full justify-center rounded-md border border-transparent bg-blue-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-blue-700 focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 focus:ring-offset-gray-800 disabled:opacity-60"
		>
			{register.pending > 0 ? 'Creating account…' : 'Create Account'}
		</button>
	</form>

	<p class="mt-6 text-center text-sm text-gray-400">
		Already have an account?
		<a href={resolve('/login')} class="font-medium text-blue-400 hover:text-blue-300">
			Log in here
		</a>
	</p>
</div>
