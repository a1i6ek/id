package changelogs

import (
	"context"
	"database/sql"
)

// Version 2: sign-in from an application's own screens (ADR 0027). An
// application turns it on, a request remembers it was started that way, and
// a social provider lists its app client ids. A column with a constant
// default is added without rewriting the table.
func init() {
	add(2, upNativeSignIn, downNativeSignIn)
}

func upNativeSignIn(_ context.Context, tx *sql.Tx) error {
	return run(tx, "adding native sign-in",
		`ALTER TABLE applications ADD COLUMN native_sign_in boolean NOT NULL DEFAULT false`,
		`ALTER TABLE authorization_requests ADD COLUMN native boolean NOT NULL DEFAULT false`,
		`ALTER TABLE social_providers ADD COLUMN native_client_ids jsonb`,
	)
}

// downNativeSignIn loses which applications sign in natively, the providers'
// app client ids, and which waiting sign-ins were native: those then finish
// only through the browser.
func downNativeSignIn(_ context.Context, tx *sql.Tx) error {
	return run(tx, "removing native sign-in",
		`ALTER TABLE social_providers DROP COLUMN native_client_ids`,
		`ALTER TABLE authorization_requests DROP COLUMN native`,
		`ALTER TABLE applications DROP COLUMN native_sign_in`,
	)
}
