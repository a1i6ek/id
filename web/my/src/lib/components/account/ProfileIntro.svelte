<script lang="ts">
	import { resolve } from '$app/paths';
	import type { TwoStep, User } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { identifierOf } from '#lib/utils/format.js';
	import { Avatar, Badge, LinkButton } from '../ui/index.js';

	type Props = {
		user: User;
		/** Null when it could not be read: the badge is left out rather than guessed. */
		twoStep: TwoStep | null;
	};

	let { user, twoStep }: Props = $props();

	const t = useTranslator();

	const name = $derived(`${user.first_name} ${user.last_name}`.trim());
	const proved = $derived(user.email ? user.email_verified : user.phone_verified);
	// Offered and not yet on: the one thing this page asks of the person.
	const unprotected = $derived(Boolean(twoStep?.offered && !twoStep.enabled));
</script>

<!-- Who this account is, at a glance, as VKUI's profile card: the avatar,
     the name, what it signs in with, and whether that and the second step
     are in place; under it, the second step to turn on when it is off. -->
<section class="intro" aria-labelledby="profile-name">
	<div class="who">
		<Avatar {user} size="xl" />
		<div class="lines">
			<h1 id="profile-name">{name || t('account.your_account')}</h1>
			<p class="identity">
				{#if identifierOf(user)}<span>{identifierOf(user)}</span>{/if}
				{#if user.username}<span class="handle">@{user.username}</span>{/if}
			</p>
			<div class="badges">
				<!-- An account that signs in only through a social provider has no
				     address or number to verify. -->
				{#if user.email || user.phone}
					{#if proved}
						<Badge size="sm" tone="success" icon="ri-check-line">{t('profile.verified')}</Badge>
					{:else}
						<Badge size="sm" tone="warning">{t('profile.not_verified')}</Badge>
					{/if}
				{/if}
				{#if twoStep?.enabled}
					<Badge size="sm" tone="success" icon="ri-shield-check-line">
						{t('profile.two_step_on')}
					</Badge>
				{:else if twoStep?.offered}
					<Badge size="sm">{t('profile.two_step_off')}</Badge>
				{/if}
			</div>
		</div>
	</div>

	{#if unprotected}
		<div class="protect">
			<span class="tile"><i class="ri-shield-keyhole-line" aria-hidden="true"></i></span>
			<div class="words">
				<strong>{t('profile.protect_title')}</strong>
				<span>{t('profile.protect_body')}</span>
			</div>
			<LinkButton href={resolve('security')} size="md">{t('profile.protect_action')}</LinkButton>
		</div>
	{/if}
</section>

<style>
	.intro {
		overflow: hidden;
		border-radius: var(--radius-surface);
		background: var(--color-surface);
		box-shadow: var(--shadow-card);
	}

	.who {
		display: flex;
		align-items: center;
		gap: var(--space-4);
		padding: var(--space-5) var(--space-4);
	}

	.lines {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		min-width: 0;
	}

	h1 {
		margin: 0;
		font: var(--font-heading-xl);
		overflow-wrap: anywhere;
	}

	.identity {
		display: flex;
		flex-wrap: wrap;
		gap: 0 var(--space-2);
		margin: 0;
		color: var(--color-text-hint);
		font: var(--font-body);
		overflow-wrap: anywhere;
	}

	.handle::before {
		margin-inline-end: var(--space-2);
		content: '·';
	}

	.identity > .handle:first-child::before {
		content: none;
	}

	.badges {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		margin-top: var(--space-1);
	}

	.protect {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-3) var(--space-4);
		border-top: 1px solid var(--color-border);
		background: var(--vk-warning-soft);
	}

	.tile {
		display: grid;
		place-items: center;
		flex-shrink: 0;
		width: 40px;
		height: 40px;
		border-radius: var(--radius-round);
		background: var(--color-surface);
		color: var(--vk-warning-text);
		font-size: var(--icon-xl);
	}

	.words {
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: var(--nudge-2);
		min-width: 0;
	}

	.words strong {
		font: var(--font-heading-sm);
	}

	.words span {
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	/* On a phone the card stands its avatar over the name, centred, and
	   the prompt's button under its words. */
	@media (max-width: 30rem) {
		.who {
			flex-direction: column;
			text-align: center;
		}

		.lines {
			align-items: center;
		}

		.identity,
		.badges {
			justify-content: center;
		}

		.protect {
			flex-wrap: wrap;
		}

		.protect :global(.control) {
			flex: 1 0 100%;
		}
	}
</style>
