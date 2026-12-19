// @vitest-environment jsdom
import { createRawSnippet } from 'svelte';
import { describe, it } from 'vitest';
import { expectAccessible } from '#lib/testing/a11y.js';
import ModalPage from './ui/ModalPage.svelte';
import AuthenticatorSetup from './account/AuthenticatorSetup.svelte';
import AuthShell from './layout/AuthShell.svelte';
import BrandLogo from './layout/BrandLogo.svelte';
import SiteFooter from './layout/SiteFooter.svelte';
import SupportHelp from './layout/SupportHelp.svelte';
import Select from './ui/Select.svelte';
import Menu from './ui/Menu.svelte';
import HeaderSearch from './account/HeaderSearch.svelte';
import ThemeToggle from './layout/ThemeToggle.svelte';
import AccountMenu from './account/AccountMenu.svelte';
import ProfileIntro from './account/ProfileIntro.svelte';
import Cell from './ui/Cell.svelte';
import ErrorCard from './layout/ErrorCard.svelte';
import PasskeyAdd from './account/PasskeyAdd.svelte';
import PresenceCheck from './account/PresenceCheck.svelte';
import RecoveryCodeSheet from './account/RecoveryCodeSheet.svelte';
import SessionList from './account/SessionList.svelte';
import ConnectedApplication from './account/ConnectedApplication.svelte';
import ConnectedAppsEmpty from './account/ConnectedAppsEmpty.svelte';
import Alert from './ui/Alert.svelte';
import Button from './ui/Button.svelte';
import Checkbox from './ui/Checkbox.svelte';
import Panel from './ui/Panel.svelte';
import Badge from './ui/Badge.svelte';
import LinkButton from './ui/LinkButton.svelte';
import Note from './ui/Note.svelte';
import Skeleton from './ui/Skeleton.svelte';
import Spinner from './ui/Spinner.svelte';
import NewPasswordFields from './ui/NewPasswordFields.svelte';
import PasswordField from './ui/PasswordField.svelte';
import TextField from './ui/TextField.svelte';

const text = (words: string) => createRawSnippet(() => ({ render: () => `<span>${words}</span>` }));
const nothing = () => {};

