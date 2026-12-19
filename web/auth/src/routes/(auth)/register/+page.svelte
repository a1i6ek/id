<script lang="ts">
	import { goto } from '$app/navigation';
	import {
		ApiError,
		requiredSSO,
		signIn,
		type PhoneChallenge,
		type PhoneChannel,
		type SignedIn
	} from '#lib/api/index.js';
	import {
		AuthCard,
		ChannelPicker,
		PhoneCodeForm,
		SocialButtons
	} from '#lib/components/auth/index.js';
	import {
		Alert,
		Button,
		Checkbox,
		Form,
		IdentifierField,
		NewPasswordFields,
		PageTitle
	} from '#lib/components/ui/index.js';
	import { messageOf, useTranslator } from '#lib/i18n/index.js';
	import { nameOf } from '#lib/utils/app-name.js';
	import type { IdentifierKind } from '#lib/utils/identifier.js';
	import { legalLinks } from '#lib/utils/legal.js';
	import { authHref, leaveTo, secondFactorHref, ssoHref } from '#lib/utils/links.js';
	import { newPasswordReady } from '#lib/utils/password.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const t = useTranslator();

	const app = $derived(data.application);

	// Within an application's sign-in, that application and its flow decide;
	// on the account's own sign-in page, the default flow does. An account
	// is made with an address and a password, or with a number and a code.
	const allowed = $derived(
		data.login.allow_registration && (app === null || app.allow_registration)
	);
	const offerEmail = $derived(data.login.steps.includes('password'));
	const offerPhone = $derived(
		data.login.steps.includes('phone_code') && (data.login.phone_channels ?? []).length > 0
	);
	const open = $derived(allowed && (offerEmail || offerPhone));

	/** One field, as on the sign-in page: an address goes on to a password, a number to a code. */
	const accepts = $derived(offerEmail && offerPhone ? 'either' : offerPhone ? 'phone' : 'email');
	const loginHref = $derived(authHref('/login', data.request));
	let phoneWaiting = $state<PhoneChallenge | null>(null);
	// svelte-ignore state_referenced_locally
	let channel = $state<PhoneChannel>(data.login.phone_channels[0] ?? 'telegram');

	const agreements = $derived(legalLinks(app, data.organization));
	const needsConsent = $derived(agreements.length > 0);

	// svelte-ignore state_referenced_locally
	let identifier = $state(data.signInRequest?.login_hint ?? '');
	let kind = $state<IdentifierKind | null>(null);
	let ready = $state(false);
	const email = $derived(kind === 'email' ? identifier : '');
	let password = $state('');
	let confirm = $state('');
	let accepted = $state(false);
	let error = $state('');
	let sent = $state('');
	let submitting = $state(false);

	const agreed = $derived(!needsConsent || accepted);
	const canSubmit = $derived(
		ready &&
			!submitting &&
			agreed &&
			(kind === 'phone' || (kind === 'email' && newPasswordReady(password, confirm)))
	);

	async function submit() {
		if (!canSubmit || data.expired) return;
		if (kind === 'phone') {
			await sendPhoneCode();
			return;
		}

		error = '';
		submitting = true;

		try {
			const result = await signIn.register({
				request: data.request ?? '',
				email,
				password,
				accept_terms: accepted
			});

			await arrive(result);
		} catch (err) {
			const sso = requiredSSO(err);
			if (sso) {
				leaveTo(ssoHref(sso.slug, { request: data.request, email }));
				return;
			}

			if (err instanceof ApiError && err.code === 'email_not_verified') {
				sent = messageOf(err, t);
			} else {
				error = messageOf(err, t);
			}
			submitting = false;
		}
	}

	/** A number signs up by its code, the terms agreed to first. */
	async function sendPhoneCode() {
		error = '';
		submitting = true;

		try {
			const { phone } = await signIn.start({
				request: data.request ?? '',
				identifier,
				channel
			});
			if (phone) phoneWaiting = phone;
		} catch (err) {
			error = messageOf(err, t);
		}
		submitting = false;
	}

	function phoneRestart(message: string) {
		phoneWaiting = null;
		error = message;
	}

	// Where a new account goes next, as the sign-in page sends a sign-in: a
	// second factor the flow requires, an emailed code, the application, or
	// the account itself.
	async function arrive(result: SignedIn) {
		if (result.second_factor) {
			// eslint-disable-next-line svelte/no-navigation-without-resolve -- resolved, with a query
			await goto(secondFactorHref(data.request, data.next), { replace: true });
			return;
		}

		if (result.redirect_to) {
			leaveTo(result.redirect_to);
			return;
		}

		try {
			// eslint-disable-next-line svelte/no-navigation-without-resolve -- a checked path on this site
			await goto(data.next, { refreshAll: true, replace: true });
		} catch {
			window.location.replace(data.next);
		}
	}
