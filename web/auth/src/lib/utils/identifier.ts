/**
 * What the one sign-in field holds, read as it is typed: an address has an
 * @ or a letter in it, a number only digits and what people write between
 * them. The server reads it again and decides (model.ParseIdentifier).
 */
export type IdentifierKind = 'email' | 'phone';

/** What the field may take: a number, an address, or either. */
export type Accepts = IdentifierKind | 'either';

const NUMBER = /^[\d\s()+.-]+$/;
const ADDRESS = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

/** The kind a field taking `accepts` reads `text` as, or null while it cannot tell. */
export function kindOf(text: string, accepts: Accepts): IdentifierKind | null {
	if (accepts !== 'either') return accepts;

	const trimmed = text.trim();
	if (trimmed === '') return null;
	return NUMBER.test(trimmed) ? 'phone' : 'email';
}

/** Whether an address looks whole enough to send: the server checks it properly. */
export function looksLikeAddress(text: string): boolean {
	return ADDRESS.test(text.trim());
}
