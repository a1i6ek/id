import { describe, expect, it } from 'vitest';
import { kindOf, looksLikeAddress } from './identifier';

describe('kindOf', () => {
	it.each([
		['a number', '555 123 456', 'phone'],
		['an international number', '+996 (555) 12-34-56', 'phone'],
		['a number with 00', '00996555123456', 'phone'],
		['an address', 'ada@example.com', 'email'],
		['the start of an address', 'ada', 'email'],
		['digits and a letter', '555a', 'email'],
		['digits before an @', '555@example.com', 'email'],
		['nothing yet', '  ', null]
	] as const)('reads %s', (_, text, kind) => {
		expect(kindOf(text, 'either')).toBe(kind);
	});

	it('takes only what the field accepts', () => {
		expect(kindOf('ada', 'phone')).toBe('phone');
		expect(kindOf('555', 'email')).toBe('email');
	});
});

describe('looksLikeAddress', () => {
	it.each([
		['an address', 'ada@example.com', true],
		['no domain', 'ada@', false],
		['no dot in the domain', 'ada@example', false],
		['a space', 'ada @example.com', false]
	] as const)('%s', (_, text, looks) => {
		expect(looksLikeAddress(text)).toBe(looks);
	});
});
