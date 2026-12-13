<script lang="ts">
	import { applicationsApi, type Application } from '#lib/api/index.js';
	import { Button, Drawer, Select, notify } from '#lib/components/ui/index.js';
	import { saveJson } from '#lib/utils/download.js';
	import { buildChoices } from './applications';

	type Props = { application: Application };

	let { application }: Props = $props();

	const packages = $derived(buildChoices(application.android_apps.map((app) => app.package_name)));
	const appIds = $derived(buildChoices(application.ios_app_ids));
	/** One build of each is exported at once; with several, the administrator picks. */
	const picking = $derived(packages.length > 1 || appIds.length > 1);

	let open = $state(false);
	let busy = $state(false);
	let androidPackage = $state('');
	let iosAppId = $state('');

	function start() {
		androidPackage = packages[0]?.value ?? '';
		iosAppId = appIds[0]?.value ?? '';
		if (picking) open = true;
		else void download();
	}

	async function download() {
		busy = true;
		try {
			const config = await applicationsApi.mobileConfig(application.id, {
				android_package: androidPackage,
				ios_app_id: iosAppId
			});
			saveJson('config.json', config);
			open = false;
		} catch (err) {
			notify.error(err, 'Could not export config.json');
		} finally {
			busy = false;
		}
	}
</script>

<Button variant="subtle" icon="ri-download-2-line" loading={busy && !open} onclick={start}>
	Export config.json
</Button>

<Drawer
	bind:open
	title="Export config.json"
	subtitle="The file the mobile app ships as config/auth.json, for one build."
>
	<div class="pickers">
		{#if packages.length > 1}
			<Select label="Android package" bind:value={androidPackage} options={packages} />
		{/if}
		{#if appIds.length > 1}
			<Select label="iOS app ID" bind:value={iosAppId} options={appIds} />
		{/if}
	</div>

	{#snippet actions()}
		<Button variant="subtle" onclick={() => (open = false)}>Cancel</Button>
		<Button icon="ri-download-2-line" loading={busy} onclick={download}>Export</Button>
	{/snippet}
</Drawer>

<style>
	.pickers {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}
</style>
