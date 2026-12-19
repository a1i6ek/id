import { randomBytes } from 'node:crypto';
import { describe, expect, it } from 'vitest';
import { open, readKey, seal } from './seal';

const key = randomBytes(32);

describe('a sealed value', () => {
	it('opens to what was sealed', () => {
		expect(open(key, 'session', seal(key, 'session', { a: 1 }))).toEqual({ a: 1 });
	});

	it.each([
		['for another cookie', () => open(key, 'login', seal(key, 'session', { a: 1 }))],
		['with another key', () => open(randomBytes(32), 'session', seal(key, 'session', { a: 1 }))],
		[
			'once altered',
			() => {
				const sealed = Buffer.from(seal(key, 'session', { a: 1 }), 'base64url');
				sealed[14] ^= 1;
				return open(key, 'session', sealed.toString('base64url'));
			}
		],
		['when cut short', () => open(key, 'session', 'abc')],
		['when there is none', () => open(key, 'session', undefined)]
	])('does not open %s', (_, attempt) => {
		expect(attempt()).toBeNull();
	});
});

describe('readKey', () => {
	it('takes 32 bytes', () => {
		expect(readKey(randomBytes(32).toString('base64')).length).toBe(32);
	});

	it.each(['', 'c2hvcnQ=', randomBytes(31).toString('base64')])('refuses %j', (encoded) => {
		expect(() => readKey(encoded)).toThrow(/MY_SESSION_KEY/);
	});
});
