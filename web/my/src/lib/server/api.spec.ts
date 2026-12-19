import type { RequestEvent } from '@sveltejs/kit';
import { afterEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/env/private', () => ({
	API_URL: 'http://my-api.test',
	AUTH_API_URL: 'http://auth-api.test'
}));

const freshTokens = vi.fn();
vi.mock('./session', () => ({ freshTokens }));

const { isApiPath, toApi } = await import('./api');

const session = (access: string) => ({ access, refresh: 'r', idToken: '', expiresAt: 0 });

function event(path: string, init: RequestInit = {}): RequestEvent {
	const url = new URL(path, 'http://my.test');
	return {
		request: new Request(url, init),
		url,
		getClientAddress: () => '192.0.2.1'
	} as unknown as RequestEvent;
}

afterEach(() => {
	vi.unstubAllGlobals();
	freshTokens.mockReset();
});

describe('isApiPath', () => {
	const tests: { name: string; path: string; want: boolean }[] = [
		{ name: 'the my API', path: '/api/v1/my/me', want: true },
		{ name: "the organisation's settings", path: '/api/v1/auth/organization', want: true },
		{ name: 'a language', path: '/api/v1/auth/languages/ru', want: true },
		{ name: 'another API under a longer name', path: '/api/v1/mystery', want: false },
		{ name: 'a sign-in step', path: '/api/v1/auth/login/start', want: false },
		{ name: 'the provider', path: '/oauth2/token', want: false },
		{ name: 'the admin API', path: '/api/v1/admin/me', want: false },
		{ name: 'a page', path: '/security', want: false }
	];

	for (const { name, path, want } of tests) {
		it(name, () => expect(isApiPath(path)).toBe(want));
	}
});

describe('toApi', () => {
	it('says a browser with no session is signed out', async () => {
		freshTokens.mockResolvedValue(null);
		const answer = await toApi(event('/api/v1/my/me'));
		expect(answer.status).toBe(401);
		expect((await answer.json()).code).toBe('signed_out');
	});

	it.each([
		['from another site', { origin: 'https://evil.test', 'content-type': 'application/json' }],
		['with no origin', { 'content-type': 'application/json' }],
		['as a form', { origin: 'http://my.test', 'content-type': 'application/x-www-form-urlencoded' }]
	])('refuses a change %s', async (_, headers) => {
		freshTokens.mockResolvedValue(session('a'));
		const fetch = vi.fn();
		vi.stubGlobal('fetch', fetch);

		const answer = await toApi(event('/api/v1/my/me', { method: 'PATCH', headers, body: '{}' }));
		expect(answer.status).toBe(403);
		expect(fetch).not.toHaveBeenCalled();
	});

	it("passes a call on with the session's token, and never the browser's cookies", async () => {
		freshTokens.mockResolvedValue(session('access-1'));
		const fetch = vi.fn().mockResolvedValue(new Response('{}'));
		vi.stubGlobal('fetch', fetch);

		await toApi(
			event('/api/v1/my/me', {
				method: 'PATCH',
				headers: {
					origin: 'http://my.test',
					'content-type': 'application/json',
					cookie: 'id_my_session=sealed',
					authorization: 'Bearer planted',
					'x-forwarded-for': '203.0.113.9'
				},
				body: '{}'
			})
		);

		const [url, init] = fetch.mock.calls[0];
		expect(String(url)).toBe('http://my-api.test/api/v1/my/me');
		const headers = init.headers as Headers;
		expect(headers.get('authorization')).toBe('Bearer access-1');
		expect(headers.get('cookie')).toBeNull();
		expect(headers.get('x-forwarded-for')).toBe('192.0.2.1');
	});

	it('tries a renewed token once when the API refuses the first', async () => {
		freshTokens.mockResolvedValueOnce(session('old')).mockResolvedValueOnce(session('new'));
		const fetch = vi
			.fn()
			.mockResolvedValueOnce(new Response('{}', { status: 401 }))
			.mockResolvedValueOnce(new Response('{}'));
		vi.stubGlobal('fetch', fetch);

		const answer = await toApi(event('/api/v1/my/me'));
		expect(answer.status).toBe(200);
		expect(freshTokens).toHaveBeenLastCalledWith(expect.anything(), true);
		expect((fetch.mock.calls[1][1].headers as Headers).get('authorization')).toBe('Bearer new');
	});

	it('signs out when the renewed grant is over too', async () => {
		freshTokens.mockResolvedValueOnce(session('old')).mockResolvedValueOnce(null);
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('{}', { status: 401 })));

		const answer = await toApi(event('/api/v1/my/me'));
		expect((await answer.json()).code).toBe('signed_out');
	});

	it('reads public settings at the auth API, with nothing of the session', async () => {
		const fetch = vi.fn().mockResolvedValue(new Response('{}'));
		vi.stubGlobal('fetch', fetch);

		await toApi(event('/api/v1/auth/organization', { headers: { cookie: 'id_my_session=x' } }));

		const [url, init] = fetch.mock.calls[0];
		expect(String(url)).toBe('http://auth-api.test/api/v1/auth/organization');
		expect((init.headers as Headers).get('cookie')).toBeNull();
		expect((init.headers as Headers).get('authorization')).toBeNull();
		expect(freshTokens).not.toHaveBeenCalled();
	});

	it('only reads public settings', async () => {
		const answer = await toApi(
			event('/api/v1/auth/organization', { method: 'POST', headers: { origin: 'http://my.test' } })
		);
		expect(answer.status).toBe(405);
	});

	it.each([
		['an API that does not answer in time', new DOMException('timed out', 'TimeoutError'), 504],
		['an API that cannot be reached', new TypeError('fetch failed'), 502]
	])('%s', async (_, failure, want) => {
		freshTokens.mockResolvedValue(session('a'));
		vi.stubGlobal('fetch', vi.fn().mockRejectedValue(failure));
		expect((await toApi(event('/api/v1/my/me'))).status).toBe(want);
	});
});
