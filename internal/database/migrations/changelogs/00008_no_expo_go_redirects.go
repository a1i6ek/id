package changelogs

import (
	"context"
	"database/sql"
)

// Version 8: no application registers Expo Go's exp:// addresses any more,
// so the switch that let a native app in development have them goes, and
// so do any it registered: left in place they would still be honoured. A
// development build, of Expo, Flutter or a native app, is sent back to the
// app's own private-use scheme instead.
func init() {
	add(8, upNoExpoGoRedirects, downNoExpoGoRedirects)
}

// withoutExpoGo is the column's addresses less Expo Go's, in their order.
func withoutExpoGo(column string) string {
	return `COALESCE((SELECT jsonb_agg(uri ORDER BY position)
		FROM jsonb_array_elements_text(` + column + `) WITH ORDINALITY AS listed(uri, position)
		WHERE uri NOT LIKE 'exp://%' AND uri NOT LIKE 'exps://%'), '[]'::jsonb)`
}

func upNoExpoGoRedirects(_ context.Context, tx *sql.Tx) error {
	return run(tx, "removing Expo Go's redirects",
		`UPDATE applications SET redirect_uris = `+withoutExpoGo("redirect_uris")+`, updated_at = now()
			WHERE jsonb_typeof(redirect_uris) = 'array' AND redirect_uris::text ~ '"exps?://'`,
		`UPDATE applications SET post_logout_redirect_uris = `+withoutExpoGo("post_logout_redirect_uris")+`, updated_at = now()
			WHERE jsonb_typeof(post_logout_redirect_uris) = 'array' AND post_logout_redirect_uris::text ~ '"exps?://'`,
		`ALTER TABLE applications DROP COLUMN allow_development_redirects`,
	)
}

// downNoExpoGoRedirects brings the switch back, off everywhere: the
// addresses version 8 removed are not restored.
func downNoExpoGoRedirects(_ context.Context, tx *sql.Tx) error {
	return run(tx, "bringing back the switch for Expo Go's redirects",
		`ALTER TABLE applications ADD COLUMN allow_development_redirects boolean NOT NULL DEFAULT false`,
	)
}
