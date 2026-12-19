<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Organization, PublicLanguage } from '#lib/api/index.js';
	import { BRAND } from '#lib/brand.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { supportLinks } from '#lib/utils/legal.js';
	import BrandLogo from './BrandLogo.svelte';
	import LanguagePicker from './LanguagePicker.svelte';
	import ThemeToggle from './ThemeToggle.svelte';

	type Props = {
		languages: PublicLanguage[];
		language: string;
		/** Whose pages these are: how to reach its support, where known. */
		organization?: Organization | null;
		children: Snippet;
	};

	let { languages, language, organization = null, children }: Props = $props();

	const t = useTranslator();

	const support = $derived(supportLinks(organization));
</script>

<!-- The frame around a page outside the account: signing in, or an error.
     AVTOTET's: a bar with the company's logo, the language and the theme,
     the step as a card on the grey page, and how to get help below. -->
<div class="shell">
	<header class="bar">
		<span class="identity"><BrandLogo height={24} label={BRAND.company} /></span>
		<span class="tools">
			<LanguagePicker {languages} current={language} />
			<ThemeToggle />
		</span>
	</header>

	<main>
		<div class="column">
			{@render children()}
		</div>
	</main>

	{#if support.length > 0}
		<footer>
			{t('shell.trouble')}
			{#each support as link, index (link.href)}
				{#if index > 0}<span aria-hidden="true">·</span>{/if}
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
				<a href={link.href}>{link.label}</a>
			{/each}
		</footer>
	{/if}
</div>

<style>
	.shell {
		display: grid;
		grid-template-rows: auto 1fr auto;
		min-height: 100dvh;
		padding: 0 env(safe-area-inset-right) env(safe-area-inset-bottom) env(safe-area-inset-left);
		background: var(--color-body);
	}

	.bar {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
		height: calc(var(--bar-height) + env(safe-area-inset-top));
		padding: env(safe-area-inset-top) var(--space-3) 0 var(--space-4);
		background: var(--color-header);
	}

	.identity {
		display: flex;
		min-width: 0;
		color: var(--color-text);
	}

	.tools {
		display: flex;
		align-items: center;
		gap: var(--space-1);
	}

	main {
		display: flex;
		align-items: flex-start;
		justify-content: center;
		padding: var(--space-4) var(--space-3) var(--space-6);
	}

	.column {
		width: 100%;
		max-width: var(--auth-width);
	}

	/* A step with the showcase beside it takes the wider card. */
	.column:has(:global(.card[data-showcase])) {
		max-width: var(--auth-wide-width);
	}

	footer {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-1) var(--space-2);
		padding: var(--space-4);
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	footer a {
		color: inherit;
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}

	footer a:hover {
		color: var(--color-text);
	}

	/* From a tablet up the card stands in the middle of the page. */
	@media (min-width: 40rem) {
		.bar {
			padding: env(safe-area-inset-top) var(--space-5) 0 var(--space-6);
		}

		main {
			align-items: center;
			padding: var(--space-7) var(--space-5);
		}
	}
</style>
