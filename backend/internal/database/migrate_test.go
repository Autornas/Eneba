package database_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Autornas/Eneba/backend/internal/database/dbtest"
)

// Proves the catalog CHECK / UNIQUE constraints reject bad data at the database level.
func TestCatalogConstraints(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()

	mustExec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	mustExec(`INSERT INTO platforms (slug, name) VALUES ('steam', 'Steam')`)
	mustExec(`INSERT INTO regions (slug, name) VALUES ('global', 'GLOBAL')`)
	mustExec(`INSERT INTO sellers (name, rating) VALUES ('Acme', 4.5)`)
	mustExec(`INSERT INTO products (slug, name, platform_id, region_id, kind, retail_price_cents)
	          VALUES ('game', 'Game', 1, 1, 'game', 1000)`)
	mustExec(`INSERT INTO offers (product_id, seller_id, price_cents) VALUES (1, 1, 900)`)

	const (
		checkViolation  = "23514"
		uniqueViolation = "23505"
		fkViolation     = "23503"
	)
	cases := []struct {
		name, sql, code string
	}{
		{"offer price must be > 0", `INSERT INTO offers (product_id, seller_id, price_cents)
			VALUES (1, 1, 0)`, checkViolation},
		{"one offer per seller and product", `INSERT INTO offers (product_id, seller_id, price_cents)
			VALUES (1, 1, 800)`, uniqueViolation},
		{"retail price must be > 0", `INSERT INTO products (slug, name, platform_id, region_id, kind, retail_price_cents)
			VALUES ('free', 'Free', 1, 1, 'game', 0)`, checkViolation},
		{"unknown product kind", `INSERT INTO products (slug, name, platform_id, region_id, kind, retail_price_cents)
			VALUES ('x', 'X', 1, 1, 'hardware', 100)`, checkViolation},
		{"slug must be url-safe", `INSERT INTO products (slug, name, platform_id, region_id, kind, retail_price_cents)
			VALUES ('Bad Slug', 'X', 1, 1, 'game', 100)`, checkViolation},
		{"duplicate product slug", `INSERT INTO products (slug, name, platform_id, region_id, kind, retail_price_cents)
			VALUES ('game', 'Other', 1, 1, 'game', 100)`, uniqueViolation},
		{"product needs a real platform", `INSERT INTO products (slug, name, platform_id, region_id, kind, retail_price_cents)
			VALUES ('y', 'Y', 99, 1, 'game', 100)`, fkViolation},
		{"rating between 0 and 5", `INSERT INTO sellers (name, rating) VALUES ('Too Good', 5.5)`, checkViolation},
		{"unknown key status", `INSERT INTO keys (offer_id, code, status) VALUES (1, 'K1', 'lost')`, checkViolation},
		{"duplicate key code", `INSERT INTO keys (offer_id, code) VALUES (1, 'K2'), (1, 'K2')`, uniqueViolation},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := pool.Exec(ctx, tc.sql)
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != tc.code {
				t.Fatalf("got %v, want SQLSTATE %s", err, tc.code)
			}
		})
	}
}
