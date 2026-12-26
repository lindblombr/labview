package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/lindblombr/labview/internal/domain"
)

// RecordServiceVerification persists verification history and current retry state.
// LastVerifiedAt on the service is updated only when Success is true.
func (s *Store) RecordServiceVerification(ctx context.Context, verification domain.ServiceVerification) error {
	mac, err := domain.NormalizeMAC(verification.EntityMAC)
	if err != nil {
		return err
	}
	if verification.Port < 1 || verification.Port > 65535 {
		return fmt.Errorf("invalid service port %d", verification.Port)
	}
	if verification.RetryCount < 0 {
		return fmt.Errorf("invalid retry count %d", verification.RetryCount)
	}
	protocol := strings.ToLower(strings.TrimSpace(verification.Protocol))
	if protocol == "" {
		return fmt.Errorf("service protocol is required")
	}
	if verification.VerifiedAt.IsZero() {
		verification.VerifiedAt = time.Now().UTC()
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin service verification: %w", err)
	}
	defer tx.Rollback()
	var lastVerifiedValue any
	if verification.Success {
		lastVerifiedValue = verification.VerifiedAt
	}
	stateSinceValue := any(verification.VerifiedAt)
	if verification.Status == "up" {
		stateSinceValue = nil
	}
	// Apply the state transition atomically so no stale SELECT can overwrite
	// a concurrent verification's current state.
	upsert := `INSERT INTO services (entity_mac, port, protocol, possible_service, status, first_seen_at, last_seen_at, last_verified_at, retry_count, state_since)
		VALUES (` + s.bind(1) + `, ` + s.bind(2) + `, ` + s.bind(3) + `, ` + s.bind(4) + `, ` + s.bind(5) + `, ` + s.bind(6) + `, ` + s.bind(7) + `, ` + s.bind(8) + `, ` + s.bind(9) + `, ` + s.bind(10) + `)
		ON CONFLICT(entity_mac, port, protocol) DO UPDATE SET
			possible_service = excluded.possible_service,
			status = excluded.status,
			last_seen_at = excluded.last_seen_at,
			last_verified_at = CASE
				WHEN excluded.last_verified_at IS NOT NULL THEN excluded.last_verified_at
				ELSE services.last_verified_at
			END,
			retry_count = excluded.retry_count,
			state_since = CASE
				WHEN excluded.status = 'up' THEN NULL
				WHEN services.status = excluded.status AND services.state_since IS NOT NULL THEN services.state_since
				ELSE excluded.state_since
			END`
	if _, err := tx.ExecContext(ctx, upsert, mac, verification.Port, protocol, verification.PossibleService, verification.Status, verification.VerifiedAt, verification.VerifiedAt, lastVerifiedValue, verification.RetryCount, stateSinceValue); err != nil {
		return fmt.Errorf("upsert service state: %w", err)
	}
	history := `INSERT INTO service_verifications (entity_mac, port, protocol, possible_service, status, success, retry_count, verified_at)
		VALUES (` + s.bind(1) + `, ` + s.bind(2) + `, ` + s.bind(3) + `, ` + s.bind(4) + `, ` + s.bind(5) + `, ` + s.bind(6) + `, ` + s.bind(7) + `, ` + s.bind(8) + `)`
	if _, err := tx.ExecContext(ctx, history, mac, verification.Port, protocol, verification.PossibleService, verification.Status, verification.Success, verification.RetryCount, verification.VerifiedAt); err != nil {
		return fmt.Errorf("insert service verification history: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit service verification: %w", err)
	}
	return nil
}

// GetService retrieves the current state of one service.
func (s *Store) GetService(ctx context.Context, rawMAC string, port int, rawProtocol string) (domain.Service, error) {
	mac, err := domain.NormalizeMAC(rawMAC)
	if err != nil {
		return domain.Service{}, err
	}
	protocol := strings.ToLower(strings.TrimSpace(rawProtocol))
	query := `SELECT entity_mac, port, protocol, possible_service, status, first_seen_at, last_seen_at, last_verified_at, retry_count, state_since
		FROM services WHERE entity_mac = ` + s.bind(1) + ` AND port = ` + s.bind(2) + ` AND protocol = ` + s.bind(3)
	var service domain.Service
	var lastVerified, stateSince sql.NullTime
	if err := s.db.QueryRowContext(ctx, query, mac, port, protocol).Scan(&service.EntityMAC, &service.Port, &service.Protocol, &service.PossibleService, &service.Status, &service.FirstSeenAt, &service.LastSeenAt, &lastVerified, &service.RetryCount, &stateSince); err != nil {
		return domain.Service{}, fmt.Errorf("get service: %w", err)
	}
	service.LastVerifiedAt = nullTimePointer(lastVerified)
	service.StateSince = nullTimePointer(stateSince)
	return service, nil
}

// ListServiceVerifications lists verification history for one service.
func (s *Store) ListServiceVerifications(ctx context.Context, rawMAC string, port int, rawProtocol string) ([]domain.ServiceVerification, error) {
	mac, err := domain.NormalizeMAC(rawMAC)
	if err != nil {
		return nil, err
	}
	protocol := strings.ToLower(strings.TrimSpace(rawProtocol))
	rows, err := s.db.QueryContext(ctx, `SELECT entity_mac, port, protocol, possible_service, status, success, retry_count, verified_at
		FROM service_verifications WHERE entity_mac = `+s.bind(1)+` AND port = `+s.bind(2)+` AND protocol = `+s.bind(3)+` ORDER BY id`, mac, port, protocol)
	if err != nil {
		return nil, fmt.Errorf("list service verifications: %w", err)
	}
	defer rows.Close()
	history := []domain.ServiceVerification{}
	for rows.Next() {
		var verification domain.ServiceVerification
		if err := rows.Scan(&verification.EntityMAC, &verification.Port, &verification.Protocol, &verification.PossibleService, &verification.Status, &verification.Success, &verification.RetryCount, &verification.VerifiedAt); err != nil {
			return nil, fmt.Errorf("scan service verification: %w", err)
		}
		history = append(history, verification)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list service verifications: %w", err)
	}
	return history, nil
}

func nullTimePointer(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	text := value.Time
	return &text
}
