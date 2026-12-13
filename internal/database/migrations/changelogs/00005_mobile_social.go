package changelogs

import (
	"context"
	"database/sql"
)

// Version 5: a mobile application's settings for each social provider —
// whether its config.json offers it, the client the app signs in as, and
// where the provider's app sends each build back to — move from the
// provider (version 4) to the application, whose builds they name.
func init() {
	add(5, upMobileSocial, downMobileSocial)
}

func upMobileSocial(_ context.Context, tx *sql.Tx) error {
	return run(tx, "moving social app settings to the applications",
		`ALTER TABLE applications ADD COLUMN mobile_social jsonb`,
		`ALTER TABLE social_providers DROP COLUMN app_redirects`,
	)
}

// downMobileSocial loses every application's provider settings: a provider
// gets back an empty list of app redirects, entered again in the panel.
func downMobileSocial(_ context.Context, tx *sql.Tx) error {
	return run(tx, "moving social app settings back to the providers",
		`ALTER TABLE social_providers ADD COLUMN app_redirects jsonb`,
		`ALTER TABLE applications DROP COLUMN mobile_social`,
	)
}
