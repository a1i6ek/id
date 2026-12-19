import { describe, expect, it } from 'vitest';
import type { Application } from '#lib/api/index.js';
import type { Translate } from '#lib/i18n/index.js';
import { nameOf } from './app-name';

const t = ((key: string) => (key === 'shell.account' ? 'Аккаунт' : key)) as Translate;

const app = (over: Partial<Application>): Application => ({
	account: false,
	allow_registration: true,
	logo_url: '',
	name: 'Shop',
	privacy_url: '',
	terms_url: '',
	website_url: '',
	...over
});

describe('nameOf', () => {
	it.each([
		['an application, by the name the panel gave it', app({}), 'Shop'],
		[
			"the account app, in the reader's language",
			app({ account: true, name: 'Account' }),
			'Аккаунт'
		],
		['no application, as nothing', null, '']
	])('names %s', (_, application, want) => {
		expect(nameOf(application, t)).toBe(want);
	});
});
