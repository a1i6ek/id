import { error, json } from '@sveltejs/kit';
import { logoutURL, revoke } from '#lib/server/oidc.js';
import { clearTokens, readTokens } from '#lib/server/session.js';
import type { RequestHandler } from './$types';

// Signs out here and at the issuer: the refresh token is revoked, the session
// cookie goes, and the page is sent to the issuer's logout, which ends the
// session there and comes back. Only this app's own pages may ask.
export const POST: RequestHandler = async (event) => {
	const { cookies, request, url } = event;
	if (request.headers.get('origin') !== url.origin) {
		error(403, 'This request did not come from this site.');
	}

	const tokens = readTokens(cookies, url);
	clearTokens(cookies, url);
	if (tokens) await revoke(tokens, event.getClientAddress());

	return json(
		{ location: logoutURL(tokens?.idToken ?? '', `${url.origin}/`) },
		{ headers: { 'Cache-Control': 'no-store' } }
	);
};
