package changelogs

import (
	"context"
	"database/sql"
)

// Version 6: a mobile application's settings for each social provider
// (version 5) go. Where a provider's own app sends each build back to, and
// the client it signs in as, are the app's to keep, not the sign-in server's.
func init() {
	add(6, upDropMobileSocial, downDropMobileSocial)
}

func upDropMobileSocial(_ context.Context, tx *sql.Tx) error {
	return run(tx, "dropping the applications' social app settings",
		`ALTER TABLE applications DROP COLUMN mobile_social`,
	)
}

// downDropMobileSocial brings the column back empty: settings saved before
// version 6 are not restored.
func downDropMobileSocial(_ context.Context, tx *sql.Tx) error {
	return run(tx, "bringing the applications' social app settings back",
		`ALTER TABLE applications ADD COLUMN mobile_social jsonb`,
	)
}
