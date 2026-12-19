<script module lang="ts">
	export type MenuItem =
		| { separator: true }
		| {
				separator?: false;
				label: string;
				/** A second, quieter line: a language's English name. */
				hint?: string;
				/** A Remix Icon class. */
				icon?: string;
				/** Somewhere to go; else `onselect` runs. */
				href?: string;
				/** Picks one of several: the item says so, and the chosen one is ticked. */
				checked?: boolean;
				/** The page being shown, where an item leads to a page. */
				current?: boolean;
				danger?: boolean;
				disabled?: boolean;
				lang?: string;
				/** Told the menu's button, for anything that starts where it is. */
				onselect?: (trigger: HTMLElement) => void;
		  };
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import { tick } from 'svelte';

	type Props = {
		items: MenuItem[];
		/** What the menu is, for screen readers: on its button and on the list. */
		label: string;
		/** The button: a Remix Icon class for an icon button, or `button` for one of its own. */
		icon?: string;
		button?: Snippet;
		/** Over the items: who is signed in, say. */
		header?: Snippet;
		busy?: boolean;
		/** The side the list lines up with. */
		align?: 'start' | 'end';
		/** A `button` drawn as it is, with no padding or background of the menu's: an avatar. */
		bare?: boolean;
		/** A `button` in a circle as high as the header's buttons: the account's avatar. */
		round?: boolean;
	};

	let {
		items,
		label,
		icon,
		button,
		header,
		busy = false,
		align = 'end',
		bare = false,
		round = false
	}: Props = $props();

	const uid = $props.id();
	const menuId = `menu-${uid}`;

	let root = $state<HTMLDivElement>();
	let trigger = $state<HTMLButtonElement>();
	let list = $state<HTMLDivElement>();
	let open = $state(false);

	const radio = $derived(items.some((item) => !item.separator && item.checked !== undefined));

	function entries(): HTMLElement[] {
		return [
			...(list?.querySelectorAll<HTMLElement>('[data-item]:not([aria-disabled="true"])') ?? [])
		];
	}

	async function show(focus: 'chosen' | 'first' | 'last' = 'chosen') {
		open = true;
		await tick();

		const all = entries();
		// The option chosen, or the page one is on, is where the list opens.
		const chosen = all.find(
			(entry) =>
				entry.getAttribute('aria-checked') === 'true' ||
				entry.getAttribute('aria-current') === 'page'
		);
		const target = focus === 'last' ? all.at(-1) : focus === 'chosen' && chosen ? chosen : all[0];
		target?.focus();
	}

	function close(focus = true) {
		if (!open) return;

		open = false;
		if (focus) trigger?.focus();
	}

	function move(by: number | 'first' | 'last') {
		const all = entries();
		const at = all.indexOf(document.activeElement as HTMLElement);
		const next =
			by === 'first'
				? 0
				: by === 'last'
					? all.length - 1
					: (Math.max(at, 0) + by + all.length) % all.length;
		all[next]?.focus();
	}

	// Typing letters jumps to the item they start, as a menu's do.
	let typed = '';
	let typedAt = 0;

	function seek(key: string) {
		const now = Date.now();
		typed = now - typedAt > 700 ? key : typed + key;
		typedAt = now;

		const all = entries();
		const at = all.indexOf(document.activeElement as HTMLElement);
		const order = [...all.keys()].map((step) => (at + 1 + step) % all.length);
		const found = order.find((index) =>
			(all[index].dataset.label ?? '').toLocaleLowerCase().startsWith(typed.toLocaleLowerCase())
		);
		if (found !== undefined) all[found].focus();
	}

	function onTriggerKey(event: KeyboardEvent) {
		if (event.key === 'ArrowDown' || event.key === 'Enter' || event.key === ' ') {
			event.preventDefault();
			void show(event.key === 'ArrowDown' ? 'first' : 'chosen');
		} else if (event.key === 'ArrowUp') {
			event.preventDefault();
			void show('last');
		}
	}

	function onMenuKey(event: KeyboardEvent) {
		switch (event.key) {
			case 'ArrowDown':
				event.preventDefault();
				move(1);
				break;
			case 'ArrowUp':
				event.preventDefault();
				move(-1);
				break;
			case 'Home':
				event.preventDefault();
				move('first');
				break;
			case 'End':
				event.preventDefault();
				move('last');
				break;
			case 'Escape':
				event.preventDefault();
				close();
				break;
			case 'Tab':
				close(false);
				break;
			default:
				if (event.key.length === 1 && !event.metaKey && !event.ctrlKey && !event.altKey) {
					seek(event.key);
				}
		}
	}

	function choose(item: Extract<MenuItem, { label: string }>) {
		if (item.disabled) return;

		close();
		if (!item.href && trigger) item.onselect?.(trigger);
	}

	function outside(event: PointerEvent) {
		if (open && root && !root.contains(event.target as Node)) close(false);
	}
