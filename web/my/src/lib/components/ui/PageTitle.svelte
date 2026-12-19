<script lang="ts">
	import { page } from '$app/state';
	import type { Organization } from '#lib/api/index.js';
	import { pageTitle } from '#lib/utils/title.js';

	/** The page's <title>: its name, then the organisation's (set in the admin panel), so a tab
	    reads "Sign in · Avtotet". */
	let { name }: { name: string } = $props();

	const organization = $derived(
		(page.data as { organization?: Organization | null }).organization?.name
	);
	const title = $derived(pageTitle(name, organization));
</script>

<svelte:head>
	<title>{title}</title>
</svelte:head>
