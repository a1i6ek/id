// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import Select from './Select.svelte';

const options = [
	{ value: 'en', label: 'English' },
	{ value: 'ru', label: 'Русский', hint: 'Russian' },
	{ value: 'ky', label: 'Кыргызча', hint: 'Kyrgyz' }
];

describe('the custom select', () => {
	let cleanup = () => {};
	afterEach(() => cleanup());

	function render(value = 'en') {
		const onchange = vi.fn();
		const target = document.createElement('main');
		document.body.append(target);
		const component = mount(Select, {
			target,
			props: { options, value, label: 'Language', onchange }
		});
		flushSync();
		cleanup = () => {
			unmount(component);
			target.remove();
		};

		const trigger = target.querySelector<HTMLButtonElement>('[role="combobox"]')!;
		const list = target.querySelector<HTMLUListElement>('[role="listbox"]')!;
		const press = (key: string) => {
			trigger.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
			flushSync();
		};

		return { trigger, list, press, onchange };
	}

	it('shows the chosen option and keeps its list closed', () => {
		const { trigger, list } = render('ru');

		expect(trigger.textContent).toContain('Русский');
		expect(trigger.getAttribute('aria-expanded')).toBe('false');
		expect(list.hidden).toBe(true);
	});

	it('opens on the chosen option, moves with the arrows and chooses with Enter', () => {
		const { trigger, list, press, onchange } = render('en');

		press('ArrowDown');
		expect(list.hidden).toBe(false);
		expect(trigger.getAttribute('aria-activedescendant')).toMatch(/-0$/);

		press('ArrowDown');
		press('ArrowDown');
		press('ArrowDown');
		expect(trigger.getAttribute('aria-activedescendant')).toMatch(/-2$/);

		press('Home');
		press('ArrowDown');
		press('Enter');
		expect(onchange).toHaveBeenCalledExactlyOnceWith('ru');
		expect(list.hidden).toBe(true);
	});

	it('closes on Escape without choosing', () => {
		const { list, press, onchange } = render();

		press('Enter');
		press('End');
		press('Escape');

		expect(list.hidden).toBe(true);
		expect(onchange).not.toHaveBeenCalled();
	});

	it('jumps to the option typed letters start', () => {
		const { press, onchange } = render();

		press('к');

		expect(onchange).toHaveBeenCalledExactlyOnceWith('ky');
	});

	it('chooses an option clicked, and not the one already chosen', () => {
		const { trigger, list, onchange } = render('en');

		trigger.click();
		flushSync();
		list.querySelectorAll('li')[0].click();
		flushSync();
		expect(onchange).not.toHaveBeenCalled();

		trigger.click();
		flushSync();
		list.querySelectorAll('li')[2].click();
		flushSync();
		expect(onchange).toHaveBeenCalledExactlyOnceWith('ky');
	});
});
