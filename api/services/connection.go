package services

import (
	"auth-api/conf"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var Gorm *gorm.DB

func OpenORMConnection() {
	connectionString, err := conf.GetPropertyString("database.url")

	if err != nil {
		panic(err)
	}

	db, err := gorm.Open(postgres.Open(connectionString), &gorm.Config{})

	if err != nil {
		panic(err)
	}

	Gorm = db
}
