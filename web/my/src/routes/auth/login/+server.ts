import { redirect } from '@sveltejs/kit';
import { COOKIES } from '#lib/brand.js';
import { ISSUER_ORIGIN, authorizeURL, newPending } from '#lib/server/oidc.js';
import { writePending } from '#lib/server/session.js';
import { readChoice } from '#lib/utils/cookies.js';
import { safeNext } from '#lib/utils/next.js';
import type { RequestHandler } from './$types';

// Signs in at the issuer: where the browser is already signed in there, it
// comes straight back; `prompt=login` asks for the sign-in again, for a change
// that wants one made just now.
export const GET: RequestHandler = ({ cookies, url }) => {
	const pending = newPending(safeNext(url.searchParams.get('next')));
	writePending(cookies, url, pending);

	redirect(
		303,
		authorizeURL(pending, url.origin, {
			language: readChoice(cookies, COOKIES.language, url),
			prompt: url.searchParams.get('prompt') === 'login' ? 'login' : undefined
		}),
		{ external: [ISSUER_ORIGIN] }
	);
};
