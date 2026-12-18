import { describe, expect, it } from 'vitest';
import { privateUseScheme, redirectSchemeWarning } from './applications';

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

	it('warns when there is no scheme of the app’s own at all, for the browser to come back to', () => {
		expect(redirectSchemeWarning(['https://shop.example.com/cb'], [], [])).toMatch(/own scheme/);
	});

	it('leaves a scheme alone while no build is listed to hold it to', () => {
		expect(redirectSchemeWarning(['com.example.shop:/cb'], [], [])).toBeUndefined();
	});
});
