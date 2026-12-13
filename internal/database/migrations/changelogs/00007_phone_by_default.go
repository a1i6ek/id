package changelogs

import (
	"context"
	"database/sql"
)

// Version 7: an address and a number are both ways in by default. The
// default flow offers a phone code beside the emailed one, and applications
// that sign people in may ask for the phone scope. Only what still holds
// the defaults it started with changes: a flow or application an
// administrator has set otherwise keeps their choice.
func init() {
	add(7, upPhoneByDefault, downPhoneByDefault)
}

const (
	emailOnlySteps = `'["identifier","email_code","password","social"]'::jsonb`
	bothSteps      = `'["identifier","email_code","phone_code","password","social"]'::jsonb`
	emailOnlyScope = `'["openid","profile","email"]'::jsonb`
	bothScopes     = `'["openid","profile","email","phone"]'::jsonb`
)

func upPhoneByDefault(_ context.Context, tx *sql.Tx) error {
	return run(tx, "offering phone sign-in by default",
		`UPDATE login_flows SET steps = `+bothSteps+`, updated_at = now()
			WHERE slug = 'default' AND steps = `+emailOnlySteps,
		`UPDATE applications SET scopes = `+bothScopes+`, updated_at = now()
			WHERE profile <> 'machine' AND scopes = `+emailOnlyScope,
	)
}

// downPhoneByDefault takes phone back out only where it still stands as
// version 7 left it; one added or kept since is not told apart.
func downPhoneByDefault(_ context.Context, tx *sql.Tx) error {
	return run(tx, "offering email sign-in alone by default",
		`UPDATE login_flows SET steps = `+emailOnlySteps+`, updated_at = now()
			WHERE slug = 'default' AND steps = `+bothSteps,
		`UPDATE applications SET scopes = `+emailOnlyScope+`, updated_at = now()
			WHERE profile <> 'machine' AND scopes = `+bothScopes,
	)
}
