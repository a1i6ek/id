import type { Application } from '#lib/api/index.js';
import type { Translate } from '#lib/i18n/index.js';

/** What an application is called on these pages: the built-in account app in the
    reader's language, any other by the name the panel gave it. */
export function nameOf(application: Application | null | undefined, t: Translate): string {
	if (!application) return '';

	return application.account ? t('shell.account') : application.name;
}
