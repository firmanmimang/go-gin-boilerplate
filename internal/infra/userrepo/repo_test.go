package userrepo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"gorm.io/gorm"

	"go-gin-boilerplate/internal/domain/user"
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

func TestRepository_CreateGetByIDAndEmail(t *testing.T) {
	db := newTestDB(t)
	if err := db.AutoMigrate(&user.User{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	repo := New(db)
	ctx := context.Background()

	model := &user.User{
		Name:         "Lee",
		Email:        "lee@example.com",
		PasswordHash: "hash",
	}
	if err := repo.Create(ctx, model); err != nil {
		t.Fatalf("create: %v", err)
	}
	if model.ID == 0 {
		t.Fatal("expected ID to be set")
	}

	byID, err := repo.GetByID(ctx, model.ID)
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if byID.Email != model.Email || byID.Name != model.Name {
		t.Fatalf("unexpected model: %#v", byID)
	}

	byEmail, err := repo.GetByEmail(ctx, model.Email)
	if err != nil {
		t.Fatalf("get by email: %v", err)
	}
	if byEmail.ID != model.ID {
		t.Fatalf("unexpected model: %#v", byEmail)
	}
}

func TestRepository_GetByEmail_NotFound(t *testing.T) {
	db := newTestDB(t)
	if err := db.AutoMigrate(&user.User{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	repo := New(db)
	_, err := repo.GetByEmail(context.Background(), "missing@example.com")
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected not found, got: %v", err)
	}
}
