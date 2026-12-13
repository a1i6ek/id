package changelogs

import (
	"context"
	"database/sql"
)

// Version 3: app attestation for native sign-in (ADR 0027). An application
// says whether its native sign-ins must prove a genuine app on a genuine
// device, and keeps its Play Integrity keys; the challenges it attests
// with are taken once, and the App Attest keys Apple proved are kept with
// their counters.
func init() {
	add(3, upAppAttestation, downAppAttestation)
}

func upAppAttestation(_ context.Context, tx *sql.Tx) error {
	return run(tx, "adding app attestation",
		`ALTER TABLE applications
			ADD COLUMN app_attestation varchar(16) NOT NULL DEFAULT 'off',
			ADD COLUMN attestation_allows_development boolean NOT NULL DEFAULT false,
			ADD COLUMN play_integrity_decryption_key bytea,
			ADD COLUMN play_integrity_verification_key varchar(512) NOT NULL DEFAULT '',
			ADD COLUMN play_integrity_device_verdict varchar(16) NOT NULL DEFAULT 'device',
			ADD CONSTRAINT chk_applications_app_attestation CHECK (app_attestation IN ('off', 'monitor', 'required')),
			ADD CONSTRAINT chk_applications_play_integrity_device_verdict CHECK (play_integrity_device_verdict IN ('basic', 'device', 'strong'))`,

		`CREATE TABLE app_challenges (
			id             uuid        PRIMARY KEY,
			created_at     timestamptz NOT NULL,
			updated_at     timestamptz NOT NULL,
			application_id uuid        NOT NULL,
			hash           varchar(64) NOT NULL,
			expires_at     timestamptz NOT NULL,
			used_at        timestamptz,
			CONSTRAINT fk_app_challenges_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE
		)`,
		`CREATE INDEX idx_app_challenges_application_id ON app_challenges (application_id)`,
		`CREATE UNIQUE INDEX idx_app_challenges_hash ON app_challenges (hash)`,
		`CREATE INDEX idx_app_challenges_expires_at ON app_challenges (expires_at)`,

		`CREATE TABLE app_attest_keys (
			id             uuid         PRIMARY KEY,
			created_at     timestamptz  NOT NULL,
			updated_at     timestamptz  NOT NULL,
			application_id uuid         NOT NULL,
			key_id         varchar(64)  NOT NULL,
			public_key     bytea        NOT NULL,
			app_id         varchar(255) NOT NULL,
			development    boolean      NOT NULL DEFAULT false,
			counter        bigint       NOT NULL DEFAULT 0,
			expires_at     timestamptz  NOT NULL,
			CONSTRAINT fk_app_attest_keys_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE
		)`,
		`CREATE UNIQUE INDEX idx_app_attest_keys_key ON app_attest_keys (application_id, key_id)`,
		`CREATE INDEX idx_app_attest_keys_expires_at ON app_attest_keys (expires_at)`,
	)
}

// downAppAttestation loses every attested key, so each app attests again,
// and the Play Integrity keys, which are copied from the Play Console again.
func downAppAttestation(_ context.Context, tx *sql.Tx) error {
	return run(tx, "removing app attestation",
		`DROP TABLE app_attest_keys`,
		`DROP TABLE app_challenges`,
		`ALTER TABLE applications
			DROP COLUMN play_integrity_device_verdict,
			DROP COLUMN play_integrity_verification_key,
			DROP COLUMN play_integrity_decryption_key,
			DROP COLUMN attestation_allows_development,
			DROP COLUMN app_attestation`,
	)
}
