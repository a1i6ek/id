<script lang="ts">
	type Props = {
		title: string;
		description?: string;
	};

	let { title, description }: Props = $props();
</script>

<div class="heading">
	<h1>{title}</h1>
	{#if description}<p>{description}</p>{/if}
</div>

<style>
	h1 {
		font: var(--font-heading-xl);
		letter-spacing: -0.01em;
	}

	@media (min-width: 40rem) {
		h1 {
			font: var(--font-display);
		}
	}

	p {
		margin-top: var(--space-1);
		color: var(--color-text-hint);
	}
</style>
