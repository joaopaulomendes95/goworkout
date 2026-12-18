// Only same-site paths are allowed, so a redirect target cannot send the user to another site.
function hasControlCharacters(value: string): boolean {
	for (let i = 0; i < value.length; i++) {
		const code = value.charCodeAt(i);
		if (code <= 0x1f || code === 0x7f) return true;
	}
	return false;
}

export function safeRedirectTo(value: string | undefined): string {
	if (!value || !value.startsWith('/') || value.startsWith('//')) return '/workouts';
	if (value.includes('\\') || hasControlCharacters(value)) return '/workouts';
	return value;
}
