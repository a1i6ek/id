<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { API } from '#lib/api/index.js';
	import {
		Badge,
		CellText,
		Code,
		CopyButton,
		DataTable,
		Tag,
		Thumb,
		type Column
	} from '#lib/components/ui/index.js';
	import { apiIcon } from './scopes';

	type Props = {
		empty?: string;
		emptyHint?: string;
		emptyAction?: Snippet;
		apis: API[];
		onOpen: (api: API) => void;
		selected?: string[];
		onSelect?: (ids: string[]) => void;
	};

	let {
		apis,
		onOpen,
		selected,
		onSelect,
		empty = 'No APIs yet. Register one to give applications something to ask for tokens for.',
		emptyHint,
		emptyAction
	}: Props = $props();

	const columns: Column[] = [
		{ key: 'name', label: 'API', min: '16rem', grow: true },
		{ key: 'identifier', label: 'Identifier', min: '16rem' },
		{ key: 'scopes', label: 'Scopes', min: '14rem' },
		{ key: 'access', label: 'Access', min: '9rem' },
		{ key: 'applications', label: 'Applications', min: '8rem', align: 'end' }
	];

	const SHOWN = 2;
</script>

<DataTable
	{columns}
	rows={apis}
	{empty}
	{emptyHint}
	{emptyAction}
	{onOpen}
	label={(api) => `Open ${api.name}`}
	{selected}
	{onSelect}
>
	{#snippet row(api)}
		<td>
			<span class="identity">
				<Thumb icon={apiIcon(api)} size="xs" />
				<CellText title={api.name} detail={api.description || undefined}>
					{#if api.system}
						<Badge>Built-in</Badge>
					{/if}
				</CellText>
			</span>
		</td>

		<td>
			<!-- Copying the identifier is not opening the API. -->
			<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
			<span class="identifier" onclick={(event) => event.stopPropagation()}>
				<Code tone="quiet" truncate title={api.identifier}>{api.identifier}</Code>
				<CopyButton value={api.identifier} label={`${api.name}'s identifier`} />
			</span>
		</td>

		<td>
			<span class="scopes">
				{#each api.scopes.slice(0, SHOWN) as scope (scope.id)}
					<Tag small mono>{scope.name}</Tag>
				{:else}
					<span class="muted">None</span>
				{/each}
				{#if api.scopes.length > SHOWN}
					<span class="muted">+{api.scopes.length - SHOWN}</span>
				{/if}
			</span>
		</td>

		<td>
			<Tag tone={api.enforce_roles ? 'success' : 'neutral'} dot>
				{api.enforce_roles ? 'By roles' : 'By application'}
			</Tag>
		</td>

		<td class="end"><span class="count">{api.application_count}</span></td>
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

	.identifier {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		max-width: 18rem;
	}

	.scopes {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		white-space: nowrap;
	}

	.muted {
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
	}

	.count {
		font-variant-numeric: tabular-nums;
	}
</style>
