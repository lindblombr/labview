package persistence

import (
	"context"
	"fmt"

	"github.com/lindblombr/labview/internal/domain"
)

// AddDependency creates a directed dependency edge after validating both entities.
func (s *Store) AddDependency(ctx context.Context, rawDependentMAC, rawDependencyMAC string) error {
	dependent, err := domain.NormalizeMAC(rawDependentMAC)
	if err != nil {
		return err
	}
	dependency, err := domain.NormalizeMAC(rawDependencyMAC)
	if err != nil {
		return err
	}
	if dependent == dependency {
		return fmt.Errorf("entity %s cannot depend on itself", dependent)
	}
	for _, mac := range []string{dependent, dependency} {
		exists, err := s.entityExists(ctx, mac)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("entity %s does not exist", mac)
		}
	}
	query := `INSERT INTO entity_dependencies (dependent_mac, dependency_mac)
		VALUES (` + s.bind(1) + `, ` + s.bind(2) + `) ON CONFLICT DO NOTHING`
	if _, err := s.db.ExecContext(ctx, query, dependent, dependency); err != nil {
		return fmt.Errorf("add dependency %s -> %s: %w", dependent, dependency, err)
	}
	return nil
}

// ListDependencies lists outgoing dependency edges for an entity.
func (s *Store) ListDependencies(ctx context.Context, rawMAC string) ([]domain.Dependency, error) {
	mac, err := domain.NormalizeMAC(rawMAC)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT dependent_mac, dependency_mac FROM entity_dependencies WHERE dependent_mac = `+s.bind(1)+` ORDER BY dependency_mac`, mac)
	if err != nil {
		return nil, fmt.Errorf("list dependencies for %s: %w", mac, err)
	}
	defer rows.Close()
	dependencies := []domain.Dependency{}
	for rows.Next() {
		var dependency domain.Dependency
		if err := rows.Scan(&dependency.DependentMAC, &dependency.DependencyMAC); err != nil {
			return nil, fmt.Errorf("scan dependency for %s: %w", mac, err)
		}
		dependencies = append(dependencies, dependency)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list dependencies for %s: %w", mac, err)
	}
	return dependencies, nil
}

// DeleteDependency removes a directed dependency edge.
func (s *Store) DeleteDependency(ctx context.Context, rawDependentMAC, rawDependencyMAC string) error {
	dependent, err := domain.NormalizeMAC(rawDependentMAC)
	if err != nil {
		return err
	}
	dependency, err := domain.NormalizeMAC(rawDependencyMAC)
	if err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM entity_dependencies WHERE dependent_mac = `+s.bind(1)+` AND dependency_mac = `+s.bind(2), dependent, dependency); err != nil {
		return fmt.Errorf("delete dependency %s -> %s: %w", dependent, dependency, err)
	}
	return nil
}

func (s *Store) entityExists(ctx context.Context, mac string) (bool, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM entities WHERE mac = `+s.bind(1), mac).Scan(&count); err != nil {
		return false, fmt.Errorf("check entity %s: %w", mac, err)
	}
	return count > 0, nil
}
