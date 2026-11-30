<script lang="ts">
	import Field from './Field.svelte';

	let {
		id,
		label,
		hint,
		fieldProps
	}: {
		id: string;
		label: string;
		hint?: string;
		/** Props from a remote form field's `.as('password')`. */
		fieldProps: Record<string, unknown>;
	} = $props();

	let visible = $state(false);
</script>

<Field {label} for={id} {hint}>
	<div class="relative">
		<input
			{...fieldProps}
			{id}
			type={visible ? 'text' : 'password'}
			aria-describedby={hint ? `${id}-hint` : undefined}
			class="field-input pr-16"
			placeholder="••••••••"
		/>
		<button
			type="button"
			aria-pressed={visible}
			aria-label={visible ? 'Hide password' : 'Show password'}
			onclick={() => (visible = !visible)}
			class="absolute inset-y-0 right-0 inline-flex items-center px-3 text-xs font-medium text-blue-400 hover:text-blue-300"
		>
			{visible ? 'Hide' : 'Show'}
		</button>
	</div>
</Field>
