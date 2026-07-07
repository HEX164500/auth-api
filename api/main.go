package main

import (
	"auth-api/conf"
	"auth-api/services"
)

func main() {
	conf.ParsePropertiesFile()
	services.OpenORMConnection()
}
