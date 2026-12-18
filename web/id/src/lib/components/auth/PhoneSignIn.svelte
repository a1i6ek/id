<script lang="ts">
	import {
		ApiError,
		signIn,
		type Application,
		type Organization,
		type PhoneChallenge,
		type PhoneChannel,
		type SignedIn
	} from '#lib/api/index.js';
	import { LIMITS } from '#lib/constants.js';
	import { messageOf, useTranslator } from '#lib/i18n/index.js';
	import { legalLinks } from '#lib/utils/legal.js';
	import { Alert, Button, Checkbox, Form, Note, PhoneField, TextField } from '../ui/index.js';

	type Props = {
		/** The sign-in request, "" on the account's own page. */
		request: string;
		/** The ways a code can be sent, in the order offered. */
		channels: PhoneChannel[];
		/** The countries whose numbers may sign in; empty for every one. */
		countries?: string[];
		defaultCountry?: string;
		application: Application | null;
		organization: Organization | null;
		/** The number the application already knows, if any. */
		initial?: string;
		/** Signing up: the terms are asked for with the number. */
		signUp?: boolean;
		onsignedin: (result: SignedIn) => void;
		/** Whether a code is waiting: the page above changes its title. */
		onwaiting?: (challenge: PhoneChallenge | null) => void;
	};

	let {
		request,
		channels,
		countries = [],
		defaultCountry = '',
		application,
		organization,
		initial = '',
		signUp = false,
		onsignedin,
		onwaiting
	}: Props = $props();

	const t = useTranslator();

	// svelte-ignore state_referenced_locally
	let phone = $state(initial);
	let phoneReady = $state(false);
	let code = $state('');
	let accepted = $state(false);
	/** Signing in, a number with no account yet asks for the terms once its code is right. */
	let askDetails = $state(false);
	let error = $state('');
	let notice = $state('');
	let sending = $state<PhoneChannel | null>(null);
	/** The channel picked among several; the first until one is. */
	let picked = $state<PhoneChannel | null>(null);
	const channel = $derived(picked && channels.includes(picked) ? picked : channels[0]);
	let submitting = $state(false);
	let waiting = $state<PhoneChallenge | null>(null);
	let countdown = $state(0);

	const agreements = $derived(legalLinks(application, organization));

	$effect(() => {
		if (countdown <= 0) return;

		const timer = setInterval(() => {
			countdown = Math.max(countdown - 1, 0);
		}, 1000);

		return () => clearInterval(timer);
	});

	const busy = $derived(sending !== null || submitting);
	const asking = $derived(signUp || askDetails);
	const needsConsent = $derived(asking && agreements.length > 0);
	const detailsReady = $derived(!needsConsent || accepted);
	const canSend = $derived(phoneReady && !busy && (!signUp || detailsReady));
	const canSubmit = $derived(code.trim() !== '' && !busy && detailsReady);

	function wait(next: PhoneChallenge | null) {
		waiting = next;
		countdown = next?.resend_after ?? 0;
		code = '';
		onwaiting?.(next);
	}

	function isOver(err: unknown): boolean {
		return (
			err instanceof ApiError && (err.code === 'code_expired' || err.code === 'code_attempts_used')
		);
	}

	function startOver(message: string) {
		wait(null);
		askDetails = false;
		error = message;
	}

	async function send(channel: PhoneChannel) {
		if (!canSend) return;

		error = '';
		notice = '';
		sending = channel;

		try {
			const { phone: next } = await signIn.phone({
				request,
				phone: phone.trim(),
				channel
			});
			wait(next);
		} catch (err) {
			error = messageOf(err, t);
		} finally {
			sending = null;
		}
	}

	async function resend(channel: PhoneChannel) {
		if (!waiting || busy || countdown > 0) return;

		error = '';
		notice = '';
		sending = channel;

		try {
			const { phone: next } = await signIn.resendPhoneCode({ handle: waiting.handle, channel });
			wait(next);
			notice = t('login.phone_resent', { channel: t(`login.phone_channel.${channel}`) });
		} catch (err) {
			if (isOver(err)) {
				startOver(messageOf(err, t));
				return;
			}
			error = messageOf(err, t);
		} finally {
			sending = null;
		}
	}

	async function submit() {
		if (!waiting || !canSubmit) return;

		error = '';
		notice = '';
		submitting = true;

		try {
			onsignedin(
				await signIn.phoneCode({
					handle: waiting.handle,
					code: code.trim(),
					accept_terms: accepted
				})
			);
		} catch (err) {
			if (isOver(err)) {
				startOver(messageOf(err, t));
				submitting = false;
				return;
			}

			// Every try counts against the code, right or not.
			waiting = { ...waiting, attempts_left: Math.max(waiting.attempts_left - 1, 0) };
			submitting = false;

			// A number with no account yet: the code was right, and stays
			// good while the terms are agreed to.
			if (err instanceof ApiError && err.code === 'terms_required') {
				askDetails = true;
				notice = t('login.phone_new_account');
				return;
			}

			error = messageOf(err, t);
			code = '';
		}
	}

	function changeNumber() {
		wait(null);
		askDetails = false;
		error = '';
		notice = '';
	}
