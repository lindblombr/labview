package persistence_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/fergusstrange/embedded-postgres/v2/eptest"
	"github.com/lindblombr/labview/internal/domain"
	"github.com/lindblombr/labview/internal/persistence"
)

func newRegressionStore(t *testing.T, engine string) *persistence.Store {
	t.Helper()
	var store *persistence.Store
	var err error
	if engine == "postgres" {
		pg := eptest.Start(t)
		store, err = persistence.OpenPostgres(pg.ConnectionURL())
	} else {
		store, err = persistence.OpenSQLite(filepath.Join(t.TempDir(), "regression.db"))
	}
	if err != nil {
		t.Fatalf("open %s store: %v", engine, err)
	}
	t.Cleanup(func() { store.Close() })
	ctx := context.Background()
	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("migrate %s store: %v", engine, err)
	}
	if err := store.UpsertEntity(ctx, domain.Entity{MAC: "AA-BB-CC-DD-EE-FF", IP: "192.168.1.10"}); err != nil {
		t.Fatalf("upsert regression entity: %v", err)
	}
	return store
}

func TestServiceVerificationRejectsNegativeRetryCount(t *testing.T) {
	for _, engine := range []string{"sqlite", "postgres"} {
		t.Run(engine, func(t *testing.T) {
			store := newRegressionStore(t, engine)
			verification := domain.ServiceVerification{
				EntityMAC:  "AA-BB-CC-DD-EE-FF",
				Port:       443,
				Protocol:   "tcp",
				Status:     "down",
				RetryCount: -1,
				VerifiedAt: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC),
			}
			if err := store.RecordServiceVerification(context.Background(), verification); err == nil {
				t.Fatal("RecordServiceVerification accepted a negative retry count")
			}
		})
	}
}

func newRegressionStorePair(t *testing.T, engine string) (*persistence.Store, *persistence.Store) {
	t.Helper()
	var dsn string
	if engine == "postgres" {
		pg := eptest.Start(t)
		dsn = pg.ConnectionURL()
	} else {
		dsn = filepath.Join(t.TempDir(), "regression-pair.db")
	}
	stores := make([]*persistence.Store, 2)
	for i := range stores {
		var store *persistence.Store
		var err error
		if engine == "postgres" {
			store, err = persistence.OpenPostgres(dsn)
		} else {
			store, err = persistence.OpenSQLite(dsn)
		}
		if err != nil {
			t.Fatalf("open %s store %d: %v", engine, i, err)
		}
		stores[i] = store
		t.Cleanup(func() { store.Close() })
	}
	ctx := context.Background()
	if err := stores[0].Migrate(ctx); err != nil {
		t.Fatalf("migrate %s store: %v", engine, err)
	}
	if err := stores[0].UpsertEntity(ctx, domain.Entity{MAC: "AA-BB-CC-DD-EE-FF", IP: "192.168.1.10"}); err != nil {
		t.Fatalf("upsert regression entity: %v", err)
	}
	return stores[0], stores[1]
}

func TestServiceStateSinceFollowsStatusTransition(t *testing.T) {
	for _, engine := range []string{"sqlite", "postgres"} {
		t.Run(engine, func(t *testing.T) {
			store := newRegressionStore(t, engine)
			ctx := context.Background()
			first := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
			base := domain.ServiceVerification{
				EntityMAC:  "AA-BB-CC-DD-EE-FF",
				Port:       443,
				Protocol:   "tcp",
				Status:     "down",
				RetryCount: 5,
				VerifiedAt: first,
			}
			if err := store.RecordServiceVerification(ctx, base); err != nil {
				t.Fatalf("record down verification: %v", err)
			}
			base.Status = "unverified"
			base.VerifiedAt = first.Add(time.Minute)
			if err := store.RecordServiceVerification(ctx, base); err != nil {
				t.Fatalf("record unverified verification: %v", err)
			}
			service, err := store.GetService(ctx, base.EntityMAC, base.Port, base.Protocol)
			if err != nil {
				t.Fatalf("get service: %v", err)
			}
			if service.StateSince == nil || !service.StateSince.Equal(base.VerifiedAt) {
				t.Fatalf("state_since = %v, want new transition %s", service.StateSince, base.VerifiedAt)
			}
		})
	}
}

