<script lang="ts">
	import type { AppAttestation, DeviceVerdict } from '#lib/api/index.js';
	import {
		FormSection,
		Input,
		Note,
		PasswordInput,
		Select,
		SwitchField
	} from '#lib/components/ui/index.js';
	import type { ApplicationForm } from '../form.svelte';

	type Props = { form: ApplicationForm };

	let { form }: Props = $props();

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
