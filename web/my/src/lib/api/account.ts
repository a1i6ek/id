import type { PublicKeyCredentialCreationOptionsJSON } from '@simplewebauthn/browser';
import { request, type Fetch } from './client';
import type {
	AuthenticatorSecret,
	ConnectedApplication,
	LoginOptions,
	Organization,
	PublicLanguage,
	RecoveryCodes,
	Session,
	TwoStep,
	User
} from './types';

const encode = encodeURIComponent;

/** The sign-in pages' public settings, which every page here reads too: read at the auth API,
    without a session. */
export const signIn = {
	organization: (fetch?: Fetch) =>
		request<{ organization: Organization }>('/auth/organization', { fetch }),

	languages: (fetch?: Fetch) =>
		request<{ languages: PublicLanguage[]; default: string }>('/auth/languages', { fetch }),

	languageText: (code: string, fetch?: Fetch) =>
		request<{ language: PublicLanguage; messages: Record<string, string> }>(
			`/auth/languages/${encode(code)}`,
			{ fetch }
		),

	loginOptions: (fetch?: Fetch) =>
		request<{ login: LoginOptions }>('/auth/login-options', { fetch })
};

/** Signs out here and at the issuer: `location` is the issuer's logout, which comes back here. */
export async function signOut(): Promise<string> {
	const response = await fetch('/auth/logout', { method: 'POST', credentials: 'same-origin' });
	const body = (await response.json().catch(() => ({}))) as { location?: unknown };
	return typeof body.location === 'string' ? body.location : '/';
}

export const account = {
	me: (fetch?: Fetch) => request<{ user: User }>('/my/me', { fetch }),

	updateProfile: (body: { first_name: string; last_name: string }) =>
		request<{ user: User }>('/my/me', { method: 'PATCH', body }),

	/** A PNG or JPEG, base64, at most 512 KB. */
	setAvatar: (data: string) =>
		request<{ user: User }>('/my/avatar', { method: 'PUT', body: { data } }),

	removeAvatar: () => request<{ user: User }>('/my/avatar', { method: 'DELETE' }),

	changePassword: (body: { current_password: string; new_password: string }) =>
		request<{ status: string }>('/my/password', { method: 'POST', body }),

	changeEmail: (body: { email: string; current_password: string }) =>
		request<{ status: string }>('/my/email', { method: 'POST', body }),

	sessions: (fetch?: Fetch) => request<{ sessions: Session[] }>('/my/sessions', { fetch }),

	twoStep: (fetch?: Fetch) => request<{ two_step: TwoStep }>('/my/two-step', { fetch }),

	beginAuthenticator: (currentPassword: string) =>
		request<{ authenticator: AuthenticatorSecret }>('/my/two-step/authenticator', {
			method: 'POST',
			body: { current_password: currentPassword }
		}),

	confirmAuthenticator: (code: string) =>
		request<RecoveryCodes>('/my/two-step/authenticator/confirm', {
			method: 'POST',
			body: { code }
		}),

	beginPasskey: (currentPassword: string) =>
		request<{ passkey: PublicKeyCredentialCreationOptionsJSON }>('/my/two-step/passkeys', {
			method: 'POST',
			body: { current_password: currentPassword }
		}),

	finishPasskey: (body: { label: string; response: unknown }) =>
		request<RecoveryCodes>('/my/two-step/passkeys/finish', { method: 'POST', body }),

	removeFactor: (id: string, currentPassword: string) =>
		request<void>(`/my/two-step/factors/${encodeURIComponent(id)}`, {
			method: 'DELETE',
			body: { current_password: currentPassword }
		}),

	newRecoveryCodes: (currentPassword: string) =>
		request<RecoveryCodes>('/my/two-step/recovery-codes', {
			method: 'POST',
			body: { current_password: currentPassword }
		}),

	endSession: (id: string) => request<void>(`/my/sessions/${encode(id)}`, { method: 'DELETE' }),

	applications: (fetch?: Fetch) =>
		request<{ applications: ConnectedApplication[] }>('/my/connected-applications', {
			fetch
		}),

	disconnect: (clientId: string) =>
		request<void>(`/my/connected-applications/${encode(clientId)}`, { method: 'DELETE' })
};
