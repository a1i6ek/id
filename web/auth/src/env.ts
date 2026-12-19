import { defineEnvVars } from '@sveltejs/kit/env';

// API_URL is where the auth API really listens (the provider and the sign-in
// pages' API), which the browser never sees: this server passes the API's
// paths on to it. MY_URL is the account app, where a person signed in here
// with nowhere else to go is sent. Development runs both on this machine.
export const variables = defineEnvVars({
	API_URL: { schema: (input) => input || 'http://localhost:8080' },
	MY_URL: { schema: (input) => input || 'http://localhost:5176' }
});
