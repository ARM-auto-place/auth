//go:build integration

package postgres

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

func TestRegistration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires an isolated migrated users database")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	storage := NewAuthStorage(zerolog.Nop(), &manager{master: pool, replica: pool})
	email := uuid.NewString() + "@example.test"
	id, err := storage.UserRegister(ctx, email, "test-hash")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(ctx, `DELETE FROM users."user" WHERE id=$1`, id)
	var role string
	if err := pool.QueryRow(ctx, `SELECT role FROM users.user_role WHERE user_id=$1`, id).Scan(&role); err != nil || role != "owner" {
		t.Fatalf("role=%q err=%v", role, err)
	}
	got, err := storage.GetUserCredentialsByEmail(ctx, strings.ToUpper(email))
	if err != nil || got == nil || got.UserID != id || got.HashPassword != "test-hash" {
		t.Fatalf("credentials lookup failed: %v", err)
	}
	if _, err := storage.UserRegister(ctx, strings.ToUpper(email), "test-hash"); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("expected duplicate, got %v", err)
	}
}
