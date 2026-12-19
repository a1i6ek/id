<script lang="ts">
	import { resolve } from '$app/paths';
	import { signOut as endSession, type User } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { displayName, identifierOf } from '#lib/utils/format.js';
	import { Avatar } from '../ui/index.js';

	let { user }: { user: User } = $props();

	const t = useTranslator();

	let menu = $state<HTMLDetailsElement>();
	let signingOut = $state(false);

	const name = $derived(displayName(user));
	const identifier = $derived(identifierOf(user));

	function close(focus = false) {
		if (!menu?.open) return;

		menu.open = false;
		if (focus) menu.querySelector('summary')?.focus();
	}

	// A <details> opens and closes itself; a menu also closes when somebody
	// clicks elsewhere or presses Escape.
	function outside(event: PointerEvent) {
		if (menu && !menu.contains(event.target as Node)) close();
	}

	function escape(event: KeyboardEvent) {
		if (event.key === 'Escape') close(true);
	}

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
</script>

<svelte:document onpointerdown={outside} onkeydown={escape} />

<!-- Who is signed in, and what they can do from anywhere: the account's
     sections and signing out, behind their avatar, as VKUI's apps do. -->
<details class="account" bind:this={menu}>
	<summary aria-label={t('account.menu')}>
		<Avatar {user} />
		<span class="name">{name}</span>
		<i class="ri-arrow-down-s-line chevron" aria-hidden="true"></i>
	</summary>

	<div class="menu">
		<div class="who">
			<Avatar {user} size="lg" />
			<div class="lines">
				<strong>{name}</strong>
				{#if identifier && identifier !== name}<span>{identifier}</span>{/if}
			</div>
		</div>

		<nav aria-label={t('account.nav')}>
			<a href={resolve('')} onclick={() => close()}>
				<i class="ri-user-line" aria-hidden="true"></i>{t('account.profile')}
			</a>
			<a href={resolve('security')} onclick={() => close()}>
				<i class="ri-lock-line" aria-hidden="true"></i>{t('account.security')}
			</a>
			<a href={resolve('applications')} onclick={() => close()}>
				<i class="ri-apps-line" aria-hidden="true"></i>{t('account.applications')}
			</a>
		</nav>

		<button type="button" class="signout" disabled={signingOut} onclick={signOut}>
			<i class="ri-logout-box-r-line" aria-hidden="true"></i>{t('action.sign_out')}
		</button>
	</div>
</details>

<style>
	.account {
		position: relative;
	}

	summary {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		height: var(--control-height);
		padding: 0 var(--space-1) 0 var(--nudge-2);
		border-radius: var(--radius-round);
		color: var(--color-text);
		list-style: none;
		cursor: pointer;
		user-select: none;
	}

	summary::-webkit-details-marker {
		display: none;
	}

	summary:hover,
	.account[open] summary {
		background: var(--vk-hover);
	}

	summary:focus-visible {
		outline: 2px solid var(--color-focus);
		outline-offset: 2px;
	}

	.name {
		max-width: 12rem;
		overflow: hidden;
		font: var(--font-heading-xs);
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.chevron {
		color: var(--vk-icon-secondary);
		transition: transform var(--speed);
	}

	.account[open] .chevron {
		transform: rotate(180deg);
	}

	.menu {
		position: absolute;
		top: calc(100% + var(--space-2));
		right: 0;
		z-index: 30;
		display: flex;
		flex-direction: column;
		width: min(18rem, calc(100vw - 2 * var(--space-3)));
		padding: var(--space-2) 0;
		border-radius: var(--radius-popover);
		background: var(--popover-surface);
		box-shadow: var(--shadow-md);
		animation: drop var(--speed) ease-out;
	}

	@keyframes drop {
		from {
			opacity: 0;
			transform: translateY(-4px);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.menu {
			animation: none;
		}
	}

	.who {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-2) var(--space-4) var(--space-3);
		border-bottom: 1px solid var(--color-border);
	}

	.lines {
		display: flex;
		flex-direction: column;
		gap: var(--nudge-2);
		min-width: 0;
	}

	.lines strong {
		font: var(--font-heading-sm);
		overflow-wrap: anywhere;
	}

	.lines span {
		color: var(--color-text-hint);
		font: var(--font-body-sm);
		overflow-wrap: anywhere;
	}

	nav {
		display: flex;
		flex-direction: column;
		padding: var(--space-2) 0;
		border-bottom: 1px solid var(--color-border);
	}

	a,
	.signout {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-height: var(--control-height-lg);
		padding: 0 var(--space-4);
		border: 0;
		background: transparent;
		color: var(--color-text);
		font: var(--font-body);
		text-align: left;
		text-decoration: none;
		cursor: pointer;
	}

	a i,
	.signout i {
		color: var(--vk-brand);
		font-size: var(--icon-xl);
	}

	a:hover,
	.signout:hover,
	a:focus-visible,
	.signout:focus-visible {
		background: var(--vk-hover);
		outline: none;
	}

	.signout {
		margin-top: var(--space-2);
		color: var(--color-danger);
	}

	.signout i {
		color: inherit;
	}

	.signout:disabled {
		opacity: 0.64;
		cursor: progress;
	}

	/* On a phone the avatar is the button; the menu says the rest. */
	@media (max-width: 47.99rem) {
		.name,
		.chevron {
			display: none;
		}

		summary {
			padding: 0 var(--nudge-2);
		}
	}
</style>
