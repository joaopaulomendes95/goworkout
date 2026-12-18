import { cn } from '#lib/utils';

type ButtonVariant = 'primary' | 'secondary' | 'outline' | 'ghost' | 'destructive';
type ButtonSize = 'default' | 'sm' | 'icon';

const base =
	'inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-lg text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40 disabled:pointer-events-none disabled:opacity-50';

const variants: Record<ButtonVariant, string> = {
	primary: 'bg-primary text-primary-foreground shadow-xs hover:bg-primary/90',
	secondary: 'bg-secondary text-secondary-foreground hover:bg-secondary/80',
	outline: 'border border-border bg-card text-foreground shadow-xs hover:bg-muted',
	ghost: 'text-muted-foreground hover:bg-muted hover:text-foreground',
	destructive: 'bg-destructive text-destructive-foreground shadow-xs hover:bg-destructive/90'
};

const sizes: Record<ButtonSize, string> = {
	default: 'h-10 px-4 py-2',
	sm: 'h-8 rounded-md px-3 text-xs',
	icon: 'size-10'
};

export function buttonVariants({
	variant = 'primary',
	size = 'default',
	class: className
}: { variant?: ButtonVariant; size?: ButtonSize; class?: string | undefined } = {}): string {
	return cn(base, variants[variant], sizes[size], className);
}
