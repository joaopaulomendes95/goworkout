<script lang="ts">
	import type { Snippet } from 'svelte';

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

	// The native <dialog> provides the modal semantics: inert page, focus containment, top
	// layer, ::backdrop, Esc and the back gesture, and focus returned to the invoker.
	let dialog = $state<HTMLDialogElement | null>(null);

	$effect(() => {
		if (!dialog) return;
		if (open && !dialog.open) dialog.showModal();
		else if (!open && dialog.open) dialog.close();
	});

	// <form method="dialog"> sets returnValue to the clicked button's value. Esc and light
	// dismiss leave it empty, and browsers differ on clearing it, so always reset it.
	function onClose() {
		open = false;
		const choice = dialog?.returnValue;
		if (dialog) dialog.returnValue = '';
		if (choice === 'confirm') onconfirm();
	}
</script>

<!-- closedby="any": Esc, the back gesture, or a click on the backdrop close it (a dismiss
     cancels, which is the safe direction for a destructive action). -->
<dialog
	bind:this={dialog}
	onclose={onClose}
	closedby="any"
	aria-labelledby="confirm-title"
	class="m-auto w-full max-w-sm rounded-lg bg-gray-800 p-6 text-white shadow-xl backdrop:bg-black/60"
>
	<h1 id="confirm-title" class="text-lg font-semibold">{title}</h1>
	<div class="mt-2 text-sm text-gray-300">
		{@render children()}
	</div>

	<form method="dialog" class="mt-6 flex justify-end gap-2">
		<!-- Focus lands on the safe action, not on the destructive one. The dialog guide asks for
		     this explicitly; the linter only sees autofocus on a page, not inside a modal. -->
		<!-- svelte-ignore a11y_autofocus -->
		<button
			value="cancel"
			autofocus
			class="min-h-12 rounded border border-gray-600 px-4 text-sm text-gray-200 hover:bg-gray-700"
		>
			Cancel
		</button>
		<button
			value="confirm"
			class="min-h-12 rounded bg-red-600 px-4 text-sm font-medium text-white hover:bg-red-500"
		>
			{confirmLabel}
		</button>
	</form>
</dialog>

<style>
	/* Scroll gestures inside the dialog or over the backdrop must not chain to the page behind. */
	dialog:modal {
		overscroll-behavior: contain;
	}

	dialog::backdrop {
		overflow: hidden;
		overscroll-behavior: contain;
	}
</style>
