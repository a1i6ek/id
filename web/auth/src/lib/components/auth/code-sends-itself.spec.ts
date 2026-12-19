// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import '#lib/testing/a11y.js';
import type { CodeChallenge } from '#lib/api/index.js';

const code = vi.hoisted(() => vi.fn());

vi.mock('#lib/api/index.js', async (original) => ({
	...(await original<typeof import('#lib/api/index.js')>()),
	signIn: { code }
}));

const { default: CodeForm } = await import('./CodeForm.svelte');

const challenge: CodeChallenge = {
	attempts_left: 5,
	code_length: 6,
	email: 'p•••@example.com',
	expires_at: '',
	handle: 'h',
	resend_after: 30
};

function type(input: HTMLInputElement, value: string) {
	input.value = value;
	input.dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
}

describe('the emailed code form', () => {
	let cleanup = () => {};
	afterEach(() => {
		cleanup();
		code.mockReset();
	});

	function render() {
		const target = document.createElement('main');
		document.body.append(target);
		const mounted = mount(CodeForm, {
			target,
			props: { challenge, onsignedin: () => {}, onexpired: () => {} }
		});
		cleanup = () => {
			void unmount(mounted);
			target.remove();
		};
		return target.querySelector<HTMLInputElement>('input[autocomplete="one-time-code"]')!;
	}

	it('sends a whole code by itself, once', () => {
		code.mockReturnValue(new Promise(() => {}));
		const input = render();

		type(input, '12345');
		expect(code).not.toHaveBeenCalled();

		type(input, '123456');
		type(input, '123456');
		expect(code).toHaveBeenCalledTimes(1);
		expect(code).toHaveBeenCalledWith({ handle: 'h', code: '123456', accept_terms: false });
	});

	it('waits for the button when what is typed is not all digits', () => {
		const input = render();

		type(input, '12345a');
		expect(code).not.toHaveBeenCalled();
	});
});
