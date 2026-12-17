import { defineEnvVars } from '@sveltejs/kit/env';

// Available on the server through `$app/env/private`. Validated once when the app starts,
// instead of being read from the environment at an arbitrary import.
export const variables = defineEnvVars({
	API_URL: {
		description: 'Base URL of the Go API',
		schema: (value) => value || 'http://app:8080'
	},
	ORIGIN: {
		description: 'Public URL of this app, read by adapter-node in production',
		schema: (value) => value
	}
});
