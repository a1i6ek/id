<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Application, Organization } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { nameOf } from '#lib/utils/app-name.js';
	import { legalLinks } from '#lib/utils/legal.js';
	import AppMark from './AppMark.svelte';

	type Props = {
		application?: Application | null;
		organization?: Organization | null;
		title: string;
		subtitle?: string;
		children: Snippet;
		below?: Snippet;
		/** The words on the button that goes on: under it, as VK ID's, that pressing it
		    accepts the terms. */
		consent?: string;
		/** A step back within the page, as VK ID's arrow at the box's top left. */
		onback?: () => void;
	};

	let {
		application = null,
		organization = null,
		title,
		subtitle,
		children,
		below,
		consent = '',
		onback
	}: Props = $props();

	const t = useTranslator();
	const uid = $props.id();

	// The application's own terms: the organisation's are in the footer.
	const legal = $derived(legalLinks(application, null));

	// What pressing Continue accepts: the application's terms, else the
	// organisation's. Each part names its link, plain text where none is set.
	const accepted = $derived(legalLinks(application, organization));
	const consentParts = $derived.by(() => {
		const marked = t('legal.consent', {
			action: consent,
			terms: '\u0000terms\u0000',
			privacy: '\u0000privacy\u0000'
		});
		return marked.split('\u0000').map((part, index) => {
			if (index % 2 === 0) return { text: part, href: '' };
			const href = accepted.find((link) => link.key === `legal.${part}`)?.href ?? '';
			return { text: t(`legal.consent_${part}`), href };
		});
	});
</script>

<section class="card" aria-labelledby="auth-title-{uid}">
	<header data-back={onback ? '' : undefined}>
		{#if onback}
			<button type="button" class="back" aria-label={t('action.back')} onclick={onback}>
				<i class="ri-arrow-left-line" aria-hidden="true"></i>
			</button>
		{/if}

		<!-- The company's logo is the header's; an application's own mark
		     heads the box, so the person sees what they sign in to. -->
		{#if application?.logo_url}
			<AppMark name={nameOf(application, t)} logo={application.logo_url} size={48} />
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

	{#if consent && accepted.length > 0}
		<p class="consent">
			{#each consentParts as part, index (index)}
				{#if part.href}
					<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
					<a href={part.href} target="_blank" rel="noopener noreferrer">{part.text}</a>
				{:else}
					{part.text}
				{/if}
			{/each}
		</p>
	{:else if legal.length > 0}
		<nav class="legal" aria-label={t('legal.label')}>
			{#each legal as link (link.key)}
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
				<a href={link.href} target="_blank" rel="noopener noreferrer">{t(link.key)}</a>
			{/each}
		</nav>
	{/if}
</section>

<style>
	/* A sign-in step as VKUI lays one out: a white card with 12px corners
	   on the grey page, its title and what it asks for centred over the
	   fields, which span the card. */
	.card {
		position: relative;
		display: flex;
		flex-direction: column;
		width: 100%;
		padding: var(--space-5) var(--space-4);
		border-radius: var(--radius-surface);
		background: var(--color-surface);
		box-shadow: var(--shadow-card);
	}

	header {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-2);
		margin-bottom: var(--space-5);
		text-align: center;
	}

	/* VK ID's back button: a round, quiet one at the box's corner, level
	   with the mark, the arrow in the hint grey until pointed at. */
	.back {
		position: absolute;
		top: var(--space-4);
		left: var(--space-4);
		display: grid;
		place-items: center;
		width: var(--control-height);
		height: var(--control-height);
		margin: 0;
		padding: 0;
		border: 0;
		border-radius: var(--radius-round);
		background: var(--color-secondary);
		color: var(--color-text-hint);
		font-size: var(--field-icon-sm);
		cursor: pointer;
		transition:
			background-color var(--speed),
			color var(--speed),
			transform var(--speed);
	}

	.back:hover {
		background: var(--color-secondary-alt);
		color: var(--color-text);
	}

	.back:active {
		transform: scale(0.94);
	}

	.back:focus-visible {
		outline: var(--nudge-2) solid var(--color-focus);
		outline-offset: var(--nudge-2);
	}

	.back i {
		display: flex;
	}

	@media (prefers-reduced-motion: reduce) {
		.back:active {
			transform: none;
		}
	}

	/* Beside the back button the title keeps clear of it on both sides,
	   so it stays centred. */
	header[data-back] {
		padding-inline: calc(var(--control-height) + var(--space-1));
	}

	header :global(.mark) {
		margin-bottom: var(--space-2);
	}

	h1 {
		font: var(--font-heading-lg);
		overflow-wrap: anywhere;
	}

	.subtitle {
		color: var(--color-text-hint);
		font: var(--font-body-sm);
		overflow-wrap: anywhere;
	}

	.body {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.below {
		margin-top: var(--space-5);
		color: var(--color-text-hint);
		font: var(--font-body-sm);
		text-align: center;
	}

	.below :global(a) {
		color: var(--color-link);
		font-weight: var(--font-weight-medium);
		text-decoration: none;
	}

	.below :global(a:hover) {
		text-decoration: underline;
	}

	.consent {
		margin: var(--space-4) 0 0;
		color: var(--color-text-hint);
		font: var(--font-caption);
		text-align: center;
		text-wrap: pretty;
	}

	.consent a {
		color: var(--color-link);
		text-decoration: none;
	}

	.consent a:hover {
		text-decoration: underline;
	}

	.legal {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-1) var(--space-4);
		margin-top: var(--space-5);
		font: var(--font-caption);
	}

	.legal a {
		color: var(--color-text-hint);
		text-decoration: none;
	}

	.legal a:hover {
		text-decoration: underline;
	}

	/* From a tablet up: VK ID's narrow box, 360 wide, 24 in from each side. */
	@media (min-width: 48rem) {
		.card {
			padding: var(--space-5);
		}
	}
</style>
