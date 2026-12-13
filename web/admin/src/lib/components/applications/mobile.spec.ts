import { describe, expect, it } from 'vitest';
import { buildChoices, privateUseScheme, redirectSchemeWarning } from './applications';

describe('a mobile app’s own scheme (RFC 8252 §7.1)', () => {
	it.each([
		['com.example.shop:/oauth2redirect', 'com.example.shop'],
		['COM.Example.Shop:/cb', 'com.example.shop'],
		['https://shop.example.com/cb', ''],
		['exp://192.168.1.2:8081', ''],
		['myapp:/cb', ''],
		['not a uri', '']
	])('%s has the scheme %j', (uri, scheme) => {
		expect(privateUseScheme(uri)).toBe(scheme);
	});

	it('says nothing when a scheme is a package, or the reverse domain above one', () => {
		expect(
			redirectSchemeWarning(['com.example.shop:/cb'], ['com.example.shop'], [])
		).toBeUndefined();
		expect(redirectSchemeWarning(['com.example:/cb'], ['com.example.shop'], [])).toBeUndefined();
		expect(
			redirectSchemeWarning(['com.example.shop:/cb'], [], ['ABCDE12345.com.example.shop'])
		).toBeUndefined();
	});

	it('warns when no scheme is any build’s, naming one that would be', () => {
		expect(redirectSchemeWarning(['com.other:/cb'], ['com.example.shop'], [])).toMatch(
			/com\.example\.shop:\/oauth2redirect/
		);
		expect(redirectSchemeWarning(['com.examples:/cb'], ['com.example.shop'], [])).toMatch(
			/RFC 8252/
		);
	});

	it('warns when there is no scheme of the app’s own at all, which the export needs', () => {
		expect(redirectSchemeWarning(['https://shop.example.com/cb'], [], [])).toMatch(/config\.json/);
	});

	it('leaves a scheme alone while no build is listed to hold it to', () => {
		expect(redirectSchemeWarning(['com.example.shop:/cb'], [], [])).toBeUndefined();
	});
});

describe('the builds config.json is exported for', () => {
	it('offers each once, in the order listed', () => {
		expect(buildChoices(['com.example.shop', 'com.example.shop.dev', 'com.example.shop'])).toEqual([
			{ value: 'com.example.shop', label: 'com.example.shop' },
			{ value: 'com.example.shop.dev', label: 'com.example.shop.dev' }
		]);
	});
});
