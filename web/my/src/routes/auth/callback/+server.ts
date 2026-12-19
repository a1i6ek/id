import { error, redirect } from '@sveltejs/kit';
import { redeem, sameState, SignedOut } from '#lib/server/oidc.js';
import { clearTokens, takePending, writeTokens } from '#lib/server/session.js';
import type { RequestHandler } from './$types';

// Where the issuer sends a sign-in back. The state must be the one this
// browser was given, so nobody else's code is taken in; the code is redeemed
// here, and the tokens never reach the browser.
export const GET: RequestHandler = async (event) => {
	const { cookies, url } = event;
	const pending = takePending(cookies, url);

	if (!pending || !sameState(pending, url.searchParams.get('state'))) {
		error(400, 'This sign-in has expired. Try again.');
	}

	const code = url.searchParams.get('code');
	if (!code) {
		// The person turned the sign-in down at the issuer, or it could not go on.
		error(400, 'The sign-in did not finish. Try again.');
	}

	try {
		const tokens = await redeem(pending, code, url.origin, event.getClientAddress());
		writeTokens(cookies, url, tokens);
	} catch (err) {
		clearTokens(cookies, url);
		if (err instanceof SignedOut) error(400, 'The sign-in did not finish. Try again.');
		error(502, 'Could not reach the server. Try again.');
	}

	redirect(303, pending.next);
};
