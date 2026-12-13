<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { createQuery } from '@tanstack/svelte-query';
	import { ADMIN_API_PATH, pageTitle } from '#lib/brand.js';
	import { DetailHeader, Tabs, Tag, type Tab } from '#lib/components/ui/index.js';
	import ApplicationMark from '#lib/components/applications/ApplicationMark.svelte';
	import { can } from '#lib/permissions.js';
	import { applicationAccessOptions, applicationOptions } from '#lib/query/index.js';
	import ApplicationActivity from '#lib/components/applications/ApplicationActivity.svelte';
	import ApplicationApis from '#lib/components/applications/ApplicationApis.svelte';
	import ApplicationCredentials from '#lib/components/applications/ApplicationCredentials.svelte';
	import ApplicationOverview from '#lib/components/applications/ApplicationOverview.svelte';
	import ApplicationSettings from '#lib/components/applications/ApplicationSettings.svelte';
	import ClientSetup from '#lib/components/applications/ClientSetup.svelte';
	import MachineSetup from '#lib/components/applications/MachineSetup.svelte';
	import MobileConfigExport from '#lib/components/applications/MobileConfigExport.svelte';
	import TokenPreviewPanel from '#lib/components/applications/TokenPreviewPanel.svelte';
	import { profiles } from '#lib/components/applications/applications.js';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	const query = createQuery(() => applicationOptions(data.application.id, data.application));
	const application = $derived(query.data);

	const editable = $derived(can(data.admin, 'applications.write', application.id));
	const kind = $derived(profiles[application.profile]);

	let tab = $derived<string>(data.tab);

	/** What it may call, for its Connect tab: asked for only there. */
	const access = createQuery(() => ({
		...applicationAccessOptions(application.id),
		enabled: tab === 'connect'
	}));

	function show(value: string) {
		tab = value;

		const url = new URL(page.url.href);
		if (value === 'overview') url.searchParams.delete('tab');
		else url.searchParams.set('tab', value);

		// The same page, with only its query changed.
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		void goto(url, { shallow: true, replace: true, state: page.state });
	}

	const tabs: Tab[] = [
		{ value: 'overview', label: 'Overview', icon: 'ri-dashboard-line' },
		{ value: 'connect', label: 'Connect', icon: 'ri-plug-line' },
		{ value: 'apis', label: 'API access', icon: 'ri-code-box-line' },
		{ value: 'credentials', label: 'Credentials', icon: 'ri-key-2-line' },
		{ value: 'settings', label: 'Settings', icon: 'ri-settings-3-line' },
		{ value: 'activity', label: 'Activity', icon: 'ri-history-line' }
	];

	const adminApiUrl = $derived(`${page.url.origin}${ADMIN_API_PATH}`);
</script>

<svelte:head><title>{pageTitle(application.name, 'Applications')}</title></svelte:head>

<div class="page">
	<DetailHeader
		trail={[{ label: 'Applications', href: resolve('/(panel)/applications') }]}
		title={application.name}
		identifier={{ value: application.client_id, label: 'Client ID' }}
		description={application.description || undefined}
	>
		{#snippet mark()}
			<ApplicationMark {application} size="lg" />
		{/snippet}
		{#snippet tags()}
			<Tag tone="neutral">{kind.label}</Tag>
			<Tag tone={application.is_enabled ? 'success' : 'neutral'} dot>
				{application.is_enabled ? 'Enabled' : 'Disabled'}
			</Tag>
		{/snippet}
		{#snippet actions()}
			{#if application.profile === 'native'}
				<MobileConfigExport {application} />
			{/if}
		{/snippet}
	</DetailHeader>

	<Tabs {tabs} bind:value={() => tab, show} label="Application sections">
		{#snippet panel(value)}
			<div class="panel">
				{#if value === 'overview'}
					<ApplicationOverview {application} onTab={show} />
				{:else if value === 'connect'}
					{#if application.profile === 'machine'}
						<MachineSetup {application} access={access.data} {adminApiUrl} />
					{:else}
						<ClientSetup {application} access={access.data} {adminApiUrl} />
					{/if}
				{:else if value === 'apis'}
					<ApplicationApis applicationId={application.id} {editable} />
					<section class="preview" aria-labelledby="preview-title">
						<h3 id="preview-title">Preview a token</h3>
						<TokenPreviewPanel {application} admin={data.admin} />
					</section>
				{:else if value === 'credentials'}
					<ApplicationCredentials {application} {editable} />
				{:else if value === 'settings'}
					<ApplicationSettings {application} {editable} />
				{:else if value === 'activity'}
					<ApplicationActivity {application} />
				{/if}
			</div>
		{/snippet}
	</Tabs>
</div>

<style>
	.page {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.panel {
		padding-bottom: var(--space-6);
	}

	.preview {
		margin-top: var(--space-6);
	}

	.preview h3 {
		margin: 0 0 var(--space-1);
		font-size: var(--font-size-md);
	}
</style>
