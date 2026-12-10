package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func disposableDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("SKI_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set SKI_TEST_DATABASE_URL to the disposable ski_final_test database")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ConnConfig.Database != "ski_final_test" {
		t.Fatal("only a disposable database named ski_final_test is supported")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	root, err := pgxpool.NewWithConfig(ctx, cfg.Copy())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(root.Close)
	var database string
	if err := root.QueryRow(ctx, "SELECT current_database()").Scan(&database); err != nil || database != "ski_final_test" {
		t.Fatalf("unexpected test database %q: %v", database, err)
	}
	if _, err := root.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS btree_gist WITH SCHEMA public"); err != nil {
		t.Fatal(err)
	}

	schema := pgx.Identifier{fmt.Sprintf("ski_test_%d", time.Now().UnixNano())}.Sanitize()
	if _, err := root.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := root.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})

	cfg.ConnConfig.RuntimeParams["search_path"] = schema + ", public"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	for _, migration := range []string{
		"000001_init", "000005_lesson_user_no_overlap", "000006_equipment_sport_type", "000007_rental_actual_times",
		"000008_instructor_time_off", "000009_equipment_unit_history",
	} {
		sql, err := os.ReadFile(filepath.Join("..", "..", "migrations", migration+".up.sql"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("apply %s: %v", migration, err)
		}
	}

	return pool
}
