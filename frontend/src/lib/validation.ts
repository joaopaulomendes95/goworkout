// Keeps the accessibility state of native form validation in sync with what the user sees.
//
// Native constraints (`required`, `minlength`, `pattern`) already mark a control `:user-invalid`
// after the user has interacted with it, but that visual state is invisible to assistive
// technology. This module mirrors it into `aria-invalid`, and announces the browser's own
// validation message through a single polite live region when the user leaves a field.
//
// Server-side issues are separate: a remote form sets `aria-invalid` itself, and those are left
// alone (see `handled` below).

let started = false;

/** Controls whose `aria-invalid` this module set, so foreign values are not overwritten. */
const handled = new WeakSet<HTMLElement>();
/** Controls whose current error has already been announced. */
const announced = new WeakSet<HTMLElement>();

const CONTROL_SELECTOR = 'input, select, textarea';

export function startValidation(): () => void {
	if (started || typeof document === 'undefined') return () => {};
	started = true;

	// One live region for the page: a region that appears is announced unreliably, a region
	// whose text changes is not.
	const announcer = document.createElement('div');
	announcer.setAttribute('aria-live', 'polite');
	announcer.className = 'visually-hidden';
	document.body.append(announcer);

	let timer: ReturnType<typeof setTimeout> | undefined;

	const announce = (control: HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement) => {
		if (!control.validationMessage) return;
		clearTimeout(timer);
		announcer.textContent = '';
		// Wait a moment so the screen reader finishes reading the field being focused.
		timer = setTimeout(() => {
			const label = control.labels?.[0]?.textContent?.trim();
			announcer.textContent = label
				? `${label}: ${control.validationMessage}`
				: control.validationMessage;
		}, 500);
	};

	const sync = (target: EventTarget | null, { speak }: { speak: boolean }): void => {
		if (!(target instanceof HTMLElement) || !target.matches(CONTROL_SELECTOR)) return;
		const control = target as HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement;

		if (control.matches(':user-invalid')) {
			control.setAttribute('aria-invalid', 'true');
			handled.add(control);

			if (speak && !announced.has(control)) {
				announced.add(control);
				announce(control);
			}
		} else if (handled.has(control) || control.getAttribute('aria-invalid') !== 'true') {
			control.setAttribute('aria-invalid', 'false');
			handled.delete(control);
			announced.delete(control);
			clearTimeout(timer);
			announcer.textContent = '';
		}
	};

	// Start every control at aria-invalid="false": Firefox and Safari expose an empty required
	// field as invalid from page load, which would be announced before any interaction.
	document.querySelectorAll(CONTROL_SELECTOR).forEach((el) => sync(el, { speak: false }));

	const onBlur = (event: FocusEvent) => sync(event.target, { speak: true });
	const onChange = (event: Event) => sync(event.target, { speak: true });
	const onInput = (event: Event) => sync(event.target, { speak: false });
	// A failed submit fires `invalid` per failing control, including untouched ones.
	const onInvalid = (event: Event) => {
		sync(event.target, { speak: false });
		const control = event.target;
		if (control instanceof HTMLElement) announced.add(control);
	};
	const onReset = (event: Event) => {
		// `:user-invalid` is cleared after the reset, so look again on the next tick.
		setTimeout(() => {
			if (event.target instanceof HTMLFormElement) {
				event.target.querySelectorAll(CONTROL_SELECTOR).forEach((el) => sync(el, { speak: false }));
			}
		});
	};

	document.addEventListener('blur', onBlur, true);
	document.addEventListener('change', onChange, true);
	document.addEventListener('input', onInput);
	document.addEventListener('invalid', onInvalid, true);
	document.addEventListener('reset', onReset, true);

	return () => {
		document.removeEventListener('blur', onBlur, true);
		document.removeEventListener('change', onChange, true);
		document.removeEventListener('input', onInput);
		document.removeEventListener('invalid', onInvalid, true);
		document.removeEventListener('reset', onReset, true);
		announcer.remove();
		started = false;
	};
}
