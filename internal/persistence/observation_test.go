package persistence_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/lindblombr/labview/internal/domain"
	"github.com/lindblombr/labview/internal/persistence"
)

func TestSQLitePendingObservationDoesNotCreateEntity(t *testing.T) {
	ctx := context.Background()
	store, err := persistence.OpenSQLite(filepath.Join(t.TempDir(), "observations.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()
	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	observation := domain.PendingObservation{IP: "192.168.1.50", Hostname: "unknown"}
	if err := store.AddPendingObservation(ctx, observation); err != nil {
		t.Fatalf("AddPendingObservation: %v", err)
	}
	observations, err := store.ListPendingObservations(ctx)
	if err != nil {
		t.Fatalf("ListPendingObservations: %v", err)
	}
	if len(observations) != 1 || observations[0].ID == 0 || observations[0].IP != observation.IP || observations[0].Hostname != observation.Hostname || observations[0].DiscoveredAt.IsZero() {
		t.Fatalf("ListPendingObservations = %+v, want one timestamped observation", observations)
	}
	entities, err := store.ListEntities(ctx)
	if err != nil {
		t.Fatalf("ListEntities: %v", err)
	}
	if len(entities) != 0 {
		t.Fatalf("ListEntities = %+v, want no entities for a MAC-less observation", entities)
	}
}
