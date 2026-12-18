<script lang="ts">
	import { Alert, FormSection, Textarea } from '#lib/components/ui/index.js';
	import { redirectSchemeWarning, lines } from '../applications';
	import type { ApplicationForm } from '../form.svelte';

	type Props = { form: ApplicationForm };

	let { form }: Props = $props();

	/** Advice, never a refusal: apps registered before it keep saving. */
	const schemeWarning = $derived(
		redirectSchemeWarning(lines(form.redirects), form.androidPackages, form.iosApps)
	);
</script>

<FormSection
	title="App builds"
	icon="ri-smartphone-line"
	description="Each build of the app, by store: published for passkeys, and what app attestation checks. The app keeps its own sign-in settings."
>
	<Textarea
		label="Android apps"
		bind:value={form.android}
		rows={2}
		placeholder="com.example.app 14:6D:E9:83:C5:73:06:50:D8:EE:B9:95:2F:34:FC:64:16:A0:83:42:E6:1D:BE:A8:8A:04:96:B2:3F:CF:44:E5"
		hint="One per line: the package, then the SHA-256 fingerprint of each certificate it is signed with (Play app signing, and your upload or debug key)."
	/>
	<Textarea
		label="iOS app IDs"
		bind:value={form.iosAppIds}
		rows={2}
		placeholder="ABCDE12345.com.example.app"
		hint="One per line: the team ID, a dot, the bundle ID."
	/>
	{#if schemeWarning}
		<Alert tone="warning">{schemeWarning}</Alert>
	{/if}
</FormSection>
