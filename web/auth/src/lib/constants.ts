/** How long a remembered choice (language, theme) lasts, in seconds. */
export const ONE_YEAR = 60 * 60 * 24 * 365;

/**
 * The lengths the API accepts (internal/http/login/request.go, and
 * model.MinUserPasswordLength and MaxPasswordLength, which
 * TestThePagesKnowThePasswordLengths holds these to). The server checks them
 * regardless; the pages use them so a form says so before it is sent.
 */
export const LIMITS = {
	name: 100,
	email: 255,
	/** As typed, spaces and brackets included; kept as at most 15 digits. */
	phone: 32,
	/** One field's address or number: an address's limit. */
	identifier: 255,
	code: 16,
	passwordMin: 12,
	passwordMax: 128
} as const;
