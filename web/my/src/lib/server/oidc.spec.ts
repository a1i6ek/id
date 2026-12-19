import { createHash } from 'node:crypto';
import { afterEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/env/private', () => ({
	AUTH_API_URL: 'http://auth-api.test',
	ISSUER: 'https://auth.example.com',
	MY_CLIENT_SECRET: 'secret'
}));

const { authorizeURL, newPending, redeem, refresh, sameState, SignedOut } = await import('./oidc');

const idToken = (claims: object) =>
	`e30.${Buffer.from(JSON.stringify(claims)).toString('base64url')}.sig`;

function answering(status: number, body: object) {
	const fetch = vi.fn().mockResolvedValue(Response.json(body, { status }));
	vi.stubGlobal('fetch', fetch);
	return fetch;
}

afterEach(() => vi.unstubAllGlobals());

describe('authorizeURL', () => {
	it('asks for the my API as the my client, with PKCE', () => {
		const pending = newPending('/security');
		const url = new URL(authorizeURL(pending, 'https://my.example.com', { prompt: 'login' }));
		const query = url.searchParams;

		expect(url.origin + url.pathname).toBe('https://auth.example.com/oauth2/authorize');
		expect(query.get('client_id')).toBe('my');
		expect(query.get('redirect_uri')).toBe('https://my.example.com/auth/callback');
		expect(query.get('resource')).toBe('urn:id:my-api');
		expect(query.get('scope')).toBe('openid offline_access my.read my.write');
		expect(query.get('state')).toBe(pending.state);
		expect(query.get('nonce')).toBe(pending.nonce);
		expect(query.get('code_challenge_method')).toBe('S256');
		expect(query.get('code_challenge')).toBe(
			createHash('sha256').update(pending.verifier).digest('base64url')
		);
		expect(query.get('prompt')).toBe('login');
	});

	it('gives every sign-in its own secrets', () => {
		const [a, b] = [newPending('/'), newPending('/')];
		expect(a.state).not.toBe(b.state);
		expect(a.verifier).not.toBe(b.verifier);
	});
});

describe('sameState', () => {
	const pending = newPending('/');
	it.each([
		['the same state', pending.state, true],
		['another', `${pending.state.slice(1)}x`, false],
		['a shorter one', pending.state.slice(1), false],
		['none', null, false]
	])('takes %s: %s', (_, state, want) => {
		expect(sameState(pending, state)).toBe(want);
	});
});

describe('redeem', () => {
	const pending = newPending('/');
	const good = { iss: 'https://auth.example.com', aud: 'my', nonce: pending.nonce };

	it('takes tokens whose ID token answers this sign-in', async () => {
		const fetch = answering(200, {
			access_token: 'a',
			refresh_token: 'r',
			id_token: idToken(good),
			expires_in: 300
		});

		const tokens = await redeem(pending, 'code', 'https://my.example.com', '192.0.2.1');
		expect(tokens.access).toBe('a');

		const [url, init] = fetch.mock.calls[0];
		expect(String(url)).toBe('http://auth-api.test/oauth2/token');
		expect(init.headers.Authorization).toBe(`Basic ${Buffer.from('my:secret').toString('base64')}`);
		expect(init.headers['X-Forwarded-For']).toBe('192.0.2.1');
		const form = init.body as URLSearchParams;
		expect(form.get('code_verifier')).toBe(pending.verifier);
		expect(form.get('resource')).toBe('urn:id:my-api');
	});

	it.each([
		['another nonce', { ...good, nonce: 'other' }],
		['another issuer', { ...good, iss: 'https://evil.test' }],
		['another audience', { ...good, aud: 'someone-else' }]
	])('refuses an ID token with %s', async (_, claims) => {
		answering(200, { access_token: 'a', id_token: idToken(claims), expires_in: 300 });
		await expect(redeem(pending, 'code', 'https://my.example.com', '')).rejects.toBeInstanceOf(
			SignedOut
		);
	});
});

describe('refresh', () => {
	const current = { access: 'a', refresh: 'r', idToken: 'i', expiresAt: 0 };

	it('keeps what the server does not send again', async () => {
		answering(200, { access_token: 'b', expires_in: 300 });
		const renewed = await refresh(current, '');
		expect(renewed).toMatchObject({ access: 'b', refresh: 'r', idToken: 'i' });
	});

	it('says the grant is over when the server refuses it', async () => {
		answering(400, { error: 'invalid_grant' });
		await expect(refresh(current, '')).rejects.toBeInstanceOf(SignedOut);
	});

	it('keeps the grant when the server is failing', async () => {
		answering(503, {});
		const failure = await refresh(current, '').catch((err: unknown) => err);
		expect(failure).not.toBeInstanceOf(SignedOut);
	});
});
