package changelogs

import (
	"context"
	"database/sql"
)

// Every phone sign-in start asks for the codes sent to its number within the
// resend wait (store.CreatePhoneCode): without an index that read the whole
// table, on the way in most people use.
func init() {
	addOutsideTransaction(3, upPhoneCodesIndex, downPhoneCodesIndex)
}

func upPhoneCodesIndex(ctx context.Context, db *sql.DB) error {
	return onOneConnection(ctx, db, "indexing phone codes by number",
		`DROP INDEX CONCURRENTLY IF EXISTS idx_phone_codes_phone`,
		`CREATE INDEX CONCURRENTLY idx_phone_codes_phone ON phone_codes (phone, sent_at)`,
	)
}

func downPhoneCodesIndex(ctx context.Context, db *sql.DB) error {
	return onOneConnection(ctx, db, "dropping the phone codes' index",
		`DROP INDEX CONCURRENTLY IF EXISTS idx_phone_codes_phone`,
	)
}
