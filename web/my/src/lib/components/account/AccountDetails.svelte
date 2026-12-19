<script lang="ts">
	import type { User } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { notify } from '#lib/state/toast.svelte.js';
	import { formatDate } from '#lib/utils/format.js';
	import { Cell, Panel } from '../ui/index.js';

	type Props = {
		user: User;
		/** The organisation's, in which every date on these pages is shown. */
		timezone: string;
	};

	let { user, timezone }: Props = $props();

	const t = useTranslator();

	/** The id is what support asks for: one press puts it on the clipboard. */
	async function copyId() {
		try {
			await navigator.clipboard.writeText(user.id);
			notify.success(t('profile.copied'));
		} catch {
			// No clipboard (an insecure origin, a refused permission): the id
			// is on screen to select by hand.
		}
	}
</script>

<Panel id="details" title={t('profile.details_title')} flush>
	<Cell icon="ri-calendar-line" label={t('profile.member_since')}>
		{formatDate(user.created_at, t, timezone)}
	</Cell>
	<Cell icon="ri-time-line" label={t('profile.last_sign_in')}>
		{user.last_login_at ? formatDate(user.last_login_at, t, timezone) : t('time.never')}
	</Cell>
	<Cell icon="ri-fingerprint-line" label={t('profile.account_id')} after={copy}>
		<code>{user.id}</code>
	</Cell>
</Panel>

{#snippet copy()}
	<button
		type="button"
		class="control"
		data-size="md"
		data-variant="ghost"
		data-palette="neutral"
		data-icon
		aria-label={t('profile.copy_id')}
		title={t('profile.copy_id')}
		onclick={copyId}
	>
		<i class="ri-file-copy-line" aria-hidden="true"></i>
	</button>
{/snippet}

<style>
	code {
		font-family: var(--font-family-mono);
		font-size: var(--font-size-sm);
	}
</style>
