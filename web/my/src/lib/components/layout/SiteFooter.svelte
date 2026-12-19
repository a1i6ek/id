<script lang="ts">
	import type { Organization, PublicLanguage } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { legalLinks, supportLinks } from '#lib/utils/legal.js';
	import LanguagePicker from './LanguagePicker.svelte';

	type Props = {
		/** Whose pages these are: its name, its terms and how to reach it. */
		organization?: Organization | null;
		/** What the support links answer: on the sign-in pages, trouble signing in. */
		help?: string;
		/** The language, chosen at the end of the footer; left out where a header holds it. */
		languages?: PublicLanguage[];
		language?: string;
		/** How to reach support: left out where a Help button under the box offers it. */
		contacts?: boolean;
		/** Across the whole page, where no header sets a narrower width. */
		wide?: boolean;
		/** As wide as the page's column, where the header is too. */
		narrow?: boolean;
		/** Under the sign-in box, as wide: its lines stacked and centred. */
		column?: boolean;
	};

	let {
		organization = null,
		help,
		languages = [],
		language = '',
		contacts = true,
		wide = false,
		narrow = false,
		column = false
	}: Props = $props();

	const t = useTranslator();

	const legal = $derived(legalLinks(null, organization));
	const support = $derived(contacts ? supportLinks(organization) : []);
	const year = new Date().getFullYear();
	const choosesLanguage = $derived(languages.length > 1);
</script>

<!-- One quiet line at the foot of the page: the organisation, how to reach
     it and its terms at the start, the language at the end; on a phone,
     stacked and centred. -->
{#if choosesLanguage || organization?.name || legal.length > 0 || support.length > 0}
	<footer>
		<div
			class="inner"
			data-wide={wide || undefined}
			data-narrow={narrow || undefined}
			data-column={column || undefined}
		>
			<div class="about">
				{#if organization?.name}
					<span>© {year} {organization.name}</span>
				{/if}

				{#if support.length > 0}
					<span class="support">
						<span>{help ?? t('shell.help')}</span>
						{#each support as link (link.href)}
							<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
							<a href={link.href}>{link.label}</a>
						{/each}
					</span>
				{/if}

				{#if legal.length > 0}
					<nav aria-label={t('legal.label')}>
						{#each legal as link (link.key)}
							<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
							<a href={link.href} target="_blank" rel="noopener noreferrer">{t(link.key)}</a>
						{/each}
					</nav>
				{/if}
			</div>

			{#if choosesLanguage}
				<LanguagePicker {languages} current={language} />
			{/if}
		</div>
	</footer>
{/if}

<style>
	footer {
		padding: var(--space-3) 0 calc(var(--space-3) + env(safe-area-inset-bottom));
		color: var(--color-text-hint);
		font: var(--font-caption);
	}

	.inner {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-3);
		width: 100%;
		max-width: var(--account-width);
		margin: 0 auto;
		padding: 0 var(--space-4);
		text-align: center;
	}

	.inner[data-wide] {
		max-width: none;
	}

	/* Its gutters too are the column's, so its ends meet the page's. */
	.inner[data-narrow] {
		max-width: var(--content-width);
		padding: 0 var(--space-3);
	}

	@media (min-width: 40rem) {
		.inner[data-narrow] {
			padding: 0 var(--space-5);
		}
	}

	.about,
	.support,
	nav {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: center;
		gap: var(--space-1) var(--space-3);
	}

	.about {
		gap: var(--space-1) var(--space-4);
	}

	.support {
		gap: var(--space-1) var(--space-2);
	}

	a {
		color: var(--color-text-hint);
		text-decoration: none;
	}

	a:hover,
	a:focus-visible {
		color: var(--color-text);
	}

	@media (min-width: 48rem) {
		.inner {
			flex-direction: row;
			justify-content: space-between;
			gap: var(--space-5);
			padding: 0 var(--space-5);
			text-align: start;
		}

		.about {
			justify-content: flex-start;
		}

		.inner > :global(.picker) {
			flex: none;
		}
	}

	/* Under the sign-in box, its width and gutters: two quiet centred lines,
	   the organisation over its terms, at any width. */
	.inner[data-column] {
		flex-direction: column;
		justify-content: center;
		gap: var(--space-1);
		max-width: calc(var(--auth-width) + 2 * var(--space-4));
		padding: 0 var(--space-4);
		text-align: center;
	}

	.inner[data-column] .about {
		justify-content: center;
	}

	.inner[data-column] nav {
		gap: var(--space-1) var(--space-2);
	}
</style>
