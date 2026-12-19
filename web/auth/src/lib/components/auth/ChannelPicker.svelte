<script lang="ts">
	import type { PhoneChannel } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';

	type Props = {
		/** The ways a code can be sent, in the order offered. */
		channels: PhoneChannel[];
		/** The channel picked; the first until one is. */
		value: PhoneChannel;
		disabled?: boolean;
	};

	let { channels, value = $bindable(), disabled = false }: Props = $props();

	const t = useTranslator();
</script>

<!-- Where the code goes, when there is a choice: one tile each. -->
<fieldset class="channels" {disabled}>
	<legend>{t('login.phone_channel_pick')}</legend>
	{#each channels as option (option)}
		<label class="channel">
			<input type="radio" name="channel" value={option} bind:group={value} />
			<i
				class={option === 'telegram' ? 'ri-telegram-2-fill' : 'ri-whatsapp-fill'}
				aria-hidden="true"
			></i>
			{t(`login.phone_channel.${option}`)}
		</label>
	{/each}
</fieldset>

<style>
	.channels {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(8rem, 1fr));
		gap: var(--space-2);
		min-width: 0;
		margin: 0;
		padding: 0;
		border: 0;
	}

	legend {
		margin-bottom: var(--space-2);
		padding: 0;
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	/* A tile, a field's height and fill; the chosen one bordered in blue. */
	.channel {
		position: relative;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-2);
		height: var(--field-height);
		border: var(--vk-border-width) solid var(--color-input-border);
		border-radius: var(--radius-field);
		background: var(--color-field);
		font: var(--font-button-lg);
		cursor: pointer;
		transition:
			background-color var(--speed-fast),
			border-color var(--speed-fast);
	}

	.channel:hover {
		border-color: var(--color-input-border-hover);
	}

	.channel:has(input:checked) {
		border-color: var(--vk-brand);
		box-shadow: inset 0 0 0 var(--vk-border-width) var(--vk-brand);
	}

	.channel:has(input:checked) i {
		color: var(--vk-brand);
	}

	.channel:has(input:focus-visible) {
		outline: 2px solid var(--color-focus);
		outline-offset: 2px;
	}

	.channels:disabled .channel {
		cursor: not-allowed;
		opacity: 0.52;
	}

	.channel input {
		position: absolute;
		opacity: 0;
		pointer-events: none;
	}

	.channel i {
		font-size: var(--icon-lg);
	}
</style>
