// @vitest-environment jsdom
import { createRawSnippet } from 'svelte';
import { describe, it } from 'vitest';
import { expectAccessible } from '#lib/testing/a11y.js';
import AuthenticatorSetup from './factors/AuthenticatorSetup.svelte';
import AuthShell from './layout/AuthShell.svelte';
import BrandLogo from './layout/BrandLogo.svelte';
import PageProgress from './layout/PageProgress.svelte';
import SiteFooter from './layout/SiteFooter.svelte';
import SupportHelp from './layout/SupportHelp.svelte';
import Select from './ui/Select.svelte';
import SegmentedControl from './ui/SegmentedControl.svelte';
import Decision from './auth/Decision.svelte';
import ErrorCard from './auth/ErrorCard.svelte';
import AuthCard from './auth/AuthCard.svelte';
import DeviceCodeField from './auth/DeviceCodeField.svelte';
import DeviceOrigin from './auth/DeviceOrigin.svelte';
import LegalLinkList from './auth/LegalLinkList.svelte';
import ChannelPicker from './auth/ChannelPicker.svelte';
import PhoneCodeForm from './auth/PhoneCodeForm.svelte';
import IdentifierField from './ui/IdentifierField.svelte';
import PasskeyAdd from './factors/PasskeyAdd.svelte';
import RecoveryCodeSheet from './factors/RecoveryCodeSheet.svelte';
import ScopeList from './auth/ScopeList.svelte';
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
import PasswordRules from './ui/PasswordRules.svelte';
import TextField from './ui/TextField.svelte';

const text = (words: string) => createRawSnippet(() => ({ render: () => `<span>${words}</span>` }));
const nothing = () => {};

describe('the sign-in pages are usable without seeing them', () => {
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

	it('a later sign-in step, with its back arrow and the consent line', () =>
		expectAccessible(
			AuthCard,
			{
				title: 'Check your email',
				children: text('The code'),
				onback: nothing,
				consent: 'Continue',
				organization: {
					name: 'Avtotet',
					terms_url: 'https://example.com/terms',
					privacy_url: 'https://example.com/privacy'
				} as never
			},
			{ page: true }
		));

	it('the phone and email tabs', () =>
		expectAccessible(SegmentedControl, {
			options: [
				{ value: 'phone', label: 'Phone', icon: 'ri-smartphone-line' },
				{ value: 'email', label: 'Email', icon: 'ri-mail-line' }
			],
			value: 'phone',
			label: 'How you sign in'
		}));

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

	it('the page progress bar, while nothing loads', () => expectAccessible(PageProgress, {}));

	it('a button', () => expectAccessible(Button, { children: text('Continue') }));

	it('a choice of where to send the code', () =>
		expectAccessible(ChannelPicker, { channels: ['telegram', 'whatsapp'], value: 'telegram' }));

	it('a code sent to a phone, with ways to send another', () =>
		expectAccessible(PhoneCodeForm, {
			challenge: {
				attempts_left: 5,
				channel: 'telegram',
				channels: ['telegram', 'whatsapp'],
				expires_at: '',
				handle: 'h',
				phone: '+996 *** *** 456',
				resend_after: 0,
				code_length: 6
			},
			application: null,
			organization: null,
			onsignedin: nothing,
			onrestart: nothing,
			onchange: nothing
		}));

	it('one field for a number or an address, holding a number', () =>
		expectAccessible(IdentifierField, {
			label: 'Phone number or email',
			value: '+996555123456',
			accepts: 'either',
			hint: 'We send a sign-in code to it.'
		}));

	it('one field for a number or an address, holding an address', () =>
		expectAccessible(IdentifierField, {
			label: 'Phone number or email',
			value: 'ada@example.com',
			accepts: 'either'
		}));

	it('a phone number field with every country', () =>
		expectAccessible(IdentifierField, { label: 'Phone number', value: '+996555123456' }));

	it('a phone number field for one country', () =>
		expectAccessible(IdentifierField, {
			label: 'Phone number',
			value: '',
			countries: ['KG'],
			hint: 'We send a code to it.'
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

	it('a yes or no answer', () =>
		expectAccessible(Decision, { yes: 'Allow', no: 'Deny', onanswer: nothing }));

	it('what an application asks for, with what it would get', () =>
		expectAccessible(ScopeList, {
			scopes: [
				{ name: 'openid', description: '' },
				{ name: 'profile', description: '' },
				{ name: 'email', description: '' },
				{ name: 'phone', description: '' },
				{ name: 'orders.read', description: 'Read your orders', api: 'Shop' }
			],
			user: {
				id: '1',
				created_at: '2026-01-01T00:00:00Z',
				last_login_at: null,
				first_name: 'Ada',
				last_name: 'Lovelace',
				username: 'ada',
				email: '',
				email_verified: false,
				phone: '+996555123456',
				phone_verified: true
			}
		}));

	it('the terms to accept', () =>
		expectAccessible(LegalLinkList, {
			links: [
				{ label: 'Terms of service', href: 'https://example.com/terms' },
				{ label: 'Privacy policy', href: 'https://example.com/privacy' }
			]
		}));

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

	it('a device code, in two groups of four', () =>
		expectAccessible(DeviceCodeField, { label: 'Code', value: 'BCDF-GH', hint: 'Like BCDF-GHJK' }));

	it('where a device asked from', () =>
		expectAccessible(DeviceOrigin, {
			origin: {
				ip: '203.0.113.7',
				user_agent: 'Mozilla/5.0 (Macintosh) Chrome/140.0',
				at: '2026-11-22T10:00:00Z'
			}
		}));

	it("a new password's rules, some met and some not", () =>
		expectAccessible(PasswordRules, { id: 'rules', password: 'short', confirm: 'short' }));

	it('a new password, typed twice, with its rules', () =>
		expectAccessible(NewPasswordFields, {
			password: 'a-long-enough-one',
			confirm: 'a-long-enough-on'
		}));
});
