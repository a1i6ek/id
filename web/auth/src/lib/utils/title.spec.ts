import { describe, expect, it } from 'vitest';
import { pageTitle } from './title';

describe('the page title', () => {
	it.each([
		['the page, then the organisation', ['Sign in'], 'Avtotet', 'Sign in · Avtotet'],
		['the application between', ['Sign in', 'Shop'], 'Avtotet', 'Sign in · Shop · Avtotet'],
		['no organisation yet', ['Sign in', 'Shop'], undefined, 'Sign in · Shop'],
		[
			'an application named as the organisation, once',
			['Sign in', 'Avtotet'],
			'Avtotet',
			'Sign in · Avtotet'
		],
		['empty parts left out', ['Sign in', null, '  '], ' Avtotet ', 'Sign in · Avtotet']
	] as const)('%s', (_, parts, organization, want) => {
		expect(pageTitle([...parts], organization)).toBe(want);
	});
});
