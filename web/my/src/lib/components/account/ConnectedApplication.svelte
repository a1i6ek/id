<script module lang="ts">
	/** The sentence and icon for each scope the server grants; any other is shown by name. */
	const scopes: Record<string, { key: string; icon: string }> = {
		openid: { key: 'apps.scope_openid', icon: 'ri-login-circle-line' },
		profile: { key: 'apps.scope_profile', icon: 'ri-user-line' },
		email: { key: 'apps.scope_email', icon: 'ri-mail-line' },
		phone: { key: 'apps.scope_phone', icon: 'ri-phone-line' },
		offline_access: { key: 'apps.scope_offline', icon: 'ri-refresh-line' },
		roles: { key: 'apps.scope_roles', icon: 'ri-shield-user-line' }
	};
</script>

<script lang="ts">
	import { refreshAll } from '$app/navigation';
	import { account, type ConnectedApplication } from '#lib/api/index.js';
	import { messageOf, useTranslator } from '#lib/i18n/index.js';
	import { notify } from '#lib/state/toast.svelte.js';
	import { formatDate, timeAgo } from '#lib/utils/format.js';
	import AppMark from './AppMark.svelte';
	import { Button } from '../ui/index.js';
	import ModalPage from '../ui/ModalPage.svelte';

	type Props = {
		application: ConnectedApplication;
		timezone: string;
	};

	let { application: app, timezone }: Props = $props();

	const t = useTranslator();

	let confirming = $state(false);
	let disconnecting = $state(false);

	async function disconnect() {
		disconnecting = true;

		try {
			await account.disconnect(app.client_id);
			notify.success(t('apps.disconnected', { app: app.name }), t('apps.disconnected_body'));
			confirming = false;
			await refreshAll();
		} catch (err) {
			notify.error(messageOf(err, t));
		} finally {
			disconnecting = false;
		}
	}
</script>

<!-- One application that can act for the person: its mark and name, what
     it may do, since when, and a way to take it back, asked again first. -->
<article class="app" aria-labelledby="app-{app.client_id}">
	<header>
		<AppMark name={app.name} logo={app.logo_url} size={48} />
		<div class="who">
			<h2 id="app-{app.client_id}" title={app.name}>{app.name}</h2>
			<p>
				<i class="ri-time-line" aria-hidden="true"></i>
				{t('apps.last_used', { when: timeAgo(app.last_used_at, t) })}
			</p>
		</div>
	</header>

	<section class="can">
		<h3>{t('apps.it_can')}</h3>
		<ul>
			{#each app.scopes as scope (scope)}
				<li>
					<span class="glyph" aria-hidden="true">
						<i class={scopes[scope]?.icon ?? 'ri-checkbox-circle-line'}></i>
					</span>
					<span>{scopes[scope] ? t(scopes[scope].key) : scope}</span>
				</li>
			{/each}
		</ul>
	</section>

	<footer>
		<p class="since">
			{t('apps.connected_since', { when: formatDate(app.authorized_at, t, timezone) })}
			{#if app.website_url}
				<span aria-hidden="true">·</span>
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
				<a href={app.website_url} target="_blank" rel="noopener noreferrer">
					{t('apps.visit')}<i class="ri-external-link-line" aria-hidden="true"></i>
				</a>
			{/if}
		</p>
		<Button
			variant="soft"
			colorPalette="danger"
			size="sm"
			icon="ri-link-unlink"
			onclick={() => (confirming = true)}
		>
			{t('apps.disconnect')}
		</Button>
	</footer>
</article>

<ModalPage
	bind:open={confirming}
	title={t('apps.disconnect_confirm', { app: app.name })}
	closeLabel={t('apps.keep')}
>
	<p class="confirm">{t('apps.disconnect_body')}</p>
	<div class="actions">
		<Button block colorPalette="danger" loading={disconnecting} onclick={disconnect}>
			{t('apps.disconnect')}
		</Button>
		<Button block variant="soft" disabled={disconnecting} onclick={() => (confirming = false)}>
			{t('apps.keep')}
		</Button>
	</div>
</ModalPage>

<style>
	/* The account's card: the profile's surface, radius and shadow. */
	.app {
		display: flex;
		flex-direction: column;
		min-width: 0;
		border-radius: var(--radius-surface);
		background: var(--color-surface);
		box-shadow: var(--shadow-card);
	}

	header {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-4);
	}

	.who {
		flex: 1;
		min-width: 0;
	}

	h2 {
		margin: 0;
		overflow: hidden;
		font: var(--font-heading-sm);
		white-space: nowrap;
		text-overflow: ellipsis;
	}

	.who p {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		margin: var(--nudge-2) 0 0;
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	.who p i {
		display: flex;
		font-size: var(--icon-md);
	}

	.can {
		padding: 0 var(--space-4) var(--space-3);
	}

	h3 {
		margin: 0 0 var(--space-2);
		color: var(--color-text-hint);
		font: var(--font-heading-xs);
	}

	/* Each permission a small block of its own, two to a row where there
	   is room: its icon in a circle of the card's white, then what it allows. */
	ul {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(13rem, 1fr));
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}

	li {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-width: 0;
		padding: var(--space-2) var(--space-3) var(--space-2) var(--space-2);
		border-radius: var(--radius-md);
		background: var(--color-secondary);
		font: var(--font-body-sm);
	}

	.glyph {
		display: grid;
		flex: none;
		place-items: center;
		width: var(--control-height);
		height: var(--control-height);
		border-radius: var(--radius-round);
		background: var(--color-surface);
		color: var(--color-link);
		font-size: var(--icon-lg);
	}

	footer {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2) var(--space-3);
		padding: var(--space-3) var(--space-4);
		border-top: var(--vk-border-width) solid var(--color-border);
	}

	.since {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1);
		margin: 0;
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	.since a {
		display: inline-flex;
		align-items: center;
		gap: var(--nudge-2);
		color: var(--color-link);
		text-decoration: none;
	}

	.since a:hover {
		text-decoration: underline;
	}

	.since a i {
		font-size: var(--icon-md);
	}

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
</style>
