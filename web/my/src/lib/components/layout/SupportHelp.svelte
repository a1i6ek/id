<script lang="ts">
	import type { Organization } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import Button from '../ui/Button.svelte';

	type Props = {
		/** Whose support it is: its address and number, where the panel set them. */
		organization?: Organization | null;
	};

	let { organization = null }: Props = $props();

	const t = useTranslator();
	const uid = $props.id();

	let dialog = $state<HTMLDialogElement>();

	const email = $derived(organization?.support_email?.trim() ?? '');
	const phone = $derived(organization?.support_phone?.trim() ?? '');

	function open() {
		dialog?.showModal();
	}

	function close() {
		dialog?.close();
	}

	// A click on the dimmed page around the card closes it, as VKUI's ModalCard.
	function backdrop(event: MouseEvent) {
		if (event.target === dialog) close();
	}
</script>

<!-- Under the sign-in box: the way to the organisation's support, in a
     card of its own (VKUI's ModalCard), with a call and a message a tap
     away. Shown only where the panel set an address or a number. -->
{#if email || phone}
	<div class="help">
		<Button variant="ghost" size="sm" icon="ri-question-line" onclick={open}>
			{t('support.open')}
		</Button>
	</div>

	<dialog bind:this={dialog} aria-labelledby="support-title-{uid}" onclick={backdrop}>
		<div class="card">
			<button
				type="button"
				class="control close"
				data-icon
				data-variant="ghost"
				data-size="sm"
				aria-label={t('support.close')}
				onclick={close}
			>
				<i class="ri-close-line" aria-hidden="true"></i>
			</button>

			<span class="badge" aria-hidden="true"><i class="ri-customer-service-2-line"></i></span>
			<h2 id="support-title-{uid}">{t('support.title')}</h2>
			<p class="body">{t('support.body')}</p>

			<ul>
				{#if phone}
					<li>
						<i class="ri-phone-line icon" aria-hidden="true"></i>
						<span class="text">
							<span class="kind">{t('support.phone')}</span>
							<span class="value">{phone}</span>
						</span>
						<a
							class="control"
							data-variant="soft"
							data-size="sm"
							href="tel:{phone.replace(/[^+0-9]/g, '')}">{t('support.call')}</a
						>
					</li>
				{/if}
				{#if email}
					<li>
						<i class="ri-mail-line icon" aria-hidden="true"></i>
						<span class="text">
							<span class="kind">{t('support.email')}</span>
							<span class="value">{email}</span>
						</span>
						<a class="control" data-variant="soft" data-size="sm" href="mailto:{email}"
							>{t('support.write')}</a
						>
					</li>
				{/if}
			</ul>

			<Button block variant="subtle" onclick={close}>{t('support.close')}</Button>
		</div>
	</dialog>
{/if}

<style>
	.help {
		display: flex;
		justify-content: center;
		margin-top: var(--space-3);
	}

	.help :global(.control) {
		color: var(--color-text-hint);
	}

	dialog {
		width: min(100% - 2 * var(--space-4), 22.5rem);
		max-width: none;
		margin: auto;
		padding: 0;
		border: 0;
		border-radius: var(--radius-surface);
		background: var(--color-surface);
		color: var(--color-text);
		box-shadow: var(--shadow-md);
	}

	dialog::backdrop {
		background: var(--color-overlay);
	}

	dialog[open] {
		animation: appear var(--speed) ease-out;
	}

	@keyframes appear {
		from {
			opacity: 0;
			transform: scale(0.96);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		dialog[open] {
			animation: none;
		}
	}

	.card {
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
		padding: var(--space-5) var(--space-4) var(--space-4);
		text-align: center;
	}

	.close {
		position: absolute;
		top: var(--space-2);
		right: var(--space-2);
	}

	.badge {
		display: grid;
		place-items: center;
		width: 56px;
		height: 56px;
		margin-bottom: var(--space-3);
		border-radius: 50%;
		background: var(--vk-field);
		color: var(--vk-stroke-accent);
		font-size: var(--field-icon);
	}

	h2 {
		margin: 0;
		font: var(--font-heading-lg);
	}

	.body {
		margin: var(--space-2) 0 var(--space-4);
		color: var(--color-text-hint);
		font: var(--font-body-sm);
		text-wrap: pretty;
	}

	ul {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		width: 100%;
		margin: 0 0 var(--space-4);
		padding: 0;
		list-style: none;
	}

	/* A contact: VKUI's SimpleCell on the field grey, the way to reach it
	   at its end. */
	li {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-2) var(--space-2) var(--space-2) var(--space-3);
		border-radius: var(--radius-field);
		background: var(--vk-field);
		text-align: start;
	}

	.icon {
		display: flex;
		color: var(--vk-icon-secondary);
		font-size: var(--field-icon);
	}

	.text {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
	}

	.kind {
		color: var(--vk-text-subhead);
		font: var(--font-caption);
	}

	.value {
		overflow: hidden;
		font: var(--font-body);
		white-space: nowrap;
		text-overflow: ellipsis;
	}

	li a {
		flex: none;
		text-decoration: none;
	}
</style>
