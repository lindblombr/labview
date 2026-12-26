package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/lindblombr/labview/internal/domain"
)

// SetMetadata replaces the complete metadata value for an entity.
func (s *Store) SetMetadata(ctx context.Context, rawMAC string, metadata domain.Metadata) error {
	mac, err := domain.NormalizeMAC(rawMAC)
	if err != nil {
		return err
	}
	additional := metadata.Additional
	if additional == nil {
		additional = map[string]any{}
	}
	additionalJSON, err := json.Marshal(additional)
	if err != nil {
		return fmt.Errorf("marshal additional metadata: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin metadata update: %w", err)
	}
	defer tx.Rollback()
	query := `INSERT INTO entity_metadata (entity_mac, title, description, additional_json)
		VALUES (` + s.bind(1) + `, ` + s.bind(2) + `, ` + s.bind(3) + `, ` + s.bind(4) + `)
		ON CONFLICT(entity_mac) DO UPDATE SET
			title = excluded.title,
			description = excluded.description,
			additional_json = excluded.additional_json`
	if _, err := tx.ExecContext(ctx, query, mac, nullableString(metadata.Title), nullableString(metadata.Description), string(additionalJSON)); err != nil {
		return fmt.Errorf("upsert metadata for %s: %w", mac, err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM entity_tags WHERE entity_mac = `+s.bind(1), mac); err != nil {
		return fmt.Errorf("clear tags for %s: %w", mac, err)
	}
	for key, value := range metadata.Tags {
		insert := `INSERT INTO entity_tags (entity_mac, tag_key, tag_value) VALUES (` + s.bind(1) + `, ` + s.bind(2) + `, ` + s.bind(3) + `)`
		if _, err := tx.ExecContext(ctx, insert, mac, key, value); err != nil {
			return fmt.Errorf("insert tag %q for %s: %w", key, mac, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit metadata update: %w", err)
	}
	return nil
}

// GetMetadata retrieves an entity's metadata. Missing metadata returns an empty value.
func (s *Store) GetMetadata(ctx context.Context, rawMAC string) (domain.Metadata, error) {
	mac, err := domain.NormalizeMAC(rawMAC)
	if err != nil {
		return domain.Metadata{}, err
	}
	metadata := domain.Metadata{Tags: map[string]string{}, Additional: map[string]any{}}
	// Keep both reads on one snapshot across concurrent SetMetadata commits.
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return domain.Metadata{}, fmt.Errorf("begin metadata read: %w", err)
	}
	defer tx.Rollback()
	query := `SELECT title, description, additional_json FROM entity_metadata WHERE entity_mac = ` + s.bind(1)
	var title, description sql.NullString
	var additionalJSON string
	if err := tx.QueryRowContext(ctx, query, mac).Scan(&title, &description, &additionalJSON); err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return domain.Metadata{}, fmt.Errorf("get metadata for %s: %w", mac, err)
		}
	} else {
		metadata.Title = nullStringPointer(title)
		metadata.Description = nullStringPointer(description)
		if additionalJSON != "" {
			if err := json.Unmarshal([]byte(additionalJSON), &metadata.Additional); err != nil {
				return domain.Metadata{}, fmt.Errorf("decode additional metadata for %s: %w", mac, err)
			}
		}
	}
	rows, err := tx.QueryContext(ctx, `SELECT tag_key, tag_value FROM entity_tags WHERE entity_mac = `+s.bind(1)+` ORDER BY tag_key`, mac)
	if err != nil {
		return domain.Metadata{}, fmt.Errorf("list tags for %s: %w", mac, err)
	}
	defer rows.Close()
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return domain.Metadata{}, fmt.Errorf("scan tag for %s: %w", mac, err)
		}
		metadata.Tags[key] = value
	}
	if err := rows.Err(); err != nil {
		return domain.Metadata{}, fmt.Errorf("list tags for %s: %w", mac, err)
	}
	if err := rows.Close(); err != nil {
		return domain.Metadata{}, fmt.Errorf("close tags for %s: %w", mac, err)
	}
	if err := tx.Commit(); err != nil {
		return domain.Metadata{}, fmt.Errorf("commit metadata read: %w", err)
	}
	return metadata, nil
}

// DeleteMetadata removes an entity's metadata and tags.
func (s *Store) DeleteMetadata(ctx context.Context, rawMAC string) error {
	mac, err := domain.NormalizeMAC(rawMAC)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin metadata delete: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM entity_tags WHERE entity_mac = `+s.bind(1), mac); err != nil {
		return fmt.Errorf("delete tags for %s: %w", mac, err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM entity_metadata WHERE entity_mac = `+s.bind(1), mac); err != nil {
		return fmt.Errorf("delete metadata for %s: %w", mac, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit metadata delete: %w", err)
	}
	return nil
}

func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullStringPointer(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	text := value.String
	return &text
}
