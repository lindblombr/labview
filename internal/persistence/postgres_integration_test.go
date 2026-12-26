package persistence_test

import (
	"context"
	"testing"
	"time"

	"github.com/fergusstrange/embedded-postgres/v2/eptest"
	"github.com/lindblombr/labview/internal/domain"
	"github.com/lindblombr/labview/internal/persistence"
)

func TestPostgresM1RecordsPersistAcrossRestart(t *testing.T) {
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
	dependent := domain.Entity{MAC: "AA-BB-CC-DD-EE-FF", IP: "192.168.1.10", Hostname: "printer"}
	dependency := domain.Entity{MAC: "11-22-33-44-55-66", IP: "192.168.1.20", Hostname: "server"}
	for _, entity := range []domain.Entity{dependent, dependency} {
		if err := store.UpsertEntity(ctx, entity); err != nil {
			t.Fatalf("UpsertEntity: %v", err)
		}
	}
	title := "Office printer"
	if err := store.SetMetadata(ctx, dependent.MAC, domain.Metadata{Title: &title, Tags: map[string]string{"location": "office"}, Additional: map[string]any{"make": "Acme"}}); err != nil {
		t.Fatalf("SetMetadata: %v", err)
	}
	if err := store.AddDependency(ctx, dependent.MAC, dependency.MAC); err != nil {
		t.Fatalf("AddDependency: %v", err)
	}
	if err := store.AddPendingObservation(ctx, domain.PendingObservation{IP: "192.168.1.50"}); err != nil {
		t.Fatalf("AddPendingObservation: %v", err)
	}
	verifiedAt := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	if err := store.RecordServiceVerification(ctx, domain.ServiceVerification{EntityMAC: dependent.MAC, Port: 443, Protocol: "tcp", PossibleService: "https", Status: "unverified", RetryCount: 5, VerifiedAt: verifiedAt}); err != nil {
		t.Fatalf("RecordServiceVerification: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := persistence.OpenPostgres(dsn)
	if err != nil {
		t.Fatalf("reopen OpenPostgres: %v", err)
	}
	defer reopened.Close()
	metadata, err := reopened.GetMetadata(ctx, dependent.MAC)
	if err != nil {
		t.Fatalf("GetMetadata: %v", err)
	}
	if metadata.Title == nil || *metadata.Title != title || metadata.Tags["location"] != "office" || metadata.Additional["make"] != "Acme" {
		t.Fatalf("GetMetadata = %+v", metadata)
	}
	dependencies, err := reopened.ListDependencies(ctx, dependent.MAC)
	if err != nil {
		t.Fatalf("ListDependencies: %v", err)
	}
	if len(dependencies) != 1 || dependencies[0].DependencyMAC != "11:22:33:44:55:66" {
		t.Fatalf("ListDependencies = %+v", dependencies)
	}
	observations, err := reopened.ListPendingObservations(ctx)
	if err != nil {
		t.Fatalf("ListPendingObservations: %v", err)
	}
	if len(observations) != 1 {
		t.Fatalf("ListPendingObservations = %+v", observations)
	}
	service, err := reopened.GetService(ctx, dependent.MAC, 443, "tcp")
	if err != nil {
		t.Fatalf("GetService: %v", err)
	}
	if service.RetryCount != 5 || service.Status != "unverified" || service.StateSince == nil || !service.StateSince.Equal(verifiedAt) {
		t.Fatalf("GetService = %+v", service)
	}
	history, err := reopened.ListServiceVerifications(ctx, dependent.MAC, 443, "tcp")
	if err != nil {
		t.Fatalf("ListServiceVerifications: %v", err)
	}
	if len(history) != 1 || history[0].RetryCount != 5 || !history[0].VerifiedAt.Equal(verifiedAt) {
		t.Fatalf("ListServiceVerifications = %+v", history)
	}
	updated := domain.Entity{MAC: "aa:bb:cc:dd:ee:ff", IP: "192.168.1.11", Hostname: "printer-new"}
	if err := reopened.UpsertEntity(ctx, updated); err != nil {
		t.Fatalf("UpsertEntity update: %v", err)
	}
	got, err := reopened.GetEntity(ctx, dependent.MAC)
	if err != nil {
		t.Fatalf("GetEntity update: %v", err)
	}
	if got.IP != updated.IP || got.Hostname != updated.Hostname {
		t.Fatalf("GetEntity update = %+v, want %+v", got, updated)
	}
	entities, err := reopened.ListEntities(ctx)
	if err != nil {
		t.Fatalf("ListEntities: %v", err)
	}
	if len(entities) != 2 {
		t.Fatalf("ListEntities = %+v, want two stable entities and no pending entity", entities)
	}
}
