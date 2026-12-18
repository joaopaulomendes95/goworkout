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
/** Error descriptions created for native validation messages, one per control. */
const errorElements = new WeakMap<HTMLElement, HTMLElement>();

type ValidatableControl = HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement;

let errorSequence = 0;

const CONTROL_SELECTOR = 'input, select, textarea';
const supportsUserInvalid =
	typeof CSS !== 'undefined' &&
	typeof CSS.supports === 'function' &&
	CSS.supports('selector(:user-invalid)');

function isUserInvalid(control: Element): boolean {
	return supportsUserInvalid && control.matches(':user-invalid');
}

function addDescribedBy(control: HTMLElement, id: string): void {
	const tokens = (control.getAttribute('aria-describedby') ?? '').split(/\s+/).filter(Boolean);
	if (!tokens.includes(id)) control.setAttribute('aria-describedby', [...tokens, id].join(' '));
}

function removeDescribedBy(control: HTMLElement, id: string): void {
	const tokens = (control.getAttribute('aria-describedby') ?? '').split(/\s+/).filter(Boolean);
	const next = tokens.filter((token) => token !== id);
	if (next.length > 0) control.setAttribute('aria-describedby', next.join(' '));
	else control.removeAttribute('aria-describedby');
}

/** Mirrors the browser's validation message into a described-by element while shown. */
function syncError(control: ValidatableControl): void {
	const message = control.validationMessage;
	const existing = errorElements.get(control);

	if (!message || !isUserInvalid(control)) {
		if (existing) {
			removeDescribedBy(control, existing.id);
			existing.remove();
			errorElements.delete(control);
		}
		return;
	}

	let error = existing;
	if (!error) {
		error = document.createElement('span');
		error.id = `validation-error-${++errorSequence}`;
		error.className = 'visually-hidden';
		errorElements.set(control, error);
	}

	error.textContent = message;
	if (!error.isConnected) control.insertAdjacentElement('afterend', error);
	addDescribedBy(control, error.id);
}

/** Move focus to the first field marked invalid, e.g. after a remote form failure. */
export function focusFirstInvalid(form: HTMLFormElement | null | undefined): void {
	if (!form) return;
	const control = form.querySelector<HTMLElement>('[aria-invalid="true"]');
	if (control && typeof control.focus === 'function') control.focus();
}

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
		const control = target as ValidatableControl;

		if (isUserInvalid(control)) {
			control.setAttribute('aria-invalid', 'true');
			handled.add(control);
			syncError(control);

			if (speak && !announced.has(control)) {
				announced.add(control);
				announce(control);
			}
		} else if (handled.has(control) || control.getAttribute('aria-invalid') !== 'true') {
			control.setAttribute('aria-invalid', 'false');
			handled.delete(control);
			announced.delete(control);
			syncError(control);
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
