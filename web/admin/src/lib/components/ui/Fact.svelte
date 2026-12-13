<script lang="ts">
	import type { Snippet } from 'svelte';

	/** One fact in Facts; with onclick, its value opens where it is managed. */
	type Props = { label: string; children: Snippet; onclick?: () => void; action?: string };

	let { label, children, onclick, action }: Props = $props();
</script>

<div class="fact">
	<dt>{label}</dt>
	<dd>
		{#if onclick}
			<button type="button" {onclick} aria-label={action}>
				{@render children()}
				<i class="ri-arrow-right-s-line" aria-hidden="true"></i>
			</button>
		{:else}
			{@render children()}
		{/if}
	</dd>
</div>

<style>
	.fact {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
		min-height: var(--control-height);
		padding: var(--space-2) 0;
	}

	dt {
		flex-shrink: 0;
		color: var(--color-text-hint);
		font: var(--font-body);
	}

	dd {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: var(--space-1);
		min-width: 0;
		margin: 0;
		color: var(--color-text);
		font: var(--font-body);
		text-align: right;
		overflow-wrap: anywhere;
	}

	button {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		padding: 0;
		border: none;
		background: none;
		color: inherit;
		font: inherit;
		cursor: pointer;
	}

	button i {
		color: var(--color-text-hint);
	}

	button:hover {
		color: var(--color-link);
		text-decoration: underline;
		text-underline-offset: 3px;
	}
</style>
