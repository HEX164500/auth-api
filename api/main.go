package main

import (
	"auth-api/conf"
	"auth-api/services"
	"fmt"
)

func main() {
	conf.ParsePropertiesFile()
	services.OpenORMConnection()

	fmt.Println(services.GetTokenSignedString(true, "tenant", "lucas", "1234"))
}
