/** A page's title: its name, then the organisation's, as "Sign in · Avtotet"; nothing more,
    so a tab stays short. A missing part is left out, and a name that is the organisation's
    shows once. */
export function pageTitle(name: string | null | undefined, organization?: string): string {
	return [...new Set([name, organization].map((part) => part?.trim()).filter(Boolean))].join(' · ');
}
