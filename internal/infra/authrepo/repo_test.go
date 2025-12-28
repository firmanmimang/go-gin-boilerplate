package authrepo

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"go-gin-boilerplate/internal/domain/auth"
	"go-gin-boilerplate/internal/infra/db"
)

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	driver := os.Getenv("TEST_DATABASE_DRIVER")
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if driver == "" {
		driver = "sqlite"
	}

	name := strings.ReplaceAll(t.Name(), "/", "_")
	if dsn == "" && driver == "sqlite" {
		dsn = fmt.Sprintf("file:%s?mode=memory&cache=shared", name)
	} else if dsn == "" {
		t.Fatalf("TEST_DATABASE_DSN required for driver %s", driver)
	}

	db, err := db.New(driver, dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	return db
}

func TestRepository_CreateGetRevoke(t *testing.T) {
	db := newTestDB(t)
	if err := db.AutoMigrate(&auth.RefreshToken{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	repo := New(db)
	ctx := context.Background()

	expiresAt := time.Now().Add(2 * time.Hour)
	model := &auth.RefreshToken{
		Token:     "token-123",
		UserID:    42,
		ExpiresAt: expiresAt,
		UserAgent: "test-agent",
		Location:  "127.0.0.1",
	}
	if err := repo.Create(ctx, model); err != nil {
		t.Fatalf("create: %v", err)
	}
	if model.ID == 0 {
		t.Fatal("expected ID to be set")
	}

	got, err := repo.GetByToken(ctx, model.Token)
	if err != nil {
		t.Fatalf("get by token: %v", err)
	}
	if got.UserID != model.UserID || got.Token != model.Token {
		t.Fatalf("unexpected model: %#v", got)
	}

	if err := repo.Revoke(ctx, model.Token); err != nil {
		t.Fatalf("revoke: %v", err)
	}

	revoked, err := repo.GetByToken(ctx, model.Token)
	if err != nil {
		t.Fatalf("get after revoke: %v", err)
	}
	if revoked.RevokedAt == nil {
		t.Fatal("expected revoked_at to be set")
	}
}
