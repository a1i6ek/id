<script lang="ts">
	import type { PublicLanguage } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { switchLanguage } from '#lib/i18n/switch.js';
	import Menu from '../ui/Menu.svelte';

	type Props = {
		languages: PublicLanguage[];
		current: string;
	};

	let { languages, current }: Props = $props();

	const t = useTranslator();

	let switching = $state(false);

	async function pick(code: string) {
		if (code === current || switching) return;

		switching = true;
		try {
			await switchLanguage(code);
		} finally {
			switching = false;
		}
	}

	const items = $derived(
		languages.map((language) => ({
			label: language.native_name,
			lang: language.code,
			checked: language.code === current,
			onselect: () => void pick(language.code)
		}))
	);
</script>

<!-- The language: an icon button, its menu every language in its own name. -->
{#if languages.length > 1}
	<Menu {items} label={t('shell.language')} icon="ri-global-line" busy={switching} />
{/if}
