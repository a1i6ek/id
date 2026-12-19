/**
 * The account app's brand: its fallback mark, its favicon, and every name it builds from the slug.
 * The sign-in pages (web/auth), the admin panel and the server keep their own; internal/brand's
 * tests hold them all to the same slug.
 *
 * What people read is the organisation's: its name, logo, terms and privacy links, which an
 * administrator sets in the admin panel. These pages never name a product.
 */
import favicon from '#lib/assets/favicon.svg';

export const BRAND = {
	/** What the names below are built from, and the recovery codes' file name: lower-case letters
	    and digits, as the server's. */
	slug: 'id',

	/** The company whose wordmark (BrandLogo) heads the account pages, as a screen reader names it. */
	company: 'Avtotet',

	/** The mark drawn where there is no logo: a Remix Icon class. */
	icon: 'ri-shield-keyhole-line',

	/** Imported, so Vite builds it into the app and the URL works in production. */
	favicon
} as const;

export const COOKIES = {
	/** This app's session: the tokens it signed in with, sealed (#lib/server/seal.ts), HttpOnly.
	    Over https the __Host- one, which no sibling subdomain can plant. Named apart from the
	    sign-in pages' cookies, which on localhost every port shares. */
	session: `${BRAND.slug}_my_session`,
	secureSession: `__Host-${BRAND.slug}_my_session`,

	/** A sign-in on its way: the state, nonce and PKCE verifier, for ten minutes. */
	signIn: `${BRAND.slug}_my_sign_in`,
	secureSignIn: `__Host-${BRAND.slug}_my_sign_in`,

	theme: `${BRAND.slug}-account-theme`,

	language: `${BRAND.slug}-account-language`
} as const;

/** The my API, which this app's tokens are for: the server's brand.MyAPIIdentifier. */
export const MY_API = `urn:${BRAND.slug}:my-api` as const;

/** The client this app signs in as: the server's model.MyClientID. */
export const CLIENT_ID = 'my';

export const LANGUAGE_DEPENDENCY = `${BRAND.slug}:language` as const;
