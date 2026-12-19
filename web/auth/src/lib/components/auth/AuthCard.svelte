<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Application, Organization } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { legalLinks } from '#lib/utils/legal.js';
	import { BRAND } from '#lib/brand.js';
	import BrandLogo from '../layout/BrandLogo.svelte';
	import AppMark from './AppMark.svelte';

	type Props = {
		application?: Application | null;
		organization?: Organization | null;
		title: string;
		subtitle?: string;
		/** The first step of signing in or up: from a laptop up, what the
		    account is for stands beside it, on the dark panel. */
		showcase?: boolean;
		children: Snippet;
		below?: Snippet;
	};

	let {
		application = null,
		organization = null,
		title,
		subtitle,
		showcase = false,
		children,
		below
	}: Props = $props();

	const t = useTranslator();
	const uid = $props.id();

	const legal = $derived(legalLinks(application, organization));
</script>

<section class="card" data-showcase={showcase || undefined} aria-labelledby="auth-title-{uid}">
	{#if showcase}
		<aside class="showcase">
			<BrandLogo height={24} label={BRAND.company} />
			<p class="pitch">{t('shell.showcase_title')}</p>
			<ul>
				{#each ['shell.showcase_once', 'shell.showcase_place', 'shell.showcase_private'] as key (key)}
					<li><i class="ri-checkbox-circle-fill" aria-hidden="true"></i>{t(key)}</li>
				{/each}
			</ul>
		</aside>
	{/if}

	<div class="step">
		<header>
			<!-- The organisation's mark is the shell's; an application's own is
			     shown here, as the one being signed in to. -->
			{#if application}
				<AppMark
					name={application.name}
					logo={application.logo_url || organization?.logo_url}
					size={48}
				/>
			{/if}
			<h1 id="auth-title-{uid}">{title}</h1>
			{#if subtitle}<p class="subtitle">{subtitle}</p>{/if}
		</header>

		<div class="body">
			{@render children()}
		</div>

		{#if below}
			<p class="below">{@render below()}</p>
		{/if}

		{#if legal.length > 0}
			<nav class="legal" aria-label={t('legal.label')}>
				{#each legal as link (link.key)}
					<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
					<a href={link.href} target="_blank" rel="noopener noreferrer">{t(link.key)}</a>
				{/each}
			</nav>
		{/if}
	</div>
</section>

<style>
	/* AVTOTET's sign-in card: white on the grey page, 16px corners, the
	   title large and on the same left edge as every field under it. */
	.card {
		display: flex;
		overflow: hidden;
		width: 100%;
		border-radius: var(--app-radius);
		background: var(--color-surface);
	}

	.step {
		display: flex;
		flex: 1 1 0;
		flex-direction: column;
		min-width: 0;
		padding: var(--space-5);
	}

	header {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-2);
		margin-bottom: var(--space-5);
	}

	h1 {
		font: var(--font-heading-xl);
		letter-spacing: -0.01em;
	}

	.subtitle {
		color: var(--color-text-hint);
		font: var(--font-body);
		overflow-wrap: anywhere;
	}

	.body {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	.below {
		margin-top: var(--space-4);
		color: var(--color-text-hint);
		font: var(--font-body);
	}

	.below :global(a) {
		color: var(--color-link);
		font-weight: var(--font-weight-medium);
	}

	.legal {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-3);
		margin-top: var(--space-4);
		font: var(--font-body-sm);
	}

	.legal a {
		color: var(--color-link);
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}

	/* The showcase is the brand's dark panel, in either theme. */
	.showcase {
		/* The logo draws in the text colour: here, the panel's. */
		--color-text: var(--av-on-showcase);

		display: none;
		flex: 1 1 0;
		flex-direction: column;
		gap: var(--space-5);
		padding: var(--space-7);
		background: var(--av-showcase);
		color: var(--av-on-showcase);
	}

	.pitch {
		font: var(--font-display);
		letter-spacing: -0.01em;
	}

	ul {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		margin: 0;
		padding: 0;
		list-style: none;
	}

	li {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		color: var(--av-on-showcase-hint);
		font: var(--font-body);
	}

	li i {
		flex: none;
		color: var(--av-showcase-tick);
		font-size: var(--icon-lg);
	}

	@media (min-width: 40rem) {
		.step {
			padding: var(--space-7);
		}

		h1 {
			font: var(--font-display);
		}
	}

	@media (min-width: 60rem) {
		.showcase {
			display: flex;
		}
	}
</style>
