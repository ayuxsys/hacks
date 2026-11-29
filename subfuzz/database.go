package main

import (
	"github.com/ayuxsys/pkg/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var conn *DatabaseConnection

type DatabaseConnection struct {
	*gorm.DB
}

func ConnnectDatabase(dsn string) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Warn)})
	if err != nil {
		log.Err.Fatal(err)
	}
	conn = &DatabaseConnection{db}
}
