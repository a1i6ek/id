<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = {
		tone?: 'danger' | 'warning' | 'info' | 'success';
		children: Snippet;
	};

	let { tone = 'danger', children }: Props = $props();

	const icons = {
		danger: 'ri-close-circle-fill',
		warning: 'ri-error-warning-fill',
		info: 'ri-information-fill',
		success: 'ri-checkbox-circle-fill'
	};
</script>

<!-- An error is announced as soon as it appears; a notice is just read in its
     place. -->
<div class="alert {tone}" role={tone === 'danger' ? 'alert' : 'status'}>
	<i class={icons[tone]} aria-hidden="true"></i>
	<div class="body">{@render children()}</div>
</div>

<!-- VKUI's form status: the tone's soft ground, its filled icon, and the
     sentence in the tone's text colour, saying what to do next. -->
<style>
	.alert {
		--tone: var(--vk-danger);
		--tone-surface: var(--vk-danger-soft);
		--tone-text: var(--vk-danger-text);

		display: flex;
		align-items: flex-start;
		gap: var(--nudge-8);
		padding: var(--space-3);
		border-radius: var(--radius-md);
		background: var(--tone-surface);
		color: var(--tone-text);
		font: var(--font-body-sm);
	}

	.alert > i {
		flex-shrink: 0;
		color: var(--tone);
		font-size: var(--icon-lg);
		line-height: var(--line-height-sm);
	}

	.body {
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.body :global(a) {
		color: inherit;
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}

	.warning {
		--tone: var(--vk-warning);
		--tone-surface: var(--vk-warning-soft);
		--tone-text: var(--vk-warning-text);
	}

	.info {
		--tone: var(--vk-brand);
		--tone-surface: var(--vk-info-soft);
		--tone-text: var(--vk-info-text);
	}

	.success {
		--tone: var(--vk-success);
		--tone-surface: var(--vk-success-soft);
		--tone-text: var(--vk-success-text);
	}
</style>
