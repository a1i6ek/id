import { defineEnvVars } from '@sveltejs/kit/env';

// The account app signs in at the issuer as the built-in "my" client and keeps
// the tokens in a sealed cookie; the browser never holds one.
//
// API_URL is the my API's listener, AUTH_API_URL the auth API's (the token
// endpoint and the sign-in pages' public settings), both reached from this
// server only. ISSUER is where the browser goes to sign in. MY_CLIENT_SECRET
// is the server's ID_MY_CLIENT_SECRET; MY_SESSION_KEY seals the session
// cookie: 32 random bytes, base64. Development runs everything on this machine.
export const variables = defineEnvVars({
	API_URL: { schema: (input) => input || 'http://localhost:8081' },
	AUTH_API_URL: { schema: (input) => input || 'http://localhost:8080' },
	ISSUER: { schema: (input) => input || 'http://localhost:5173' },
	MY_CLIENT_SECRET: { schema: (input) => input ?? '' },
	MY_SESSION_KEY: { schema: (input) => input ?? '' }
});
