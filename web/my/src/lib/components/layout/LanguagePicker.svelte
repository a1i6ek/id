<script lang="ts">
	import { page } from '$app/state';
	import type { PublicLanguage } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { switchLanguage } from '#lib/i18n/switch.js';
	import Select from '../ui/Select.svelte';

	type Props = {
		languages: PublicLanguage[];
		current: string;
	};

	let { languages, current }: Props = $props();

	const t = useTranslator();

	let switching = $state(false);

	const options = $derived(
		languages.map((language) => ({
			value: language.code,
			label: language.native_name,
			hint: language.name !== language.native_name ? language.name : undefined,
			lang: language.code
		}))
	);

	/** Where each language leads without JavaScript: this page, asking for it.
	    The server remembers the choice and redirects the parameter away. */
	function href(code: string): string {
		const url = new URL(page.url.href);
		url.searchParams.set('lang', code);

		return `${url.pathname}${url.search}`;
	}

	async function choose(code: string) {
		if (code === current || switching) return;

		switching = true;
		try {
			await switchLanguage(code);
		} finally {
			switching = false;
		}
	}
</script>

{#if languages.length > 1}
	<div class="picker">
		<Select
			{options}
			value={current}
			label={t('shell.language')}
			icon="ri-global-line"
			size="sm"
			busy={switching}
			onchange={choose}
		/>

		<noscript>
			<nav aria-label={t('shell.language')}>
				{#each languages as language (language.code)}
					<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
					<a href={href(language.code)} lang={language.code}>{language.native_name}</a>
				{/each}
			</nav>
		</noscript>
	</div>
{/if}

<style>
	.picker {
		display: inline-flex;
		align-items: center;
		gap: var(--space-3);
	}

	nav {
		display: flex;
		gap: var(--space-2);
	}

	a {
		color: var(--color-link);
		font: var(--font-body-sm);
	}
</style>
