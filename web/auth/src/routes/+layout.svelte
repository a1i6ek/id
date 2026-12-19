<script lang="ts">
	import { beforeNavigate } from '$app/navigation';
	import { updated } from '$app/state';
	import { BRAND } from '#lib/brand.js';
	import { Toaster } from '#lib/components/ui/index.js';
	import { provideTranslator, translator } from '#lib/i18n/index.js';
	import 'remixicon/fonts/remixicon.css';
	import '#lib/styles/fonts.css';
	import '#lib/styles/app.css';
	import cyrillicText from '#lib/assets/fonts/inter/inter-cyrillic-400-normal.woff2';
	import latinText from '#lib/assets/fonts/inter/inter-latin-400-normal.woff2';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();

	provideTranslator(
		translator(
			() => data.messages,
			() => data.language
		)
	);

	$effect(() => {
		document.documentElement.lang = data.language;
	});

	// After a deploy, a tab that was already open still runs the old code;
	// the next link it follows loads the new version whole instead.
	beforeNavigate(({ willUnload, to }) => {
		if (updated.current && !willUnload && to?.url) location.href = to.url.href;
	});
</script>

<svelte:head>
	<link rel="icon" href={BRAND.favicon} type="image/svg+xml" />
	<!-- The regular text in both alphabets the pages ship in, found before the
	     stylesheet asks; fonts are fetched anonymously, so the preloads are too. -->
	<link rel="preload" href={cyrillicText} as="font" type="font/woff2" crossorigin="anonymous" />
	<link rel="preload" href={latinText} as="font" type="font/woff2" crossorigin="anonymous" />
</svelte:head>

{@render children()}

<Toaster />
