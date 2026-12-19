import { describe, expect, it } from 'vitest';
import type { Translate } from '#lib/i18n/index.js';
import { searchSettings } from './settings';

const text: Record<string, string> = {
	'profile.personal_title': 'Личные данные',
	'profile.name': 'Имя',
	'profile.username': 'Имя пользователя',
	'profile.sign_in_title': 'Как вы входите',
	'field.email': 'Электронная почта',
	'security.password_title': 'Смена пароля',
	'field.password': 'Пароль',
	'security.sessions_title': 'Где выполнен вход',
	'account.profile': 'Профиль',
	'account.security': 'Безопасность',
	'apps.title': 'Подключённые приложения',
	'account.applications': 'Подключённые приложения'
};

const t = Object.assign((key: string) => text[key] ?? key, {
	has: (key: string) => key in text
}) as unknown as Translate;

describe('searchSettings', () => {
	it.each([
		['a section by its title', 'пароль', ['Смена пароля']],
		['a section by a field in it', 'почта', ['Как вы входите']],
		['by its page', 'безопасность', ['Смена пароля', 'Где выполнен вход']],
		['by every word typed', 'имя пользователя', ['Личные данные']],
		['in any case', 'ПАРОЛЬ', ['Смена пароля']],
		['nothing for nothing typed', '   ', []],
		['nothing for what no section holds', 'погода', []]
	])('finds %s', (_, query, titles) => {
		expect(searchSettings(query, t).map((match) => match.title)).toEqual(titles);
	});

	it('says where a match is, and which section to go to', () => {
		expect(searchSettings('пароль', t)[0]).toMatchObject({
			where: 'Безопасность',
			page: 'security',
			section: 'password'
		});
	});
});
