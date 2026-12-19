import { describe, expect, it } from 'vitest';
import { sharedValue } from './scopes';

const person = {
	first_name: 'Ada',
	last_name: 'Lovelace',
	email: 'ada@example.com',
	phone: '+996555123456',
	username: 'ada'
};
const bare = { first_name: '', last_name: '', email: '', phone: '', username: '' };

describe('sharedValue', () => {
	const cases: [string, string, typeof person, string | null][] = [
		['the full name for profile', 'profile', person, 'Ada Lovelace'],
		['the username where there is no name', 'profile', { ...bare, username: 'ada' }, '@ada'],
		['nothing for profile with neither', 'profile', bare, ''],
		['the address for email', 'email', person, 'ada@example.com'],
		['nothing for email without an address', 'email', bare, ''],
		['the number, grouped, for phone', 'phone', person, '+996 555 123 456'],
		['nothing for phone without a number', 'phone', bare, ''],
		['no value for openid', 'openid', person, null],
		['no value for an API scope', 'orders.read', person, null]
	];

	it.each(cases)('gives %s', (_, scope, user, expected) => {
		expect(sharedValue(scope, user)).toBe(expected);
	});
});
