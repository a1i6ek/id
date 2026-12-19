import { redirect } from '@sveltejs/kit';
import { MY_URL } from '$app/env/private';
import type { PageServerLoad } from './$types';

// The sign-in pages have no home of their own: a person who signs in here
// with no application waiting is taken to their account, which signs them
// in again from this session without a page.
export const load: PageServerLoad = () => {
	redirect(303, MY_URL, { external: [new URL(MY_URL).origin] });
};
