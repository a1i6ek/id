<script lang="ts" generics="T extends string">
	type Props = {
		options: { value: T; label: string; icon?: string }[];
		value: T;
		/** What the choice is, for screen readers. */
		label: string;
		disabled?: boolean;
		onchange?: (value: T) => void;
	};

	let { options, value = $bindable(), label, disabled = false, onchange }: Props = $props();

	const uid = $props.id();
	const name = `segment-${uid}`;

	function choose(next: T) {
		value = next;
		onchange?.(next);
	}
</script>

<!-- VKUI's SegmentedControl: radio buttons on a grey track, the chosen one
     raised on it; the arrows move between them, as a radio group's do. -->
<div class="segmented" role="radiogroup" aria-label={label} data-disabled={disabled || undefined}>
	{#each options as option (option.value)}
		<label class="segment" data-chosen={option.value === value || undefined}>
			<input
				type="radio"
				{name}
				value={option.value}
				checked={option.value === value}
				{disabled}
				onchange={() => choose(option.value)}
			/>
			{#if option.icon}<i class={option.icon} aria-hidden="true"></i>{/if}
			<span>{option.label}</span>
		</label>
	{/each}
</div>

<style>
	.segmented {
		display: flex;
		gap: var(--nudge-2);
		padding: var(--nudge-2);
		border-radius: var(--radius-field);
		background: var(--vk-segment-track);
	}

	.segmented[data-disabled] {
		opacity: 0.52;
	}

	.segment {
		position: relative;
		display: flex;
		flex: 1;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		min-width: 0;
		height: calc(var(--control-height) - 2 * var(--nudge-2));
		padding: 0 var(--space-2);
		border-radius: var(--radius-sm);
		color: var(--color-text);
		font: var(--font-button-md);
		cursor: pointer;
		user-select: none;
		transition:
			background-color var(--speed),
			box-shadow var(--speed);
	}

	.segment[data-chosen] {
		background: var(--vk-segment-chosen);
		box-shadow: var(--vk-shadow-raised);
	}

	.segment:not([data-chosen]):hover {
		color: var(--color-text-hint);
	}

	.segmented[data-disabled] .segment {
		cursor: not-allowed;
	}

	.segment i {
		display: flex;
		font-size: var(--field-icon-sm);
	}

	.segment span {
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
	}

	/* The radio itself is hidden; its focus shows on the segment. */
	input {
		position: absolute;
		inset: 0;
		margin: 0;
		opacity: 0;
		cursor: inherit;
	}

	.segment:has(input:focus-visible) {
		outline: 2px solid var(--color-focus);
		outline-offset: 1px;
	}
</style>
