package persistence_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/lindblombr/labview/internal/domain"
	"github.com/lindblombr/labview/internal/persistence"
)

func TestSQLiteServiceVerificationPersistsRetryState(t *testing.T) {
	ctx := context.Background()
	store, err := persistence.OpenSQLite(filepath.Join(t.TempDir(), "services.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()
	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	entity := domain.Entity{MAC: "AA-BB-CC-DD-EE-FF", IP: "192.168.1.10"}
	if err := store.UpsertEntity(ctx, entity); err != nil {
		t.Fatalf("UpsertEntity: %v", err)
	}
	verifiedAt := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	verification := domain.ServiceVerification{
		EntityMAC:       entity.MAC,
		Port:            443,
		Protocol:        "tcp",
		PossibleService: "https",
		Status:          "unverified",
		Success:         false,
		RetryCount:      5,
		VerifiedAt:      verifiedAt,
	}
	if err := store.RecordServiceVerification(ctx, verification); err != nil {
		t.Fatalf("RecordServiceVerification: %v", err)
	}
	service, err := store.GetService(ctx, entity.MAC, 443, "tcp")
	if err != nil {
		t.Fatalf("GetService: %v", err)
	}
	if service.RetryCount != 5 || service.Status != "unverified" || service.PossibleService != "https" || service.LastVerifiedAt != nil || service.StateSince == nil || !service.StateSince.Equal(verifiedAt) {
		t.Fatalf("GetService = %+v, want unverified retry state at %s", service, verifiedAt)
	}
	history, err := store.ListServiceVerifications(ctx, entity.MAC, 443, "tcp")
	if err != nil {
		t.Fatalf("ListServiceVerifications: %v", err)
	}
	if len(history) != 1 || history[0].RetryCount != 5 || history[0].Success || !history[0].VerifiedAt.Equal(verifiedAt) {
		t.Fatalf("ListServiceVerifications = %+v, want one failed verification", history)
	}
}
