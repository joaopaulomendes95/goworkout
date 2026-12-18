<script lang="ts">
	import '../app.css';
	import { onNavigate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { browser } from '$app/env';
	import { LogOut } from '@lucide/svelte';
	import AppNav from '#lib/components/AppNav.svelte';
	import ThemeToggle from '#lib/components/ThemeToggle.svelte';
	import { buttonVariants } from '#lib/components/ui/button';
	import { startValidation } from '#lib/validation';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();

	$effect(() => {
		if (!browser) return;
		return startValidation();
	});

	onNavigate((navigation) => {
		if (!document.startViewTransition) return;
		if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;

		return new Promise((resolve) => {
			document.startViewTransition(async () => {
				resolve();
				await navigation.complete;
			});
		});
	});

	const initials = $derived((data.user?.username ?? 'TN').slice(0, 2).toUpperCase());
</script>

<a
	href="#main"
	class="bg-primary text-primary-foreground sr-only rounded px-4 py-2 focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:z-50"
>
	Skip to content
</a>

<div class="bg-background text-foreground min-h-dvh">
	{#if data.authenticated}
		<div class="md:flex">
			<aside
				class="border-border bg-card hidden w-64 shrink-0 border-r md:flex md:min-h-dvh md:flex-col"
			>
				<a href={resolve('/')} class="border-border flex h-16 items-center gap-2.5 border-b px-4">
					<span
						class="bg-primary text-primary-foreground grid size-8 place-items-center rounded-lg text-sm font-bold"
					>
						TN
					</span>
					<span class="text-base font-semibold tracking-tight">TaskNest</span>
				</a>

				<div class="flex-1 overflow-y-auto p-3">
					<AppNav />
				</div>

				<div class="border-border space-y-3 border-t p-3">
					<div class="flex items-center gap-2 px-2">
						<span
							class="bg-secondary text-secondary-foreground grid size-8 shrink-0 place-items-center rounded-full text-xs font-semibold"
						>
							{initials}
						</span>
						<div class="min-w-0">
							<p class="truncate text-sm font-medium">{data.user?.username}</p>
							<p class="text-muted-foreground truncate text-xs">{data.user?.email}</p>
						</div>
					</div>
					<div class="flex items-center justify-between gap-2">
						<ThemeToggle />
						<form method="POST" action="/logout">
							<button
								type="submit"
								class={buttonVariants({
									variant: 'ghost',
									size: 'sm',
									class: 'text-muted-foreground'
								})}
							>
								<LogOut class="size-4" />
								Log out
							</button>
						</form>
					</div>
				</div>
			</aside>

			<div class="flex min-h-dvh min-w-0 flex-1 flex-col">
				<header class="border-border bg-card border-b md:hidden">
					<div class="flex h-14 items-center justify-between gap-3 px-4">
						<a href={resolve('/')} class="flex items-center gap-2">
							<span
								class="bg-primary text-primary-foreground grid size-7 place-items-center rounded-lg text-xs font-bold"
							>
								TN
							</span>
							<span class="font-semibold tracking-tight">TaskNest</span>
						</a>
						<div class="flex items-center gap-1">
							<ThemeToggle />
							<form method="POST" action="/logout">
								<button
									type="submit"
									class={buttonVariants({ variant: 'ghost', size: 'icon' })}
									aria-label="Log out"
									title="Log out"
								>
									<LogOut class="size-4" />
								</button>
							</form>
						</div>
					</div>
					<div class="px-3 pb-2">
						<AppNav mobile />
					</div>
				</header>

				<main id="main" class="mx-auto w-full max-w-6xl flex-1 px-4 py-6 sm:px-6 lg:px-8">
					{@render children()}
				</main>
			</div>
		</div>
	{:else}
		<div class="flex min-h-dvh flex-col">
			<header class="border-border bg-card/70 border-b">
				<div class="mx-auto flex h-14 max-w-5xl items-center justify-between px-4">
					<a href={resolve('/')} class="flex items-center gap-2.5">
						<span
							class="bg-primary text-primary-foreground grid size-8 place-items-center rounded-lg text-sm font-bold"
						>
							TN
						</span>
						<span class="font-semibold tracking-tight">TaskNest</span>
					</a>
					<ThemeToggle />
				</div>
			</header>
			<main
				id="main"
				class="mx-auto flex w-full max-w-md flex-1 flex-col justify-center px-4 py-10"
			>
				{@render children()}
			</main>
		</div>
	{/if}
</div>
