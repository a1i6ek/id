package changelogs

import (
	"context"
	"database/sql"
)

// Version 4: where a social provider's own app sends a sign-in back to each
// of the organisation's mobile builds (Telegram's App Link per Android
// package), so the panel can export them in a mobile app's config.json.
func init() {
	add(4, upSocialAppRedirects, downSocialAppRedirects)
}

func upSocialAppRedirects(_ context.Context, tx *sql.Tx) error {
	return run(tx, "adding social providers' app redirects",
		`ALTER TABLE social_providers ADD COLUMN app_redirects jsonb`,
	)
}

// downSocialAppRedirects loses every provider's app redirects: an exported
// config.json then has none, and they are entered again in the panel.
func downSocialAppRedirects(_ context.Context, tx *sql.Tx) error {
	return run(tx, "removing social providers' app redirects",
		`ALTER TABLE social_providers DROP COLUMN app_redirects`,
	)
}
