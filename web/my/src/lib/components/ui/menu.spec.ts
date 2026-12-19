// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import Menu from './Menu.svelte';

describe('the header menu', () => {
	let cleanup = () => {};
	afterEach(() => cleanup());

	async function render() {
		const light = vi.fn();
		const dark = vi.fn();
		const target = document.createElement('main');
		document.body.append(target);
		const component = mount(Menu, {
			target,
			props: {
				label: 'Theme',
				icon: 'ri-sun-line',
				items: [
					{ label: 'Light', checked: false, onselect: light },
					{ label: 'Dark', checked: true, onselect: dark },
					{ separator: true },
					{ label: 'Gone', checked: false, disabled: true }
				]
			}
		});
		flushSync();
		cleanup = () => {
			unmount(component);
			target.remove();
		};

		const trigger = target.querySelector<HTMLButtonElement>('button[aria-haspopup="menu"]')!;
		const key = async (on: Element, key: string) => {
			on.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
			flushSync();
			await new Promise((done) => setTimeout(done, 0));
			flushSync();
		};
		const menu = () => target.querySelector('[role="menu"]');
		return { trigger, key, menu, light, dark };
	}

	it('opens on the chosen item, a radio menu', async () => {
		const { trigger, key, menu } = await render();

		await key(trigger, 'Enter');

		expect(trigger.getAttribute('aria-expanded')).toBe('true');
		expect(document.activeElement?.textContent).toContain('Dark');
		expect(menu()?.querySelectorAll('[role="menuitemradio"]')).toHaveLength(3);
	});

	it('moves with the arrows past what is disabled, and wraps', async () => {
		const { trigger, key, menu } = await render();

		await key(trigger, 'ArrowDown');
		expect(document.activeElement?.textContent).toContain('Light');

		await key(menu()!, 'ArrowDown');
		await key(menu()!, 'ArrowDown');
		expect(document.activeElement?.textContent).toContain('Light');
	});

	it('runs an item with its button, closes, and gives focus back', async () => {
		const { trigger, key, menu, light } = await render();

		await key(trigger, 'ArrowDown');
		(document.activeElement as HTMLElement).click();
		flushSync();

		expect(light).toHaveBeenCalledExactlyOnceWith(trigger);
		expect(menu()).toBeNull();
		expect(document.activeElement).toBe(trigger);
	});

	it('closes on Escape without choosing', async () => {
		const { trigger, key, menu, light, dark } = await render();

		await key(trigger, 'Enter');
		await key(menu()!, 'Escape');

		expect(menu()).toBeNull();
		expect(light).not.toHaveBeenCalled();
		expect(dark).not.toHaveBeenCalled();
	});

	it('opens a list of pages on the one you are on, and marks only that one', async () => {
		const target = document.createElement('main');
		document.body.append(target);
		const component = mount(Menu, {
			target,
			props: {
				label: 'Account',
				icon: 'ri-user-line',
				items: [
					{ label: 'Profile', href: '/' },
					{ label: 'Security', href: '/security', current: true },
					{ label: 'Apps', href: '/applications' }
				]
			}
		});
		flushSync();
		cleanup = () => {
			unmount(component);
			target.remove();
		};

		const trigger = target.querySelector<HTMLButtonElement>('button[aria-haspopup="menu"]')!;
		trigger.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
		flushSync();
		await new Promise((done) => setTimeout(done, 0));

		const current = target.querySelectorAll('[aria-current="page"]');
		expect([...current].map((item) => item.textContent?.trim())).toEqual(['Security']);
		expect(document.activeElement?.textContent).toContain('Security');
	});
});
