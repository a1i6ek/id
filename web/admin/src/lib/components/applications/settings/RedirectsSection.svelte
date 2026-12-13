<script lang="ts">
	import type { ApplicationProfile } from '#lib/api/index.js';
	import { FormSection, Input, Textarea } from '#lib/components/ui/index.js';
	import type { ApplicationForm } from '../form.svelte';

	type Props = { form: ApplicationForm };

	let { form }: Props = $props();

	/** Where each profile may be sent back to, as the server holds it. */
	const redirectHints: Record<ApplicationProfile, string> = {
		web: 'One per line. https, or http on localhost.',
		spa: 'One per line. https, or http on localhost.',
		native:
			'One per line. A claimed https address (Universal Links, App Links) or a private-use scheme such as com.example.app:/callback.',
		desktop:
			'One per line. A loopback address such as http://127.0.0.1/callback, which matches on any port, or a private-use scheme. Not localhost.',
		machine: ''
	};

	/** The origins its redirect URIs name: what a web or SPA app allows when it lists none. */
	const redirectOrigins = $derived(
		[
			...new Set(
				form.redirects
					.split('\n')
					.map((line) => {
						try {
							const url = new URL(line.trim());
							return url.protocol === 'https:' || url.protocol === 'http:' ? url.origin : '';
						} catch {
							return '';
						}
					})
					.filter(Boolean)
			)
		].join('\n')
	);

	const originHint = $derived(
		form.input.profile === 'web' || form.input.profile === 'spa'
			? 'The sites a browser may call the token endpoint from for this app, one per line: https://host, with a port if it has one. Left empty, its redirect URIs’ origins.'
			: 'The origins its web view sends, one per line, if it should be held to them. Left empty, any.'
	);
</script>

<FormSection
	title="Redirects"
	description="Where users may be sent back to. Each URI is matched exactly, with no wildcards."
>
	<Textarea
		label="Redirect URIs"
		bind:value={form.redirects}
		rows={3}
		placeholder="https://shop.example.com/auth/callback"
		hint={redirectHints[form.input.profile]}
	/>

	<Textarea
		label="Allowed origins"
		bind:value={form.origins}
		rows={2}
		placeholder={redirectOrigins || 'https://shop.example.com'}
		hint={originHint}
	/>

	<Textarea
		label="Post-logout redirect URIs"
		bind:value={form.logoutRedirects}
		rows={2}
		placeholder="https://shop.example.com/"
		hint="One per line. Where the app may send users after they sign out."
	/>

	{#if form.input.profile === 'web'}
		<Input
			label="Back-channel logout URI"
			type="url"
			bind:value={form.input.backchannel_logout_uri}
			maxlength={512}
			placeholder="https://shop.example.com/auth/backchannel-logout"
			hint="Optional. The server posts a logout token here when someone signed in to this app signs out, so the app can end its own session too."
		/>
	{/if}
</FormSection>
