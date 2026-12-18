<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';

	let { authenticated }: { authenticated: boolean } = $props();

	let row = $state<HTMLDivElement | null>(null);
	let menu = $state<HTMLUListElement | null>(null);
	let wide = $state(false);
	const supportsPopover =
		typeof CSS !== 'undefined' &&
		typeof CSS.supports === 'function' &&
		CSS.supports('selector(:popover-open)');

	// One navigation tree at every size. Collapsed, the list is a native popover opened by the
	// button (that is also what works without JavaScript). Once the inline row fits, the
	// popover attribute is removed and the same list lays out inside the header.
	function measure() {
		if (!row || !menu) return;

		const wasOpen = supportsPopover && menu.matches(':popover-open');
		menu.removeAttribute('popover');

		const fits = row.scrollWidth <= row.clientWidth;
		wide = fits;

		if (!fits && supportsPopover) {
			menu.setAttribute('popover', 'auto');
			if (wasOpen) menu.showPopover();
		}
	}

	$effect(() => {
		if (!row) return;
		measure();

		const observer = new ResizeObserver(measure);
		observer.observe(row);
		return () => observer.disconnect();
	});

	const link = 'inline-flex min-h-12 items-center rounded px-3 hover:text-blue-300';
	const current =
		'font-semibold text-white underline decoration-blue-400 decoration-2 underline-offset-8';
</script>

<div bind:this={row} class="flex items-center gap-2">
	<nav class="flex items-center gap-2" aria-label="Primary">
		<button
			type="button"
			popovertarget="site-menu"
			popovertargetaction="toggle"
			aria-controls="site-menu"
			class="menu-button inline-flex min-h-12 items-center rounded px-3 text-sm hover:text-blue-300 {wide
				? 'hidden'
				: ''}"
		>
			Menu
		</button>

		<ul bind:this={menu} id="site-menu" popover="auto" class="site-menu">
			{#if authenticated}
				<li>
					<a
						href={resolve('/(protected)/workouts')}
						class="{link} {page.url.pathname.startsWith('/workouts') ? current : ''}"
						aria-current={page.url.pathname.startsWith('/workouts') ? 'page' : undefined}
					>
						Workouts
					</a>
				</li>
				<li>
					<a
						href={resolve('/(protected)/profile')}
						class="{link} {page.url.pathname.startsWith('/profile') ? current : ''}"
						aria-current={page.url.pathname.startsWith('/profile') ? 'page' : undefined}
					>
						Profile
					</a>
				</li>
				<li>
					<form method="POST" action="/logout" class="inline-flex">
						<button
							type="submit"
							class="inline-flex min-h-12 items-center rounded px-3 text-sm hover:text-red-400"
						>
							Logout
						</button>
					</form>
				</li>
			{:else}
				<li>
					<a
						href={resolve('/login')}
						class="{link} {page.url.pathname === '/login' ? current : ''}"
						aria-current={page.url.pathname === '/login' ? 'page' : undefined}
					>
						Login
					</a>
				</li>
				<li>
					<a
						href={resolve('/register')}
						class="{link} {page.url.pathname === '/register' ? current : ''}"
						aria-current={page.url.pathname === '/register' ? 'page' : undefined}
					>
						Register
					</a>
				</li>
			{/if}
		</ul>
	</nav>
</div>

<style>
	.site-menu {
		font-size: 0.875rem;
	}

	/* Collapsed: anchored under the header, scrollable, never wider than the viewport. */
	.site-menu[popover] {
		position: fixed;
		inset: auto;
		inset-block-start: 3.75rem;
		inset-inline-end: 1rem;
		width: min(80vw, 14rem);
		max-width: calc(100vw - 2rem);
		height: auto;
		max-height: calc(100dvh - 5rem);
		margin: 0;
		padding: 0.5rem;
		overflow: auto;
		border: 1px solid var(--color-gray-700);
		border-radius: 0.5rem;
		background: var(--color-gray-800);
		color: white;
	}

	.site-menu[popover]::backdrop {
		background: rgb(0 0 0 / 0.4);
	}

	/* Wide: the same list, inline in the header. */
	.site-menu:not([popover]) {
		display: flex;
		align-items: center;
		gap: 0.25rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	/* No popover support: the button cannot open anything, so show the links inline instead.
	   Without the attribute's UA styles the list is already visible; this makes it look right. */
	@supports not selector(:popover-open) {
		.site-menu[popover] {
			position: static;
			inset: auto;
			display: flex;
			align-items: center;
			gap: 0.25rem;
			width: auto;
			max-width: none;
			max-height: none;
			margin: 0;
			padding: 0;
			overflow: visible;
			border: 0;
			background: transparent;
			color: inherit;
		}

		.menu-button {
			display: none;
		}
	}
</style>