</script>

<svelte:document onpointerdown={outside} />

<!-- A header's menu, after VKUI's ActionSheet as a dropdown: a button that
     opens a compact list under it, the chosen item ticked; the ARIA menu
     pattern, its keys included. -->
<div class="menu" data-open={open || undefined} bind:this={root}>
	<button
		bind:this={trigger}
		type="button"
		class="trigger"
		data-kind={icon ? 'icon' : bare ? 'bare' : round ? 'round' : 'custom'}
		aria-label={label}
		aria-haspopup="menu"
		aria-expanded={open}
		aria-controls={open ? menuId : undefined}
		aria-busy={busy || undefined}
		onclick={() => (open ? close() : show())}
		onkeydown={onTriggerKey}
	>
		{#if icon}
			<i class={icon} aria-hidden="true"></i>
		{:else if button}
			{@render button()}
		{/if}
	</button>

	{#if open}
		<!-- svelte-ignore a11y_interactive_supports_focus -->
		<div
			bind:this={list}
			id={menuId}
			class="list"
			data-align={align}
			data-radio={radio || undefined}
			role="menu"
			aria-label={label}
			onkeydown={onMenuKey}
		>
			{#if header}
				<div class="header">{@render header()}</div>
			{/if}

			{#each items as item, index (index)}
				{#if item.separator}
					<div class="separator" role="separator"></div>
				{:else if item.href}
					<!-- The caller resolved it. -->
					<!-- eslint-disable svelte/no-navigation-without-resolve -->
					<a
						data-item
						data-label={item.label}
						data-danger={item.danger || undefined}
						role="menuitem"
						tabindex="-1"
						href={item.href}
						aria-current={item.current ? 'page' : undefined}
						lang={item.lang}
						onclick={() => choose(item)}
					>
						{#if item.icon}<i class="{item.icon} icon" aria-hidden="true"></i>{/if}
						<span class="names">
							<span class="label" title={item.label}>{item.label}</span>
							{#if item.hint}<span class="hint">{item.hint}</span>{/if}
						</span>
					</a>
					<!-- eslint-enable svelte/no-navigation-without-resolve -->
				{:else}
					<button
						type="button"
						data-item
						data-label={item.label}
						data-danger={item.danger || undefined}
						role={radio ? 'menuitemradio' : 'menuitem'}
						tabindex="-1"
						aria-checked={radio ? (item.checked ?? false) : undefined}
						aria-disabled={item.disabled || undefined}
						lang={item.lang}
						onclick={() => choose(item)}
					>
						{#if item.icon}<i class="{item.icon} icon" aria-hidden="true"></i>{/if}
						<span class="names">
							<span class="label" title={item.label}>{item.label}</span>
							{#if item.hint}<span class="hint">{item.hint}</span>{/if}
						</span>
						<!-- VKUI's selected option: its tick at the end, in the accent. -->
						{#if radio && item.checked}
							<i class="ri-check-line tick" aria-hidden="true"></i>
						{/if}
					</button>
				{/if}
			{/each}
		</div>
	{/if}
</div>

<style>
	.menu {
		position: relative;
		display: inline-flex;
	}

	/* The header's buttons: square, quiet, the icon in the secondary grey
	   until pointed at or open. */
	.trigger {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		height: var(--control-height);
		min-width: var(--control-height);
		margin: 0;
		padding: 0;
		border: 0;
		border-radius: var(--radius-control);
		background: transparent;
		color: var(--vk-icon-secondary);
		font: var(--font-body-sm);
		cursor: pointer;
		transition:
			background-color var(--speed),
			color var(--speed);
	}

	.trigger[data-kind='icon'] i {
		display: flex;
		font-size: var(--field-icon);
	}

	.trigger[data-kind='custom'] {
		padding: 0 var(--space-1);
		color: var(--color-text);
	}

	.trigger:hover,
	.menu[data-open] .trigger {
		background: var(--vk-hover);
		color: var(--color-text);
	}

	.trigger[data-kind='bare'],
	.trigger[data-kind='bare']:hover,
	.menu[data-open] .trigger[data-kind='bare'] {
		height: auto;
		min-width: 0;
		border-radius: var(--radius-round);
		background: transparent;
	}

	.trigger[data-kind='round'] {
		width: var(--control-height);
		border-radius: var(--radius-round);
	}

	.trigger:focus-visible {
		outline: 2px solid var(--color-focus);
		outline-offset: 1px;
	}

	.trigger[aria-busy='true'] {
		cursor: progress;
		opacity: 0.6;
	}

	/* The list: VKUI's ActionSheet as a menu (its desktop look), a card under
	   the button with 8 px above and below its rows and the overlay shadow;
	   it rises in as VKUI's does. */
	.list {
		position: absolute;
		top: calc(100% + var(--space-1));
		z-index: 30;
		display: flex;
		flex-direction: column;
		width: 17.5rem;
		max-width: min(20rem, calc(100vw - 2 * var(--space-2)));
		max-height: min(28rem, 70dvh);
		padding: var(--space-2) 0;
		overflow-y: auto;
		border-radius: var(--radius-popover);
		background: var(--popover-surface);
		box-shadow: var(--shadow-md);
		animation: rise var(--speed-slow) var(--ease-platform);
	}

	.list[data-align='end'] {
		right: 0;
	}

	.list[data-align='start'] {
		left: 0;
	}

	@keyframes rise {
		from {
			opacity: 0;
			transform: translateY(var(--space-1));
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.list {
			animation: none;
		}
	}

	/* One inset for everything: the header, the rows and the line between
	   them start 16 px in, as ActionSheet's items. */
	.header {
		padding: var(--space-2) var(--space-4) var(--space-3);
		margin-bottom: var(--space-2);
		border-bottom: var(--vk-border-width) solid var(--color-border);
	}

	.separator {
		height: var(--vk-border-width);
		margin: var(--space-2) var(--space-4);
		background: var(--color-border);
	}

	/* A row: ActionSheetItem, full width, 16 px in, VKUI's paragraph type, the
	   icon in the accent 12 px before the words; 44 high by touch, 36 with a
	   mouse (the density's control height plus its own padding). */
	[data-item] {
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--space-3);
		width: 100%;
		min-height: var(--field-height);
		margin: 0;
		padding: var(--space-2) var(--space-4);
		border: 0;
		border-radius: 0;
		background: transparent;
		color: var(--color-text);
		font: var(--font-body-lg);
		text-align: start;
		text-decoration: none;
		cursor: pointer;
		outline: none;
		transition: background-color var(--speed-fast);
	}

	/* Pointed at, or reached by the keyboard: VKUI's transparent hover. Focus
	   that follows a click (the list opening on its item) draws nothing, so
	   only one row ever reads as chosen. */
	[data-item]:hover,
	[data-item]:focus-visible {
		background: var(--vk-hover);
	}

	[data-item]:focus-visible {
		outline: 2px solid var(--color-focus);
		outline-offset: -2px;
	}

	/* The page one is on: in the accent, so it reads as where one is. A
	   chosen option is marked by its tick alone, as VKUI marks one. */
	[data-item][aria-current='page'] {
		color: var(--color-link);
		font-weight: var(--font-weight-medium);
	}

	[data-item][aria-current='page'] .icon {
		color: inherit;
	}

	[data-item][data-danger] {
		color: var(--color-danger);
	}

	[data-item][aria-disabled='true'] {
		cursor: not-allowed;
		opacity: 0.52;
	}

	.icon {
		display: flex;
		flex: none;
		color: var(--vk-stroke-accent);
		font-size: var(--field-icon-sm);
	}

	[data-item][data-danger] .icon {
		color: inherit;
	}

	/* One line each; the menu keeps its width, so a long name or address ends
	   in an ellipsis. */
	.names {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
	}

	.label,
	.hint {
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
	}

	.hint {
		color: var(--color-text-hint);
		font: var(--font-caption);
	}

	/* VKUI's selected mark: a 16 px tick at the end, in the accent. */
	.tick {
		display: flex;
		flex: none;
		margin-inline-start: var(--space-2);
		color: var(--vk-stroke-accent);
		font-size: var(--icon-md);
	}

	/* A choice of one (the language): as narrow as its options. */
	.list[data-radio] {
		width: auto;
		min-width: 12rem;
	}
</style>
