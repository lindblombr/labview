package persistence_test

import (
	"context"
	"testing"

	"github.com/fergusstrange/embedded-postgres/v2/eptest"
	"github.com/lindblombr/labview/internal/domain"
	"github.com/lindblombr/labview/internal/persistence"
)

func TestPostgresEntityPersistsAcrossRestart(t *testing.T) {
	pg := eptest.Start(t)
	ctx := context.Background()
	dsn := pg.ConnectionURL()

	store, err := persistence.OpenPostgres(dsn)
	if err != nil {
		t.Fatalf("OpenPostgres: %v", err)
	}
	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	entity := domain.Entity{
		MAC:          "AA-BB-CC-DD-EE-FF",
		IP:           "192.168.1.20",
		Hostname:     "server",
		Availability: "up",
	}
	if err := store.UpsertEntity(ctx, entity); err != nil {
		t.Fatalf("UpsertEntity: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := persistence.OpenPostgres(dsn)
	if err != nil {
		t.Fatalf("reopen OpenPostgres: %v", err)
	}
	defer reopened.Close()
	got, err := reopened.GetEntity(ctx, "aa:bb:cc:dd:ee:ff")
	if err != nil {
		t.Fatalf("GetEntity: %v", err)
	}
	if got.MAC != "aa:bb:cc:dd:ee:ff" || got.IP != entity.IP || got.Hostname != entity.Hostname || got.Availability != entity.Availability {
		t.Fatalf("GetEntity = %+v, want MAC/IP/hostname/availability from %+v", got, entity)
	}
}
