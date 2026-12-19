package database_test

import (
	"io"
	"log/slog"
	"testing"

	"github.com/a1i6ek/id/internal/brand"
	"github.com/a1i6ek/id/internal/database"
	"github.com/a1i6ek/id/internal/database/databasetest"
	"github.com/a1i6ek/id/internal/model"
)

// An installation from before the split has the account API the server
// made; the changelog renames it to the My API, scopes and all, so the
// server finds it at its next start rather than making a second one.
func TestLiveTheAccountAPIBecomesTheMyAPI(t *testing.T) {
	t.Parallel()

	db, _ := databasetest.Open(t)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	// Back to the setup alone, as an installation from before the split is.
	for {
		var version int64
		if err := db.Raw(`SELECT COALESCE(MAX(version_id), 0) FROM ` + database.VersionTable + ` WHERE is_applied`).Scan(&version).Error; err != nil {
			t.Fatal(err)
		}
		if version <= 1 {
			break
		}
		if err := database.MigrateDown(db, log); err != nil {
			t.Fatal(err)
		}
	}
	old := model.API{
		Name:             "Account API",
		Identifier:       "urn:" + brand.Slug + ":account-api",
		System:           "account",
		SigningAlgorithm: model.AlgRS256,
		Scopes:           []model.APIScope{{Name: "account.read", IsDefault: true}, {Name: "account.write"}},
	}
	if err := db.Create(&old).Error; err != nil {
		t.Fatal(err)
	}

	if err := database.Migrate(db, log); err != nil {
		t.Fatal(err)
	}

	var renamed model.API
	if err := db.Preload("Scopes").First(&renamed, "id = ?", old.ID).Error; err != nil {
		t.Fatal(err)
	}
	if renamed.System != model.SystemMyAPI || renamed.Identifier != brand.MyAPIIdentifier || renamed.Name != "My API" {
		t.Errorf("after the changelog: %s %s %q, want the My API", renamed.System, renamed.Identifier, renamed.Name)
	}
	names := map[string]bool{}
	for _, scope := range renamed.Scopes {
		names[scope.Name] = true
	}
	if len(names) != 2 || !names[model.ScopeMyRead] || !names[model.ScopeMyWrite] {
		t.Errorf("scopes = %v, want my.read and my.write, under their old ids", names)
	}

	// Back to the setup alone, as an installation from before the split is.
	for {
		var version int64
		if err := db.Raw(`SELECT COALESCE(MAX(version_id), 0) FROM ` + database.VersionTable + ` WHERE is_applied`).Scan(&version).Error; err != nil {
			t.Fatal(err)
		}
		if version <= 1 {
			break
		}
		if err := database.MigrateDown(db, log); err != nil {
			t.Fatal(err)
		}
	}
	var back model.API
	if err := db.First(&back, "id = ?", old.ID).Error; err != nil || back.System != "account" || back.Identifier != old.Identifier {
		t.Errorf("after going down: %+v %v, want the account API again", back, err)
	}
}
