package database

import (
	"fmt"
	"todoV2/configs"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Database struct {
	DB *gorm.DB
}

func NewDatabase(conf *configs.Configs) (*Database, error) {
	if conf == nil || conf.Db.Dsn == "" {
		return nil, fmt.Errorf("database config is nil or DSN is empty")
	}

	db, err := gorm.Open(postgres.Open(conf.Db.Dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return &Database{DB: db}, nil
}
