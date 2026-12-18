<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import Field from '#lib/components/Field.svelte';
	import Notice from '#lib/components/Notice.svelte';
	import PasswordField from '#lib/components/PasswordField.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import { login } from '#lib/session.remote';

	const justRegistered = $derived(page.url.searchParams.get('registered') === 'true');
	const formIssues = $derived(
		(login.fields.allIssues() ?? []).filter((issue) => issue.path.length === 0)
	);
</script>

<svelte:head>
	<title>Log in · TaskNest</title>
</svelte:head>

<div
	class="border-border bg-card text-card-foreground space-y-6 rounded-xl border p-6 shadow-sm sm:p-8"
>
	<div class="space-y-1 text-center">
		<h1 class="text-2xl font-semibold tracking-tight">Welcome back</h1>
		<p class="text-muted-foreground text-sm">Sign in to keep your day on track.</p>
	</div>

	{#if justRegistered}
		<Notice kind="success">Account created. Log in to get started.</Notice>
	{/if}

	{#each formIssues as issue, i (i)}
		<Notice kind="error">{issue.message}</Notice>
	{/each}

	<form {...login} class="space-y-4">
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

		<Button type="submit" class="w-full" disabled={login.pending > 0} aria-busy={login.pending > 0}>
			{login.pending > 0 ? 'Logging in…' : 'Log in'}
		</Button>
	</form>

	<p class="text-muted-foreground text-center text-sm">
		Don't have an account?
		<a href={resolve('/register')} class="text-primary hover:text-primary/80 font-medium">
			Create one
		</a>
	</p>
</div>
