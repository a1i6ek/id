<script lang="ts">
	import { resolve } from '$app/paths';
	import type { PublicLanguage } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { BRAND } from '#lib/brand.js';
	import BrandLogo from './BrandLogo.svelte';
	import LanguageMenu from './LanguageMenu.svelte';
	import ThemeToggle from './ThemeToggle.svelte';

	type Props = {
		languages: PublicLanguage[];
		language: string;
	};

	let { languages, language }: Props = $props();

	const t = useTranslator();
</script>

<!-- The sign-in pages' header, fixed along the top as the account's is: the
     company's logo at its start, a way home, and the language and the
     theme as icon buttons at its end, held to the middle. -->
<header>
	<div class="bar">
		<!-- "/" takes a signed-in person to their account, anybody else to sign in. -->
		<a class="logo" href={resolve('/')} aria-label={t('shell.home', { name: BRAND.company })}>
			<BrandLogo height={30} />
		</a>

		<div class="end">
			<LanguageMenu {languages} current={language} />
			<ThemeToggle />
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

	/* Held to the middle, as the account's: the logo at its left, the
	   buttons at its right, the gutters wider once there is room. */
	.bar {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
		width: 100%;
		max-width: 64rem;
		height: var(--bar-height);
		margin: 0 auto;
		padding: 0 var(--space-4);
	}

	@media (min-width: 48rem) {
		.bar {
			padding: 0 var(--space-6);
		}
	}

	.logo {
		display: flex;
		align-items: center;
		border-radius: var(--radius-xs);
		color: var(--color-text);
		text-decoration: none;
		transition: opacity var(--speed);
	}

	.logo:hover {
		opacity: 0.72;
	}

	.logo:focus-visible {
		outline: var(--nudge-2) solid var(--color-focus);
		outline-offset: var(--space-1);
	}

	/* The icon buttons' own padding is drawn inside them: the last one is
	   pulled out to it, so its icon, not its box, meets the edge. */
	.end {
		display: flex;
		align-items: center;
		gap: var(--nudge-2);
		margin-inline-end: calc((var(--control-height) - var(--field-icon)) / -2);
	}
</style>
