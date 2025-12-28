package db

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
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

	database, err := New(driver, dsn)
	if err != nil {
		t.Fatalf("new db: %v", err)
	}

	sqlDB, err := database.DB()
	if err != nil {
		t.Fatalf("get sql db: %v", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("ping: %v", err)
	}
}
