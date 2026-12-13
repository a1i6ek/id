<script lang="ts">
	import type { Snippet } from 'svelte';
	import CopyButton from './CopyButton.svelte';

	type Crumb = { label: string; href: string };

	/** The head of one thing's page: where it sits, its mark, its name and
	    state, the identifier other systems know it by, and what may be done
	    with it. */
	type Props = {
		trail: Crumb[];
		title: string;
		/** Its logo or type, drawn large beside the name. */
		mark: Snippet;
		tags?: Snippet;
		identifier: { value: string; label: string };
		description?: string;
		actions?: Snippet;
	};

	let { trail, title, mark, tags, identifier, description, actions }: Props = $props();
</script>

<header class="detail-header">
	<nav class="trail" aria-label="Breadcrumb">
		{#each trail as crumb, index (crumb.href)}
			{#if index > 0}<span class="separator" aria-hidden="true">/</span>{/if}
			<!-- The page resolved the address: it knows the route. -->
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
			<a href={crumb.href}>{crumb.label}</a>
		{/each}
	</nav>

	<div class="row">
		<div class="identity">
			<span class="mark">{@render mark()}</span>

			<div class="text">
				<div class="name">
					<h1>{title}</h1>
					{#if tags}<div class="tags">{@render tags()}</div>{/if}
				</div>

				<div class="sub">
					<span class="identifier">
						<code title={identifier.label}>{identifier.value}</code>
						<CopyButton value={identifier.value} label={identifier.label} />
					</span>
					{#if description}
						<span class="description" title={description}>{description}</span>
					{/if}
				</div>
			</div>
		</div>

		{#if actions}<div class="actions">{@render actions()}</div>{/if}
	</div>
</header>

<style>
	.detail-header {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		min-width: 0;
	}

	.trail {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1);
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
	}

	.trail a {
		color: inherit;
		text-decoration: none;
		transition: color var(--speed-fast);
	}

	.trail a:hover {
		color: var(--color-text);
	}

	.separator {
		color: var(--color-text-disabled);
	}

	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3) var(--space-4);
	}

	.identity {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-width: 0;
	}

	.mark {
		display: inline-flex;
		flex-shrink: 0;
	}

	.text {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		min-width: 0;
	}

	.name {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
	}

	h1 {
		font: var(--font-heading-xl);
		overflow: hidden;
		margin: 0;
		color: var(--color-text);
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.tags {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1);
	}

	.sub {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-width: 0;
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
	}

	.identifier {
		display: inline-flex;
		flex-shrink: 0;
		align-items: center;
		gap: var(--space-1);
	}

	code {
		font-family: var(--font-family-mono);
		font-size: var(--font-size-md);
	}

	.description {
		overflow: hidden;
		padding-left: var(--space-3);
		border-left: 1px solid var(--color-border);
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.actions {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}
</style>
