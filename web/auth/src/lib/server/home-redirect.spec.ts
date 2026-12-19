import { isRedirect } from '@sveltejs/kit';
import { describe, expect, it, vi } from 'vitest';

vi.mock('$app/env/private', () => ({ MY_URL: 'https://my.example.com' }));

const { load } = await import('../../routes/+page.server');

// SvelteKit refuses a redirect to another origin unless it is allowed: the
// sign-in pages' home is the account, on its own origin.
describe('the sign-in pages’ home', () => {
	it('sends the browser to the account', () => {
		let thrown: unknown;
		try {
			load({} as never);
		} catch (err) {
			thrown = err;
		}

		expect(isRedirect(thrown)).toBe(true);
		expect((thrown as { location: string }).location).toBe('https://my.example.com');
	});
});
