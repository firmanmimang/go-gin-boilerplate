package productrepo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"gorm.io/gorm"

	"go-gin-boilerplate/internal/domain/product"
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

func TestRepository_CreateAndGetByID(t *testing.T) {
	db := newTestDB(t)
	if err := db.AutoMigrate(&product.Product{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	repo := New(db)
	ctx := context.Background()

	model := &product.Product{Name: "Tea", Price: 1200}
	if err := repo.Create(ctx, model); err != nil {
		t.Fatalf("create: %v", err)
	}
	if model.ID == 0 {
		t.Fatal("expected ID to be set")
	}

	got, err := repo.GetByID(ctx, model.ID)
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if got.Name != model.Name || got.Price != model.Price {
		t.Fatalf("unexpected model: %#v", got)
	}
}

func TestRepository_GetByID_NotFound(t *testing.T) {
	db := newTestDB(t)
	if err := db.AutoMigrate(&product.Product{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	repo := New(db)
	_, err := repo.GetByID(context.Background(), 999)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected not found, got: %v", err)
	}
}
