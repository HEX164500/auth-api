package services

import (
	"auth-api/conf"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var Gorm *gorm.DB

func OpenORMConnection() {
	connectionString, err := conf.GetPropertyString("database.url")

	if err != nil {
		panic(err)
	}

	db, err := gorm.Open(postgres.Open(connectionString), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})

	if err != nil {
		panic(err)
	}

	Gorm = db
}
