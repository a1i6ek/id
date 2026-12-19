/** A stand-in for `$app/state`'s `navigating` that a test can move. */
export const navigating = $state<{ to: unknown }>({ to: null });
