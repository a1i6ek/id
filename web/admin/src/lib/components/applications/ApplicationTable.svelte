<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Application } from '#lib/api/index.js';
	import {
		Badge,
		CellText,
		Code,
		type Column,
		CopyButton,
		DataTable,
		Tag
	} from '#lib/components/ui/index.js';
	import { formatDateTime, formatRelative } from '#lib/utils/format.js';
	import ApplicationMark from './ApplicationMark.svelte';
	import { BUILT_IN, profiles } from './applications';

	type Props = {
		empty?: string;
		emptyHint?: string;
		emptyAction?: Snippet;
		applications: Application[];
		onOpen: (application: Application) => void;
		selected?: string[];
		onSelect?: (ids: string[]) => void;
	};

	let {
		applications,
		onOpen,
		selected,
		onSelect,
		empty = 'No applications match this.',
		emptyHint,
		emptyAction
	}: Props = $props();

	const columns: Column[] = [
		{ key: 'name', label: 'Application', min: '16rem', grow: true },
		{ key: 'type', label: 'Type', min: '10rem' },
		{ key: 'client_id', label: 'Client ID', min: '15rem' },
		{ key: 'last_used_at', label: 'Last used', min: '8rem' },
		{ key: 'status', label: 'Status', min: '7rem' }
	];
</script>

<DataTable
	{columns}
	rows={applications}
	{empty}
	{emptyHint}
	{emptyAction}
	{onOpen}
	label={(application) => `Open ${application.name}`}
	canSelect={(application) => !BUILT_IN.has(application.client_id)}
	{selected}
	{onSelect}
>
	{#snippet row(application)}
		<td>
			<span class="identity">
				<ApplicationMark {application} />
				<CellText title={application.name} detail={application.description || undefined}>
					{#if BUILT_IN.has(application.client_id)}
						<Badge>Built-in</Badge>
					{/if}
				</CellText>
			</span>
		</td>

		<td>
			<span class="type">{profiles[application.profile].label}</span>
		</td>

		<td>
			<!-- Copying the ID is not opening the application. -->
			<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
			<span class="client" onclick={(event) => event.stopPropagation()}>
				<Code tone="quiet" truncate title={application.client_id}>{application.client_id}</Code>
				<CopyButton value={application.client_id} label={`${application.name}'s client ID`} />
			</span>
		</td>

		<td>
			{#if application.last_used_at}
				<span class="when" title={formatDateTime(application.last_used_at)}>
					{formatRelative(application.last_used_at)}
				</span>
			{:else}
				<span class="never">Never</span>
			{/if}
		</td>

		<td>
			<Tag tone={application.is_enabled ? 'success' : 'neutral'} dot>
				{application.is_enabled ? 'Enabled' : 'Disabled'}
			</Tag>
		</td>
	{/snippet}
</DataTable>

<style>
	.identity {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-width: 0;
	}

	.identity > :global(.cell-text) {
		flex: 1;
		min-width: 0;
	}

	.type {
		color: var(--color-text-hint);
		white-space: nowrap;
	}

	.client {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		max-width: 15rem;
	}

	.when {
		color: var(--color-text);
		white-space: nowrap;
	}

	.never {
		color: var(--color-text-disabled);
	}
</style>
