<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import type { AppAttestation, DeviceVerdict, LoginStep } from '#lib/api/index.js';
	import {
		FormSection,
		Input,
		Note,
		PasswordInput,
		Select,
		SwitchField
	} from '#lib/components/ui/index.js';
	import { loginFlowChoicesOptions } from '#lib/query/index.js';
	import type { ApplicationForm } from '../form.svelte';

	type Props = { form: ApplicationForm };

	let { form }: Props = $props();

	const flows = createQuery(() => loginFlowChoicesOptions());

	/** The flow this application signs people in under: its own, else the default. */
	const flow = $derived.by(() => {
		const all = flows.data?.flows ?? [];
		const chosen = form.input.login_flow_id;
		return all.find((one) => (chosen ? one.id === chosen : one.is_default));
	});

	/** What each step lets the app's own screens do, and the calls that do it. */
	const offers: Partial<Record<LoginStep, string>> = {
		password: 'Sign in with an email address and password (/native/password)',
		email_code: 'Sign in, or up, with a code emailed to the address (/native/email)',
		phone_code: 'Sign in, or up, with a code sent by Telegram or WhatsApp (/native/phone)',
		social:
			'Sign in with the providers on the Social page: in the system browser, or with the provider’s own SDK (/native/social)',
		totp: 'Ask for an authenticator code, or a passkey, from people who have one (/native/second-factor)',
		terms: 'Show the organisation’s terms for the person to accept (/native/agreements)',
		consent: 'Show what the app asks for and wait to be allowed (/native/consent)'
	};

	const modes: { value: AppAttestation; label: string; description: string }[] = [
		{ value: 'off', label: 'Off', description: 'Any copy of the app, or a script, may sign in' },
		{
			value: 'monitor',
			label: 'Monitor',
			description: 'Checked and counted, never refused: while older builds are in use'
		},
		{
			value: 'required',
			label: 'Required',
			description: 'Only a genuine build on a genuine device signs in'
		}
	];

	const verdicts: { value: DeviceVerdict; label: string; description: string }[] = [
		{ value: 'basic', label: 'Basic integrity', description: 'Rooted phones and emulators pass' },
		{
			value: 'device',
			label: 'Device integrity',
			description: 'A genuine, certified Android device'
		},
		{
			value: 'strong',
			label: 'Strong integrity',
			description: 'Recent security updates and hardware-backed proof'
		}
	];

	const iosCount = $derived(form.iosAppIds.split('\n').filter((line) => line.trim()).length);
	const androidCount = $derived(form.android.split('\n').filter((line) => line.trim()).length);

	const offered = $derived(
		(flow?.steps ?? []).flatMap((step) => (offers[step] ? [offers[step]] : []))
	);
</script>

<FormSection
	title="Native sign-in"
	description="Let the app sign people in from its own screens instead of the sign-in page in a browser."
>
	<SwitchField
		label="Sign in from the app’s own screens"
		description="For your organisation’s own app only. It calls the native sign-in API and gets an authorization code, which it exchanges for tokens with its PKCE verifier."
		bind:checked={form.input.native_sign_in}
	/>

	{#if form.input.native_sign_in && flow}
		<div class="offers">
			<Note>
				Under the <strong>{flow.name}</strong> login flow, its screens may:
			</Note>
			{#if flow.allow_sign_in}
				<ul>
					{#each offered as offer (offer)}
						<li>{offer}</li>
					{/each}
					{#if flow.allow_registration && form.input.allow_registration}
						<li>Create an account (/native/register)</li>
					{/if}
					{#if flow.allow_password_reset && flow.steps.includes('password')}
						<li>Send a password reset link (/native/forgot-password)</li>
					{/if}
				</ul>
			{:else}
				<Note>Nothing: the flow does not let anybody sign in.</Note>
			{/if}
			<Note>
				Change what the app offers on the Login flows page: edit this flow, or make another and
				choose it for the app under Sign-in page. The app reads its flow each time a sign-in starts.
			</Note>
		</div>
	{/if}

	{#if form.input.native_sign_in && form.input.profile === 'native'}
		<Select
			label="App attestation"
			bind:value={form.input.app_attestation}
			options={modes}
			hint="Each sign-in proves it comes from your app as published, on a real device: App Attest on iOS, Play Integrity on Android. Start with Monitor, and require it once the app's builds that attest are the ones in use."
		/>

		{#if form.input.app_attestation !== 'off'}
			<SwitchField
				label="Accept development builds"
				description="App Attest's development environment, and Android builds Play does not know. Turn it off before the app is released."
				bind:checked={form.input.attestation_allows_development}
			/>
			<Note boxed>
				iOS: checked against the iOS app IDs under Redirects ({iosCount === 0
					? 'none listed yet'
					: `${iosCount} listed`}). Android: checked against the Android apps there ({androidCount ===
				0
					? 'none listed yet'
					: `${androidCount} listed`}), with the keys from the Play Console, App integrity, Manage
				response encryption.
			</Note>
			<PasswordInput
				label="Play Integrity decryption key"
				bind:value={form.playDecryptionKey}
				autocomplete="new-password"
				hint={form.hasPlayDecryptionKey
					? 'Kept, encrypted. Paste a new one to replace it.'
					: 'The AES key in base64. Kept encrypted, never shown again.'}
			/>
			<Input
				label="Play Integrity verification key"
				bind:value={form.input.play_integrity_verification_key}
				placeholder="MFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAE…"
				hint="The EC public key in base64. Clearing it removes both keys."
			/>
			<Select
				label="Least device verdict on Android"
				bind:value={form.input.play_integrity_device_verdict}
				options={verdicts}
			/>
		{/if}
	{/if}
</FormSection>

<style>
	.offers {
		display: grid;
		gap: var(--space-2);
	}

	ul {
		display: grid;
		gap: var(--space-1);
		margin: 0;
		padding-left: var(--space-5);
		font: var(--font-body);
	}
</style>
