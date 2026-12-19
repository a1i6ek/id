<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';

	import { onMount, tick } from 'svelte';

	import {
		ApiError,
		requiredSSO,
		signIn,
		type CodeChallenge,
		type PhoneChallenge,
		type PhoneChannel,
		type SSOConnection,
		type SignedIn
	} from '#lib/api/index.js';

	import {
		AuthCard,
		ChannelPicker,
		CodeForm,
		PasskeySignIn,
		PhoneCodeForm,
		SocialButtons,
		SSOButtons
	} from '#lib/components/auth/index.js';
	import {
		Alert,
		Button,
		Form,
		IdentifierField,
		Note,
		PageTitle,
		PasswordField,
		SegmentedControl
	} from '#lib/components/ui/index.js';
	import { messageOf, useTranslator } from '#lib/i18n/index.js';
	import { nameOf } from '#lib/utils/app-name.js';
	import { kindOf, type IdentifierKind } from '#lib/utils/identifier.js';
	import { authHref, leaveTo, secondFactorHref, ssoHref } from '#lib/utils/links.js';
	import { waysIn } from '#lib/utils/ways.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const t = useTranslator();

	const app = $derived(data.application);

	const flow = $derived(data.login);
	const ways = $derived(waysIn(flow, app));
	const closed = $derived(!flow.allow_sign_in);

	// The application may already know who is signing in (login_hint).
	// svelte-ignore state_referenced_locally
	let identifier = $state(data.signInRequest?.login_hint ?? '');
	/** Where both are offered, tabs pick a number or an address, as VK ID's: the number
	    first, unless the application named an address. */
	const tabbed = $derived(ways.phone && ways.email);
	// svelte-ignore state_referenced_locally
	let method = $state<'phone' | 'email'>(identifier.includes('@') ? 'email' : 'phone');
	/** What the field takes; the server reads it again and decides. */
	const accepts = $derived(tabbed ? method : ways.phone ? 'phone' : 'email');
	let kind = $state<IdentifierKind | null>(null);
	let ready = $state(false);
	/** The address, once the field holds one: what the password and SSO steps name. */
	const email = $derived(kind === 'email' ? identifier : '');
	// svelte-ignore state_referenced_locally
	let channel = $state<PhoneChannel>(flow.phone_channels[0] ?? 'telegram');
	let password = $state('');
	let error = $state('');
	let notice = $state('');
	let submitting = $state(false);
	let redirecting = $state('');
	let challenge = $state<CodeChallenge | null>(null);
	const registerHref = $derived(authHref('/register', data.request));
	let phoneWaiting = $state<PhoneChallenge | null>(null);

	/** Identifier first: the address, then how that address signs in. Every
	    address that is not at a single sign-on domain gets the same second
	    step, so the page tells nothing about who has an account. */
	let stage = $state<'identify' | 'password'>('identify');
	/** The person asked for the password, where a code is offered first. */
	let withPassword = $state(false);
	const sendsCode = $derived(ways.code && !(ways.password && withPassword));
	/** A connection that owns the address's domain without requiring itself,
	    offered beside the password. */
	let offeredSSO = $state<SSOConnection | null>(null);
	/** Nothing else is offered while a code is on its way to a phone. */
	const choosing = $derived(stage === 'identify' && phoneWaiting === null);

	const canIdentify = $derived(ready && !submitting);
	const canSubmit = $derived(email !== '' && password !== '' && !submitting);

	/** A number gets its code; an address has its domain looked up: a
	    connection that requires itself takes the address there; one that does
	    not is offered; otherwise, a code or the password. */
	async function identify() {
		if (!canIdentify) return;
		if (kind === 'phone') {
			await sendPhoneCode();
			return;
		}

		error = '';
		notice = '';
		submitting = true;
		offeredSSO = null;

		try {
			const { connection, enforced } = await signIn.discoverSSO(email);
			if (enforced) {
				redirecting = connection.name;
				leaveTo(ssoHref(connection.slug, { request: data.request, next: data.next, email }));
				return;
			}
			offeredSSO = connection;
		} catch (err) {
			if (!(err instanceof ApiError && err.code === 'no_sso_connection')) {
				error = messageOf(err, t);
				submitting = false;
				return;
			}
		}

		if (sendsCode) {
			await sendCode();
			return;
		}

		submitting = false;
		await showPassword();
	}

	async function showPassword() {
		stage = 'password';
		await tick();
		document.getElementById('login-password')?.querySelector('input')?.focus();
	}

	/** Emails a code to the address: the same answer whether or not it has an
	    account, which it makes once the code is typed back. */
	async function sendCode() {
		error = '';
		notice = '';
		submitting = true;

		try {
			const { code } = await signIn.start({ request: data.request ?? '', identifier: email });
			if (code) challenge = code;
			password = '';
		} catch (err) {
			const sso = requiredSSO(err);
			if (sso) {
				redirecting = sso.name;
				leaveTo(ssoHref(sso.slug, { request: data.request, next: data.next, email }));
				return;
			}
			error = messageOf(err, t);
		}
		submitting = false;
	}

	/** Sends a code to the number by the channel picked: the same answer
	    whether or not it has an account, which it makes once the code is right. */
	async function sendPhoneCode() {
		error = '';
		notice = '';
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

	/** From the code: back to the address, its password asked for. */
	async function passwordInstead() {
		challenge = null;
		withPassword = true;
		error = '';
		await showPassword();
	}

	/** From the password: a code to the same address instead. */
	function codeInstead() {
		withPassword = false;
		void sendCode();
	}

	/** Another tab: the field starts empty, for the other kind. */
	function switchMethod() {
		identifier = '';
		error = '';
		notice = '';
	}

	/** The arrow at the box's top: from any later step, back to the first, keeping
	    what was typed. */
	function back() {
		challenge = null;
		phoneWaiting = null;
		changeAddress();
	}

	function changeAddress() {
		// Another address gets a code first again.
		withPassword = false;
		stage = 'identify';
		password = '';
		error = '';
		offeredSSO = null;
	}

	// An application that already knows the address signing in (login_hint)
	// skips the first step where a password is the way in.
	onMount(() => {
		const hint = data.signInRequest?.login_hint ?? '';
		// A code is sent only when asked for, never as the page opens.
		if (hint && kindOf(hint, accepts) === 'email' && !sendsCode && ways.password) {
			void tick().then(identify);
		}
	});

	async function arrive(result: SignedIn, next: string) {
		if (result.password_change_required && result.reset_token) {
			let query = `token=${encodeURIComponent(result.reset_token)}&reason=temporary`;
			if (data.request) query += `&request=${encodeURIComponent(data.request)}`;
			// replace so the reset token does not stay in the browser's
			// history: this entry replaces the sign-in page rather than stacking
			// on it, and Back does not return to a URL carrying a live token.
			// eslint-disable-next-line svelte/no-navigation-without-resolve -- resolved, with a query
			await goto(`${resolve('reset-password')}?${query}`, { replace: true });
			return;
		}

		if (result.second_factor) {
			// eslint-disable-next-line svelte/no-navigation-without-resolve -- resolved, with a query
			await goto(secondFactorHref(data.request, next), { replace: true });
			return;
		}

		if (result.redirect_to) {
			leaveTo(result.redirect_to);
			return;
		}

		// Signed in to the account itself. One navigation, which reloads the
		// data on the way: a separate refreshAll would re-run this page's
		// load, whose redirect for a signed-in user races this goto. `next` is
		// a checked path on this site, but one with no route makes goto reject,
		// so it is loaded the plain way and shows the not-found page.
		try {
			// eslint-disable-next-line svelte/no-navigation-without-resolve -- a checked path on this site
			await goto(next, { refreshAll: true, replace: true });
		} catch {
			window.location.replace(next);
		}
	}

	function signedInWithCode(result: SignedIn) {
		void arrive(result, data.next);
	}

	function codeExpired(message: string) {
		challenge = null;
		submitting = false;
		password = '';
		error = message;
	}

	async function submit() {
		if (!canSubmit) return;

		error = '';
		notice = '';
		submitting = true;

		// Read before anything is awaited: once the session changes, this
		// page's data can be replaced under it.
		const next = data.next;

		try {
			const result = await signIn.login({ request: data.request ?? '', email, password });

			await arrive(result, next);
		} catch (err) {
			const sso = requiredSSO(err);
			if (sso) {
				redirecting = sso.name;
				password = '';
				leaveTo(ssoHref(sso.slug, { request: data.request, next, email }));
				return;
			}

			if (err instanceof ApiError && err.code === 'email_not_verified') {
				notice = messageOf(err, t);
			} else {
				error = messageOf(err, t);
			}
			password = '';
			submitting = false;
		}
	}
</script>

<PageTitle parts={[t('login.head'), nameOf(app, t)]} />

{#if data.expired}
	<AuthCard
		organization={data.organization}
		title={t('login.expired_title')}
		subtitle={t('login.expired_subtitle')}
	>
		<Alert tone="info">{t('login.expired_body')}</Alert>

		{#snippet below()}
			{t('login.expired_or')}
			<a href={resolve('login')}>{t('login.expired_link')}</a>
		{/snippet}
	</AuthCard>
{:else if closed}
	<AuthCard
		organization={data.organization}
		application={app}
		title={t('login.closed_title')}
		subtitle={app ? t('login.subtitle_app', { app: nameOf(app, t) }) : t('login.subtitle_account')}
	>
		<Alert tone="warning">{t('login.closed_body')}</Alert>
	</AuthCard>
{:else if challenge}
	<AuthCard
		organization={data.organization}
		application={app}
		title={t('login.code_title')}
		subtitle={t('login.code_subtitle', { email: challenge.email })}
		onback={back}
	>
		<CodeForm
			{challenge}
			application={app}
			organization={data.organization}
			onsignedin={signedInWithCode}
			onexpired={codeExpired}
		/>

		<!-- The password is the other way in, offered once the code is on its
		     way: the address is known by then. -->
		{#if ways.password}
			<div class="or"><span>{t('login.or')}</span></div>
			<Button block variant="subtle" icon="ri-lock-password-line" onclick={passwordInstead}>
				{t('login.with_password')}
			</Button>
		{/if}

		{#snippet below()}
			<a href={resolve('login')}>{t('login.code_back')}</a>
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
			: t('login.title')}
		subtitle={phoneWaiting
			? t('login.phone_code_subtitle', {
					channel: t(`login.phone_channel.${phoneWaiting.channel}`)
				})
			: t('login.start_subtitle')}
		consent={!phoneWaiting && stage === 'identify'
			? kind === 'phone'
				? t('login.phone_send_by', { channel: t(`login.phone_channel.${channel}`) })
				: t('login.next')
			: ''}
		onback={phoneWaiting || stage !== 'identify' ? back : undefined}
	>
		{#if phoneWaiting}
			<PhoneCodeForm
				challenge={phoneWaiting}
				application={app}
				organization={data.organization}
				onsignedin={(result) => arrive(result, data.next)}
				onrestart={phoneRestart}
				onchange={() => (phoneWaiting = null)}
				onresent={(next) => (phoneWaiting = next)}
			/>
		{:else if (ways.email || ways.phone) && stage === 'identify'}
			<Form onsubmit={identify}>
				{#if error}<Alert>{error}</Alert>{/if}
				{#if notice}<Alert tone="info">{notice}</Alert>{/if}
				{#if redirecting}
					<Alert tone="info">{t('login.sso_redirecting', { name: redirecting })}</Alert>
				{/if}

				{#if tabbed}
					<SegmentedControl
						label={t('login.tabs')}
						options={[
							{ value: 'phone', label: t('login.tab_phone'), icon: 'ri-smartphone-line' },
							{ value: 'email', label: t('login.tab_email'), icon: 'ri-mail-line' }
						]}
						bind:value={method}
						disabled={submitting}
						onchange={switchMethod}
					/>
				{/if}

				{#key accepts}
					<IdentifierField
						label={t(accepts === 'phone' ? 'field.phone' : 'field.email')}
						bind:value={identifier}
						bind:kind
						bind:ready
						{accepts}
						countries={flow.phone_countries}
						defaultCountry={flow.phone_default_country}
						passkeys={ways.passkey}
						disabled={submitting}
						hint={accepts === 'email' ? undefined : t('login.identifier_hint')}
					/>
				{/key}

				{#if kind === 'phone' && flow.phone_channels.length > 1}
					<ChannelPicker
						channels={flow.phone_channels}
						bind:value={channel}
						disabled={submitting}
					/>
				{/if}

				<Button type="submit" block loading={submitting} disabled={!canIdentify}>
					{kind === 'phone'
						? t('login.phone_send_by', { channel: t(`login.phone_channel.${channel}`) })
						: t('login.next')}
				</Button>
			</Form>
		{:else if ways.password}
			<Form onsubmit={submit}>
				{#if error}<Alert>{error}</Alert>{/if}
				{#if notice}<Alert tone="info">{notice}</Alert>{/if}

				<div class="identity">
					<i class="ri-user-line" aria-hidden="true"></i>
					<span class="address">{email}</span>
					<Button variant="link" onclick={changeAddress} disabled={submitting}>
						{t('login.change')}
					</Button>
				</div>
				<!-- The address, for a password manager to save beside the
				     password: the field it was typed in has gone. -->
				<input
					class="username"
					type="email"
					name="email"
					autocomplete="username"
					value={email}
					readonly
					tabindex="-1"
					aria-hidden="true"
				/>

				{#if offeredSSO}
					<Button
						block
						variant="subtle"
						onclick={() =>
							leaveTo(
								ssoHref(offeredSSO!.slug, {
									request: data.request,
									next: data.next,
									email
								})
							)}
					>
						{t('login.continue_with', { name: offeredSSO.name })}
					</Button>
					<Note align="center" size="sm">{t('login.or_password')}</Note>
				{/if}

				<div id="login-password">
					<PasswordField
						label={t('field.password')}
						bind:value={password}
						disabled={submitting}
						aside={flow.allow_password_reset
							? { label: t('login.forgot'), href: authHref('/forgot-password', data.request) }
							: undefined}
					/>
				</div>

				<Button type="submit" block loading={submitting} disabled={!canSubmit}>
					{submitting ? t('login.submitting') : t('login.submit')}
				</Button>

				{#if ways.code}
					<Note align="center" size="sm">
						<Button variant="link" onclick={codeInstead} disabled={submitting}>
							{t('login.use_code')}
						</Button>
					</Note>
				{/if}
			</Form>
		{/if}

		{#if !ways.email && !ways.phone && error}<Alert>{error}</Alert>{/if}

		{#if ways.passkey && choosing}
			<PasskeySignIn
				request={data.request}
				disabled={submitting}
				onsignedin={(result) => arrive(result, data.next)}
				onerror={(message) => (error = message)}
				autofill={ways.email}
			/>
		{/if}

		<SocialButtons
			providers={ways.social && choosing ? data.socialProviders : []}
			request={data.request}
			next={data.next}
			label={t('login.social')}
			disabled={submitting}
		/>

		<SSOButtons
			connections={choosing ? data.ssoConnections : []}
			request={data.request}
			next={data.next}
			disabled={submitting}
		/>

		{#if data.ssoAvailable && choosing}
			<Note align="center" size="sm">
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
				<a href={authHref('/sso', data.request)}>{t('login.sso')}</a>
			</Note>
		{/if}

		{#snippet below()}
			{#if ways.signUpLink && !data.expired}
				{t('login.no_account')}
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
				<a href={registerHref}>{t('login.create_one')}</a>
			{/if}
		{/snippet}
	</AuthCard>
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

	.address {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		flex: 1;
		min-width: 0;
		font-weight: var(--font-weight-regular);
	}

	.username {
		display: none;
	}

	.or {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	.or::before,
	.or::after {
		flex: 1;
		height: 1px;
		background: var(--color-border);
		content: '';
	}
</style>
