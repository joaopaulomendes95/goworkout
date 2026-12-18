<script lang="ts">
	import { resolve } from '$app/paths';
	import Field from '#lib/components/Field.svelte';
	import Notice from '#lib/components/Notice.svelte';
	import PasswordField from '#lib/components/PasswordField.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import { focusIssuesOnChange } from '#lib/issue-focus.svelte.ts';
	import { register } from '#lib/session.remote';

	const allIssues = $derived(register.fields.allIssues() ?? []);
	const formIssues = $derived(allIssues.filter((issue) => issue.path.length === 0));
	let formEl = $state<HTMLFormElement | null>(null);
	focusIssuesOnChange(
		() => formEl,
		() => allIssues
	);
</script>

<svelte:head>
	<title>Create account · TaskNest</title>
</svelte:head>

<div
	class="border-border bg-card text-card-foreground space-y-6 rounded-xl border p-6 shadow-sm sm:p-8"
>
	<div class="space-y-1 text-center">
		<h1 class="text-2xl font-semibold tracking-tight">Create your account</h1>
		<p class="text-muted-foreground text-sm">A calmer place for tasks and daily plans.</p>
	</div>

	{#each formIssues as issue, i (i)}
		<Notice kind="error">{issue.message}</Notice>
	{/each}

	<form bind:this={formEl} {...register} class="space-y-4">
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
			hint="At least 8 characters, up to 72 bytes."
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
				rows="2"
				aria-describedby="bio-hint"
				class="field-textarea"
				placeholder="A little about you"></textarea>
		</Field>

		<Button
			type="submit"
			class="w-full"
			disabled={register.pending > 0}
			aria-busy={register.pending > 0}
		>
			{register.pending > 0 ? 'Creating account…' : 'Create account'}
		</Button>
	</form>

	<p class="text-muted-foreground text-center text-sm">
		Already have an account?
		<a href={resolve('/login')} class="text-primary hover:text-primary/80 font-medium">Log in</a>
	</p>
</div>
