// frontend/src/app.d.ts
// See https://svelte.dev/docs/kit/types#app.d.ts

import type { BackendUser } from '#lib/types';

declare global {
	namespace App {
		interface Locals {
			authenticated: boolean;
			// `| undefined` is required by exactOptionalPropertyTypes: hooks.server.ts
			// assigns undefined when there is no valid session.
			token?: string | undefined;
			user?: BackendUser | undefined;
		}
		interface PageData {
			// Provided by the root layout for every page.
			user?: BackendUser | undefined;
			authenticated?: boolean;
		}
		// interface Error {}
		// interface Platform {}
	}
}
