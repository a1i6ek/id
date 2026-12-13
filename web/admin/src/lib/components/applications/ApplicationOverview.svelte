<script lang="ts">
	import { resolve } from '$app/paths';
	import type { Application } from '#lib/api/index.js';
	import { Badge, Button, Fact, Facts } from '#lib/components/ui/index.js';
	import { formatDateTime, formatRelative } from '#lib/utils/format.js';
	import { connectionValues, credentialStatus } from './connection';
	import ValueList from './ValueList.svelte';

	type Props = { application: Application; onTab: (tab: string) => void };

	let { application, onTab }: Props = $props();

	const credential = $derived(credentialStatus(application));
	const machine = $derived(application.profile === 'machine');
	const values = $derived(connectionValues(application));
	const roles = $derived(`${resolve('/(panel)/roles')}?application=${application.id}`);
</script>

<div class="overview">
	<div class="main">
		<section class="card" aria-labelledby="connect-title">
			<header>
				<h2 id="connect-title">Connect it</h2>
				<p>
					{machine
						? 'Its service asks the token endpoint for a token with its client ID and key, then calls an API with it.'
						: 'Give its code these values: the issuer is enough for a library to find every endpoint.'}
				</p>
			</header>
			<ValueList {values} />
		</section>

		<div class="next">
			<button type="button" class="step" onclick={() => onTab('connect')}>
				<i class="ri-plug-line" aria-hidden="true"></i>
				<span>
					<strong>Follow the setup guide</strong>
					<small>Working code for your framework, made from these values.</small>
				</span>
				<i class="ri-arrow-right-s-line go" aria-hidden="true"></i>
			</button>
			<button type="button" class="step" onclick={() => onTab('apis')}>
				<i class="ri-code-box-line" aria-hidden="true"></i>
				<span>
					<strong>Give it an API</strong>
					<small>
						{machine
							? 'A service needs one: its tokens are for an API.'
							: 'Optional: signing in works without one.'}
					</small>
				</span>
				<i class="ri-arrow-right-s-line go" aria-hidden="true"></i>
			</button>
		</div>
	</div>

	<aside>
		<Facts title="Details">
			<Fact label="Credential" onclick={() => onTab('credentials')} action="Manage its credential">
				<Badge tone={credential.tone}>{credential.label}</Badge>
			</Fact>
			{#if !machine}
				<Fact label="Roles">
					<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
					<a href={roles} aria-label="Its roles: {application.role_count}"
						>{application.role_count}</a
					>
				</Fact>
			{/if}
			<Fact label="Last got a token">
				{#if application.last_used_at}
					<span title={formatDateTime(application.last_used_at)}>
						{formatRelative(application.last_used_at)}
					</span>
				{:else}
					<span class="none">Never</span>
				{/if}
			</Fact>
			<Fact label="Created">{formatDateTime(application.created_at)}</Fact>
		</Facts>

		{#if !application.is_enabled}
			<p class="off">Disabled: it signs nobody in and gets no tokens until it is enabled again.</p>
		{/if}

		<Button variant="subtle" onclick={() => onTab('settings')}>
			<i class="ri-settings-3-line" aria-hidden="true"></i>
			Edit settings
		</Button>
	</aside>
</div>

<style>
	.overview {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 20rem;
		align-items: start;
		gap: var(--space-5);
	}

	.main,
	aside {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		min-width: 0;
	}

	aside {
		position: sticky;
		top: var(--space-4);
	}

	.card {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		padding: var(--space-4);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-surface);
		background: var(--color-surface);
	}

	.card header {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}

	h2 {
		font: var(--font-heading-sm);
		margin: 0;
	}

	.card p {
		font: var(--font-body);
		margin: 0;
		color: var(--color-text-hint);
	}

	.next {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-3);
	}

	.step {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-3) var(--space-4);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-surface);
		background: var(--color-surface);
		color: var(--color-text);
		font: var(--font-body);
		text-align: left;
		cursor: pointer;
		transition: border-color var(--speed-fast);
	}

	.step:hover {
		border-color: var(--color-border-strong);
	}

	.step > i:first-child {
		color: var(--color-text-hint);
		font-size: var(--font-size-xl);
	}

	.step span {
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: var(--space-1);
		min-width: 0;
	}

	.step strong {
		font: var(--font-heading-xs);
	}

	.step small {
		font: var(--font-body-sm);
		color: var(--color-text-hint);
	}

	.go {
		color: var(--color-text-hint);
	}

	.none {
		color: var(--color-text-disabled);
	}

	.off {
		font: var(--font-body-sm);
		margin: 0;
		padding: var(--space-2) var(--space-3);
		border-radius: var(--radius-box);
		background: var(--surface-warning);
	}

	a {
		color: var(--color-link);
	}

	@media (max-width: 72rem) {
		.overview {
			grid-template-columns: minmax(0, 1fr);
		}

		aside {
			position: static;
		}
	}

	@media (max-width: 40rem) {
		.next {
			grid-template-columns: minmax(0, 1fr);
		}
	}
</style>
