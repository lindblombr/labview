package persistence_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/lindblombr/labview/internal/domain"
	"github.com/lindblombr/labview/internal/persistence"
)

func TestSQLiteMetadataCRUD(t *testing.T) {
	ctx := context.Background()
	store, err := persistence.OpenSQLite(filepath.Join(t.TempDir(), "metadata.db"))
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

	title := "Office printer"
	description := "Network printer"
	metadata := domain.Metadata{
		Title:       &title,
		Description: &description,
		Tags:        map[string]string{"location": "office"},
		Additional:  map[string]any{"make": "Acme"},
	}
	if err := store.SetMetadata(ctx, entity.MAC, metadata); err != nil {
		t.Fatalf("SetMetadata: %v", err)
	}
	got, err := store.GetMetadata(ctx, entity.MAC)
	if err != nil {
		t.Fatalf("GetMetadata: %v", err)
	}
	if got.Title == nil || *got.Title != title || got.Description == nil || *got.Description != description {
		t.Fatalf("GetMetadata title/description = %+v, want %q/%q", got, title, description)
	}
	if got.Tags["location"] != "office" || got.Additional["make"] != "Acme" {
		t.Fatalf("GetMetadata tags/additional = %+v, want office/Acme", got)
	}

	updatedTitle := "Lab printer"
	updated := domain.Metadata{
		Title:      &updatedTitle,
		Tags:       map[string]string{"location": "lab"},
		Additional: map[string]any{"make": "Acme", "model": "X1"},
	}
	if err := store.SetMetadata(ctx, entity.MAC, updated); err != nil {
		t.Fatalf("SetMetadata update: %v", err)
	}
	got, err = store.GetMetadata(ctx, entity.MAC)
	if err != nil {
		t.Fatalf("GetMetadata update: %v", err)
	}
	if got.Title == nil || *got.Title != updatedTitle || got.Description != nil {
		t.Fatalf("GetMetadata updated title/description = %+v, want %q/nil", got, updatedTitle)
	}
	if len(got.Tags) != 1 || got.Tags["location"] != "lab" || got.Additional["model"] != "X1" {
		t.Fatalf("GetMetadata updated tags/additional = %+v", got)
	}

	if err := store.DeleteMetadata(ctx, entity.MAC); err != nil {
		t.Fatalf("DeleteMetadata: %v", err)
	}
	got, err = store.GetMetadata(ctx, entity.MAC)
	if err != nil {
		t.Fatalf("GetMetadata after delete: %v", err)
	}
	if got.Title != nil || got.Description != nil || len(got.Tags) != 0 || len(got.Additional) != 0 {
		t.Fatalf("GetMetadata after delete = %+v, want empty metadata", got)
	}
}