</script>

<PageTitle parts={[t('register.head'), nameOf(app, t)]} />

{#if sent}
	<AuthCard organization={data.organization} application={app} title={t('verify.title')}>
		<Alert tone="info">{sent}</Alert>

		{#snippet below()}
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
			<a href={authHref('/login', data.request)}>{t('action.back_to_sign_in')}</a>
		{/snippet}
	</AuthCard>
{:else if data.expired}
	<AuthCard organization={data.organization} title={t('login.expired_title')}>
		<Alert tone="info">{t('login.expired_body')}</Alert>
	</AuthCard>
{:else if !open}
	<AuthCard organization={data.organization} application={app} title={t('register.closed_title')}>
		<Alert tone="info">
			{app ? t('register.closed_body', { app: nameOf(app, t) }) : t('register.closed_body_here')}
		</Alert>

		{#snippet below()}
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
			<a href={authHref('/login', data.request)}>{t('action.back_to_sign_in')}</a>
		{/snippet}
	</AuthCard>
{:else}
	<AuthCard
		organization={data.organization}
		application={app}
		title={phoneWaiting
			? t('login.phone_code_title', {
					channel: t(`login.phone_channel.${phoneWaiting.channel}`)
				})
			: t('register.title')}
		subtitle={phoneWaiting
			? t('login.phone_code_subtitle', {
					channel: t(`login.phone_channel.${phoneWaiting.channel}`)
				})
			: app
				? t('register.subtitle_app', { app: nameOf(app, t) })
				: undefined}
	>
		{#if phoneWaiting}
			<PhoneCodeForm
				challenge={phoneWaiting}
				application={app}
				organization={data.organization}
				bind:accepted
				onsignedin={(result) => void arrive(result)}
				onrestart={phoneRestart}
				onchange={() => (phoneWaiting = null)}
				onresent={(next) => (phoneWaiting = next)}
			/>
		{:else}
			<Form onsubmit={submit}>
				{#if error}<Alert>{error}</Alert>{/if}

				<IdentifierField
					label={t(
						accepts === 'either'
							? 'field.identifier'
							: accepts === 'phone'
								? 'field.phone'
								: 'field.email'
					)}
					bind:value={identifier}
					bind:kind
					bind:ready
					{accepts}
					countries={data.login.phone_countries}
					defaultCountry={data.login.phone_default_country}
					disabled={submitting}
				/>

				{#if kind === 'email'}
					<NewPasswordFields bind:password bind:confirm initial disabled={submitting} />
				{/if}

				{#if needsConsent}
					<Checkbox bind:checked={accepted} disabled={submitting}>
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

				{#if kind === 'phone' && data.login.phone_channels.length > 1}
					<ChannelPicker
						channels={data.login.phone_channels}
						bind:value={channel}
						disabled={submitting}
					/>
				{/if}

				<Button type="submit" block loading={submitting} disabled={!canSubmit}>
					{kind === 'phone'
						? t('login.phone_send_by', { channel: t(`login.phone_channel.${channel}`) })
						: submitting
							? t('register.submitting')
							: t('register.submit')}
				</Button>
			</Form>
		{/if}

		<SocialButtons
			providers={phoneWaiting ? [] : data.socialProviders}
			request={data.request}
			label={t('register.social')}
			disabled={submitting}
		/>

		{#snippet below()}
			{t('register.have_account')}
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
			<a href={loginHref}>{t('action.sign_in')}</a>
		{/snippet}
	</AuthCard>
{/if}