describe('the account pages are usable without seeing them', () => {
	for (const look of ['none', 'floating'] as const)
		it(`a text field whose label is ${look === 'none' ? 'not shown' : 'floating'}`, () =>
			expectAccessible(TextField, { label: 'Email', value: '', look }));

	it('a modal page, closed', () =>
		expectAccessible(ModalPage, {
			title: 'Support',
			closeLabel: 'Close',
			children: text('How to reach us')
		}));

	it('the company logo: named, and as decoration', async () => {
		await expectAccessible(BrandLogo, { label: 'Avtotet' });
		await expectAccessible(BrandLogo, {});
	});

	it('the sign-in frame, under the company logo', () =>
		expectAccessible(
			AuthShell,
			{
				languages: [
					{ code: 'en', name: 'English', native_name: 'English' },
					{ code: 'ru', name: 'Russian', native_name: 'Русский' }
				],
				language: 'en',
				organization: null,
				children: text('Sign in')
			},
			{ page: true }
		));

	for (const status of [404, 403, 500])
		it(`an error page for a ${status}`, () => expectAccessible(ErrorCard, { status }));

	it('a text field', () => expectAccessible(TextField, { label: 'Email', value: '' }));

	it('a text field with a hint and an error', () =>
		expectAccessible(TextField, {
			label: 'Code',
			value: '12',
			hint: 'Six digits',
			error: 'That code is not right'
		}));

	it('a password field', () =>
		expectAccessible(PasswordField, { label: 'Password', value: 'secret' }));

	it('the help button under the sign-in box', () =>
		expectAccessible(SupportHelp, {
			organization: {
				name: 'Avtotet',
				support_email: 'support@example.com',
				support_phone: '+996 555 555 555'
			} as never
		}));

	it('a header menu, closed', () =>
		expectAccessible(Menu, {
			label: 'Theme',
			icon: 'ri-sun-line',
			items: [
				{ label: 'Light', checked: true },
				{ label: 'Dark', checked: false }
			]
		}));

	it('the theme switch', () => expectAccessible(ThemeToggle, {}));

	it('the settings search', () => expectAccessible(HeaderSearch, {}));

	it('the custom select', () =>
		expectAccessible(Select, {
			options: [
				{ value: 'en', label: 'English' },
				{ value: 'ru', label: 'Русский', hint: 'Russian' }
			],
			value: 'en',
			label: 'Language'
		}));

	it("the organisation's footer", () =>
		expectAccessible(
			SiteFooter,
			{
				organization: {
					name: 'Avtotet',
					support_email: 'support@example.com',
					support_phone: '+996 555 555 555',
					terms_url: 'https://example.com/terms',
					privacy_url: 'https://example.com/privacy'
				} as never
			},
			{ page: true }
		));

	it('a button', () => expectAccessible(Button, { children: text('Continue') }));

	it('who the account is', () =>
		expectAccessible(ProfileIntro, {
			user: {
				id: '1',
				email: 'ada@example.com',
				first_name: 'Ada',
				last_name: 'Lovelace',
				email_verified: false,
				created_at: '',
				last_login_at: null
			} as never,
			twoStep: null
		}));

	it('an account with a phone number and no address', () =>
		expectAccessible(ProfileIntro, {
			user: {
				id: '1',
				email: '',
				email_verified: false,
				phone: '+996555123456',
				phone_verified: true,
				username: 'ada',
				first_name: '',
				last_name: '',
				created_at: '',
				last_login_at: null,
				avatar: ''
			},
			twoStep: null
		}));

	it('an account with a picture, which can be changed or removed', () =>
		expectAccessible(ProfileIntro, {
			user: {
				id: '1',
				email: 'ada@example.com',
				email_verified: true,
				phone: '',
				phone_verified: false,
				username: 'ada',
				first_name: 'Ada',
				last_name: 'Lovelace',
				created_at: '',
				last_login_at: null,
				avatar: '0123456789abcdef'
			},
			twoStep: null
		}));

	it('an account whose second step is off, asked to turn it on', () =>
		expectAccessible(ProfileIntro, {
			user: {
				id: '1',
				email: '',
				email_verified: false,
				phone: '+996555123456',
				phone_verified: true,
				username: 'ada',
				first_name: 'Ada',
				last_name: '',
				created_at: '',
				last_login_at: null
			} as never,
			twoStep: { enabled: false, offered: true } as never
		}));

	it('the account menu behind the avatar', () =>
		expectAccessible(AccountMenu, {
			user: {
				id: '1',
				email: 'ada@example.com',
				first_name: 'Ada',
				last_name: 'Lovelace',
				username: 'ada',
				created_at: '',
				last_login_at: null
			} as never
		}));

	it('a row of the profile, with its action', () =>
		expectAccessible(Cell, {
			icon: 'ri-user-line',
			label: 'Name',
			hint: 'As applications see it.',
			after: text('Edit'),
			children: text('Ada Lovelace')
		}));

	it('a button that is waiting', () =>
		expectAccessible(Button, { loading: true, children: text('Saving') }));

	it('a button in every variant', async () => {
		for (const variant of ['solid', 'subtle', 'outline', 'ghost', 'plain', 'link'] as const)
			await expectAccessible(Button, {
				variant,
				colorPalette: 'danger' as const,
				children: text('Remove')
			});
	});

	it('a link shaped like a button', () =>
		expectAccessible(LinkButton, { href: '/next', block: true, children: text('Continue') }));

	it('a disabled link shaped like a button', () =>
		expectAccessible(LinkButton, { href: '/next', disabled: true, children: text('Continue') }));

	it('a panel with a description, a status and actions', () =>
		expectAccessible(Panel, {
			title: 'Password',
			description: 'Changing it signs you out elsewhere',
			icon: 'ri-lock-line',
			meta: text('On'),
			footer: text('Save'),
			children: text('Fields')
		}));

	it('a panel whose list meets its edges', () =>
		expectAccessible(Panel, { title: 'Sessions', flush: true, children: text('Rows') }));

	it('a checkbox with a remark under it', () =>
		expectAccessible(Checkbox, { checked: true, children: text('Stay signed in') }));

	it('a disabled checkbox', () =>
		expectAccessible(Checkbox, { checked: false, disabled: true, children: text('Remember') }));

	it('a field nobody may change', () =>
		expectAccessible(TextField, { label: 'Email', value: 'ada@example.com', readonly: true }));

	it('a password field that was refused, with a way out', () =>
		expectAccessible(PasswordField, {
			label: 'Password',
			value: 'x',
			error: 'That is not right',
			aside: { label: 'Forgot password?', href: '/forgot-password' }
		}));

	it('a spinner that says what it waits for', () =>
		expectAccessible(Spinner, { label: 'Loading', size: 'lg' }));

	it('the shape of what is loading', () => expectAccessible(Skeleton, { lines: 3 }));

	it('a badge with an icon', () =>
		expectAccessible(Badge, {
			tone: 'success',
			icon: 'ri-check-line',
			children: text('Verified')
		}));

	it('an alert in every tone', async () => {
		for (const tone of ['danger', 'warning', 'info', 'success'] as const)
			await expectAccessible(Alert, { tone, children: text('Something happened') });
	});

	it('a note', () =>
		expectAccessible(Note, { boxed: true, align: 'center', children: text('Hint') }));

	it('an alert', () => expectAccessible(Alert, { tone: 'warning', children: text('Careful') }));

	it('recovery codes shown once', () =>
		expectAccessible(RecoveryCodeSheet, {
			codes: ['abcde-fghjk', 'mnpqr-stuvw'],
			ondone: nothing
		}));

	it('an authenticator being set up', () =>
		expectAccessible(AuthenticatorSetup, {
			begin: () => new Promise(nothing),
			confirm: () => new Promise(nothing),
			onadded: nothing,
			oncancel: nothing
		}));

	it('a passkey being added', () =>
		expectAccessible(PasskeyAdd, {
			begin: () => new Promise(nothing),
			finish: () => new Promise(nothing),
			onadded: nothing,
			oncancel: nothing
		}));

	it('a password asked before a change', () =>
		expectAccessible(PresenceCheck, {
			asksPassword: true,
			confirm: 'Remove',
			onconfirm: nothing,
			oncancel: nothing
		}));

	it('an application connected to the account', () =>
		expectAccessible(ConnectedApplication, {
			application: {
				client_id: 'shop',
				name: 'Demo Shop',
				logo_url: '',
				website_url: 'https://shop.example.com',
				scopes: ['openid', 'profile', 'email', 'offline_access'],
				authorized_at: '2026-11-10T10:00:00Z',
				last_used_at: '2026-12-20T08:00:00Z'
			},
			timezone: 'UTC'
		}));

	it('no application connected yet', () => expectAccessible(ConnectedAppsEmpty, {}));

	it('the list of devices signed in', () =>
		expectAccessible(SessionList, {
			timezone: 'UTC',
			sessions: [
				{
					id: '1',
					ip: '203.0.113.7',
					user_agent: 'Mozilla/5.0 (Macintosh) Chrome/140.0',
					signed_in_at: '2026-10-01T10:00:00Z',
					expires_at: '2026-11-01T10:00:00Z',
					current: true
				},
				{
					id: '2',
					ip: '',
					user_agent: '',
					signed_in_at: '2026-10-02T10:00:00Z',
					expires_at: '2026-11-02T10:00:00Z',
					current: false
				}
			]
		}));

	it('a new password, typed twice, with its rules', () =>
		expectAccessible(NewPasswordFields, {
			password: 'a-long-enough-one',
			confirm: 'a-long-enough-on'
		}));
});
