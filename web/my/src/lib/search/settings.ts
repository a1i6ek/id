import type { Translate } from '#lib/i18n/index.js';

export type SettingsPage = '' | 'security' | 'applications';

/** One thing a person may look for: a section of a page, by the words it is found with. */
type Entry = {
	/** Its title, and the page it is on. */
	title: string;
	page: SettingsPage;
	/** The section's id on that page; none for the page itself. */
	section?: string;
	icon: string;
	/** What else it is found by: the fields in it. */
	words: string[];
};

const ENTRIES: Entry[] = [
	{
		title: 'profile.personal_title',
		page: '',
		section: 'personal',
		icon: 'ri-user-line',
		words: ['profile.name', 'field.first_name', 'field.last_name', 'profile.username']
	},
	{
		title: 'profile.sign_in_title',
		page: '',
		section: 'sign-in',
		icon: 'ri-at-line',
		words: ['field.email', 'field.phone']
	},
	{
		title: 'profile.details_title',
		page: '',
		section: 'details',
		icon: 'ri-information-line',
		words: ['profile.account_id', 'profile.member_since', 'profile.last_sign_in']
	},
	{
		title: 'security.password_title',
		page: 'security',
		section: 'password',
		icon: 'ri-lock-password-line',
		words: ['field.password', 'field.new_password']
	},
	{
		title: 'security.two_step_title',
		page: 'security',
		section: 'two-step',
		icon: 'ri-shield-check-line',
		words: ['security.authenticator_title', 'security.passkeys_title', 'security.recovery_title']
	},
	{
		title: 'security.sessions_title',
		page: 'security',
		section: 'sessions',
		icon: 'ri-computer-line',
		words: []
	},
	{
		title: 'apps.title',
		page: 'applications',
		icon: 'ri-apps-line',
		words: []
	}
];

const PAGE_NAMES: Record<SettingsPage, string> = {
	'': 'account.profile',
	security: 'account.security',
	applications: 'account.applications'
};

export type SettingsMatch = {
	title: string;
	/** The page it is on, said under it. */
	where: string;
	page: SettingsPage;
	section?: string;
	icon: string;
};

/** The sections whose title, page or fields hold every word typed, in the reader's language;
    nothing for nothing typed. A title that starts with what was typed comes first. */
export function searchSettings(query: string, t: Translate): SettingsMatch[] {
	const words = query.toLocaleLowerCase().split(/\s+/).filter(Boolean);
	if (words.length === 0) return [];

	const said = (key: string) => (t.has(key) ? t(key) : '');

	return ENTRIES.map((entry) => {
		const title = said(entry.title);
		const where = said(PAGE_NAMES[entry.page]);
		const haystack = [title, where, ...entry.words.map(said)].join(' ').toLocaleLowerCase();
		return { entry, title, where, haystack };
	})
		.filter(({ title, haystack }) => title && words.every((word) => haystack.includes(word)))
		.sort(
			(a, b) =>
				Number(b.title.toLocaleLowerCase().startsWith(words[0])) -
				Number(a.title.toLocaleLowerCase().startsWith(words[0]))
		)
		.map(({ entry, title, where }) => ({
			title,
			where,
			page: entry.page,
			section: entry.section,
			icon: entry.icon
		}));
}
