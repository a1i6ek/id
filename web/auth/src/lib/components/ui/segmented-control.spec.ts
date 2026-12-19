// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import SegmentedControl from './SegmentedControl.svelte';

describe('the segmented control', () => {
	let cleanup = () => {};
	afterEach(() => cleanup());

	function render(disabled = false) {
		const onchange = vi.fn();
		const target = document.createElement('main');
		document.body.append(target);
		const component = mount(SegmentedControl, {
			target,
			props: {
				options: [
					{ value: 'phone', label: 'Phone' },
					{ value: 'email', label: 'Email' }
				],
				value: 'phone',
				label: 'How you sign in',
				disabled,
				onchange
			}
		});
		flushSync();
		cleanup = () => {
			unmount(component);
			target.remove();
		};

		const radios = [...target.querySelectorAll<HTMLInputElement>('input[type="radio"]')];
		return { target, radios, onchange };
	}

	it('starts on the value it is given, one radio group', () => {
		const { radios } = render();

		expect(radios.map((radio) => radio.checked)).toEqual([true, false]);
		expect(new Set(radios.map((radio) => radio.name)).size).toBe(1);
	});

	it('says which segment was chosen and raises it', () => {
		const { target, radios, onchange } = render();

		radios[1].click();
		flushSync();

		expect(onchange).toHaveBeenCalledExactlyOnceWith('email');
		expect(target.querySelector('[data-chosen]')?.textContent).toContain('Email');
	});

	it('takes nothing while disabled', () => {
		const { radios } = render(true);

		expect(radios.every((radio) => radio.disabled)).toBe(true);
	});
});
