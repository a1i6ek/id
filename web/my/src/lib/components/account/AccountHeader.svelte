<script lang="ts">
	import { resolve } from '$app/paths';
	import type { PublicLanguage, User } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { Brand, LanguagePicker, ThemeToggle } from '../layout/index.js';
	import AccountMenu from './AccountMenu.svelte';

	type Props = {
		user: User;
		languages: PublicLanguage[];
		language: string;
	};

	let { user, languages, language }: Props = $props();

	const t = useTranslator();
</script>

<!-- VKUI's panel header: a white bar with a hairline under it, the
     company's logo at its start and, at its end, the language, the theme
     and the account menu behind the avatar. -->
<header>
	<div class="bar">
		<a class="home" href={resolve('')} aria-label={t('account.your_account')}><Brand /></a>

		<div class="end">
			<LanguagePicker {languages} current={language} />
			<ThemeToggle />
			<span class="divider" aria-hidden="true"></span>
			<AccountMenu {user} />
		</div>
	</div>
</header>

<style>
	header {
		position: fixed;
		top: 0;
		right: 0;
		left: 0;
		z-index: 20;
		padding: env(safe-area-inset-top) env(safe-area-inset-right) 0 env(safe-area-inset-left);
		border-bottom: 1px solid var(--color-border);
		background: var(--color-header);
	}

	.bar {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		width: 100%;
		max-width: var(--account-width);
		height: var(--bar-height);
		margin: 0 auto;
		padding: 0 var(--space-2) 0 var(--space-4);
	}

	.home {
		display: flex;
		min-width: 0;
		text-decoration: none;
	}

	.end {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		min-width: 0;
	}

	.divider {
		width: 1px;
		height: 24px;
		margin: 0 var(--space-1);
		background: var(--color-border);
	}

	@media (min-width: 48rem) {
		.bar {
			padding: 0 var(--space-5);
		}
	}
</style>
