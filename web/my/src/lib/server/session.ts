import type { Cookies, RequestEvent } from '@sveltejs/kit';
import { MY_SESSION_KEY } from '$app/env/private';
import { COOKIES } from '#lib/brand.js';
import { refresh, SignedOut, type Pending, type Tokens } from './oidc';
import { open, readKey, seal } from './seal';

/** An access token this close to its end is renewed before it is used. */
const RENEW_BEFORE_MS = 30_000;

/** How long a sign-in may take at the issuer. */
const SIGN_IN_SECONDS = 10 * 60;

/** How long the session cookie lasts with no visit: the refresh token's own limit is the server's. */
const SESSION_SECONDS = 30 * 24 * 60 * 60;

let key: Buffer | undefined;

function sessionKey(): Buffer {
	key ??= readKey(MY_SESSION_KEY);
	return key;
}

function names(url: URL) {
	const secure = url.protocol === 'https:';
	return {
		secure,
		session: secure ? COOKIES.secureSession : COOKIES.session,
		signIn: secure ? COOKIES.secureSignIn : COOKIES.signIn
	};
}

/** HttpOnly, this host and path alone; Lax, so the issuer's redirect back carries the sign-in. */
function options(secure: boolean, maxAge: number) {
	return { path: '/', httpOnly: true, sameSite: 'lax', secure, maxAge } as const;
}

export function readTokens(cookies: Cookies, url: URL): Tokens | null {
	const { session } = names(url);
	return open<Tokens>(sessionKey(), session, cookies.get(session));
}

export function writeTokens(cookies: Cookies, url: URL, tokens: Tokens): void {
	const { session, secure } = names(url);
	cookies.set(session, seal(sessionKey(), session, tokens), options(secure, SESSION_SECONDS));
}

export function clearTokens(cookies: Cookies, url: URL): void {
	const { session, secure } = names(url);
	cookies.delete(session, options(secure, 0));
}

export function writePending(cookies: Cookies, url: URL, pending: Pending): void {
	const { signIn, secure } = names(url);
	cookies.set(signIn, seal(sessionKey(), signIn, pending), options(secure, SIGN_IN_SECONDS));
}

/** The sign-in on its way, taken once: the cookie goes as it is read. */
export function takePending(cookies: Cookies, url: URL): Pending | null {
	const { signIn, secure } = names(url);
	const pending = open<Pending>(sessionKey(), signIn, cookies.get(signIn));
	cookies.delete(signIn, options(secure, 0));
	return pending;
}

/**
 * The session's tokens, renewed when the access token is about to end. A grant
 * the server has ended (signed out elsewhere, blocked, a password changed)
 * clears the session; a server that cannot be reached keeps it, and the old
 * token is tried.
 */
export async function freshTokens(
	event: Pick<RequestEvent, 'cookies' | 'url' | 'getClientAddress'>,
	force = false
): Promise<Tokens | null> {
	const { cookies, url } = event;
	const tokens = readTokens(cookies, url);
	if (!tokens) return null;
	if (!force && tokens.expiresAt - Date.now() > RENEW_BEFORE_MS) return tokens;

	try {
		const renewed = await refresh(tokens, event.getClientAddress());
		writeTokens(cookies, url, renewed);
		return renewed;
	} catch (err) {
		if (err instanceof SignedOut) {
			clearTokens(cookies, url);
			return null;
		}
		return tokens;
	}
}
