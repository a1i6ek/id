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
	import { Alert, Button, Checkbox, Form, Note, TextField } from '../ui/index.js';

	type Props = {
		/** The code on its way, as the start answered it. */
		challenge: PhoneChallenge;
		application: Application | null;
		organization: Organization | null;
		/** The terms, where they were agreed to with the number (signing up). */
		accepted?: boolean;
		onsignedin: (result: SignedIn) => void;
		/** The code is spent or out of tries: the number is asked for again, with why. */
		onrestart: (message: string) => void;
		/** Another number, asked for by the person. */
		onchange: () => void;
		/** A code sent again, perhaps by the other channel. */
		onresent?: (challenge: PhoneChallenge) => void;
	};

	let {
		challenge,
		application,
		organization,
		accepted = $bindable(false),
		onsignedin,
		onrestart,
		onchange,
		onresent
	}: Props = $props();

	const t = useTranslator();

	// svelte-ignore state_referenced_locally
	let waiting = $state<PhoneChallenge>(challenge);
	let code = $state('');
	/** A number with no account yet asks for the terms once its code is right. */
	let askDetails = $state(false);
	let error = $state('');
	let notice = $state('');
	let sending = $state<PhoneChannel | null>(null);
	let submitting = $state(false);
	// svelte-ignore state_referenced_locally
	let countdown = $state(challenge.resend_after);

	const agreements = $derived(legalLinks(application, organization));
	const needsConsent = $derived(askDetails && agreements.length > 0);
	const busy = $derived(sending !== null || submitting);
	const canSubmit = $derived(code.trim() !== '' && !busy && (!needsConsent || accepted));

	// A whole code, typed or filled in from a message, is sent at once:
	// once per code, so a wrong one cleared and retyped goes again, and
	// one waiting on the terms waits for the button.
	let sentByItself = '';
	$effect(() => {
		const typed = code.trim();
		if (
			canSubmit &&
			waiting.code_length > 0 &&
			typed.length === waiting.code_length &&
			/^\d+$/.test(typed) &&
			typed !== sentByItself
		) {
			sentByItself = typed;
			void submit();
		}
	});

	$effect(() => {
		if (countdown <= 0) return;

		const timer = setInterval(() => {
			countdown = Math.max(countdown - 1, 0);
		}, 1000);

		return () => clearInterval(timer);
	});

	function isOver(err: unknown): boolean {
		return (
			err instanceof ApiError && (err.code === 'code_expired' || err.code === 'code_attempts_used')
		);
	}

	async function resend(channel: PhoneChannel) {
		if (busy || countdown > 0) return;

		error = '';
		notice = '';
		sending = channel;

		try {
			const { phone: next } = await signIn.resendPhoneCode({ handle: waiting.handle, channel });
			waiting = next;
			countdown = next.resend_after;
			code = '';
			onresent?.(next);
			notice = t('login.phone_resent', { channel: t(`login.phone_channel.${channel}`) });
		} catch (err) {
			if (isOver(err)) {
				onrestart(messageOf(err, t));
				return;
			}
			error = messageOf(err, t);
		} finally {
			sending = null;
		}
	}

	async function submit() {
		if (!canSubmit) return;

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
			submitting = false;
			if (isOver(err)) {
				onrestart(messageOf(err, t));
				return;
			}

			// Every try counts against the code, right or not.
			waiting = { ...waiting, attempts_left: Math.max(waiting.attempts_left - 1, 0) };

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
</script>

<Form onsubmit={submit}>
	{#if error}<Alert>{error}</Alert>{/if}
	{#if notice}<Alert tone="info">{notice}</Alert>{/if}

	<div class="identity">
		<i class="ri-smartphone-line" aria-hidden="true"></i>
		<span class="number">{waiting.phone}</span>
		<Button variant="link" onclick={onchange} disabled={busy}>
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

	.again {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-1) var(--space-3);
		font-size: var(--font-size-md);
	}
</style>
