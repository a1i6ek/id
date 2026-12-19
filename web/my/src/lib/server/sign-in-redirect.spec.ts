import { isRedirect } from '@sveltejs/kit';
import { describe, expect, it, vi } from 'vitest';

vi.mock('$app/env/private', () => ({
	AUTH_API_URL: 'http://auth-api.test',
	ISSUER: 'https://auth.example.com',
	MY_CLIENT_SECRET: 'secret',
	MY_SESSION_KEY: Buffer.alloc(32, 7).toString('base64')
}));

const { GET } = await import('../../routes/auth/login/+server');

function cookieJar() {
	const jar = new Map<string, string>();
	return {
		get: (name: string) => jar.get(name),
		set: (name: string, value: string) => void jar.set(name, value),
		delete: (name: string) => void jar.delete(name),
		jar
	};
}

// SvelteKit refuses a redirect to another origin unless it is allowed: the
// sign-in has to reach the issuer, and nowhere else.
describe('GET /auth/login', () => {
	it('sends the browser to the issuer, keeping the sign-in on its way', () => {
		const cookies = cookieJar();
		const url = new URL('https://my.example.com/auth/login?next=/security');

		let thrown: unknown;
		try {
			GET({ cookies, url } as never);
		} catch (err) {
			thrown = err;
		}

		expect(isRedirect(thrown)).toBe(true);
		const location = new URL((thrown as { location: string }).location);
		expect(location.origin + location.pathname).toBe('https://auth.example.com/oauth2/authorize');
		expect(cookies.jar.size).toBe(1);
	});
});
