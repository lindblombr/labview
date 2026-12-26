package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/lindblombr/labview/internal/domain"
	_ "modernc.org/sqlite"
)

type dialect int

const (
	sqliteDialect dialect = iota
	postgresDialect
)

// Store provides persistence for Labview records.
type Store struct {
	db      *sql.DB
	dialect dialect
}

type migration struct {
	version  int
	sqlite   []string
	postgres []string
}

var migrations = []migration{
	{
		version: 1,
		sqlite: []string{
			`CREATE TABLE IF NOT EXISTS entities (
				mac TEXT PRIMARY KEY,
				ip TEXT NOT NULL DEFAULT '',
				hostname TEXT NOT NULL DEFAULT '',
				availability TEXT NOT NULL DEFAULT '',
				created_at TIMESTAMP NOT NULL,
				updated_at TIMESTAMP NOT NULL
			)`,
		},
		postgres: []string{
			`CREATE TABLE IF NOT EXISTS entities (
				mac TEXT PRIMARY KEY,
				ip TEXT NOT NULL DEFAULT '',
				hostname TEXT NOT NULL DEFAULT '',
				availability TEXT NOT NULL DEFAULT '',
				created_at TIMESTAMP NOT NULL,
				updated_at TIMESTAMP NOT NULL
			)`,
		},
	},
	{
		version: 2,
		sqlite: []string{
			`CREATE TABLE IF NOT EXISTS entity_metadata (
				entity_mac TEXT PRIMARY KEY REFERENCES entities(mac) ON DELETE CASCADE,
				title TEXT,
				description TEXT,
				additional_json TEXT NOT NULL DEFAULT '{}'
			)`,
			`CREATE TABLE IF NOT EXISTS entity_tags (
				entity_mac TEXT NOT NULL REFERENCES entities(mac) ON DELETE CASCADE,
				tag_key TEXT NOT NULL,
				tag_value TEXT NOT NULL,
				PRIMARY KEY (entity_mac, tag_key)
			)`,
		},
		postgres: []string{
			`CREATE TABLE IF NOT EXISTS entity_metadata (
				entity_mac TEXT PRIMARY KEY REFERENCES entities(mac) ON DELETE CASCADE,
				title TEXT,
				description TEXT,
				additional_json TEXT NOT NULL DEFAULT '{}'
			)`,
			`CREATE TABLE IF NOT EXISTS entity_tags (
				entity_mac TEXT NOT NULL REFERENCES entities(mac) ON DELETE CASCADE,
				tag_key TEXT NOT NULL,
				tag_value TEXT NOT NULL,
				PRIMARY KEY (entity_mac, tag_key)
			)`,
		},
	},
	{
		version: 3,
		sqlite: []string{
			`CREATE TABLE IF NOT EXISTS entity_dependencies (
				dependent_mac TEXT NOT NULL REFERENCES entities(mac) ON DELETE CASCADE,
				dependency_mac TEXT NOT NULL REFERENCES entities(mac) ON DELETE CASCADE,
				PRIMARY KEY (dependent_mac, dependency_mac),
				CHECK (dependent_mac <> dependency_mac)
			)`,
		},
		postgres: []string{
			`CREATE TABLE IF NOT EXISTS entity_dependencies (
				dependent_mac TEXT NOT NULL REFERENCES entities(mac) ON DELETE CASCADE,
				dependency_mac TEXT NOT NULL REFERENCES entities(mac) ON DELETE CASCADE,
				PRIMARY KEY (dependent_mac, dependency_mac),
				CHECK (dependent_mac <> dependency_mac)
			)`,
		},
	},
	{
		version: 4,
		sqlite: []string{
			`CREATE TABLE IF NOT EXISTS pending_observations (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				ip TEXT NOT NULL DEFAULT '',
				hostname TEXT NOT NULL DEFAULT '',
				discovered_at TIMESTAMP NOT NULL
			)`,
		},
		postgres: []string{
			`CREATE TABLE IF NOT EXISTS pending_observations (
				id BIGSERIAL PRIMARY KEY,
				ip TEXT NOT NULL DEFAULT '',
				hostname TEXT NOT NULL DEFAULT '',
				discovered_at TIMESTAMP NOT NULL
			)`,
		},
	},
	{
		version: 5,
		sqlite: []string{
			`CREATE TABLE IF NOT EXISTS services (
				entity_mac TEXT NOT NULL REFERENCES entities(mac) ON DELETE CASCADE,
				port INTEGER NOT NULL,
				protocol TEXT NOT NULL,
				possible_service TEXT NOT NULL DEFAULT '',
				status TEXT NOT NULL,
				first_seen_at TIMESTAMP NOT NULL,
				last_seen_at TIMESTAMP NOT NULL,
				last_verified_at TIMESTAMP,
				retry_count INTEGER NOT NULL DEFAULT 0,
				state_since TIMESTAMP,
				PRIMARY KEY (entity_mac, port, protocol)
			)`,
			`CREATE TABLE IF NOT EXISTS service_verifications (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				entity_mac TEXT NOT NULL REFERENCES entities(mac) ON DELETE CASCADE,
				port INTEGER NOT NULL,
				protocol TEXT NOT NULL,
				possible_service TEXT NOT NULL DEFAULT '',
				status TEXT NOT NULL,
				success BOOLEAN NOT NULL,
				retry_count INTEGER NOT NULL,
				verified_at TIMESTAMP NOT NULL
			)`,
		},
		postgres: []string{
			`CREATE TABLE IF NOT EXISTS services (
				entity_mac TEXT NOT NULL REFERENCES entities(mac) ON DELETE CASCADE,
				port INTEGER NOT NULL,
				protocol TEXT NOT NULL,
				possible_service TEXT NOT NULL DEFAULT '',
				status TEXT NOT NULL,
				first_seen_at TIMESTAMP NOT NULL,
				last_seen_at TIMESTAMP NOT NULL,
				last_verified_at TIMESTAMP,
				retry_count INTEGER NOT NULL DEFAULT 0,
				state_since TIMESTAMP,
				PRIMARY KEY (entity_mac, port, protocol)
			)`,
			`CREATE TABLE IF NOT EXISTS service_verifications (
				id BIGSERIAL PRIMARY KEY,
				entity_mac TEXT NOT NULL REFERENCES entities(mac) ON DELETE CASCADE,
				port INTEGER NOT NULL,
				protocol TEXT NOT NULL,
				possible_service TEXT NOT NULL DEFAULT '',
				status TEXT NOT NULL,
				success BOOLEAN NOT NULL,
				retry_count INTEGER NOT NULL,
				verified_at TIMESTAMP NOT NULL
			)`,
		},
	},
}

