package changelogs

import (
	"context"
	"database/sql"
)

// People's pictures (model.UserAvatar): uploaded on the account page, or
// taken from a social provider when it makes the account. A new table, so
// its index is built empty, inside the transaction.
func init() {
	add(4, upUserAvatars, downUserAvatars)
}

func upUserAvatars(_ context.Context, tx *sql.Tx) error {
	return run(tx, "adding people's pictures",
		`CREATE TABLE user_avatars (
		    id           uuid        PRIMARY KEY,
		    created_at   timestamptz NOT NULL,
		    updated_at   timestamptz NOT NULL,
		    user_id      uuid        NOT NULL,
		    content_type varchar(32) NOT NULL DEFAULT '',
		    data         bytea       NOT NULL,
		    version      varchar(16) NOT NULL DEFAULT '',
		    CONSTRAINT fk_user_avatars_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
		)`,
		`CREATE UNIQUE INDEX idx_user_avatars_user_id ON user_avatars (user_id)`,
	)
}

// downUserAvatars drops every picture: people go back to their initials.
func downUserAvatars(_ context.Context, tx *sql.Tx) error {
	return run(tx, "dropping people's pictures", `DROP TABLE IF EXISTS user_avatars`)
}