func TestConcurrentMigrate(t *testing.T) {
	for _, engine := range []string{"sqlite", "postgres"} {
		t.Run(engine, func(t *testing.T) {
			ctx := context.Background()
			var dsn string
			if engine == "postgres" {
				pg := eptest.Start(t)
				dsn = pg.ConnectionURL()
			} else {
				dsn = filepath.Join(t.TempDir(), "concurrent-migrate.db")
			}
			stores := make([]*persistence.Store, 2)
			for i := range stores {
				var store *persistence.Store
				var err error
				if engine == "postgres" {
					store, err = persistence.OpenPostgres(dsn)
				} else {
					store, err = persistence.OpenSQLite(dsn)
				}
				if err != nil {
					t.Fatalf("open store %d: %v", i, err)
				}
				stores[i] = store
				t.Cleanup(func() { store.Close() })
			}
			start := make(chan struct{})
			errs := make(chan error, len(stores))
			for _, store := range stores {
				go func() {
					<-start
					errs <- store.Migrate(ctx)
				}()
			}
			close(start)
			for range stores {
				if err := <-errs; err != nil {
					t.Errorf("concurrent Migrate: %v", err)
				}
			}
		})
	}
}

func TestGetMetadataReadsConsistentSnapshot(t *testing.T) {
	for _, engine := range []string{"sqlite", "postgres"} {
		t.Run(engine, func(t *testing.T) {
			firstStore, secondStore := newRegressionStorePair(t, engine)
			ctx := context.Background()
			setMetadata := func(generation string) error {
				title := generation
				return firstStore.SetMetadata(ctx, "AA-BB-CC-DD-EE-FF", domain.Metadata{
					Title:      &title,
					Tags:       map[string]string{"generation": generation},
					Additional: map[string]any{"generation": generation},
				})
			}
			if err := setMetadata("initial"); err != nil {
				t.Fatalf("set initial metadata: %v", err)
			}
			const iterations = 100
			start := make(chan struct{})
			errs := make(chan error, 2)
			go func() {
				<-start
				for i := 0; i < iterations; i++ {
					generation := "a"
					if i%2 == 1 {
						generation = "b"
					}
					if err := setMetadata(generation); err != nil {
						errs <- fmt.Errorf("set metadata: %w", err)
						return
					}
				}
				errs <- nil
			}()
			go func() {
				<-start
				for i := 0; i < iterations; i++ {
					metadata, err := secondStore.GetMetadata(ctx, "AA-BB-CC-DD-EE-FF")
					if err != nil {
						errs <- fmt.Errorf("get metadata: %w", err)
						return
					}
					generation := ""
					if metadata.Title != nil {
						generation = *metadata.Title
					}
					if generation == "" || metadata.Tags["generation"] != generation || metadata.Additional["generation"] != generation {
						errs <- fmt.Errorf("inconsistent metadata: %+v", metadata)
						return
					}
				}
				errs <- nil
			}()
			close(start)
			for range 2 {
				if err := <-errs; err != nil {
					t.Error(err)
				}
			}
		})
	}
}

func TestConcurrentServiceVerificationPreservesSuccessfulState(t *testing.T) {
	for _, engine := range []string{"sqlite", "postgres"} {
		t.Run(engine, func(t *testing.T) {
			firstStore, secondStore := newRegressionStorePair(t, engine)
			ctx := context.Background()
			baseTime := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
			const rounds = 50
			for i := 0; i < rounds; i++ {
				port := 1000 + i
				successAt := baseTime.Add(time.Duration(i) * time.Hour)
				failureAt := successAt.Add(time.Minute)
				success := domain.ServiceVerification{
					EntityMAC:  "AA-BB-CC-DD-EE-FF",
					Port:       port,
					Protocol:   "tcp",
					Status:     "up",
					Success:    true,
					RetryCount: 0,
					VerifiedAt: successAt,
				}
				failure := domain.ServiceVerification{
					EntityMAC:  "AA-BB-CC-DD-EE-FF",
					Port:       port,
					Protocol:   "tcp",
					Status:     "down",
					Success:    false,
					RetryCount: 1,
					VerifiedAt: failureAt,
				}
				start := make(chan struct{})
				errs := make(chan error, 2)
				go func() {
					<-start
					errs <- firstStore.RecordServiceVerification(ctx, success)
				}()
				go func() {
					<-start
					errs <- secondStore.RecordServiceVerification(ctx, failure)
				}()
				close(start)
				for range 2 {
					if err := <-errs; err != nil {
						t.Fatalf("concurrent RecordServiceVerification round %d: %v", i, err)
					}
				}
				service, err := firstStore.GetService(ctx, success.EntityMAC, port, "tcp")
				if err != nil {
					t.Fatalf("get service round %d: %v", i, err)
				}
				if service.Status == "down" && (service.LastVerifiedAt == nil || !service.LastVerifiedAt.Equal(successAt)) {
					t.Fatalf("round %d: last_verified_at = %v, want successful verification %s", i, service.LastVerifiedAt, successAt)
				}
				if service.Status == "up" && (service.LastVerifiedAt == nil || !service.LastVerifiedAt.Equal(successAt)) {
					t.Fatalf("round %d: last_verified_at = %v, want successful verification %s", i, service.LastVerifiedAt, successAt)
				}
			}
		})
	}
}
