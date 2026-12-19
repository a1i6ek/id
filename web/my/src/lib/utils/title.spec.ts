import { describe, expect, it } from 'vitest';
import { pageTitle } from './title';

describe('the page title', () => {
	it.each([
		['the page, then the organisation', 'Sign in', 'Avtotet', 'Sign in · Avtotet'],
		['no organisation yet', 'Sign in', undefined, 'Sign in'],
		['a page named as the organisation, once', 'Avtotet', 'Avtotet', 'Avtotet'],
		['no name, the organisation alone', '  ', ' Avtotet ', 'Avtotet']
	] as const)('%s', (_, name, organization, want) => {
		expect(pageTitle(name, organization)).toBe(want);
	});
});
