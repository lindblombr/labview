package persistence_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/lindblombr/labview/internal/domain"
	"github.com/lindblombr/labview/internal/persistence"
)

func TestSQLiteDependencyCRUD(t *testing.T) {
	ctx := context.Background()
	store, err := persistence.OpenSQLite(filepath.Join(t.TempDir(), "dependencies.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()
	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	dependent := domain.Entity{MAC: "AA-BB-CC-DD-EE-FF", IP: "192.168.1.10"}
	dependency := domain.Entity{MAC: "11-22-33-44-55-66", IP: "192.168.1.20"}
	for _, entity := range []domain.Entity{dependent, dependency} {
		if err := store.UpsertEntity(ctx, entity); err != nil {
			t.Fatalf("UpsertEntity: %v", err)
		}
	}

	if err := store.AddDependency(ctx, dependent.MAC, dependency.MAC); err != nil {
		t.Fatalf("AddDependency: %v", err)
	}
	dependencies, err := store.ListDependencies(ctx, dependent.MAC)
	if err != nil {
		t.Fatalf("ListDependencies: %v", err)
	}
	if len(dependencies) != 1 || dependencies[0].DependentMAC != "aa:bb:cc:dd:ee:ff" || dependencies[0].DependencyMAC != "11:22:33:44:55:66" {
		t.Fatalf("ListDependencies = %+v, want normalized A -> B", dependencies)
	}
	if err := store.AddDependency(ctx, dependent.MAC, dependent.MAC); err == nil {
		t.Fatal("AddDependency accepted a self-dependency")
	}
	if err := store.AddDependency(ctx, dependent.MAC, "99-88-77-66-55-44"); err == nil {
		t.Fatal("AddDependency accepted an unknown dependency entity")
	}

	if err := store.DeleteDependency(ctx, dependent.MAC, dependency.MAC); err != nil {
		t.Fatalf("DeleteDependency: %v", err)
	}
	dependencies, err = store.ListDependencies(ctx, dependent.MAC)
	if err != nil {
		t.Fatalf("ListDependencies after delete: %v", err)
	}
	if len(dependencies) != 0 {
		t.Fatalf("ListDependencies after delete = %+v, want empty", dependencies)
	}
}
