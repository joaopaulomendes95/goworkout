<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Dialog } from 'bits-ui';
	import { buttonVariants } from './ui/button';

	let {
		open = $bindable(false),
		title,
		confirmLabel = 'Delete',
		onconfirm,
		children
	}: {
		open?: boolean;
		title: string;
		confirmLabel?: string;
		onconfirm: () => void;
		children: Snippet;
	} = $props();
</script>

<Dialog.Root bind:open>
	<Dialog.Portal>
		<Dialog.Overlay class="fixed inset-0 z-50 bg-black/50 backdrop-blur-[2px]" />
		<Dialog.Content
			class="border-border bg-card text-card-foreground fixed top-1/2 left-1/2 z-50 w-[calc(100%-2rem)] max-w-sm -translate-x-1/2 -translate-y-1/2 rounded-xl border p-6 shadow-xl focus:outline-none"
		>
			<Dialog.Title class="text-lg font-semibold">{title}</Dialog.Title>
			<Dialog.Description class="text-muted-foreground mt-2 text-sm">
				{@render children()}
			</Dialog.Description>
			<div class="mt-6 flex justify-end gap-2">
				<Dialog.Close class={buttonVariants({ variant: 'outline' })}>Cancel</Dialog.Close>
				<button
					type="button"
					class={buttonVariants({ variant: 'destructive' })}
					onclick={() => {
						open = false;
						onconfirm();
					}}
				>
					{confirmLabel}
				</button>
			</div>
		</Dialog.Content>
	</Dialog.Portal>
</Dialog.Root>
