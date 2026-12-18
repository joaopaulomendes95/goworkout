<script lang="ts">
	import type { PageProps } from './$types';
	import Field from '#lib/components/Field.svelte';
	import Notice from '#lib/components/Notice.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Card from '#lib/components/Card.svelte';
	import { focusIssuesOnChange } from '#lib/issue-focus.svelte.ts';
	import { updateProfile } from '#lib/account.remote';

	let { data }: PageProps = $props();
	const allIssues = $derived(updateProfile.fields.allIssues() ?? []);
	const formIssues = $derived(allIssues.filter((issue) => issue.path.length === 0));
	let formEl = $state<HTMLFormElement | null>(null);
	focusIssuesOnChange(
		() => formEl,
		() => allIssues
	);

	// Seed the form fields from the load so saving works without JavaScript.
	// svelte-ignore state_referenced_locally
	updateProfile.fields.username.set(data.profile.username);
	// svelte-ignore state_referenced_locally
	updateProfile.fields.email.set(data.profile.email);
	// svelte-ignore state_referenced_locally
	updateProfile.fields.bio.set(data.profile.bio ?? '');
</script>

<svelte:head>
	<title>Profile · TaskNest</title>
</svelte:head>

<div class="mx-auto max-w-xl space-y-6">
	<div>
		<h1 class="text-2xl font-semibold tracking-tight">Profile</h1>
		<p class="text-muted-foreground mt-1 text-sm">Manage the account details shown in TaskNest.</p>
	</div>

	<Card class="p-5 sm:p-6">
		<form bind:this={formEl} {...updateProfile} class="space-y-4">
			{#each formIssues as issue, i (i)}
				<Notice kind="error">{issue.message}</Notice>
			{/each}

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
					placeholder="A little about you"></textarea>
			</Field>

			<Button
				type="submit"
				disabled={updateProfile.pending > 0}
				aria-busy={updateProfile.pending > 0}
			>
				{updateProfile.pending > 0 ? 'Saving…' : 'Save changes'}
			</Button>
		</form>
	</Card>
</div>
