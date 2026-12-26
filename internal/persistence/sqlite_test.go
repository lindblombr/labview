package persistence_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/lindblombr/labview/internal/domain"
	"github.com/lindblombr/labview/internal/persistence"
)

func TestSQLiteEntityPersistsAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "labview.db")
	ctx := context.Background()

	store, err := persistence.OpenSQLite(path)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	entity := domain.Entity{
		MAC:          "AA-BB-CC-DD-EE-FF",
		IP:           "192.168.1.10",
		Hostname:     "printer",
		Availability: "up",
	}
	if err := store.UpsertEntity(ctx, entity); err != nil {
		t.Fatalf("UpsertEntity: %v", err)
	}
	updated := domain.Entity{MAC: "aa:bb:cc:dd:ee:ff", IP: "192.168.1.11", Hostname: "printer-new", Availability: "down"}
	if err := store.UpsertEntity(ctx, updated); err != nil {
		t.Fatalf("UpsertEntity update: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := persistence.OpenSQLite(path)
	if err != nil {
		t.Fatalf("reopen OpenSQLite: %v", err)
	}
	defer reopened.Close()
	got, err := reopened.GetEntity(ctx, "aa:bb:cc:dd:ee:ff")
	if err != nil {
		t.Fatalf("GetEntity: %v", err)
	}
	if got.MAC != "aa:bb:cc:dd:ee:ff" || got.IP != updated.IP || got.Hostname != updated.Hostname || got.Availability != updated.Availability {
		t.Fatalf("GetEntity = %+v, want updated values from %+v", got, updated)
	}
	entities, err := reopened.ListEntities(ctx)
	if err != nil {
		t.Fatalf("ListEntities: %v", err)
	}
	if len(entities) != 1 {
		t.Fatalf("ListEntities = %+v, want one stable MAC identity", entities)
	}
}
