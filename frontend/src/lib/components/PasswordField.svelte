<script lang="ts">
	import Field from './Field.svelte';

	let {
		id,
		label,
		hint,
		error,
		fieldProps
	}: {
		id: string;
		label: string;
		hint?: string | undefined;
		error?: string | undefined;
		/** Props from a remote form field's `.as('password')`. */
		fieldProps: Record<string, unknown>;
	} = $props();

	let visible = $state(false);
</script>

<Field {label} for={id} {hint} {error}>
	<div class="relative">
		<input
			{...fieldProps}
			{id}
			type={visible ? 'text' : 'password'}
			maxlength="72"
			aria-describedby={[hint ? `${id}-hint` : null, error ? `${id}-error` : null]
				.filter(Boolean)
				.join(' ') || undefined}
			class="field-input pr-16"
			placeholder="••••••••"
		/>
		<button
			type="button"
			aria-pressed={visible}
			aria-label={visible ? 'Hide password' : 'Show password'}
			onclick={() => (visible = !visible)}
			class="text-primary hover:text-primary/80 absolute inset-y-0 right-0 inline-flex items-center px-3 text-xs font-medium"
		>
			{visible ? 'Hide' : 'Show'}
		</button>
	</div>
</Field>
