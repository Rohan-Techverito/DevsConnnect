package store

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func migrationTestPool(t *testing.T, schema string) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(admin.Close)
	if _, err := admin.Exec(ctx, `DROP SCHEMA IF EXISTS `+schema+` CASCADE`); err != nil {
		t.Fatalf("drop schema: %v", err)
	}
	if _, err := admin.Exec(ctx, `CREATE SCHEMA `+schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse dsn: %v", err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestMigrateConcurrentStarts(t *testing.T) {
	pool := migrationTestPool(t, "devsconnect_migrate_concurrent")
	ctx := context.Background()

	const workers = 5
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- Migrate(ctx, pool)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent migrate: %v", err)
		}
	}

	var applied int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&applied); err != nil {
		t.Fatalf("count migrations: %v", err)
	}
	if applied != 1 {
		t.Fatalf("schema_migrations rows = %d, want 1", applied)
	}
	var users int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM "User"`).Scan(&users); err != nil {
		t.Fatalf("query User: %v", err)
	}
}

func TestMigrateBaselinesLegacyPrismaDatabase(t *testing.T) {
	pool := migrationTestPool(t, "devsconnect_migrate_legacy")
	ctx := context.Background()

	// A database managed by the previous Prisma deployment already has the
	// schema and _prisma_migrations.
	for _, q := range []string{
		`CREATE TABLE "_prisma_migrations" (id TEXT PRIMARY KEY)`,
		`CREATE TABLE "User" (id SERIAL PRIMARY KEY)`,
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatalf("seed legacy schema: %v", err)
		}
	}
	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate legacy: %v", err)
	}
	var applied int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&applied); err != nil {
		t.Fatalf("count migrations: %v", err)
	}
	if applied != 1 {
		t.Fatalf("schema_migrations rows = %d, want 1", applied)
	}
	// The initial DDL was not replayed: the legacy table is untouched.
	var columns int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = 'User'`).Scan(&columns); err != nil {
		t.Fatalf("count columns: %v", err)
	}
	if columns != 1 {
		t.Fatalf("legacy User was altered: %d columns", columns)
	}
}
