<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import Field from '#lib/components/Field.svelte';
	import Notice from '#lib/components/Notice.svelte';
	import PasswordField from '#lib/components/PasswordField.svelte';
	import { login } from '#lib/session.remote';

	const justRegistered = $derived(page.url.searchParams.get('registered') === 'true');
	const formIssues = $derived(
		(login.fields.allIssues() ?? []).filter((issue) => issue.path.length === 0)
	);
</script>

<svelte:head>
	<title>Log in · GoWorkout</title>
</svelte:head>

<div class="mx-auto mt-10 w-full max-w-md space-y-6 rounded-lg bg-gray-800 p-8 shadow-xl">
	<div class="text-center">
		<h1 class="text-3xl font-bold tracking-tight">Log in</h1>
		<p class="mt-2 text-sm text-gray-400">Access your GoWorkout account</p>
	</div>

	{#if justRegistered}
		<Notice kind="success">
			<strong class="font-bold">Registration successful!</strong>
			<span class="block sm:inline"> Please log in.</span>
		</Notice>
	{/if}

	{#each formIssues as issue, i (i)}
		<Notice kind="error">
			<strong class="font-bold">Login Failed:</strong>
			<span class="block sm:inline"> {issue.message}</span>
		</Notice>
	{/each}

	<form {...login} class="space-y-6">
		<input
			{...login.fields.redirectTo.as('hidden', page.url.searchParams.get('redirectTo') ?? '')}
		/>

		<Field label="Username" for="username" error={login.fields.username.issues()?.[0]?.message}>
			<input
				{...login.fields.username.as('text')}
				id="username"
				required
				autocomplete="username"
				autocapitalize="none"
				autocorrect="off"
				spellcheck="false"
				class="field-input"
				placeholder="Your username"
			/>
		</Field>

		<PasswordField
			id="password"
			label="Password"
			hint="At least 8 characters."
			error={login.fields.password.issues()?.[0]?.message}
			fieldProps={login.fields.password.as('password')}
		/>

		<button
			type="submit"
			disabled={login.pending > 0}
			aria-busy={login.pending > 0}
			class="flex w-full justify-center rounded-md border border-transparent bg-blue-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-blue-700 focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 focus:ring-offset-gray-800 disabled:opacity-60"
		>
			{login.pending > 0 ? 'Logging in…' : 'Log in'}
		</button>
	</form>

	<p class="mt-4 text-center text-sm text-gray-400">
		Don't have an account?
		<a href={resolve('/register')} class="font-medium text-blue-400 hover:text-blue-300">
			Register here
		</a>
	</p>
</div>
