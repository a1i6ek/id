<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = {
		/** Shown while true; closing it (the button, Escape, the backdrop) sets it false. */
		open?: boolean;
		title: string;
		/** What the close buttons say to a screen reader. */
		closeLabel: string;
		/** VKUI's widths on a wide screen: s 430, m 680. */
		size?: 's' | 'm';
		children: Snippet;
	};

	let { open = $bindable(false), title, closeLabel, size = 's', children }: Props = $props();

	const uid = $props.id();

	let dialog = $state<HTMLDialogElement>();
	let page = $state<HTMLDivElement>();
	let closing = $state(false);

	// The longest way out, the phone's slide down: the page leaves only once it is over.
	const LEAVE_MS = 200;

	$effect(() => {
		if (!dialog) return;

		if (open && !dialog.open) {
			closing = false;
			dialog.showModal();
			// The page itself takes focus, as VKUI's does, not its first button: nothing is
			// ringed before the reader moves.
			page?.focus({ preventScroll: true });
		} else if (!open && dialog.open && !closing) {
			leave();
		}
	});

	function leave() {
		if (matchMedia('(prefers-reduced-motion: reduce)').matches) {
			dialog?.close();
			return;
		}

		closing = true;
		setTimeout(() => {
			closing = false;
			dialog?.close();
		}, LEAVE_MS);
	}

	function dismiss() {
		open = false;
	}

	// Escape is the dialog's own: it closes the way the buttons do, animated.
	function cancel(event: Event) {
		event.preventDefault();
		dismiss();
	}

	// A press on the dimmed page around the modal closes it, as VKUI's does.
	function backdrop(event: MouseEvent) {
		if (event.target === dialog) dismiss();
	}
</script>

<!-- VKUI's ModalPage: on a wide screen a page centred over the dimmed one,
     on a phone a sheet that slides up from the bottom; its close button in
     its header, at the end. -->
<dialog
	bind:this={dialog}
	class="modal"
	data-size={size}
	data-closing={closing || undefined}
	aria-labelledby="modal-title-{uid}"
	oncancel={cancel}
	onclose={() => (open = false)}
	onclick={backdrop}
>
	<div class="page" bind:this={page} tabindex="-1">
		<header class="head">
			<h2 id="modal-title-{uid}">{title}</h2>
			<button type="button" class="dismiss-in" aria-label={closeLabel} onclick={dismiss}>
				<i class="ri-close-line" aria-hidden="true"></i>
			</button>
		</header>
		<div class="content">
			{@render children()}
		</div>
	</div>
</dialog>

<style>
	/* The dialog is only the frame: the page inside it is what shows. */
	.modal {
		width: min(100% - 2 * var(--space-4), 430px);
		max-width: none;
		max-height: none;
		margin: auto;
		padding: 0;
		overflow: visible;
		border: 0;
		background: transparent;
		color: var(--color-text);
	}

	.modal[data-size='m'] {
		width: min(100% - 2 * var(--space-4), 680px);
	}

	/* VKUI's backdrop: its overlay colour in light, a deeper black on a
	   dark page (palette.css), no blur, fading in over 0.2 s and out over
	   0.1 s. */
	.modal::backdrop {
		background: var(--vk-modal-backdrop);
		animation: backdrop-in 200ms linear;
	}

	.modal[data-closing]::backdrop {
		animation: backdrop-out 100ms linear forwards;
	}

	.page {
		outline: none;
		display: flex;
		flex-direction: column;
		max-height: min(640px, 100dvh - 2 * var(--space-6));
		overflow: hidden;
		border-radius: var(--radius-surface);
		background: var(--vk-card-overlay);
		box-shadow: var(--shadow-md);
		animation: page-in 200ms ease-in 100ms both;
	}

	.modal[data-closing] .page {
		animation: page-out 100ms ease-out forwards;
	}

	.head {
		display: flex;
		flex: none;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		min-height: var(--bar-height);
		padding: 0 var(--space-3) 0 var(--space-4);
		border-bottom: var(--vk-border-width) solid var(--color-border);
	}

	h2 {
		margin: 0;
		font: var(--font-heading-lg);
		overflow-wrap: anywhere;
	}

	.content {
		overflow-y: auto;
		padding: var(--space-4);
		overscroll-behavior: contain;
	}

	/* The close button, in the header at its end: round and quiet, the
	   cross in the secondary grey on the field grey, darker when pointed at. */
	.dismiss-in {
		display: grid;
		flex: none;
		place-items: center;
		width: var(--control-height);
		height: var(--control-height);
		margin: 0;
		padding: 0;
		border: 0;
		border-radius: var(--radius-round);
		background: var(--color-secondary);
		color: var(--color-text-hint);
		font-size: var(--field-icon-sm);
		cursor: pointer;
		transition:
			background-color var(--speed),
			color var(--speed);
	}

	.dismiss-in:hover {
		background: var(--color-secondary-alt);
		color: var(--color-text);
	}

	.dismiss-in:focus-visible {
		outline: var(--nudge-2) solid var(--color-focus);
		outline-offset: var(--nudge-2);
	}

	.dismiss-in i {
		display: flex;
	}

	/* On a phone (under 768, VKUI's tablet line) a sheet from the bottom:
	   the screen's width up to 430, its top corners round, sliding up over
	   0.5 s and down over 0.2 s, the backdrop over 0.4 s. */
	@media (max-width: 47.99rem) {
		.modal,
		.modal[data-size='m'] {
			width: 100%;
			max-width: 430px;
			margin: auto auto 0;
		}

		.modal::backdrop {
			animation-duration: 400ms;
		}

		.modal[data-closing]::backdrop {
			animation-duration: 400ms;
		}

		.page {
			max-height: calc(100dvh - var(--space-7));
			padding-bottom: env(safe-area-inset-bottom);
			border-radius: var(--radius-surface) var(--radius-surface) 0 0;
			animation: sheet-in 500ms cubic-bezier(0.3, 0.3, 0.5, 1) 100ms both;
		}

		.modal[data-closing] .page {
			animation: sheet-out 200ms ease forwards;
		}
	}

	@keyframes backdrop-in {
		0% {
			opacity: 0;
		}
	}

	@keyframes backdrop-out {
		100% {
			opacity: 0;
		}
	}

	@keyframes page-in {
		0% {
			opacity: 0;
		}
	}

	@keyframes page-out {
		100% {
			opacity: 0;
		}
	}

	@keyframes sheet-in {
		0% {
			transform: translate3d(0, 100%, 0);
		}
	}

	@keyframes sheet-out {
		100% {
			transform: translate3d(0, 100%, 0);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.modal::backdrop,
		.modal[data-closing]::backdrop,
		.page,
		.modal[data-closing] .page {
			animation: none;
		}
	}
</style>
