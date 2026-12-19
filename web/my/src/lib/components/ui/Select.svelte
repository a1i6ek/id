<script lang="ts">
	import { tick } from 'svelte';

	export type SelectOption = {
		value: string;
		label: string;
		/** A second line, quieter: a language's English name, say. */
		hint?: string;
		/** The option's own language, for screen readers. */
		lang?: string;
	};

	type Props = {
		options: SelectOption[];
		value: string;
		/** What the select chooses, for screen readers. */
		label: string;
		onchange?: (value: string) => void;
		/** A Remix Icon class shown before the value. */
		icon?: string;
		/** A field's height (`md`), or a button's (`sm`) where it sits in a footer or a bar. */
		size?: 'md' | 'sm';
		disabled?: boolean;
		busy?: boolean;
	};

	let {
		options,
		value,
		label,
		onchange,
		icon,
		size = 'md',
		disabled = false,
		busy = false
	}: Props = $props();

	const uid = $props.id();
	const listId = `select-list-${uid}`;
	const optionId = (index: number) => `select-option-${uid}-${index}`;

	let root = $state<HTMLDivElement>();
	let trigger = $state<HTMLButtonElement>();
	let list = $state<HTMLUListElement>();
	let open = $state(false);
	let upward = $state(false);
	let active = $state(-1);

	const selected = $derived(options.findIndex((option) => option.value === value));
	const shown = $derived(options[selected]);

	// Typing letters while it is focused jumps to the option they start.
	let typed = '';
	let typedAt = 0;

	async function show() {
		if (disabled || open) return;

		// Opens towards the side with room: upwards at the foot of the page.
		const box = trigger?.getBoundingClientRect();
		const wanted = Math.min(options.length * 48 + 8, 320);
		upward = !!box && innerHeight - box.bottom < wanted && box.top > innerHeight - box.bottom;

		active = Math.max(selected, 0);
		open = true;
		await tick();
		reveal();
	}

	function close(focus = true) {
		if (!open) return;

		open = false;
		if (focus) trigger?.focus();
	}

	function choose(index: number) {
		const option = options[index];
		close();
		if (option && option.value !== value) onchange?.(option.value);
	}

	function move(to: number) {
		active = Math.min(Math.max(to, 0), options.length - 1);
		reveal();
	}

	function reveal() {
		list?.querySelector(`#${CSS.escape(optionId(active))}`)?.scrollIntoView?.({ block: 'nearest' });
	}

	function seek(key: string) {
		const now = Date.now();
		typed = now - typedAt > 700 ? key : typed + key;
		typedAt = now;

		const start = open ? active : selected;
		const order = [...options.keys()].map((step) => (start + 1 + step) % options.length);
		const found = order.find((index) =>
			options[index].label.toLocaleLowerCase().startsWith(typed.toLocaleLowerCase())
		);
		if (found === undefined) return;

		if (open) move(found);
		else if (options[found].value !== value) onchange?.(options[found].value);
	}

	function keydown(event: KeyboardEvent) {
		if (disabled) return;

		if (!open) {
			if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(event.key)) {
				event.preventDefault();
				void show();
			} else if (event.key.length === 1 && !event.metaKey && !event.ctrlKey && !event.altKey) {
				seek(event.key);
			}
			return;
		}

		switch (event.key) {
			case 'ArrowDown':
				event.preventDefault();
				move(active + 1);
				break;
			case 'ArrowUp':
				event.preventDefault();
				move(active - 1);
				break;
			case 'Home':
			case 'PageUp':
				event.preventDefault();
				move(0);
				break;
			case 'End':
			case 'PageDown':
				event.preventDefault();
				move(options.length - 1);
				break;
			case 'Enter':
			case ' ':
				event.preventDefault();
				choose(active);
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

	function outside(event: PointerEvent) {
		if (open && root && !root.contains(event.target as Node)) close(false);
	}
</script>

<svelte:document onpointerdown={outside} />

<!-- VKUI's CustomSelect: a field that opens a list of its own, the chosen
     option ticked; the ARIA pattern of a select-only combobox. -->
<div
	class="select"
	data-size={size}
	data-open={open || undefined}
	data-upward={(open && upward) || undefined}
	bind:this={root}
>
	<button
		bind:this={trigger}
		type="button"
		role="combobox"
		class="trigger"
		aria-label={label}
		aria-haspopup="listbox"
		aria-expanded={open}
		aria-controls={listId}
		aria-activedescendant={open && active >= 0 ? optionId(active) : undefined}
		aria-busy={busy || undefined}
		{disabled}
		onclick={() => (open ? close() : show())}
		onkeydown={keydown}
	>
		{#if icon}<i class="{icon} before" aria-hidden="true"></i>{/if}
		<span class="value" lang={shown?.lang}>{shown?.label ?? ''}</span>
		<i class="ri-arrow-down-s-line chevron" aria-hidden="true"></i>
	</button>

	<ul
		bind:this={list}
		id={listId}
		class="list"
		role="listbox"
		aria-label={label}
		data-upward={upward || undefined}
		hidden={!open}
	>
		{#each options as option, index (option.value)}
			<!-- The keys are the combobox's: it names the active option
			     (aria-activedescendant), so an option takes only the pointer. -->
			<!-- svelte-ignore a11y_click_events_have_key_events -->
			<li
				id={optionId(index)}
				role="option"
				aria-selected={index === selected}
				data-active={index === active || undefined}
				lang={option.lang}
				onpointermove={() => (active = index)}
				onpointerdown={(event) => event.preventDefault()}
				onclick={() => choose(index)}
			>
				<span class="names">
					<span class="label">{option.label}</span>
					{#if option.hint}<span class="hint">{option.hint}</span>{/if}
				</span>
				{#if index === selected}<i class="ri-check-line tick" aria-hidden="true"></i>{/if}
			</li>
		{/each}
	</ul>
</div>

<style>
	.select {
		position: relative;
		display: inline-flex;
		min-width: 0;
	}

	/* The field: VKUI's CustomSelect, its grey fill and 1px border, darker
	   when pointed at, the accent's border while focused; open, the side the
	   list meets goes square, so the two read as one. */
	.trigger {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		width: 100%;
		height: var(--field-height);
		margin: 0;
		padding: 0 var(--space-2) 0 var(--space-3);
		border: var(--vk-border-width) solid var(--vk-field-line);
		border-radius: var(--radius-field);
		background: var(--vk-field);
		color: var(--color-text);
		font: var(--font-field);
		text-align: start;
		cursor: pointer;
		outline: none;
		transition:
			border-color var(--speed),
			background-color var(--speed);
	}

	.select[data-size='sm'] .trigger {
		height: var(--control-height);
		font: var(--font-body-sm);
	}

	.trigger:hover {
		border-color: var(--vk-field-line-hover);
		background: var(--vk-field-hover);
	}

	.select[data-open] .trigger {
		border-end-start-radius: 0;
		border-end-end-radius: 0;
	}

	.select[data-open][data-upward] .trigger {
		border-radius: 0 0 var(--radius-field) var(--radius-field);
	}

	.trigger:focus-visible,
	.select[data-open] .trigger {
		border-color: var(--vk-stroke-accent);
	}

	.trigger:disabled {
		cursor: not-allowed;
		opacity: 0.52;
	}

	.trigger[aria-busy='true'] {
		cursor: progress;
	}

	.value {
		flex: 1;
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
	}

	.before,
	.chevron,
	.tick {
		display: flex;
		flex: none;
		font-size: var(--field-icon-sm);
		line-height: 1;
	}

	.before,
	.chevron {
		color: var(--vk-icon-secondary);
	}

	.chevron {
		transition: transform var(--speed);
	}

	.select[data-open] .chevron {
		transform: rotate(180deg);
	}

	/* The list: VKUI's CustomSelectDropdown, against the field with no gap
	   and as wide as it, its 8 px corners and 1px border, the raised shadow (cast upward when it
	   opens above), its options edge to edge. */
	.list {
		position: absolute;
		top: 100%;
		right: 0;
		left: 0;
		z-index: 30;
		display: flex;
		flex-direction: column;
		max-height: min(20rem, 60dvh);
		margin: 0;
		padding: 0;
		overflow-y: auto;
		border: var(--vk-border-width) solid var(--vk-field-line);
		border-top: 0;
		border-radius: 0 0 var(--radius-field) var(--radius-field);
		background: var(--popover-surface);
		box-shadow: var(--vk-shadow-raised);
		list-style: none;
		transform-origin: top center;
		animation: drop var(--speed-slow) var(--ease-platform);
	}

	.list[data-upward] {
		top: auto;
		bottom: 100%;
		border-top: var(--vk-border-width) solid var(--vk-field-line);
		border-bottom: 0;
		border-radius: var(--radius-field) var(--radius-field) 0 0;
		box-shadow: var(--vk-shadow-raised-up);
		transform-origin: bottom center;
		animation-name: rise;
	}

	.list[hidden] {
		display: none;
	}

	@keyframes drop {
		from {
			opacity: 0;
			transform: translateY(calc(-1 * var(--space-1)));
		}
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

	/* An option: VKUI's CustomSelectOption, edge to edge, 8 px by 12, its
	   paragraph type, 44 high by touch and 36 with a mouse; the pointed or
	   keyed one on the transparent hover, the chosen one ticked at the end. */
	li {
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--field-height);
		padding: var(--space-2) var(--space-3);
		color: var(--color-text);
		font: var(--font-body-lg);
		cursor: pointer;
		user-select: none;
	}

	li[data-active] {
		background: var(--vk-hover);
	}

	.names {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
	}

	.label {
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
	}

	.hint {
		color: var(--color-text-hint);
		font: var(--font-caption);
	}

	.tick {
		color: var(--vk-stroke-accent);
		font-size: var(--icon-md);
	}
</style>
