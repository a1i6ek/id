<script lang="ts">
	import { resolve } from '$app/paths';
	import type { PublicLanguage, User } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { BRAND } from '#lib/brand.js';
	import BrandLogo from '../layout/BrandLogo.svelte';
	import { LanguageMenu, ThemeToggle } from '../layout/index.js';
	import AccountMenu from './AccountMenu.svelte';
	import HeaderSearch from './HeaderSearch.svelte';

	type Props = {
		user: User;
		languages: PublicLanguage[];
		language: string;
	};

	let { user, languages, language }: Props = $props();

	const t = useTranslator();
</script>

<!-- The account's header, fixed along the top and as wide as the page's
     column, its ends at the column's: the logo, the settings search, and
     the language and the theme as icon buttons beside the account menu. -->
<header>
	<div class="bar">
		<a class="home" href={resolve('')} aria-label={t('account.your_account')}>
			<BrandLogo height={30} label={BRAND.company} />
		</a>

		<HeaderSearch />

		<div class="end">
			<LanguageMenu {languages} current={language} />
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
		border-bottom: var(--vk-border-width) solid var(--color-border);
		background: var(--color-header);
	}

	/* Wider than the page's column but held to the middle: the logo at its
	   left, the menus at its right, the search centred between them. */
	.bar {
		display: grid;
		grid-template-columns: minmax(max-content, 1fr) minmax(0, 32rem) minmax(max-content, 1fr);
		align-items: center;
		gap: var(--space-3);
		width: 100%;
		max-width: 64rem;
		height: var(--bar-height);
		margin: 0 auto;
		padding: 0 var(--space-4);
	}

	.home {
		display: flex;
		flex: none;
		justify-self: start;
		align-items: center;
		color: var(--color-text);
		text-decoration: none;
	}

	.end {
		display: flex;
		flex: none;
		justify-self: end;
		align-items: center;
		gap: var(--nudge-2);
	}

	.divider {
		width: var(--vk-border-width);
		height: 20px;
		margin: 0 var(--space-1);
		background: var(--color-border);
	}

	@media (min-width: 48rem) {
		.bar {
			gap: var(--space-4);
			padding: 0 var(--space-6);
		}
	}
</style>
