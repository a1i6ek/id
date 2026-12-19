// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '#lib/testing/a11y.js';
import { navigating } from '#lib/testing/navigating.svelte.js';

vi.mock('$app/state', async () => await import('#lib/testing/navigating.svelte.js'));

const { default: PageProgress } = await import('./PageProgress.svelte');

describe('the page progress bar', () => {
	let target: HTMLElement;
	let mounted: ReturnType<typeof mount>;

	beforeEach(() => {
		vi.useFakeTimers();
		target = document.createElement('div');
		document.body.append(target);
		mounted = mount(PageProgress, { target, props: {} });
	});

	afterEach(async () => {
		navigating.to = null;
		await unmount(mounted);
		target.remove();
		vi.useRealTimers();
	});

	const bar = () => target.querySelector<HTMLElement>('[role="progressbar"]');

	function go(to: unknown) {
		navigating.to = to;
		flushSync();
	}

	function wait(ms: number) {
		vi.advanceTimersByTime(ms);
		flushSync();
	}

	it('stays away for a page that loads at once', () => {
		go({ url: '/next' });
		wait(100);
		go(null);
		wait(1000);
		expect(bar()).toBeNull();
	});

	it('shows for a page that takes a moment, then fills and goes', () => {
		go({ url: '/next' });
		wait(200);
		expect(bar()?.dataset.state).toBe('loading');

		go(null);
		expect(bar()?.dataset.state).toBe('done');

		wait(500);
		expect(bar()).toBeNull();
	});
});
