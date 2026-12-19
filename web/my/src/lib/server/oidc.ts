import { createHash, randomBytes, timingSafeEqual } from 'node:crypto';
import { AUTH_API_URL, ISSUER, MY_CLIENT_SECRET } from '$app/env/private';
import { CLIENT_ID, MY_API } from '#lib/brand.js';

/** What this app asks for: who the person is, a refresh token, and the my API. */
export const SCOPE = 'openid offline_access my.read my.write';

/** The path the issuer sends a sign-in back to: the server's model.MyCallbackPath. */
export const CALLBACK_PATH = '/auth/callback';

// The one origin this app sends the browser to, for SvelteKit's external
// redirect check: the issuer's, never another.
export const ISSUER_ORIGIN = new URL(ISSUER).origin;

/** A sign-in on its way, kept in a sealed cookie until the issuer answers. */
export type Pending = {
	state: string;
	nonce: string;
	verifier: string;
	/** A checked path on this site, where the person was going. */
	next: string;
};

/** The tokens one sign-in holds. */
export type Tokens = {
	access: string;
	refresh: string;
	/** Kept to name the session when signing out (id_token_hint). */
	idToken: string;
	/** When the access token stops working, in milliseconds since the epoch. */
	expiresAt: number;
};

/** The token endpoint said the grant is gone: revoked, used up, or the session ended. */
export class SignedOut extends Error {
	constructor(readonly reason: string) {
		super(`signed out: ${reason}`);
		this.name = 'SignedOut';
	}
}

function random(): string {
	return randomBytes(32).toString('base64url');
}

export function newPending(next: string): Pending {
	return { state: random(), nonce: random(), verifier: random(), next };
}

/** The issuer's authorization endpoint for `pending`, PKCE's S256 challenge included. */
export function authorizeURL(
	pending: Pending,
	origin: string,
	options: { language?: string; prompt?: 'login' } = {}
): string {
	const url = new URL('/oauth2/authorize', ISSUER);
	const query = url.searchParams;
	query.set('response_type', 'code');
	query.set('client_id', CLIENT_ID);
	query.set('redirect_uri', origin + CALLBACK_PATH);
	query.set('scope', SCOPE);
	query.set('resource', MY_API);
	query.set('state', pending.state);
	query.set('nonce', pending.nonce);
	query.set('code_challenge', createHash('sha256').update(pending.verifier).digest('base64url'));
	query.set('code_challenge_method', 'S256');
	if (options.language) query.set('ui_locales', options.language);
	if (options.prompt) query.set('prompt', options.prompt);
	return url.href;
}

/** Whether the state the issuer sent back is the one this browser was given, compared in constant time. */
export function sameState(pending: Pending, state: string | null): boolean {
	if (!state) return false;
	const want = Buffer.from(pending.state);
	const got = Buffer.from(state);
	return want.length === got.length && timingSafeEqual(want, got);
}

/** The issuer's logout, which ends the session there too and comes back to `returnTo`. */
export function logoutURL(idToken: string, returnTo: string): string {
	const url = new URL('/oauth2/logout', ISSUER);
	url.searchParams.set('client_id', CLIENT_ID);
	url.searchParams.set('post_logout_redirect_uri', returnTo);
	if (idToken) url.searchParams.set('id_token_hint', idToken);
	return url.href;
}

/**
 * Calls the auth API as the my client, authenticated with its secret (client_secret_basic). The
 * person's address goes with it, which the API believes from this server alone
 * (ID_TRUSTED_PROXIES): its rate limits count each person, not this app.
 */
async function asClient(
	path: string,
	form: Record<string, string>,
	caller: string
): Promise<Response> {
	if (!MY_CLIENT_SECRET) throw new Error('MY_CLIENT_SECRET is not set');

	const credentials = Buffer.from(
		`${encodeURIComponent(CLIENT_ID)}:${encodeURIComponent(MY_CLIENT_SECRET)}`
	).toString('base64');

	return fetch(new URL(path, AUTH_API_URL), {
		method: 'POST',
		headers: {
			Authorization: `Basic ${credentials}`,
			'Content-Type': 'application/x-www-form-urlencoded',
			Accept: 'application/json',
			'X-Forwarded-For': caller
		},
		body: new URLSearchParams(form),
		signal: AbortSignal.timeout(15_000)
	});
}

type TokenAnswer = {
	access_token?: string;
	refresh_token?: string;
	id_token?: string;
	expires_in?: number;
	error?: string;
};

async function tokens(
	form: Record<string, string>,
	caller: string,
	previous?: Tokens
): Promise<Tokens> {
	const response = await asClient('/oauth2/token', { ...form, resource: MY_API }, caller);
	const answer = (await response.json().catch(() => ({}))) as TokenAnswer;

	if (!response.ok || !answer.access_token) {
		// A grant the server refuses is over; anything else (the server down,
		// a timeout) is not, and the session is kept for the next try.
		if (response.status === 400 || response.status === 401) {
			throw new SignedOut(answer.error ?? `status ${response.status}`);
		}
		throw new Error(`token endpoint answered ${response.status}`);
	}

	return {
		access: answer.access_token,
		refresh: answer.refresh_token ?? previous?.refresh ?? '',
		idToken: answer.id_token ?? previous?.idToken ?? '',
		expiresAt: Date.now() + (answer.expires_in ?? 0) * 1000
	};
}

/** Redeems the code the issuer sent back, and checks the ID token is this sign-in's. */
export async function redeem(
	pending: Pending,
	code: string,
	origin: string,
	caller: string
): Promise<Tokens> {
	const result = await tokens(
		{
			grant_type: 'authorization_code',
			code,
			redirect_uri: origin + CALLBACK_PATH,
			code_verifier: pending.verifier
		},
		caller
	);

	// The token came straight from the issuer over a connection this server
	// opened, so its signature is the issuer's (OIDC Core 3.1.3.7); what is
	// left to check is that it answers this sign-in.
	const claims = claimsOf(result.idToken);
	if (
		withoutSlash(claims?.iss ?? '') !== withoutSlash(ISSUER) ||
		!audienceHas(claims?.aud, CLIENT_ID) ||
		claims?.nonce !== pending.nonce
	) {
		throw new SignedOut('id_token does not answer this sign-in');
	}

	return result;
}

/** New tokens for the refresh token; SignedOut when the grant is over. */
export function refresh(current: Tokens, caller: string): Promise<Tokens> {
	if (!current.refresh) return Promise.reject(new SignedOut('no refresh token'));
	return tokens({ grant_type: 'refresh_token', refresh_token: current.refresh }, caller, current);
}

/** Revokes the refresh token, which ends its family; best effort, as signing out goes on regardless. */
export async function revoke(current: Tokens, caller: string): Promise<void> {
	if (!current.refresh) return;
	await asClient(
		'/oauth2/revoke',
		{ token: current.refresh, token_type_hint: 'refresh_token' },
		caller
	).catch(() => undefined);
}

type Claims = { iss?: string; aud?: string | string[]; nonce?: string; sid?: string };

function claimsOf(token: string): Claims | null {
	const payload = token.split('.')[1];
	if (!payload) return null;
	try {
		return JSON.parse(Buffer.from(payload, 'base64url').toString('utf8')) as Claims;
	} catch {
		return null;
	}
}

function audienceHas(aud: Claims['aud'], client: string): boolean {
	return Array.isArray(aud) ? aud.includes(client) : aud === client;
}

function withoutSlash(url: string): string {
	return url.replace(/\/+$/, '');
}