// OpenSQLite opens a SQLite-backed store at path.
func OpenSQLite(path string) (*Store, error) {
	return open("sqlite", path, sqliteDialect)
}

// OpenPostgres opens a PostgreSQL-backed store using a pgx-compatible DSN.
func OpenPostgres(dsn string) (*Store, error) {
	return open("pgx", dsn, postgresDialect)
}

func open(driverName, dsn string, d dialect) (*Store, error) {
	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("open %s store: %w", driverName, err)
	}
	if d == sqliteDialect {
		db.SetMaxOpenConns(1)
		if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
			db.Close()
			return nil, fmt.Errorf("enable SQLite foreign keys: %w", err)
		}
		if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
			db.Close()
			return nil, fmt.Errorf("set SQLite busy timeout: %w", err)
		}
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping %s store: %w", driverName, err)
	}
	return &Store{db: db, dialect: d}, nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

type migrationExecutor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

const postgresMigrationLockKey int64 = 0x4c41424956455731

// Migrate applies all pending versioned migrations.
func (s *Store) Migrate(ctx context.Context) error {
	for _, m := range migrations {
		var err error
		if s.dialect == postgresDialect {
			err = s.migratePostgres(ctx, m)
		} else {
			err = s.migrateSQLite(ctx, m)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) migratePostgres(ctx context.Context, m migration) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration %d: %w", m.version, err)
	}
	defer tx.Rollback()
	// Serialize migration runs before creating schema_migrations.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(`+s.bind(1)+`)`, postgresMigrationLockKey); err != nil {
		return fmt.Errorf("lock migration %d: %w", m.version, err)
	}
	if err := s.applyMigration(ctx, tx, m); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration %d: %w", m.version, err)
	}
	return nil
}

