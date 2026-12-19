import type { RequestEvent } from '@sveltejs/kit';
import { API_URL, AUTH_API_URL } from '$app/env/private';
import { freshTokens } from './session';

/**
 * The paths the browser calls on this app's own origin, which this server passes on: the my API,
 * with the session's access token added, and the few public settings of the sign-in pages every
 * page reads (the organisation, its languages). The API's routing test holds every route to
 * these lists.
 */
const API_PATHS = ['/api/v1/my'];

/** Read-only, public and cookie-free at the auth API: nothing of the person goes there. */
const PUBLIC_AUTH_PATHS = [
	'/api/v1/auth/organization',
	'/api/v1/auth/languages',
	'/api/v1/auth/login-options'
];

// The request headers passed on: what describes the body and what the API
// answers in. Never the browser's cookies, which are this app's, nor an
// Authorization of its own.
const PASSED_ON = ['accept', 'accept-language', 'content-type', 'if-none-match', 'user-agent'];

// The API's own write timeout (writeTimeout, in the server's serve.go): past
// it the API has given up too, so waiting longer only holds a connection.
const API_TIMEOUT_MS = 2 * 60 * 1000;

function under(paths: string[], pathname: string): boolean {
	return paths.some((path) => pathname === path || pathname.startsWith(`${path}/`));
}

/** Whole segments only: `/api/v1/my` takes `/api/v1/my/me`, not `/api/v1/mystery`. */
export function isApiPath(pathname: string): boolean {
	return under(API_PATHS, pathname) || under(PUBLIC_AUTH_PATHS, pathname);
}

function problem(status: number, code: string, detail: string): Response {
	return Response.json(
		{ type: 'about:blank', title: detail, status, code, detail },
		{ status, headers: { 'Content-Type': 'application/problem+json', 'Cache-Control': 'no-store' } }
	);
}

/**
 * Only this app's own pages change anything, and only as JSON: the session is
 * a cookie, so another site's form or fetch must not ride it. The API takes the
 * token as it comes and cannot tell; this is the check.
 */
function fromThisApp(request: Request, url: URL): boolean {
	if (request.method === 'GET' || request.method === 'HEAD') return true;
	if (request.headers.get('origin') !== url.origin) return false;
	const type = request.headers.get('content-type');
	return type === null || type.split(';')[0].trim().toLowerCase() === 'application/json';
}

/** Passes a request on to the API at `base` and its answer back unchanged. */
async function send(
	event: RequestEvent,
	base: string,
	body: ArrayBuffer | undefined,
	token?: string
): Promise<Response> {
	const { request, url } = event;

	const headers = new Headers();
	for (const name of PASSED_ON) {
		const value = request.headers.get(name);
		if (value !== null) headers.set(name, value);
	}
	// The caller's address, resolved here and sent alone: the API believes
	// X-Forwarded-For only from this server (ID_TRUSTED_PROXIES).
	headers.set('x-forwarded-for', event.getClientAddress());
	if (token) headers.set('authorization', `Bearer ${token}`);

	let answer: Response;
	try {
		answer = await fetch(new URL(url.pathname + url.search, base), {
			method: request.method,
			headers,
			body,
			redirect: 'manual',
			signal: AbortSignal.any([request.signal, AbortSignal.timeout(API_TIMEOUT_MS)])
		});
	} catch (error) {
		const timedOut = error instanceof DOMException && error.name === 'TimeoutError';
		return new Response(null, { status: timedOut ? 504 : 502 });
	}

	// fetch has already decoded the body, so the encoding and length it came
	// with no longer describe it; and the API sets no cookie this app should keep.
	const out = new Headers(answer.headers);
	out.delete('content-encoding');
	out.delete('content-length');
	out.delete('set-cookie');

	return new Response(answer.body, {
		status: answer.status,
		statusText: answer.statusText,
		headers: out
	});
}

/**
 * Answers a path isApiPath takes: the browser's own requests, and the ones a load makes while the
 * page is rendered here, which SvelteKit sends through the same hook.
 */
export async function toApi(event: RequestEvent): Promise<Response> {
	const { request, url } = event;

	if (under(PUBLIC_AUTH_PATHS, url.pathname)) {
		if (request.method !== 'GET' && request.method !== 'HEAD') {
			return problem(405, 'method_not_allowed', 'This address only reads.');
		}
		return send(event, AUTH_API_URL, undefined);
	}

	if (!fromThisApp(request, url)) {
		return problem(403, 'csrf_failed', 'This request did not come from this site.');
	}

	const tokens = await freshTokens(event);
	if (!tokens) return problem(401, 'signed_out', 'Sign in again to continue.');

	const body =
		request.method === 'GET' || request.method === 'HEAD' ? undefined : await request.arrayBuffer();

	const answer = await send(event, API_URL, body, tokens.access);
	if (answer.status !== 401) return answer;

	// The token was refused before its time: the server ended it (a password
	// changed, the session ended elsewhere). A renewed one is tried once; a
	// grant that is over too signs this app out.
	const renewed = await freshTokens(event, true);
	if (!renewed || renewed.access === tokens.access) {
		return problem(401, 'signed_out', 'Sign in again to continue.');
	}
	return send(event, API_URL, body, renewed.access);
}
