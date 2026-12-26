package persistence

import (
	"context"
	"fmt"
	"time"

	"github.com/lindblombr/labview/internal/domain"
)

// AddPendingObservation records a discovery observation without creating an entity.
func (s *Store) AddPendingObservation(ctx context.Context, observation domain.PendingObservation) error {
	if observation.DiscoveredAt.IsZero() {
		observation.DiscoveredAt = time.Now().UTC()
	}
	query := `INSERT INTO pending_observations (ip, hostname, discovered_at) VALUES (` + s.bind(1) + `, ` + s.bind(2) + `, ` + s.bind(3) + `)`
	if _, err := s.db.ExecContext(ctx, query, observation.IP, observation.Hostname, observation.DiscoveredAt); err != nil {
		return fmt.Errorf("add pending observation: %w", err)
	}
	return nil
}

// ListPendingObservations lists observations awaiting a MAC identity.
func (s *Store) ListPendingObservations(ctx context.Context) ([]domain.PendingObservation, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, ip, hostname, discovered_at FROM pending_observations ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list pending observations: %w", err)
	}
	defer rows.Close()
	observations := []domain.PendingObservation{}
	for rows.Next() {
		var observation domain.PendingObservation
		if err := rows.Scan(&observation.ID, &observation.IP, &observation.Hostname, &observation.DiscoveredAt); err != nil {
			return nil, fmt.Errorf("scan pending observation: %w", err)
		}
		observations = append(observations, observation)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list pending observations: %w", err)
	}
	return observations, nil
}

// ListEntities lists all MAC-keyed entities.
func (s *Store) ListEntities(ctx context.Context) ([]domain.Entity, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT mac, ip, hostname, availability FROM entities ORDER BY mac`)
	if err != nil {
		return nil, fmt.Errorf("list entities: %w", err)
	}
	defer rows.Close()
	entities := []domain.Entity{}
	for rows.Next() {
		var entity domain.Entity
		if err := rows.Scan(&entity.MAC, &entity.IP, &entity.Hostname, &entity.Availability); err != nil {
			return nil, fmt.Errorf("scan entity: %w", err)
		}
		entities = append(entities, entity)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list entities: %w", err)
	}
	return entities, nil
}