</script>

{#snippet details()}
	{#if needsConsent}
		<Checkbox bind:checked={accepted} disabled={busy}>
			{t('register.consent')}
			{#each agreements as agreement, index (agreement.key)}
				{#if index > 0}{` ${t('register.consent_and')} `}{/if}
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
				<a href={agreement.href} target="_blank" rel="noopener noreferrer">
					{t(agreement.key)}
				</a>
			{/each}
		</Checkbox>
	{/if}
{/snippet}

{#if waiting}
	<Form onsubmit={submit}>
		{#if error}<Alert>{error}</Alert>{/if}
		{#if notice}<Alert tone="info">{notice}</Alert>{/if}

		<div class="identity">
			<i class="ri-smartphone-line" aria-hidden="true"></i>
			<span class="number">{waiting.phone}</span>
			<Button variant="link" onclick={changeNumber} disabled={busy}>
				{t('login.change')}
			</Button>
		</div>

		<TextField
			label={t('login.code_label')}
			bind:value={code}
			name="one-time-code"
			inputmode="numeric"
			autocomplete="one-time-code"
			autocapitalize="none"
			spellcheck={false}
			maxlength={LIMITS.code}
			disabled={busy}
			hint={t('login.code_attempts_left', { count: waiting.attempts_left })}
		/>

		{#if askDetails}{@render details()}{/if}

		<Button type="submit" block loading={submitting} disabled={!canSubmit}>
			{submitting ? t('login.code_submitting') : t('login.code_submit')}
		</Button>

		<div class="again">
			{#if countdown > 0}
				<Note align="center" size="sm">
					{t('login.code_resend_in', { seconds: countdown })}
				</Note>
			{:else}
				{#each waiting.channels as channel (channel)}
					<Button variant="link" onclick={() => resend(channel)} disabled={busy}>
						{channel === waiting.channel
							? t('login.phone_resend_same', { channel: t(`login.phone_channel.${channel}`) })
							: t('login.phone_resend_other', { channel: t(`login.phone_channel.${channel}`) })}
					</Button>
				{/each}
			{/if}
		</div>
	</Form>
{:else}
	<Form onsubmit={() => send(channel)}>
		{#if error}<Alert>{error}</Alert>{/if}

		<PhoneField
			label={t('field.phone')}
			bind:value={phone}
			bind:ready={phoneReady}
			{countries}
			{defaultCountry}
			disabled={busy}
			hint={t('login.phone_hint')}
		/>

		{#if signUp}{@render details()}{/if}

		<!-- Where the code goes, when there is a choice: one tile each, then
		     one button that sends it there. -->
		{#if channels.length > 1}
			<fieldset class="channels" disabled={busy}>
				<legend>{t('login.phone_channel_pick')}</legend>
				{#each channels as option (option)}
					<label class="channel">
						<input
							type="radio"
							name="channel"
							value={option}
							checked={option === channel}
							onchange={() => (picked = option)}
						/>
						<i
							class={option === 'telegram' ? 'ri-telegram-2-fill' : 'ri-whatsapp-fill'}
							aria-hidden="true"
						></i>
						{t(`login.phone_channel.${option}`)}
					</label>
				{/each}
			</fieldset>
		{/if}

		<Button type="submit" block loading={sending !== null} disabled={!canSend}>
			{t('login.phone_send_by', { channel: t(`login.phone_channel.${channel}`) })}
		</Button>
	</Form>
{/if}

<style>
	.identity {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--field-height);
		padding: 0 var(--space-2) 0 var(--nudge-14);
		border-radius: var(--radius-field);
		background: var(--color-well);
	}

	.number {
		flex: 1;
		min-width: 0;
		font-variant-numeric: tabular-nums;
	}

	.channels {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(8rem, 1fr));
		gap: var(--space-2);
		min-width: 0;
		margin: 0;
		padding: 0;
		border: 0;
	}

	legend {
		margin-bottom: var(--space-2);
		padding: 0;
		font: var(--font-heading-xs);
	}

	/* A tile: the card's ground and a hairline; the chosen one in the accent,
	   on its soft ground. */
	.channel {
		position: relative;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-2);
		height: var(--control-height);
		border: var(--av-border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: var(--font-heading-sm);
		cursor: pointer;
		transition:
			background-color var(--speed-fast),
			border-color var(--speed-fast);
	}

	.channel:hover {
		background: var(--color-field-hover);
	}

	.channel:has(input:checked) {
		border-color: var(--color-brand);
		background: var(--color-selected);
		box-shadow: inset 0 0 0 var(--av-border-width) var(--color-brand);
		color: var(--color-selected-text);
	}

	.channel:has(input:focus-visible) {
		outline: 2px solid var(--color-focus);
		outline-offset: 2px;
	}

	.channels:disabled .channel {
		cursor: not-allowed;
		opacity: 0.6;
	}

	.channel input {
		position: absolute;
		opacity: 0;
		pointer-events: none;
	}

	.channel i {
		font-size: var(--icon-lg);
	}

	.again {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-1) var(--space-3);
		font-size: var(--font-size-md);
	}
</style>
