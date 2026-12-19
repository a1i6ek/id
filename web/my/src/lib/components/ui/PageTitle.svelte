<script lang="ts">
	import { page } from '$app/state';
	import type { Organization } from '#lib/api/index.js';
	import { pageTitle } from '#lib/utils/title.js';

	/** The page's <title>: its parts, most specific first, then the organisation's name (set in
	    the admin panel), so a tab reads "Sign in · Shop · Avtotet". */
	let { parts }: { parts: (string | null | undefined)[] } = $props();

	const organization = $derived(
		(page.data as { organization?: Organization | null }).organization?.name
	);
	const title = $derived(pageTitle(parts, organization));
</script>

<svelte:head>
	<title>{title}</title>
</svelte:head>
