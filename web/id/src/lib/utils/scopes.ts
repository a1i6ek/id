import { parsePhoneNumberFromString } from 'libphonenumber-js';

type Holder = {
	first_name: string;
	last_name: string;
	email: string;
	phone: string;
	username: string;
};

/**
 * What allowing a standard scope hands the application from this account, as the ID token
 * carries it (`model.idClaims`): `profile` its name (else its username), `email` and `phone`
 * the address and number. "" where the account has none, so nothing is sent; null for a scope
 * that shares no value of the account's.
 */
export function sharedValue(scope: string, user: Holder): string | null {
	switch (scope) {
		case 'profile':
			return (
				`${user.first_name} ${user.last_name}`.trim() || (user.username ? `@${user.username}` : '')
			);
		case 'email':
			return user.email;
		case 'phone':
			return user.phone
				? (parsePhoneNumberFromString(user.phone)?.formatInternational() ?? user.phone)
				: '';
		default:
			return null;
	}
}