func (s *Store) migrateSQLite(ctx context.Context, m migration) error {
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire SQLite migration connection: %w", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `PRAGMA busy_timeout = 5000`); err != nil {
		return fmt.Errorf("set SQLite migration busy timeout: %w", err)
	}
	// Acquire the write lock before checking schema_migrations.
	if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		return fmt.Errorf("begin SQLite migration %d: %w", m.version, err)
	}
	defer conn.ExecContext(context.Background(), `ROLLBACK`)
	if err := s.applyMigration(ctx, conn, m); err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
		return fmt.Errorf("commit SQLite migration %d: %w", m.version, err)
	}
	return nil
}

func (s *Store) applyMigration(ctx context.Context, tx migrationExecutor, m migration) error {
	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at TIMESTAMP NOT NULL
	)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	var count int
	query := `SELECT COUNT(*) FROM schema_migrations WHERE version = ` + s.bind(1)
	if err := tx.QueryRowContext(ctx, query, m.version).Scan(&count); err != nil {
		return fmt.Errorf("check migration %d: %w", m.version, err)
	}
	if count > 0 {
		return nil
	}
	statements := m.sqlite
	if s.dialect == postgresDialect {
		statements = m.postgres
	}
	for _, statement := range statements {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("migration %d: %w", m.version, err)
		}
	}
	insert := `INSERT INTO schema_migrations (version, applied_at) VALUES (` + s.bind(1) + `, ` + s.bind(2) + `)`
	if _, err := tx.ExecContext(ctx, insert, m.version, time.Now().UTC()); err != nil {
		return fmt.Errorf("record migration %d: %w", m.version, err)
	}
	return nil
}

// UpsertEntity inserts or updates an entity while preserving its MAC identity.
func (s *Store) UpsertEntity(ctx context.Context, entity domain.Entity) error {
	mac, err := entity.Key()
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	query := `INSERT INTO entities (mac, ip, hostname, availability, created_at, updated_at)
		VALUES (` + s.bind(1) + `, ` + s.bind(2) + `, ` + s.bind(3) + `, ` + s.bind(4) + `, ` + s.bind(5) + `, ` + s.bind(6) + `)
		ON CONFLICT(mac) DO UPDATE SET
			ip = excluded.ip,
			hostname = excluded.hostname,
			availability = excluded.availability,
			updated_at = excluded.updated_at`
	_, err = s.db.ExecContext(ctx, query, mac, entity.IP, entity.Hostname, entity.Availability, now, now)
	if err != nil {
		return fmt.Errorf("upsert entity %s: %w", mac, err)
	}
	return nil
}

// GetEntity retrieves an entity by MAC address.
func (s *Store) GetEntity(ctx context.Context, rawMAC string) (domain.Entity, error) {
	mac, err := domain.NormalizeMAC(rawMAC)
	if err != nil {
		return domain.Entity{}, err
	}
	query := `SELECT mac, ip, hostname, availability FROM entities WHERE mac = ` + s.bind(1)
	var entity domain.Entity
	if err := s.db.QueryRowContext(ctx, query, mac).Scan(&entity.MAC, &entity.IP, &entity.Hostname, &entity.Availability); err != nil {
		return domain.Entity{}, fmt.Errorf("get entity %s: %w", mac, err)
	}
	return entity, nil
}

func (s *Store) bind(n int) string {
	if s.dialect == postgresDialect {
		return fmt.Sprintf("$%d", n)
	}
	return "?"
}
