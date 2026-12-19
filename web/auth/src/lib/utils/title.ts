/** A page's title: its parts, most specific first, then the organisation's name; the empty
    ones and repeats left out (an application named as the organisation shows once). */
export function pageTitle(parts: (string | null | undefined)[], organization?: string): string {
	return [...new Set([...parts, organization].map((part) => part?.trim()).filter(Boolean))].join(
		' · '
	);
}
