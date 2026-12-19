import type {
	PublicKeyCredentialCreationOptionsJSON,
	PublicKeyCredentialRequestOptionsJSON
} from '@simplewebauthn/browser';
import { request, type Fetch } from './client';
import type {
	Application,
	AuthenticatorSecret,
	CodeChallenge,
	PhoneChallenge,
	PhoneChannel,
	ConsentPage,
	DevicePage,
	LoginOptions,
	Organization,
	PublicLanguage,
	RegisterInput,
	SSOConnection,
	SecondFactorAnswer,
	SecondFactorChallenge,
	SignInRequest,
	SignedIn,
	SignedInUser,
	SocialProvider,
	Started,
	StepAnswer
} from './types';

const encode = encodeURIComponent;

export const signIn = {
	request: (handle: string, fetch?: Fetch) =>
		request<SignInRequest>(`/auth/requests/${encode(handle)}`, { fetch }),

	application: (clientId: string, fetch?: Fetch) =>
		request<{ application: Application }>(`/auth/applications/${encode(clientId)}`, { fetch }),

	organization: (fetch?: Fetch) =>
		request<{ organization: Organization }>('/auth/organization', { fetch }),

	socialProviders: (fetch?: Fetch) =>
		request<{ providers: SocialProvider[] }>('/auth/social-providers', { fetch }),

	ssoConnections: (fetch?: Fetch) =>
		request<{ connections: SSOConnection[]; available: boolean }>('/auth/sso', { fetch }),

	discoverSSO: (email: string) =>
		request<{ connection: SSOConnection; enforced: boolean }>('/auth/sso/discover', {
			method: 'POST',
			body: { email }
		}),

	languages: (fetch?: Fetch) =>
		request<{ languages: PublicLanguage[]; default: string }>('/auth/languages', { fetch }),

	languageText: (code: string, fetch?: Fetch) =>
		request<{ language: PublicLanguage; messages: Record<string, string> }>(
			`/auth/languages/${encodeURIComponent(code)}`,
			{ fetch }
		),

	loginOptions: (handle: string, fetch?: Fetch) =>
		request<{ login: LoginOptions }>(
			handle ? `/auth/login-options?request=${encode(handle)}` : '/auth/login-options',
			{ fetch }
		),

	login: (body: { request: string; email: string; password: string }) =>
		request<SignedIn>('/auth/login', { method: 'POST', body }),

	register: (body: RegisterInput) => request<SignedIn>('/auth/register', { method: 'POST', body }),

	/** Starts a code sign-in from the one field: an address gets an emailed code, a number one by
	    the channel picked (the first set up when none is). The server decides which it is. */
	start: (body: { request: string; identifier: string; channel?: PhoneChannel }) =>
		request<Started>('/auth/login/start', { method: 'POST', body }),

	code: (body: { handle: string; code: string; accept_terms: boolean }) =>
		request<SignedIn>('/auth/login/code', { method: 'POST', body }),

	resendCode: (body: { handle: string }) =>
		request<{ code: CodeChallenge }>('/auth/login/code/resend', { method: 'POST', body }),

	phoneCode: (body: { handle: string; code: string; accept_terms: boolean }) =>
		request<SignedIn>('/auth/login/phone/code', { method: 'POST', body }),

	resendPhoneCode: (body: { handle: string; channel: PhoneChannel }) =>
		request<{ phone: PhoneChallenge }>('/auth/login/phone/resend', { method: 'POST', body }),

	forgotPassword: (body: { request: string; email: string; language: string }) =>
		request<{ status: string }>('/auth/forgot-password', { method: 'POST', body }),

	checkReset: (token: string, fetch?: Fetch) =>
		request<{ valid: boolean }>(`/auth/reset-password?token=${encode(token)}`, { fetch }),

	resetPassword: (body: { token: string; password: string }) =>
		request<{ status: string }>('/auth/reset-password', { method: 'POST', body }),

	verifyEmail: (body: { token: string; password?: string }) =>
		request<{ status: string }>('/auth/verify-email', { method: 'POST', body }),

	consent: (handle: string, fetch?: Fetch) =>
		request<{ consent: ConsentPage }>(`/auth/consent?request=${encode(handle)}`, { fetch }),

	answerConsent: (body: StepAnswer) =>
		request<{ redirect_to: string }>('/auth/consent', { method: 'POST', body }),

	answerAgreements: (body: StepAnswer) =>
		request<{ redirect_to: string }>('/auth/agreements', { method: 'POST', body }),

	beginPasskey: (body: { request: string }) =>
		request<{ handle: string; passkey: PublicKeyCredentialRequestOptionsJSON }>(
			'/auth/login/passkey',
			{ method: 'POST', body }
		),

	finishPasskey: (body: { handle: string; response: unknown }) =>
		request<SignedIn>('/auth/login/passkey/finish', { method: 'POST', body }),

	secondFactor: (fetch?: Fetch) =>
		request<{ second_factor: SecondFactorChallenge }>('/auth/login/second-factor', { fetch }),

	submitSecondFactor: (body: SecondFactorAnswer) =>
		request<SignedIn>('/auth/login/second-factor', { method: 'POST', body }),

	/** Setting up a first factor while signing in, for an application that requires one; the
	    waiting sign-in's cookie names whose. */
	beginEnrolAuthenticator: () =>
		request<{ authenticator: AuthenticatorSecret }>('/auth/login/second-factor/authenticator', {
			method: 'POST'
		}),

	confirmEnrolAuthenticator: (code: string) =>
		request<SignedIn>('/auth/login/second-factor/authenticator/confirm', {
			method: 'POST',
			body: { code }
		}),

	beginEnrolPasskey: () =>
		request<{ passkey: PublicKeyCredentialCreationOptionsJSON }>(
			'/auth/login/second-factor/passkeys',
			{ method: 'POST' }
		),

	finishEnrolPasskey: (body: { label: string; response: unknown }) =>
		request<SignedIn>('/auth/login/second-factor/passkeys/finish', { method: 'POST', body }),

	/** Gives up the waiting sign-in ("Not now"); `redirect_to` is the application, told the
	    person did not continue, or the account page. */
	leaveSecondFactor: () => request<SignedIn>('/auth/login/second-factor/leave', { method: 'POST' }),

	/** Signs this browser out. The confirmation page passes on what the
	    application's logout named; `location` is where the server says to go. */
	logout: (body?: {
		client_id: string;
		post_logout_redirect_uri: string;
		state: string;
		ui_locales: string;
	}) => request<{ status: string; location: string }>('/auth/logout', { method: 'POST', body })
};

/** The steps of a sign-in that need this browser signed in here. */
export const account = {
	/** Who the sign-in pages greet: the browser's session, or a 401 for none. */
	me: (fetch?: Fetch) => request<{ user: SignedInUser }>('/auth/me', { fetch }),

	device: (userCode: string, fetch?: Fetch) =>
		request<{ device: DevicePage }>(`/auth/device?user_code=${encode(userCode)}`, { fetch }),

	answerDevice: (body: { user_code: string; yes: boolean; accept_terms: boolean }) =>
		request<void>('/auth/device', { method: 'POST', body }),

	/** Starts a step-up of this session for the application a device asks for; `second_factor`
	    when the second-factor page is to finish it. */
	stepUp: (userCode: string) =>
		request<SignedIn>('/auth/step-up', { method: 'POST', body: { user_code: userCode } })
};
