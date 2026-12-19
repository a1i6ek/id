<script module lang="ts">
	import type { IconName } from '../ui/index.js';

	/** The standard scopes, each with how the list draws it. An API's scope takes the API's own
	    words instead. */
	const standard: Record<string, IconName> = {
		openid: 'ri-user-line',
		profile: 'ri-profile-line',
		email: 'ri-mail-line',
		phone: 'ri-phone-line',
		offline_access: 'ri-time-line',
		roles: 'ri-shield-user-line'
	};
</script>

<script lang="ts">
	import type { RequestedScope, SignedInUser } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { sharedValue } from '#lib/utils/scopes.js';

	/** user, when known, shows beside each scope what allowing it shares from the account. */
	type Props = { scopes: RequestedScope[]; user?: SignedInUser | null };

	let { scopes, user = null }: Props = $props();

	const t = useTranslator();

	function describe(scope: RequestedScope): string {
		if (scope.name in standard) return t(`consent.scope.${scope.name}`);
		return t('consent.scope.api', {
			api: scope.api ?? '',
			scope: scope.description || scope.name
		});
	}
</script>

<ul class="scopes">
	{#each scopes as scope (scope.name)}
		<li>
			<i class={standard[scope.name] ?? 'ri-key-2-line'} aria-hidden="true"></i>
			<div class="scope">
				<span>{describe(scope)}</span>
				{#if user}
					{@const value = sharedValue(scope.name, user)}
					{#if value}
						<span class="value">{value}</span>
					{:else if value === ''}
						<span class="value none">{t('consent.scope_none')}</span>
					{/if}
				{/if}
			</div>
		</li>
	{/each}
</ul>

<style>
	.scopes {
		display: grid;
		margin: 0;
		padding: 0;
		border: 1px solid var(--color-border);
		border-radius: var(--radius-box);
		list-style: none;
	}

	li {
		display: grid;
		grid-template-columns: auto 1fr;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-3);
	}

	li + li {
		border-top: 1px solid var(--color-border);
	}

	i {
		color: var(--color-text-hint);
	}

	.scope {
		display: grid;
		min-width: 0;
	}

	.value {
		overflow-wrap: anywhere;
		font-weight: var(--font-weight-semibold);
	}

	.none {
		color: var(--color-text-hint);
		font-size: var(--font-size-sm);
		font-weight: var(--font-weight-regular);
	}
</style>
