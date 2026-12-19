<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { signOut as endSession, type User } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { displayName, identifierOf } from '#lib/utils/format.js';
	import { Avatar, Button, Menu, type MenuItem } from '../ui/index.js';
	import ModalPage from '../ui/ModalPage.svelte';

	let { user }: { user: User } = $props();

	const t = useTranslator();

	let signingOut = $state(false);
	let confirming = $state(false);

	const name = $derived(displayName(user));
	const identifier = $derived(identifierOf(user));

	/** Ends the session here, then at the issuer, which comes back to the account and so to its
	    sign-in. A full navigation: nothing of the account stays on screen. */
	async function signOut() {
		signingOut = true;
		let location = '/';
		try {
			location = await endSession();
		} finally {
			window.location.replace(location);
		}
	}

	const items = $derived<MenuItem[]>([
		{
			label: t('account.profile'),
			icon: 'ri-user-line',
			href: resolve(''),
			current: page.url.pathname === resolve('')
		},
		{
			label: t('account.security'),
			icon: 'ri-shield-keyhole-line',
			href: resolve('security'),
			current: page.url.pathname === resolve('security')
		},
		{
			label: t('account.applications'),
			icon: 'ri-apps-line',
			href: resolve('applications'),
			current: page.url.pathname === resolve('applications')
		},
		{ separator: true },
		{
			label: t('action.sign_out'),
			icon: 'ri-logout-box-r-line',
			danger: true,
			disabled: signingOut,
			onselect: () => (confirming = true)
		}
	]);
</script>

<!-- Behind the avatar: who is signed in, in two short lines, then the
     account's three pages and signing out, which asks first. -->
<Menu {items} label={t('account.menu')} busy={signingOut} round>
	{#snippet button()}
		<Avatar {user} />
	{/snippet}

	{#snippet header()}
		<div class="who">
			<Avatar {user} />
			<div class="lines">
				<span class="name" title={name}>{name}</span>
				{#if identifier && identifier !== name}<span class="identifier" title={identifier}
						>{identifier}</span
					>{/if}
			</div>
		</div>
	{/snippet}
</Menu>

<ModalPage
	bind:open={confirming}
	title={t('account.sign_out_title')}
	closeLabel={t('action.cancel')}
>
	<p class="confirm">{t('account.sign_out_body')}</p>
	<div class="actions">
		<Button block colorPalette="danger" loading={signingOut} onclick={() => void signOut()}>
			{t('action.sign_out')}
		</Button>
		<Button block variant="soft" disabled={signingOut} onclick={() => (confirming = false)}>
			{t('action.cancel')}
		</Button>
	</div>
</ModalPage>

<style>
	.confirm {
		margin: 0 0 var(--space-4);
		color: var(--color-text-hint);
		font: var(--font-body);
	}

	.actions {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}

	.who {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
	}

	.lines {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
	}

	.name {
		overflow: hidden;
		color: var(--color-text);
		font: var(--font-heading-xs);
		white-space: nowrap;
		text-overflow: ellipsis;
	}

	.identifier {
		overflow: hidden;
		color: var(--color-text-hint);
		font: var(--font-caption);
		white-space: nowrap;
		text-overflow: ellipsis;
	}
</style>
