package changelogs

import (
	"context"
	"database/sql"

	"github.com/a1i6ek/id/internal/brand"
)

// The account API became the My API when the account moved to an app of
// its own (ADR 0030): the server makes it at every start, by its system
// name, so the row an installation already has is renamed rather than left
// beside a new one. Its scopes keep their ids, so whatever was allowed
// stays allowed under the new names.
func init() {
	add(2, upMyAPI, downMyAPI)
}

const (
	accountAPIIdentifier = "urn:" + brand.Slug + ":account-api"
	myAPIIdentifier      = "urn:" + brand.Slug + ":my-api"
)

func upMyAPI(_ context.Context, tx *sql.Tx) error {
	return run(tx, "renaming the account API to the My API",
		`UPDATE api_scopes SET name = 'my.' || substring(name from 9)
		  WHERE name IN ('account.read', 'account.write')
		    AND api_id IN (SELECT id FROM apis WHERE system = 'account')`,
		`UPDATE apis SET system = 'my', name = 'My API', identifier = '`+myAPIIdentifier+`'
		  WHERE system = 'account'`,
	)
}

// downMyAPI names it the account API again. Nothing is lost; tokens issued
// for the My API stop being accepted, as they would for any API renamed.
func downMyAPI(_ context.Context, tx *sql.Tx) error {
	return run(tx, "renaming the My API back to the account API",
		`UPDATE api_scopes SET name = 'account.' || substring(name from 4)
		  WHERE name IN ('my.read', 'my.write')
		    AND api_id IN (SELECT id FROM apis WHERE system = 'my')`,
		`UPDATE apis SET system = 'account', name = 'Account API', identifier = '`+accountAPIIdentifier+`'
		  WHERE system = 'my'`,
	)
}
