package db

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func New(dsn string) (*gorm.DB, error) {
	database, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return database, nil
}
