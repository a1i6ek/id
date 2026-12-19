/**
 * The my API's types: what it answers, and what it is sent. The server's tests
 * (types_test.go) hold each answer to the fields its type has here, so change both together.
 */

export type Application = {
	allow_registration: boolean;
	logo_url: string;
	name: string;
	privacy_url: string;
	terms_url: string;
	website_url: string;
};

export type Organization = {
	/** The app logo, on this app's own origin; "" while there is none. */
	logo_url: string;
	name: string;
	privacy_url: string;
	support_email: string;
	support_phone: string;
	terms_url: string;
	timezone: string;
};

export type LoginStep =
	'identifier' | 'password' | 'social' | 'email_code' | 'phone_code' | 'totp' | 'terms' | 'consent';

/**
 * What these pages may offer, from the application's login flow or the default. The server
 * enforces it regardless.
 */
export type LoginOptions = {
	allow_email_change: boolean;
	allow_password_reset: boolean;
	allow_registration: boolean;
	allow_sign_in: boolean;
	/** How a code can be sent to a phone, in the order to offer them; empty without the phone step. */
	phone_channels: PhoneChannel[];
	/** The countries (ISO codes, such as KG) whose numbers may sign in; empty for every one. */
	phone_countries: string[];
	/** The country the number field starts on; "" to let the page choose. */
	phone_default_country: string;
	steps: LoginStep[];
};

export type PhoneChannel = 'telegram' | 'whatsapp';

export type PublicLanguage = {
	code: string;
	name: string;
	native_name: string;
};

export type Factor = {
	added_at: string;
	id: string;
	label: string;
	last_used_at: string | null;
};

export type TwoStep = {
	/** Whether removing a factor, or new recovery codes, ask for the password. */
	asks_password: boolean;
	authenticator: Factor | null;
	enabled: boolean;
	/** Whether factors may be added here; one already on can always be removed. */
	offered: boolean;
	passkeys: Factor[];
	recovery_codes_left: number;
};

/** Recovery codes, the one time they are shown; empty when none were made. */
export type RecoveryCodes = {
	recovery_codes: string[] | null;
};

/** An authenticator being set up: the key, and the address its QR code draws. */
export type AuthenticatorSecret = {
	secret: string;
	uri: string;
};

export type User = {
	/** The picture's version, "" for none: the picture is at /api/v1/my/avatar?v=<version>. */
	avatar: string;
	created_at: string;
	email: string;
	email_verified: boolean;
	first_name: string;
	id: string;
	last_login_at: string | null;
	last_name: string;
	/** In international form, "" for none. An account has an email, a phone, or both. */
	phone: string;
	phone_verified: boolean;
	/** A handle others see, never signed in with; "" for none. */
	username: string;
};

export type Session = {
	current: boolean;
	expires_at: string;
	id: string;
	ip: string;
	signed_in_at: string;
	user_agent: string;
};

export type ConnectedApplication = {
	authorized_at: string;
	client_id: string;
	last_used_at: string;
	logo_url: string;
	name: string;
	scopes: string[];
	website_url: string;
};
